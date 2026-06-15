package query_test

import (
	"context"
	"errors"
	"testing"

	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/application/mapper"
	"m-bulk-manager-go/internal/application/query"
	"m-bulk-manager-go/internal/bootstrap"
	"m-bulk-manager-go/internal/domain/entity"
	"m-bulk-manager-go/internal/domain/repository"
	"m-bulk-manager-go/internal/domain/valueobject"
)

type failingProcessRepo struct {
	repository.BulkProcessRepository
	findFilteredErr error
}

func (f failingProcessRepo) FindFiltered(context.Context, repository.BulkProcessFilter, repository.Page) ([]*entity.BulkProcess, int, error) {
	return nil, 0, f.findFilteredErr
}

type failingErrorRepo struct {
	repository.BulkProcessErrorRepository
	findErr error
}

func (f failingErrorRepo) FindByProcessKey(context.Context, valueobject.ProcessKey, repository.Page) ([]*entity.BulkProcessError, int, error) {
	return nil, 0, f.findErr
}

func TestListBulkProcessesUseCase_RepoError(t *testing.T) {
	mem := bootstrap.NewMemory()
	want := errors.New("list repo failed")
	list := query.NewListBulkProcessesUseCase(
		failingProcessRepo{BulkProcessRepository: mem.Repos.Processes, findFilteredErr: want},
		&mapper.ProcessEnricher{Tags: mem.Repos.Tags, Notifications: mem.Repos.Notifications},
	)
	_, err := list.Execute(context.Background(), dto.ListBulkProcessesInput{Path: "/v1/bulkProcesses"})
	if !errors.Is(err, want) {
		t.Fatalf("err: %v", err)
	}
}

func TestListBulkProcessErrorsUseCase_ErrorsRepoError(t *testing.T) {
	mem := bootstrap.NewMemory()
	ctx := context.Background()
	key := mustKey(t, "err-repo")
	if _, err := mem.Create.Execute(ctx, dto.CreateBulkProcessInput{Key: key.String(), Items: 1}); err != nil {
		t.Fatal(err)
	}
	want := errors.New("errors repo failed")
	list := query.NewListBulkProcessErrorsUseCase(
		mem.Repos.Processes,
		failingErrorRepo{BulkProcessErrorRepository: mem.Repos.Errors, findErr: want},
	)
	_, err := list.Execute(ctx, dto.ListBulkProcessErrorsInput{Key: key})
	if !errors.Is(err, want) {
		t.Fatalf("err: %v", err)
	}
}
