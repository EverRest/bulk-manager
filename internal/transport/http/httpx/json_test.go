package httpx_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	domainerrors "m-bulk-manager-go/internal/domain/errors"
	"m-bulk-manager-go/internal/transport/http/httpx"
)

func TestWriteJSON(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	payload := map[string]string{"hello": "world"}
	httpx.WriteJSON(rec, http.StatusCreated, payload)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status: %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("content-type: %q", ct)
	}
	var decoded map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded["hello"] != "world" {
		t.Fatalf("body: %v", decoded)
	}
}

func TestWriteMessage(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	httpx.WriteMessage(rec, http.StatusBadRequest, "bad request")

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status: %d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `"message":"bad request"`) || !strings.Contains(body, `"errors":{}`) {
		t.Fatalf("body: %s", body)
	}
}

func TestWriteValidationError(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	httpx.WriteValidationError(rec, "The key field is required.")

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status: %d", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `"message":"The key field is required."`) {
		t.Fatalf("body: %s", body)
	}
}

func TestWriteError(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		err    error
		status int
		msg    string
	}{
		{"not found", domainerrors.ErrNotFound, http.StatusNotFound, "not found"},
		{"not implemented", domainerrors.ErrNotImplemented, http.StatusNotImplemented, "not implemented"},
		{"invalid transition", domainerrors.ErrInvalidTransition, http.StatusBadRequest, "invalid status transition"},
		{"parent not finished", domainerrors.ErrParentNotFinished, http.StatusBadRequest, "parent bulk process is not finished"},
		{"invalid process key", domainerrors.ErrInvalidProcessKey, http.StatusBadRequest, "invalid process key"},
		{"invalid tag", domainerrors.ErrInvalidTag, http.StatusBadRequest, "invalid tag"},
		{"internal", errors.New("db down"), http.StatusInternalServerError, "Something went wrong"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			httpx.WriteError(rec, tc.err)
			if rec.Code != tc.status {
				t.Fatalf("status %d want %d", rec.Code, tc.status)
			}
			if !strings.Contains(rec.Body.String(), tc.msg) {
				t.Fatalf("body: %s", rec.Body.String())
			}
		})
	}
}
