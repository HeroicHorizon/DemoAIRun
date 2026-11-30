// Package handler exposes the HTTP API.
package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"forgeflow/usermgmt/internal/apperror"
)

type errorBody struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

type envelope struct {
	Success bool       `json:"success"`
	Data    any        `json:"data,omitempty"`
	Error   *errorBody `json:"error,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v envelope) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeData(w http.ResponseWriter, status int, data any) {
	writeJSON(w, status, envelope{Success: true, Data: data})
}

// writeError is the central error mapper. Internals are logged, never returned.
func writeError(w http.ResponseWriter, r *http.Request, err error) {
	var ve *apperror.ValidationError
	var mbe *http.MaxBytesError
	status, code, msg := http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error."
	var fields map[string]string
	switch {
	case errors.As(err, &mbe):
		status, code, msg = http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE", "Request body is too large."
	case errors.As(err, &ve):
		status, code, msg, fields = http.StatusBadRequest, "VALIDATION_ERROR", "Validation failed.", ve.Fields
	case errors.Is(err, apperror.ErrInvalidID):
		status, code, msg = http.StatusBadRequest, "INVALID_ID", "Invalid user id."
	case errors.Is(err, apperror.ErrNotFound):
		status, code, msg = http.StatusNotFound, "NOT_FOUND", "User not found."
	case errors.Is(err, apperror.ErrDuplicateEmail):
		status, code, msg = http.StatusConflict, "DUPLICATE_EMAIL", "A user with this email already exists."
	case errors.Is(err, apperror.ErrUnavailable):
		status, code, msg = http.StatusServiceUnavailable, "UNAVAILABLE", "Service temporarily unavailable."
	case r.Context().Err() != nil:
		status, code, msg = http.StatusServiceUnavailable, "CANCELLED", "Request cancelled."
	}
	if status >= 500 {
		slog.Error("request failed", "path", r.URL.Path, "error", err)
	}
	writeJSON(w, status, envelope{Error: &errorBody{Code: code, Message: msg, Fields: fields}})
}
