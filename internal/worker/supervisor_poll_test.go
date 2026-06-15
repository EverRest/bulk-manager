package worker

import (
	"context"
	"errors"
	"testing"
	"time"

	"m-bulk-manager-go/internal/application/command"
	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/config"
	"m-bulk-manager-go/internal/domain/entity"
	"m-bulk-manager-go/internal/domain/valueobject"
	"m-bulk-manager-go/internal/infrastructure/memory"
)

type fakeItemListener struct {
	listen func(context.Context, valueobject.ProcessKey, time.Duration, func(context.Context, dto.BulkMessage) error) error
}

func (f *fakeItemListener) Listen(
	ctx context.Context,
	key valueobject.ProcessKey,
	thinking time.Duration,
	handler func(context.Context, dto.BulkMessage) error,
) error {
	if f.listen != nil {
		return f.listen(ctx, key, thinking, handler)
	}
	return nil
}

type fakeChunkListener struct {
	run func(context.Context, valueobject.ProcessKey, int, time.Duration, func(context.Context, string) bool) error
}

func (f *fakeChunkListener) Run(
	ctx context.Context,
	key valueobject.ProcessKey,
	chunkSize int,
	thinking time.Duration,
	handler func(context.Context, string) bool,
) error {
	if f.run != nil {
		return f.run(ctx, key, chunkSize, thinking, handler)
	}
	return nil
}

type stubRunItem struct {
	calls int
	err   error
}

func (s *stubRunItem) Execute(_ context.Context, _ valueobject.ProcessKey, _ dto.BulkMessage) error {
	s.calls++
	return s.err
}

type stubRunChunk struct {
	calls int
	err   error
}

func (s *stubRunChunk) Execute(_ context.Context, _ valueobject.ProcessKey, _, _ string) error {
	s.calls++
	return s.err
}

func TestPollOnce_ItemMode(t *testing.T) {
	repos := memory.NewRepos()
	ctx := context.Background()
	key := "poll-item-1"
	if err := repos.Processes.Save(ctx, &entity.BulkProcess{
		Key: mustKey(t, key), Status: valueobject.StatusProcessing, ChunkSize: 1,
	}); err != nil {
		t.Fatal(err)
	}

	runItem := &stubRunItem{}
	items := &fakeItemListener{
		listen: func(ctx context.Context, k valueobject.ProcessKey, _ time.Duration, handler func(context.Context, dto.BulkMessage) error) error {
			return handler(ctx, dto.BulkMessage{Prefix: "wfa"})
		},
	}
	s := &Supervisor{
		Config:    config.Config{Worker: config.Worker{ID: "w1"}},
		Processes: repos.Processes,
		Lease:     memory.NewRecordingLease(),
		RunItem:   runItem,
		Items:     items,
		Chunks:    &fakeChunkListener{},
	}

	if err := s.pollOnce(ctx); err != nil {
		t.Fatal(err)
	}
	if runItem.calls != 1 {
		t.Fatalf("RunItem calls: %d", runItem.calls)
	}
}

func TestPollOnce_ParallelKeys(t *testing.T) {
	repos := memory.NewRepos()
	ctx := context.Background()
	for _, k := range []string{"parallel-a", "parallel-b"} {
		if err := repos.Processes.Save(ctx, &entity.BulkProcess{
			Key: mustKey(t, k), Status: valueobject.StatusProcessing, ChunkSize: 1,
		}); err != nil {
			t.Fatal(err)
		}
	}

	entered := make(chan struct{}, 2)
	items := &fakeItemListener{
		listen: func(runCtx context.Context, _ valueobject.ProcessKey, _ time.Duration, _ func(context.Context, dto.BulkMessage) error) error {
			select {
			case entered <- struct{}{}:
			default:
			}
			<-runCtx.Done()
			return runCtx.Err()
		},
	}

	runCtx, cancel := context.WithCancel(context.Background())
	defer cancel()

	s := &Supervisor{
		Config: config.Config{Worker: config.Worker{ID: "w1", KeyConcurrency: 2}},
		Processes: repos.Processes,
		Lease:     memory.NewRecordingLease(),
		Items:     items,
	}

	done := make(chan struct{})
	go func() {
		_ = s.pollOnce(runCtx)
		close(done)
	}()

	for i := 0; i < 2; i++ {
		select {
		case <-entered:
		case <-time.After(500 * time.Millisecond):
			t.Fatalf("timed out waiting for listener %d (expected parallel start)", i+1)
		}
	}

	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("pollOnce did not finish after cancel")
	}
}

func TestPollOnce_SerialWhenConcurrencyOne(t *testing.T) {
	repos := memory.NewRepos()
	ctx := context.Background()
	for _, k := range []string{"serial-a", "serial-b"} {
		if err := repos.Processes.Save(ctx, &entity.BulkProcess{
			Key: mustKey(t, k), Status: valueobject.StatusProcessing, ChunkSize: 1,
		}); err != nil {
			t.Fatal(err)
		}
	}

	firstEntered := make(chan struct{})
	secondEntered := make(chan struct{})
	unblockFirst := make(chan struct{})
	var call int

	items := &fakeItemListener{
		listen: func(context.Context, valueobject.ProcessKey, time.Duration, func(context.Context, dto.BulkMessage) error) error {
			call++
			if call == 1 {
				firstEntered <- struct{}{}
				<-unblockFirst
				return nil
			}
			secondEntered <- struct{}{}
			return nil
		},
	}

	s := &Supervisor{
		Config:    config.Config{Worker: config.Worker{ID: "w1", KeyConcurrency: 1}},
		Processes: repos.Processes,
		Lease:     memory.NewRecordingLease(),
		Items:     items,
	}

	done := make(chan struct{})
	go func() {
		_ = s.pollOnce(context.Background())
		close(done)
	}()

	select {
	case <-firstEntered:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("timed out waiting for first key")
	}

	select {
	case <-secondEntered:
		t.Fatal("second key started before first key finished")
	case <-time.After(100 * time.Millisecond):
	}

	close(unblockFirst)

	select {
	case <-secondEntered:
	case <-time.After(500 * time.Millisecond):
		t.Fatal("timed out waiting for second key after first finished")
	}

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("pollOnce did not finish")
	}
}

func TestPollOnce_LeaseNotAcquired(t *testing.T) {
	repos := memory.NewRepos()
	ctx := context.Background()
	if err := repos.Processes.Save(ctx, &entity.BulkProcess{
		Key: mustKey(t, "poll-busy"), Status: valueobject.StatusProcessing, ChunkSize: 1,
	}); err != nil {
		t.Fatal(err)
	}

	lease := memory.NewRecordingLease()
	pk, _ := valueobject.NewProcessKey("poll-busy")
	if _, err := lease.Acquire(ctx, pk, "other-worker"); err != nil {
		t.Fatal(err)
	}

	runItem := &stubRunItem{}
	s := &Supervisor{
		Config:    config.Config{Worker: config.Worker{ID: "w1"}},
		Processes: repos.Processes,
		Lease:     lease,
		RunItem:   runItem,
		Items:     &fakeItemListener{},
	}

	if err := s.pollOnce(ctx); err != nil {
		t.Fatal(err)
	}
	if runItem.calls != 0 {
		t.Fatalf("expected no run, calls=%d", runItem.calls)
	}
}

func TestRunKey_ChunkMode(t *testing.T) {
	runChunk := &stubRunChunk{}
	chunks := &fakeChunkListener{
		run: func(ctx context.Context, _ valueobject.ProcessKey, _ int, _ time.Duration, handler func(context.Context, string) bool) error {
			ok := handler(ctx, "tag-1")
			if !ok {
				t.Fatal("chunk handler returned false")
			}
			return nil
		},
	}
	s := &Supervisor{
		Config: config.Config{
			Worker: config.Worker{ID: "w1", ProcessKey: "chunk-key", ChunkSize: 3},
			Lease:  config.Lease{RenewInterval: time.Millisecond},
		},
		Lease:    memory.NewRecordingLease(),
		RunChunk: runChunk,
		Chunks:   chunks,
	}

	key, _ := valueobject.NewProcessKey("chunk-key")
	ctx, cancel := context.WithCancel(context.Background())
	go s.runKey(ctx, key)
	time.Sleep(20 * time.Millisecond)
	cancel()
	time.Sleep(10 * time.Millisecond)

	if runChunk.calls != 1 {
		t.Fatalf("RunChunk calls: %d", runChunk.calls)
	}
}

func TestResolveRunParams_ZeroChunkFromStore(t *testing.T) {
	repos := memory.NewRepos()
	ctx := context.Background()
	if err := repos.Processes.Save(ctx, &entity.BulkProcess{
		Key: mustKey(t, "zero-chunk"), Status: valueobject.StatusCreated, ChunkSize: 0, SVC: "svc",
	}); err != nil {
		t.Fatal(err)
	}
	s := &Supervisor{Config: config.Config{}, Processes: repos.Processes}
	key, _ := valueobject.NewProcessKey("zero-chunk")
	chunk, _ := s.resolveRunParams(ctx, key)
	if chunk != 1 {
		t.Fatalf("chunk=%d", chunk)
	}
}

func TestStartLeaseRenew_RenewError(t *testing.T) {
	s := &Supervisor{
		Config: config.Config{
			Worker: config.Worker{ID: "w1"},
			Lease:  config.Lease{RenewInterval: 5 * time.Millisecond},
		},
		Lease: &renewFailLease{},
	}
	key, _ := valueobject.NewProcessKey("renew-fail")
	ctx, cancel := context.WithCancel(context.Background())
	_, stop := s.startLeaseRenew(ctx, key)
	time.Sleep(15 * time.Millisecond)
	stop()
	cancel()
}

type renewFailLease struct{}

func (renewFailLease) Acquire(context.Context, valueobject.ProcessKey, string) (bool, error) {
	return true, nil
}
func (renewFailLease) Renew(context.Context, valueobject.ProcessKey, string) error {
	return errors.New("renew failed")
}
func (renewFailLease) Release(context.Context, valueobject.ProcessKey, string) error { return nil }

func TestPollOnce_ContextCancelledDuringCandidates(t *testing.T) {
	repos := memory.NewRepos()
	ctx := context.Background()
	for _, k := range []string{"poll-a", "poll-b"} {
		if err := repos.Processes.Save(ctx, &entity.BulkProcess{
			Key: mustKey(t, k), Status: valueobject.StatusProcessing, ChunkSize: 1,
		}); err != nil {
			t.Fatal(err)
		}
	}
	runCtx, cancel := context.WithCancel(context.Background())
	cancel()
	s := &Supervisor{
		Config:    config.Config{Worker: config.Worker{ID: "w1"}},
		Processes: repos.Processes,
		Lease:     memory.NewRecordingLease(),
		Items:     &fakeItemListener{},
	}
	if err := s.pollOnce(runCtx); err != context.Canceled {
		t.Fatalf("pollOnce: %v", err)
	}
}

func TestResolveRunParams_FixedKey(t *testing.T) {
	s := &Supervisor{
		Config: config.Config{Worker: config.Worker{ProcessKey: "fixed", ChunkSize: 0, SVC: "wfa"}},
	}
	key, _ := valueobject.NewProcessKey("fixed")
	chunk, svc := s.resolveRunParams(context.Background(), key)
	if chunk != 1 || svc != "wfa" {
		t.Fatalf("chunk=%d svc=%q", chunk, svc)
	}
}

func TestResolveRunParams_FromStore(t *testing.T) {
	repos := memory.NewRepos()
	ctx := context.Background()
	if err := repos.Processes.Save(ctx, &entity.BulkProcess{
		Key: mustKey(t, "store-key"), Status: valueobject.StatusCreated, ChunkSize: 5, SVC: "svc",
	}); err != nil {
		t.Fatal(err)
	}

	s := &Supervisor{Config: config.Config{}, Processes: repos.Processes}
	key, _ := valueobject.NewProcessKey("store-key")
	chunk, svc := s.resolveRunParams(ctx, key)
	if chunk != 5 || svc != "svc" {
		t.Fatalf("chunk=%d svc=%q", chunk, svc)
	}
}

func TestResolveRunParams_MissingProcess(t *testing.T) {
	repos := memory.NewRepos()
	s := &Supervisor{Config: config.Config{}, Processes: repos.Processes}
	key, _ := valueobject.NewProcessKey("missing")
	chunk, svc := s.resolveRunParams(context.Background(), key)
	if chunk != 1 || svc != "" {
		t.Fatalf("chunk=%d svc=%q", chunk, svc)
	}
}

func TestStartLeaseRenew(t *testing.T) {
	lease := memory.NewRecordingLease()
	s := &Supervisor{
		Config: config.Config{
			Worker: config.Worker{ID: "w1"},
			Lease:  config.Lease{RenewInterval: 5 * time.Millisecond},
		},
		Lease: lease,
	}
	key, _ := valueobject.NewProcessKey("renew-key")
	ctx, cancel := context.WithCancel(context.Background())
	leaseCtx, stop := s.startLeaseRenew(ctx, key)
	time.Sleep(15 * time.Millisecond)
	stop()
	cancel()
	if leaseCtx.Err() != nil && !errors.Is(leaseCtx.Err(), context.Canceled) {
		t.Fatalf("lease ctx: %v", leaseCtx.Err())
	}
}

func TestRunKey_ItemMode(t *testing.T) {
	runItem := &stubRunItem{}
	items := &fakeItemListener{
		listen: func(ctx context.Context, _ valueobject.ProcessKey, _ time.Duration, handler func(context.Context, dto.BulkMessage) error) error {
			return handler(ctx, dto.BulkMessage{Prefix: "wfa"})
		},
	}
	s := &Supervisor{
		Config: config.Config{
			Worker: config.Worker{ID: "w1", ProcessKey: "item-key", ChunkSize: 1},
			Lease:  config.Lease{RenewInterval: time.Millisecond},
		},
		Lease:   memory.NewRecordingLease(),
		RunItem: runItem,
		Items:   items,
	}
	key, _ := valueobject.NewProcessKey("item-key")
	ctx, cancel := context.WithCancel(context.Background())
	go s.runKey(ctx, key)
	time.Sleep(20 * time.Millisecond)
	cancel()
	if runItem.calls != 1 {
		t.Fatalf("RunItem calls: %d", runItem.calls)
	}
}

func TestRunKey_ChunkListenError(t *testing.T) {
	chunks := &fakeChunkListener{
		run: func(context.Context, valueobject.ProcessKey, int, time.Duration, func(context.Context, string) bool) error {
			return errors.New("chunk listen failed")
		},
	}
	s := &Supervisor{
		Config: config.Config{
			Worker: config.Worker{ID: "w1", ProcessKey: "chunk-err", ChunkSize: 2},
			Lease:  config.Lease{RenewInterval: time.Millisecond},
		},
		Lease:  memory.NewRecordingLease(),
		Chunks: chunks,
	}
	key, _ := valueobject.NewProcessKey("chunk-err")
	ctx, cancel := context.WithCancel(context.Background())
	go s.runKey(ctx, key)
	time.Sleep(20 * time.Millisecond)
	cancel()
}

func TestPollOnce_DiscoverError(t *testing.T) {
	s := &Supervisor{
		Config: config.Config{Worker: config.Worker{ProcessKey: "   "}},
		Lease:  memory.NewRecordingLease(),
	}
	if err := s.pollOnce(context.Background()); err == nil {
		t.Fatal("expected discover error")
	}
}

func TestRunKey_ItemListenError(t *testing.T) {
	items := &fakeItemListener{
		listen: func(context.Context, valueobject.ProcessKey, time.Duration, func(context.Context, dto.BulkMessage) error) error {
			return errors.New("listen failed")
		},
	}
	s := &Supervisor{
		Config: config.Config{Worker: config.Worker{ID: "w1", ProcessKey: "item-err"}},
		Lease:  memory.NewRecordingLease(),
		Items:  items,
		Chunks: &fakeChunkListener{},
	}
	key, _ := valueobject.NewProcessKey("item-err")
	ctx, cancel := context.WithCancel(context.Background())
	go s.runKey(ctx, key)
	time.Sleep(20 * time.Millisecond)
	cancel()
}

func TestPollOnce_LeaseAcquireError(t *testing.T) {
	repos := memory.NewRepos()
	ctx := context.Background()
	if err := repos.Processes.Save(ctx, &entity.BulkProcess{
		Key: mustKey(t, "lease-err"), Status: valueobject.StatusProcessing, ChunkSize: 1,
	}); err != nil {
		t.Fatal(err)
	}

	s := &Supervisor{
		Config:    config.Config{Worker: config.Worker{ID: "w1"}},
		Processes: repos.Processes,
		Lease:     &errorLease{},
		Items:     &fakeItemListener{},
	}
	if err := s.pollOnce(ctx); err != nil {
		t.Fatal(err)
	}
}

type errorLease struct{}

func (errorLease) Acquire(context.Context, valueobject.ProcessKey, string) (bool, error) {
	return false, errors.New("redis down")
}
func (errorLease) Renew(context.Context, valueobject.ProcessKey, string) error  { return nil }
func (errorLease) Release(context.Context, valueobject.ProcessKey, string) error { return nil }

func TestRun_PollOnceError(t *testing.T) {
	s := &Supervisor{
		Config: config.Config{
			Worker: config.Worker{ProcessKey: "   ", PollInterval: time.Millisecond},
		},
		Lease: memory.NewRecordingLease(),
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Millisecond)
	defer cancel()
	_ = s.Run(ctx)
}

func TestRun_Cancelled(t *testing.T) {
	s := &Supervisor{
		Config:    config.Config{Worker: config.Worker{PollInterval: time.Millisecond}},
		Processes: memory.NewRepos().Processes,
		Lease:     memory.NewRecordingLease(),
		Items:     &fakeItemListener{},
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s.Run(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Run: %v", err)
	}
}

func TestRun_DefaultPollInterval(t *testing.T) {
	s := &Supervisor{
		Config: config.Config{Worker: config.Worker{ProcessKey: "   "}},
		Lease:  memory.NewRecordingLease(),
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()
	_ = s.Run(ctx)
}

func TestRun_PollErrorThenTick(t *testing.T) {
	repos := memory.NewRepos()
	ctx := context.Background()
	if err := repos.Processes.Save(ctx, &entity.BulkProcess{
		Key: mustKey(t, "tick-key"), Status: valueobject.StatusProcessing, ChunkSize: 1,
	}); err != nil {
		t.Fatal(err)
	}
	s := &Supervisor{
		Config:    config.Config{Worker: config.Worker{ID: "w1", PollInterval: time.Millisecond}},
		Processes: repos.Processes,
		Lease:     &errorLease{},
		Items:     &fakeItemListener{},
	}
	runCtx, cancel := context.WithTimeout(context.Background(), 25*time.Millisecond)
	defer cancel()
	_ = s.Run(runCtx)
}

var (
	_ command.RunBulkItem  = (*stubRunItem)(nil)
	_ command.RunBulkChunk = (*stubRunChunk)(nil)
)

func mustKey(t *testing.T, s string) valueobject.ProcessKey {
	t.Helper()
	k, err := valueobject.NewProcessKey(s)
	if err != nil {
		t.Fatal(err)
	}
	return k
}
