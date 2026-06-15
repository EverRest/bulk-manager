// Command loadtest runs a smoke performance load against a live m-bulk-manager stack
// (API + worker + RabbitMQ + mock-wfa or real consumer).
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/config"
	"m-bulk-manager-go/internal/infrastructure/rabbitmq"
	"m-bulk-manager-go/pkg/bulkprocess"
)

type settings struct {
	baseURL       string
	mockWFAURL    string
	jobs          int
	itemsPerJob   int
	chunkSize     int
	timeout       time.Duration
	pollEvery     time.Duration
	minItemsPerSec float64
}

type jobResult struct {
	key         string
	items       int
	setup       time.Duration
	pipeline    time.Duration
	processed   uint64
	failed      uint64
	status      string
	err         error
}

func main() {
	cfg := loadSettings()
	appCfg := config.Load()

	if err := preflight(cfg.baseURL); err != nil {
		fail("preflight: %v", err)
	}

	runID := time.Now().UTC().Format("20060102-150405")
	totalItems := cfg.jobs * cfg.itemsPerJob

	fmt.Printf("Load test run=%s jobs=%d items/job=%d chunk_size=%d total_items=%d\n",
		runID, cfg.jobs, cfg.itemsPerJob, cfg.chunkSize, totalItems)
	fmt.Printf("API=%s\n", cfg.baseURL)

	startAll := time.Now()
	results := make([]jobResult, cfg.jobs)
	var wg sync.WaitGroup
	wg.Add(cfg.jobs)

	for i := 0; i < cfg.jobs; i++ {
		i := i
		go func() {
			defer wg.Done()
			key := fmt.Sprintf("load-%s-%d", runID, i)
			results[i] = runJob(context.Background(), cfg, appCfg, key)
		}()
	}
	wg.Wait()

	elapsed := time.Since(startAll)
	printReport(cfg, results, elapsed, mockConsumeCount(cfg.mockWFAURL))

	if err := validateResults(cfg, results, elapsed); err != nil {
		fail("%v", err)
	}
	fmt.Println("Load test passed")
}

func loadSettings() settings {
	apiPort := envInt("API_PUBLISH_PORT", 8012)
	mockPort := envInt("MOCK_WFA_PUBLISH_PORT", 8090)

	s := settings{
		baseURL:    strings.TrimRight(envStr("BASE_URL", fmt.Sprintf("http://127.0.0.1:%d", apiPort)), "/"),
		mockWFAURL: strings.TrimRight(envStr("MOCK_WFA_URL", fmt.Sprintf("http://127.0.0.1:%d", mockPort)), "/"),
		jobs:       envInt("LOAD_JOBS", 2),
		itemsPerJob: envInt("LOAD_ITEMS", 25),
		chunkSize:  envInt("LOAD_CHUNK_SIZE", 1),
		timeout:    time.Duration(envInt("LOAD_TIMEOUT", 180)) * time.Second,
		pollEvery:  time.Duration(envInt("LOAD_POLL_MS", 500)) * time.Millisecond,
		minItemsPerSec: envFloat("LOAD_MIN_ITEMS_PER_SEC", 0),
	}

	if s.jobs < 1 {
		s.jobs = 1
	}
	if s.itemsPerJob < 1 {
		s.itemsPerJob = 1
	}
	if s.chunkSize < 1 {
		s.chunkSize = 1
	}
	if s.pollEvery < 100*time.Millisecond {
		s.pollEvery = 100 * time.Millisecond
	}
	if s.chunkSize > 1 {
		fmt.Fprintln(os.Stderr, "WARN: LOAD_CHUNK_SIZE>1 needs a real /api/bulk/consume/{tag}/tag consumer (mock-wfa supports item mode only); use LOAD_CHUNK_SIZE=1 for compose smoke load")
	}
	return s
}

func runJob(ctx context.Context, cfg settings, appCfg config.Config, key string) jobResult {
	res := jobResult{key: key, items: cfg.itemsPerJob}
	setupStart := time.Now()

	if err := apiForm(ctx, cfg.baseURL, http.MethodPost, "/v1/bulkProcesses", url.Values{
		"key":         {key},
		"items":       {strconv.Itoa(cfg.itemsPerJob)},
		"svc":         {"wfa"},
		"chunk_size":  {strconv.Itoa(cfg.chunkSize)},
	}); err != nil {
		res.err = fmt.Errorf("create: %w", err)
		return res
	}

	if err := publishTmpMessages(appCfg.RabbitMQ, key, cfg.itemsPerJob); err != nil {
		res.err = fmt.Errorf("publish: %w", err)
		return res
	}

	if err := apiForm(ctx, cfg.baseURL, http.MethodPut, "/v1/bulkProcesses/"+key, url.Values{
		"status": {"processing"},
	}); err != nil {
		res.err = fmt.Errorf("start processing: %w", err)
		return res
	}

	res.setup = time.Since(setupStart)
	pipelineStart := time.Now()

	deadline := time.Now().Add(cfg.timeout)
	for time.Now().Before(deadline) {
		proc, err := fetchProcess(ctx, cfg.baseURL, key)
		if err != nil {
			res.err = err
			return res
		}
		res.status = proc.Status
		res.processed = proc.Processed
		res.failed = proc.Failed
		if proc.Status == "finished" {
			res.pipeline = time.Since(pipelineStart)
			return res
		}
		if proc.Status == "failed" || proc.Status == "cancelled" {
			res.err = fmt.Errorf("unexpected terminal status %q processed=%d failed=%d", proc.Status, proc.Processed, proc.Failed)
			res.pipeline = time.Since(pipelineStart)
			return res
		}
		select {
		case <-ctx.Done():
			res.err = ctx.Err()
			return res
		case <-time.After(cfg.pollEvery):
		}
	}

	res.err = fmt.Errorf("timed out after %s (status=%q processed=%d/%d failed=%d)",
		cfg.timeout, res.status, res.processed, cfg.itemsPerJob, res.failed)
	res.pipeline = time.Since(pipelineStart)
	return res
}

func publishTmpMessages(base config.RabbitMQ, processKey string, count int) error {
	tmpCfg := rabbitmq.TmpFromApp(base)
	tmpCfg.Queue = bulkprocess.TmpQueueName(tmpCfg.Queue, processKey)
	tmpCfg.Exchange = bulkprocess.TmpExchangeName(tmpCfg.Exchange, processKey)

	conn, err := rabbitmq.Dial(tmpCfg)
	if err != nil {
		return err
	}
	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()

	if err := ch.ExchangeDeclare(tmpCfg.Exchange, amqp.ExchangeTopic, false, true, false, false, nil); err != nil {
		return err
	}
	if _, err := ch.QueueDeclare(tmpCfg.Queue, false, true, false, false, nil); err != nil {
		return err
	}
	if err := ch.QueueBind(tmpCfg.Queue, "#", tmpCfg.Exchange, false, nil); err != nil {
		return err
	}

	ctx := context.Background()
	for i := 0; i < count; i++ {
		body, err := json.Marshal(dto.BulkMessage{
			Prefix: "wfa",
			Group:  "core",
			Entity: "loadtest",
			Action: "noop",
			Data:   map[string]any{"seq": i, "key": processKey},
		})
		if err != nil {
			return err
		}
		if err := ch.PublishWithContext(ctx, tmpCfg.Exchange, "", false, false, amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		}); err != nil {
			return err
		}
	}
	return nil
}

func preflight(baseURL string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/health/", nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("health HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return nil
}

func apiForm(ctx context.Context, baseURL, method, path string, form url.Values) error {
	req, err := http.NewRequestWithContext(ctx, method, baseURL+path, strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("%s %s HTTP %d: %s", method, path, resp.StatusCode, truncate(string(body), 512))
	}
	return nil
}

func fetchProcess(ctx context.Context, baseURL, key string) (dto.BulkProcessOutput, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/v1/bulkProcesses/"+key, nil)
	if err != nil {
		return dto.BulkProcessOutput{}, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return dto.BulkProcessOutput{}, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return dto.BulkProcessOutput{}, fmt.Errorf("GET process HTTP %d: %s", resp.StatusCode, truncate(string(body), 512))
	}
	var out dto.BulkProcessOutput
	if err := json.Unmarshal(body, &out); err != nil {
		return dto.BulkProcessOutput{}, err
	}
	return out, nil
}

func mockConsumeCount(mockURL string) int {
	if mockURL == "" {
		return -1
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, mockURL+"/__admin/requests", nil)
	if err != nil {
		return -1
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return -1
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return -1
	}
	var parsed struct {
		Requests []struct {
			Request struct {
				URL    string `json:"url"`
				Method string `json:"method"`
			} `json:"request"`
		} `json:"requests"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return -1
	}
	n := 0
	for _, r := range parsed.Requests {
		if r.Request.Method == http.MethodPost && strings.Contains(r.Request.URL, "/api/bulk/consume") {
			n++
		}
	}
	return n
}

func printReport(cfg settings, results []jobResult, elapsed time.Duration, mockConsumes int) {
	var okItems int
	var maxPipeline time.Duration
	failures := 0

	fmt.Println()
	fmt.Println("── job results ──")
	for _, r := range results {
		if r.err != nil {
			failures++
			fmt.Printf("  FAIL %s: %v\n", r.key, r.err)
			continue
		}
		okItems += r.items
		if r.pipeline > maxPipeline {
			maxPipeline = r.pipeline
		}
		fmt.Printf("  OK   %s items=%d setup=%s pipeline=%s processed=%d failed=%d\n",
			r.key, r.items, r.setup.Round(time.Millisecond), r.pipeline.Round(time.Millisecond), r.processed, r.failed)
	}

	throughput := float64(okItems) / elapsed.Seconds()
	fmt.Println()
	fmt.Println("── summary ──")
	fmt.Printf("  jobs_ok=%d jobs_fail=%d total_items=%d\n", cfg.jobs-failures, failures, cfg.jobs*cfg.itemsPerJob)
	fmt.Printf("  wall_time=%s\n", elapsed.Round(time.Millisecond))
	fmt.Printf("  throughput=%.2f items/s (wall clock)\n", throughput)
	if maxPipeline > 0 {
		fmt.Printf("  slowest_job_pipeline=%s\n", maxPipeline.Round(time.Millisecond))
	}
	if mockConsumes >= 0 {
		fmt.Printf("  mock_wfa_consume_requests=%d (WireMock admin)\n", mockConsumes)
	}
	if cfg.minItemsPerSec > 0 {
		fmt.Printf("  min_required_throughput=%.2f items/s\n", cfg.minItemsPerSec)
	}
}

func validateResults(cfg settings, results []jobResult, elapsed time.Duration) error {
	var errs []string
	okItems := 0
	for _, r := range results {
		if r.err != nil {
			errs = append(errs, fmt.Sprintf("%s: %v", r.key, r.err))
			continue
		}
		if r.status != "finished" {
			errs = append(errs, fmt.Sprintf("%s: status=%q", r.key, r.status))
		}
		if r.processed != uint64(r.items) {
			errs = append(errs, fmt.Sprintf("%s: processed=%d want=%d", r.key, r.processed, r.items))
		}
		if r.failed > 0 {
			errs = append(errs, fmt.Sprintf("%s: failed=%d", r.key, r.failed))
		}
		okItems += r.items
	}
	if len(errs) > 0 {
		return fmt.Errorf("%d job(s) failed:\n  %s", len(errs), strings.Join(errs, "\n  "))
	}

	if cfg.minItemsPerSec > 0 && elapsed > 0 {
		got := float64(okItems) / elapsed.Seconds()
		if got < cfg.minItemsPerSec {
			return fmt.Errorf("throughput %.2f items/s below minimum %.2f (wall %s)",
				got, cfg.minItemsPerSec, elapsed.Round(time.Millisecond))
		}
	}
	return nil
}

func envStr(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}

func envFloat(key string, def float64) float64 {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def
	}
	f, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return def
	}
	return f
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

func fail(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "ERROR: "+format+"\n", args...)
	os.Exit(1)
}
