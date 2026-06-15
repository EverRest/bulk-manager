package httpclient

import (
	"context"
	"net/http"

	"m-bulk-manager-go/internal/application/dto"
)

// Test hooks for coverage of unreachable json.Marshal / http.NewRequest error paths.

func MarshalBulkMessageForTest() func(dto.BulkMessage) ([]byte, error) {
	return marshalBulkMessage
}

func SetMarshalBulkMessageForTest(fn func(dto.BulkMessage) ([]byte, error)) {
	marshalBulkMessage = fn
}

func NewConsumeItemRequestForTest() func(context.Context, string, []byte) (*http.Request, error) {
	return newConsumeItemRequest
}

func SetNewConsumeItemRequestForTest(fn func(context.Context, string, []byte) (*http.Request, error)) {
	newConsumeItemRequest = fn
}

func NewConsumeChunkRequestForTest() func(context.Context, string) (*http.Request, error) {
	return newConsumeChunkRequest
}

func SetNewConsumeChunkRequestForTest(fn func(context.Context, string) (*http.Request, error)) {
	newConsumeChunkRequest = fn
}
