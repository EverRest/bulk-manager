package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/pkg/bulkprocess"
)

const requestTimeout = 10800 * time.Second

var (
	marshalBulkMessage = func(v dto.BulkMessage) ([]byte, error) { return json.Marshal(v) }
	newConsumeItemRequest = func(ctx context.Context, url string, body []byte) (*http.Request, error) {
		return http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	}
	newConsumeChunkRequest = func(ctx context.Context, url string) (*http.Request, error) {
		return http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader([]byte("{}")))
	}
)

// TargetClient calls WFA /api/bulk/consume endpoints.
type TargetClient struct {
	HTTP   *http.Client
	Secret string
}

func NewTargetClient(secret string) *TargetClient {
	return &TargetClient{
		HTTP:   &http.Client{Timeout: requestTimeout},
		Secret: secret,
	}
}

func (c *TargetClient) ConsumeItem(ctx context.Context, baseURL string, msg dto.BulkMessage) (dto.ConsumeLog, error) {
	endpoint := strings.TrimRight(baseURL, "/") + "/api/bulk/consume"
	body, err := marshalBulkMessage(msg)
	if err != nil {
		return failLog(msg, err), nil
	}

	req, err := newConsumeItemRequest(ctx, endpoint, body)
	if err != nil {
		return failLog(msg, err), nil
	}
	c.setHeaders(req)

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return failLog(msg, err), nil
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	var parsed struct {
		Status  string `json:"status"`
		Message any    `json:"message"`
	}
	_ = json.Unmarshal(raw, &parsed)

	log := dto.ConsumeLog{
		Status:  bulkprocess.InformStatusSuccess,
		Message: nil,
		Payload: string(body),
	}
	if !respOK(resp.StatusCode) {
		log.Status = bulkprocess.InformStatusFail
		log.Message = firstMessage(parsed.Message, raw)
		return log, nil
	}
	if parsed.Status != "" && parsed.Status != "success" {
		log.Status = bulkprocess.InformStatusFail
		log.Message = firstMessage(parsed.Message, raw)
	}
	return log, nil
}

func (c *TargetClient) ConsumeChunk(ctx context.Context, baseURL, consumerTag string) ([]dto.ConsumeLog, error) {
	endpoint := fmt.Sprintf("%s/api/bulk/consume/%s/tag", strings.TrimRight(baseURL, "/"), consumerTag)
	req, err := newConsumeChunkRequest(ctx, endpoint)
	if err != nil {
		return nil, err
	}
	c.setHeaders(req)

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	if !respOK(resp.StatusCode) {
		return nil, fmt.Errorf("chunk consume HTTP %d: %s", resp.StatusCode, truncate(string(raw), 512))
	}

	var parsed struct {
		Logs []dto.ConsumeLog `json:"logs"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("chunk consume response missing logs: %w", err)
	}
	if parsed.Logs == nil {
		return nil, fmt.Errorf("chunk consume response missing logs field")
	}
	return parsed.Logs, nil
}

func (c *TargetClient) setHeaders(req *http.Request) {
	req.Header.Set("Authorization", "Bearer "+c.Secret)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
}

func respOK(code int) bool {
	return code >= 200 && code < 300
}

func failLog(msg dto.BulkMessage, err error) dto.ConsumeLog {
	b, _ := json.Marshal(msg)
	return dto.ConsumeLog{
		Status:  bulkprocess.InformStatusFail,
		Message: err.Error(),
		Payload: string(b),
	}
}

func firstMessage(msg any, raw []byte) any {
	if msg != nil {
		return msg
	}
	if len(raw) == 0 {
		return nil
	}
	return string(raw)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}
