package query_test

import (
	"context"
	"testing"

	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/bootstrap"
	domainerrors "m-bulk-manager-go/internal/domain/errors"
	"m-bulk-manager-go/internal/domain/valueobject"
	"m-bulk-manager-go/pkg/bulkprocess"
)

func TestListBulkProcessErrorsUseCase(t *testing.T) {
	mem := bootstrap.NewMemory()
	ctx := context.Background()
	key := mustKey(t, "err-list")

	if _, err := mem.Create.Execute(ctx, dto.CreateBulkProcessInput{
		Key: key.String(), Items: 2, Status: valueobject.StatusProcessing,
	}); err != nil {
		t.Fatal(err)
	}

	if err := mem.ProcessInform.Execute(ctx, dto.InformMessage{
		Key: key.String(),
		Logs: []dto.ConsumeLog{
			{Status: bulkprocess.InformStatusFail, Payload: `{"a":1}`, Message: "fail"},
			{Status: bulkprocess.InformStatusSkipped, Payload: `{}`, Message: "skip"},
		},
	}); err != nil {
		t.Fatal(err)
	}

	out, err := mem.ListErrors.Execute(ctx, dto.ListBulkProcessErrorsInput{
		Key: key, Page: 1, PerPage: 1, Path: "/v1/bulkProcesses/" + key.String() + "/errors",
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Total != 2 || out.LastPage != 2 || len(out.Data) != 1 {
		t.Fatalf("page 1: total=%d last=%d len=%d", out.Total, out.LastPage, len(out.Data))
	}
	if out.Data[0].Status != "failed" {
		t.Fatalf("first error status: %s", out.Data[0].Status)
	}

	out, err = mem.ListErrors.Execute(ctx, dto.ListBulkProcessErrorsInput{Key: key, Page: 0, PerPage: 0})
	if err != nil {
		t.Fatal(err)
	}
	if out.CurrentPage != 1 || out.PerPage != 15 {
		t.Fatalf("defaults: page=%d per=%d", out.CurrentPage, out.PerPage)
	}

	if _, err := mem.ListErrors.Execute(ctx, dto.ListBulkProcessErrorsInput{
		Key: mustKey(t, "missing"),
	}); err != domainerrors.ErrNotFound {
		t.Fatalf("err: %v", err)
	}
}

func TestListBulkProcessErrorsUseCase_EmptyPage(t *testing.T) {
	mem := bootstrap.NewMemory()
	ctx := context.Background()
	key := mustKey(t, "no-errors")
	if _, err := mem.Create.Execute(ctx, dto.CreateBulkProcessInput{Key: key.String(), Items: 1}); err != nil {
		t.Fatal(err)
	}
	out, err := mem.ListErrors.Execute(ctx, dto.ListBulkProcessErrorsInput{Key: key, Path: "/errors"})
	if err != nil {
		t.Fatal(err)
	}
	if out.Total != 0 || out.From != nil || len(out.Data) != 0 {
		t.Fatalf("empty errors: %+v", out)
	}
}
