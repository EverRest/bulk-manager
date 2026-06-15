package request

import (
	"net/http"
	"strconv"
	"strings"

	"m-bulk-manager-go/internal/application/dto"
	"m-bulk-manager-go/internal/application/mapper"
	"m-bulk-manager-go/internal/domain/valueobject"
)

const defaultPerPage = 15

// ParseCreateBulkProcess reads POST /v1/bulkProcesses (form-urlencoded or JSON).
func ParseCreateBulkProcess(r *http.Request) (dto.CreateBulkProcessInput, error) {
	if isJSONRequest(r) {
		return parseCreateBulkProcessJSON(r)
	}
	if err := r.ParseForm(); err != nil {
		return dto.CreateBulkProcessInput{}, err
	}
	key := strings.TrimSpace(r.FormValue("key"))
	if key == "" {
		return dto.CreateBulkProcessInput{}, errValidation("The key field is required.")
	}
	items, _ := parseUint64(r.FormValue("items"))
	status := valueobject.ProcessStatus(strings.TrimSpace(r.FormValue("status")))
	if status == "" {
		status = valueobject.StatusCreated
	}
	chunk, _ := parseInt(r.FormValue("chunk_size"))
	if chunk <= 0 {
		chunk = 1
	}
	return dto.CreateBulkProcessInput{
		Key:                      key,
		Name:                     strings.TrimSpace(r.FormValue("name")),
		ParentKey:                strings.TrimSpace(r.FormValue("bulk_process_key")),
		Status:                   status,
		ChunkSize:                valueobject.ChunkSize(chunk),
		SVC:                      strings.TrimSpace(r.FormValue("svc")),
		Items:                    items,
		ClientID:                 parseOptionalInt64(r.FormValue("client_id")),
		EventID:                  parseOptionalInt64(r.FormValue("event_id")),
		UserID:                   parseOptionalInt64(r.FormValue("user_id")),
		UserEmail:                strings.TrimSpace(r.FormValue("user_email")),
		UserName:                 strings.TrimSpace(r.FormValue("user_name")),
		Tags:                     r.Form["tags"],
		ProcessUserNotifications: parseInt64Slice(r.Form["process_user_notifications"]),
	}, nil
}

// ParseUpdateBulkProcess reads PUT /v1/bulkProcesses/{key} (form-urlencoded or JSON).
func ParseUpdateBulkProcess(r *http.Request, key string) (dto.UpdateBulkProcessInput, error) {
	if isJSONRequest(r) {
		return parseUpdateBulkProcessJSON(r, key)
	}
	if err := r.ParseForm(); err != nil {
		return dto.UpdateBulkProcessInput{}, err
	}
	pk, err := valueobject.NewProcessKey(key)
	if err != nil {
		return dto.UpdateBulkProcessInput{}, err
	}
	input := dto.UpdateBulkProcessInput{Key: pk}
	if v := strings.TrimSpace(r.FormValue("status")); v != "" {
		s := valueobject.ProcessStatus(v)
		input.Status = &s
	}
	if v := strings.TrimSpace(r.FormValue("name")); v != "" {
		input.Name = &v
	}
	if v := r.FormValue("chunk_size"); v != "" {
		c, _ := parseInt(v)
		cs := valueobject.ChunkSize(c)
		input.ChunkSize = &cs
	}
	if v := strings.TrimSpace(r.FormValue("svc")); v != "" {
		input.SVC = &v
	}
	if v := r.FormValue("items"); v != "" {
		items, _ := parseUint64(v)
		input.Items = &items
	}
	input.Tags = r.Form["tags"]
	input.ProcessUserNotifications = parseInt64Slice(r.Form["process_user_notifications"])
	return input, nil
}

// ParseListBulkProcesses reads GET query params.
func ParseListBulkProcesses(r *http.Request) (dto.ListBulkProcessesInput, error) {
	q := r.URL.Query()
	page, _ := parseInt(q.Get("page"))
	if page <= 0 {
		page = 1
	}
	perPage, _ := parseInt(q.Get("per_page"))
	if perPage <= 0 {
		perPage = defaultPerPage
	}
	fields, err := mapper.ParseBulkProcessFields(q.Get("fields"))
	if err != nil {
		return dto.ListBulkProcessesInput{}, err
	}
	return dto.ListBulkProcessesInput{
		Name:     strings.TrimSpace(q.Get("name")),
		SVC:      strings.TrimSpace(q.Get("svc")),
		ClientID: parseInt64Default(q.Get("client_id")),
		EventID:  parseInt64Default(q.Get("event_id")),
		Tags:     splitCSV(q.Get("tags")),
		Page:     page,
		PerPage:  perPage,
		Path:     r.URL.Path,
		Fields:   fields,
	}, nil
}

// ParseBulkProcessFields reads optional GET field projection.
func ParseBulkProcessFields(r *http.Request) ([]string, error) {
	return mapper.ParseBulkProcessFields(r.URL.Query().Get("fields"))
}

// ParseListErrors reads GET .../errors query params.
func ParseListErrors(r *http.Request, key string) (dto.ListBulkProcessErrorsInput, error) {
	pk, err := valueobject.NewProcessKey(key)
	if err != nil {
		return dto.ListBulkProcessErrorsInput{}, err
	}
	q := r.URL.Query()
	page, _ := parseInt(q.Get("page"))
	if page <= 0 {
		page = 1
	}
	perPage, _ := parseInt(q.Get("per_page"))
	if perPage <= 0 {
		perPage = defaultPerPage
	}
	return dto.ListBulkProcessErrorsInput{
		Key:     pk,
		Page:    page,
		PerPage: perPage,
		Path:    r.URL.Path,
	}, nil
}

type validationError struct{ msg string }

func (e validationError) Error() string { return e.msg }

func errValidation(msg string) error { return validationError{msg: msg} }

func parseInt(s string) (int, error) {
	return strconv.Atoi(strings.TrimSpace(s))
}

func parseInt64Default(s string) int64 {
	n, _ := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	return n
}

func parseUint64(s string) (uint64, error) {
	return strconv.ParseUint(strings.TrimSpace(s), 10, 64)
}

func parseOptionalInt64(s string) *int64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return nil
	}
	return &n
}

func parseInt64Slice(values []string) []int64 {
	var out []int64
	for _, v := range values {
		if n, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64); err == nil {
			out = append(out, n)
		}
	}
	return out
}

func splitCSV(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
