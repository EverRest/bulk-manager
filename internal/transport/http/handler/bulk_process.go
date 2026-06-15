package handler

import (
	"net/http"

	"m-bulk-manager-go/internal/application/mapper"
	"m-bulk-manager-go/internal/domain/valueobject"
	"m-bulk-manager-go/internal/transport/http/httpx"
	"m-bulk-manager-go/internal/transport/http/request"
)

// BulkProcess handles /v1/bulkProcesses routes.
// Response envelopes follow PHP ProcessResource / PaginatedResource (see docs/api.md).
type BulkProcess struct {
	Deps Deps
}

func (h BulkProcess) List(w http.ResponseWriter, r *http.Request) {
	input, err := request.ParseListBulkProcesses(r)
	if err != nil {
		httpx.WriteValidationError(w, err.Error())
		return
	}
	out, err := h.Deps.ListBulkProcesses.Execute(r.Context(), input)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, mapper.ProjectBulkProcessList(out, input.Fields))
}

func (h BulkProcess) Create(w http.ResponseWriter, r *http.Request) {
	input, err := request.ParseCreateBulkProcess(r)
	if err != nil {
		httpx.WriteValidationError(w, err.Error())
		return
	}
	out, err := h.Deps.CreateBulkProcess.Execute(r.Context(), input)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h BulkProcess) Show(w http.ResponseWriter, r *http.Request) {
	pk, ok := parsePathKey(w, r.PathValue("key"))
	if !ok {
		return
	}
	fields, err := request.ParseBulkProcessFields(r)
	if err != nil {
		httpx.WriteValidationError(w, err.Error())
		return
	}
	out, err := h.Deps.GetBulkProcess.Execute(r.Context(), pk)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, mapper.ProjectBulkProcess(out, fields))
}

func (h BulkProcess) Update(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	input, err := request.ParseUpdateBulkProcess(r, key)
	if err != nil {
		httpx.WriteValidationError(w, err.Error())
		return
	}
	out, err := h.Deps.UpdateBulkProcess.Execute(r.Context(), input)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h BulkProcess) Destroy(w http.ResponseWriter, r *http.Request) {
	pk, ok := parsePathKey(w, r.PathValue("key"))
	if !ok {
		return
	}
	if err := h.Deps.DeleteBulkProcess.Execute(r.Context(), pk); err != nil {
		httpx.WriteError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h BulkProcess) Errors(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	input, err := request.ParseListErrors(r, key)
	if err != nil {
		httpx.WriteValidationError(w, err.Error())
		return
	}
	out, err := h.Deps.ListErrors.Execute(r.Context(), input)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func parsePathKey(w http.ResponseWriter, key string) (valueobject.ProcessKey, bool) {
	pk, err := valueobject.NewProcessKey(key)
	if err != nil {
		httpx.WriteValidationError(w, err.Error())
		return "", false
	}
	return pk, true
}
