package httpclient_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/infrastructure/httpclient"
	"m-bulk-manager-go/pkg/bulkprocess"
)

func TestTargetClient_ConsumeItem_MarshalError(t *testing.T) {
	orig := httpclient.MarshalBulkMessageForTest()
	httpclient.SetMarshalBulkMessageForTest(func(dto.BulkMessage) ([]byte, error) {
		return nil, errors.New("marshal failed")
	})
	defer httpclient.SetMarshalBulkMessageForTest(orig)

	client := httpclient.NewTargetClient("secret")
	log, err := client.ConsumeItem(context.Background(), "http://example.test", dto.BulkMessage{Prefix: "wfa"})
	if err != nil {
		t.Fatal(err)
	}
	if log.Status != bulkprocess.InformStatusFail {
		t.Fatalf("status: %d", log.Status)
	}
}

func TestTargetClient_ConsumeItem_NewRequestError(t *testing.T) {
	orig := httpclient.NewConsumeItemRequestForTest()
	httpclient.SetNewConsumeItemRequestForTest(func(context.Context, string, []byte) (*http.Request, error) {
		return nil, errors.New("bad request url")
	})
	defer httpclient.SetNewConsumeItemRequestForTest(orig)

	client := httpclient.NewTargetClient("secret")
	log, err := client.ConsumeItem(context.Background(), "http://example.test", dto.BulkMessage{Prefix: "wfa"})
	if err != nil {
		t.Fatal(err)
	}
	if log.Message != "bad request url" {
		t.Fatalf("message: %v", log.Message)
	}
}

func TestTargetClient_ConsumeChunk_NewRequestError(t *testing.T) {
	orig := httpclient.NewConsumeChunkRequestForTest()
	httpclient.SetNewConsumeChunkRequestForTest(func(context.Context, string) (*http.Request, error) {
		return nil, errors.New("chunk request failed")
	})
	defer httpclient.SetNewConsumeChunkRequestForTest(orig)

	client := httpclient.NewTargetClient("secret")
	_, err := client.ConsumeChunk(context.Background(), "http://example.test", "tag-1")
	if err == nil || err.Error() != "chunk request failed" {
		t.Fatalf("err: %v", err)
	}
}
