package query_test

import (
	"context"
	"errors"
	"testing"

	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/application/mapper"
	"m-bulk-manager-go/internal/application/query"
	"m-bulk-manager-go/internal/bootstrap"
	"m-bulk-manager-go/internal/domain/valueobject"
)

func TestListBulkProcessesUseCase(t *testing.T) {
	mem := bootstrap.NewMemory()
	ctx := context.Background()

	for _, key := range []string{"list-a", "list-b", "list-c"} {
		if _, err := mem.Create.Execute(ctx, dto.CreateBulkProcessInput{
			Key: key, Name: "job", Items: 1, SVC: "wfa", Tags: []string{"shared"},
		}); err != nil {
			t.Fatal(err)
		}
	}

	out, err := mem.ListBulkProcesses.Execute(ctx, dto.ListBulkProcessesInput{
		SVC: "wfa", Page: 1, PerPage: 2, Path: "/v1/bulkProcesses",
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Total != 3 || out.LastPage != 2 || len(out.Data) != 2 {
		t.Fatalf("page 1: total=%d last=%d len=%d", out.Total, out.LastPage, len(out.Data))
	}
	if out.From == nil || *out.From != 1 || out.To == nil || *out.To != 2 {
		t.Fatalf("from/to: %v %v", out.From, out.To)
	}

	out, err = mem.ListBulkProcesses.Execute(ctx, dto.ListBulkProcessesInput{
		Page: 0, PerPage: 0, Path: "/v1/bulkProcesses",
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.CurrentPage != 1 || out.PerPage != 15 || out.Total != 3 {
		t.Fatalf("defaults: page=%d per=%d total=%d", out.CurrentPage, out.PerPage, out.Total)
	}

	filtered, err := mem.ListBulkProcesses.Execute(ctx, dto.ListBulkProcessesInput{
		Name: "job", Tags: []string{"shared"}, Path: "/v1/bulkProcesses",
	})
	if err != nil {
		t.Fatal(err)
	}
	if filtered.Total != 3 {
		t.Fatalf("filtered total: %d", filtered.Total)
	}
}

func TestListBulkProcessesUseCase_EnrichedTags(t *testing.T) {
	mem := bootstrap.NewMemory()
	ctx := context.Background()
	if _, err := mem.Create.Execute(ctx, dto.CreateBulkProcessInput{
		Key: "tagged", Items: 1, Tags: []string{"one"},
	}); err != nil {
		t.Fatal(err)
	}
	out, err := mem.ListBulkProcesses.Execute(ctx, dto.ListBulkProcessesInput{Path: "/v1/bulkProcesses"})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Data) != 1 || len(out.Data[0].Tags) != 1 || out.Data[0].Tags[0] != "one" {
		t.Fatalf("tags: %+v", out.Data[0].Tags)
	}
	if out.Data[0].Status != valueobject.StatusCreated.String() {
		t.Fatalf("status: %s", out.Data[0].Status)
	}
}

func TestListBulkProcessesUseCase_DefaultPaginationFromTotal(t *testing.T) {
	mem := bootstrap.NewMemory()
	ctx := context.Background()
	if _, err := mem.Create.Execute(ctx, dto.CreateBulkProcessInput{Key: "only-one", Items: 1}); err != nil {
		t.Fatal(err)
	}
	out, err := mem.ListBulkProcesses.Execute(ctx, dto.ListBulkProcessesInput{
		Page: 1, PerPage: 15, Path: "/v1/bulkProcesses",
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.From == nil || *out.From != 1 || out.To == nil || *out.To != 1 {
		t.Fatalf("from/to: %v %v", out.From, out.To)
	}
}

func TestListBulkProcessesUseCase_EnrichError(t *testing.T) {
	mem := bootstrap.NewMemory()
	ctx := context.Background()
	if _, err := mem.Create.Execute(ctx, dto.CreateBulkProcessInput{Key: "list-enrich-err", Items: 1}); err != nil {
		t.Fatal(err)
	}
	want := errors.New("enrich failed")
	enricher := &mapper.ProcessEnricher{
		Tags:          queryFailingTagRepo{err: want},
		Notifications: mem.Repos.Notifications,
	}
	list := query.NewListBulkProcessesUseCase(mem.Repos.Processes, enricher)
	_, err := list.Execute(ctx, dto.ListBulkProcessesInput{Path: "/v1/bulkProcesses"})
	if !errors.Is(err, want) {
		t.Fatalf("err: %v", err)
	}
}

type queryFailingTagRepo struct {
	err error
}

func (f queryFailingTagRepo) Append(context.Context, valueobject.ProcessKey, []valueobject.Tag) error {
	return nil
}

func (f queryFailingTagRepo) DeleteByProcessKey(context.Context, valueobject.ProcessKey) error {
	return nil
}

func (f queryFailingTagRepo) ListByProcessKey(context.Context, valueobject.ProcessKey) ([]string, error) {
	return nil, f.err
}
