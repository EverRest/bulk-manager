package command

import (
	"encoding/json"
	"errors"
	"testing"

	"m-bulk-manager-go/internal/application/dto"
)

type badJSON struct{}

func (badJSON) MarshalJSON() ([]byte, error) {
	return nil, errors.New("marshal failed")
}

func TestStringifyPayload(t *testing.T) {
	t.Parallel()
	if stringifyPayload(nil) != "{}" {
		t.Fatalf("nil: %q", stringifyPayload(nil))
	}
	if stringifyPayload("raw") != "raw" {
		t.Fatalf("string: %q", stringifyPayload("raw"))
	}
	if stringifyPayload(map[string]int{"a": 1}) != `{"a":1}` {
		t.Fatalf("map: %q", stringifyPayload(map[string]int{"a": 1}))
	}
	if stringifyPayload(badJSON{}) == "" {
		t.Fatal("expected fmt.Sprint fallback")
	}
}

func TestStringifyMessage(t *testing.T) {
	t.Parallel()
	if stringifyMessage(nil) != "" {
		t.Fatalf("nil: %q", stringifyMessage(nil))
	}
	if stringifyMessage("hello") != "hello" {
		t.Fatalf("string: %q", stringifyMessage("hello"))
	}
	long := make([]int, 300)
	for i := range long {
		long[i] = 1
	}
	if len(stringifyMessage(long)) != 255 {
		t.Fatalf("truncate: len=%d", len(stringifyMessage(long)))
	}
	obj := map[string]string{"msg": "ok"}
	b, _ := json.Marshal(obj)
	if stringifyMessage(obj) != string(b) {
		t.Fatalf("object: %q", stringifyMessage(obj))
	}
	if stringifyMessage(badJSON{}) == "" {
		t.Fatal("expected fmt.Sprint fallback")
	}
}

func TestBulkItemPayload(t *testing.T) {
	t.Parallel()
	got := bulkItemPayload(dto.BulkMessage{Prefix: "wfa", Data: map[string]any{"id": 1}})
	if got == "" || got[0] != '{' {
		t.Fatalf("payload: %q", got)
	}
}

func TestBulkItemPayload_MarshalFallback(t *testing.T) {
	t.Parallel()
	got := bulkItemPayload(dto.BulkMessage{Data: map[string]any{"bad": badJSON{}}})
	if got == "" {
		t.Fatal("expected fmt.Sprint fallback")
	}
}
