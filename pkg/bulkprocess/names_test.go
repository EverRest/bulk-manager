package bulkprocess_test

import (
	"encoding/json"
	"testing"

	"m-bulk-manager-go/pkg/bulkprocess"
)

func TestTmpQueueName(t *testing.T) {
	t.Parallel()
	key := "74a08c27ac24235ae5873cd03be0389c"
	got := bulkprocess.TmpQueueName(bulkprocess.DefaultTmpQueue, key)
	want := "bulk.tmp-" + key
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestTmpExchangeName(t *testing.T) {
	t.Parallel()
	key := "abc"
	got := bulkprocess.TmpExchangeName(bulkprocess.DefaultTmpExchange, key)
	want := "bulk.tmp.topic-abc"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestSuffixName_edgeCases(t *testing.T) {
	t.Parallel()

	if got := bulkprocess.TmpQueueName("", "key"); got != "" {
		t.Fatalf("empty base: %q", got)
	}
	if got := bulkprocess.TmpQueueName("bulk.tmp", ""); got != "bulk.tmp" {
		t.Fatalf("empty key: %q", got)
	}
	if got := bulkprocess.TmpQueueName("  bulk.tmp  ", "  key  "); got != "bulk.tmp-key" {
		t.Fatalf("trimmed: %q", got)
	}
}

func TestStatusConstants(t *testing.T) {
	t.Parallel()

	if bulkprocess.StatusCreated != "created" {
		t.Fatalf("StatusCreated = %q", bulkprocess.StatusCreated)
	}
	if bulkprocess.StatusProcessing != "processing" {
		t.Fatalf("StatusProcessing = %q", bulkprocess.StatusProcessing)
	}
	if bulkprocess.InformStatusSuccess != 0 || bulkprocess.InformStatusFail != 1 || bulkprocess.InformStatusSkipped != 2 {
		t.Fatal("inform status codes mismatch")
	}
	if bulkprocess.InformTypeStandard != "inform" || bulkprocess.InformTypeChunk != "inform_chunk" {
		t.Fatal("inform type constants mismatch")
	}
}

func TestInformMessage_JSON(t *testing.T) {
	t.Parallel()

	msg := bulkprocess.InformMessage{
		Key:  "k1",
		Type: bulkprocess.InformTypeStandard,
		Logs: []bulkprocess.InformLog{
			{Status: bulkprocess.InformStatusSuccess, Message: "ok", Payload: map[string]any{"id": 1}},
		},
	}
	raw, err := json.Marshal(msg)
	if err != nil {
		t.Fatal(err)
	}

	var decoded bulkprocess.InformMessage
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded.Key != "k1" || decoded.Type != bulkprocess.InformTypeStandard {
		t.Fatalf("decoded: %+v", decoded)
	}
	if len(decoded.Logs) != 1 || decoded.Logs[0].Status != bulkprocess.InformStatusSuccess {
		t.Fatalf("logs: %+v", decoded.Logs)
	}
}

func TestDefaultNames(t *testing.T) {
	t.Parallel()

	if bulkprocess.DefaultInformQueue != "bulk.process" {
		t.Fatalf("DefaultInformQueue = %q", bulkprocess.DefaultInformQueue)
	}
	if bulkprocess.DefaultInformExchange != "bulk.process.topic" {
		t.Fatalf("DefaultInformExchange = %q", bulkprocess.DefaultInformExchange)
	}
	if bulkprocess.DefaultTmpQueue != "bulk.tmp" {
		t.Fatalf("DefaultTmpQueue = %q", bulkprocess.DefaultTmpQueue)
	}
	if bulkprocess.DefaultTmpExchange != "bulk.tmp.topic" {
		t.Fatalf("DefaultTmpExchange = %q", bulkprocess.DefaultTmpExchange)
	}
}
