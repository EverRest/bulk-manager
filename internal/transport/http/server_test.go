package httptransport_test

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"

	"m-bulk-manager-go/internal/bootstrap"
	httptransport "m-bulk-manager-go/internal/transport/http"
	"m-bulk-manager-go/internal/transport/http/handler"
)

func TestNewServer(t *testing.T) {
	mem := bootstrap.NewMemory()
	h := httptransport.NewRouter(handler.Deps{
		CreateBulkProcess: mem.Create,
		UpdateBulkProcess: mem.Update,
		DeleteBulkProcess: mem.Delete,
		GetBulkProcess:    mem.GetBulkProcess,
		ListBulkProcesses: mem.ListBulkProcesses,
		ListErrors:        mem.ListErrors,
	})
	srv := httptransport.NewServer(":0", h)
	if srv == nil {
		t.Fatal("expected server")
	}
}

func TestServerRunAndShutdown(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()

	mem := bootstrap.NewMemory()
	h := httptransport.NewRouter(handler.Deps{
		CreateBulkProcess: mem.Create,
		UpdateBulkProcess: mem.Update,
		DeleteBulkProcess: mem.Delete,
		GetBulkProcess:    mem.GetBulkProcess,
		ListBulkProcesses: mem.ListBulkProcesses,
		ListErrors:        mem.ListErrors,
	})
	srv := httptransport.NewServer(addr, h)

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Run()
	}()

	deadline := time.Now().Add(2 * time.Second)
	for {
		resp, err := http.Get("http://" + addr + "/health/")
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("server did not become ready")
		}
		time.Sleep(10 * time.Millisecond)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		t.Fatalf("shutdown: %v", err)
	}

	select {
	case err := <-errCh:
		if err != nil && err != http.ErrServerClosed {
			t.Fatalf("run: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Run did not return after shutdown")
	}
}
