package mapper

import (
	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/domain/entity"
)

func BulkProcessToOutput(p *entity.BulkProcess) dto.BulkProcessOutput {
	if p == nil {
		return dto.BulkProcessOutput{}
	}
	out := dto.BulkProcessOutput{
		Key:       p.Key.String(),
		Status:    p.Status.String(),
		ChunkSize: p.ChunkSize.Int(),
		Items:     p.Items,
		Processed: p.Processed,
		Failed:    p.Failed,
		Busy:      p.Busy,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}
	if p.Name != "" {
		out.Name = &p.Name
	}
	if p.SVC != "" {
		out.SVC = &p.SVC
	}
	if p.ClientID != nil {
		out.ClientID = p.ClientID
	}
	if p.EventID != nil {
		out.EventID = p.EventID
	}
	if p.UserID != nil {
		out.UserID = p.UserID
	}
	if p.UserEmail != "" {
		out.UserEmail = &p.UserEmail
	}
	if p.UserName != "" {
		out.UserName = &p.UserName
	}
	if len(p.Tags) > 0 {
		out.Tags = make([]string, len(p.Tags))
		for i, t := range p.Tags {
			out.Tags[i] = t.String()
		}
	}
	return withEmptyRelations(out)
}

func BulkProcessErrorToOutput(e *entity.BulkProcessError) dto.BulkProcessErrorOutput {
	return dto.BulkProcessErrorOutput{
		ID:        e.ID,
		Payload:   e.Payload,
		Status:    string(e.Status),
		Message:   e.Message,
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
	}
}

func PaginateBulkProcesses(items []*entity.BulkProcess, total, page, perPage int, path string) dto.PaginatedBulkProcesses {
	data := make([]dto.BulkProcessOutput, 0, len(items))
	for _, p := range items {
		data = append(data, BulkProcessToOutput(p))
	}
	lastPage := total / perPage
	if total%perPage != 0 {
		lastPage++
	}
	if lastPage == 0 {
		lastPage = 1
	}
	var from, to *int
	if total > 0 {
		f := (page-1)*perPage + 1
		t := f + len(items) - 1
		from, to = &f, &t
	}
	return dto.PaginatedBulkProcesses{
		CurrentPage: page,
		LastPage:    lastPage,
		Path:        path,
		From:        from,
		To:          to,
		PerPage:     perPage,
		Total:       total,
		Data:        data,
	}
}

func PaginateErrors(items []*entity.BulkProcessError, total, page, perPage int, path string) dto.PaginatedBulkProcessErrors {
	data := make([]dto.BulkProcessErrorOutput, 0, len(items))
	for _, e := range items {
		data = append(data, BulkProcessErrorToOutput(e))
	}
	lastPage := total / perPage
	if total%perPage != 0 {
		lastPage++
	}
	if lastPage == 0 {
		lastPage = 1
	}
	var from, to *int
	if total > 0 {
		f := (page-1)*perPage + 1
		t := f + len(items) - 1
		from, to = &f, &t
	}
	return dto.PaginatedBulkProcessErrors{
		CurrentPage: page,
		LastPage:    lastPage,
		Path:        path,
		From:        from,
		To:          to,
		PerPage:     perPage,
		Total:       total,
		Data:        data,
	}
}
