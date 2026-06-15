package httpx

import (
	"encoding/json"
	"errors"
	"net/http"

	domainerrors "m-bulk-manager-go/internal/domain/errors"
)

// ErrorEnvelope matches PHP Controller::error JSON shape.
type ErrorEnvelope struct {
	Message string `json:"message"`
	Errors  any    `json:"errors,omitempty"`
}

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func WriteMessage(w http.ResponseWriter, status int, message string) {
	WriteJSON(w, status, ErrorEnvelope{Message: message, Errors: map[string]any{}})
}

func WriteError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domainerrors.ErrNotFound):
		WriteMessage(w, http.StatusNotFound, err.Error())
	case errors.Is(err, domainerrors.ErrNotImplemented):
		WriteMessage(w, http.StatusNotImplemented, err.Error())
	case errors.Is(err, domainerrors.ErrInvalidTransition),
		errors.Is(err, domainerrors.ErrParentNotFinished),
		errors.Is(err, domainerrors.ErrInvalidProcessKey),
		errors.Is(err, domainerrors.ErrInvalidTag):
		WriteMessage(w, http.StatusBadRequest, err.Error())
	default:
		WriteMessage(w, http.StatusInternalServerError, "Something went wrong")
	}
}

func WriteValidationError(w http.ResponseWriter, message string) {
	WriteJSON(w, http.StatusUnprocessableEntity, ErrorEnvelope{
		Message: message,
		Errors:  map[string]any{},
	})
}
