package handler

import (
	"encoding/json"
	"net/http"
)

// RespondJSON writes a JSON-encoded payload with the given status code.
func RespondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// ErrorResponse is the standard error envelope returned by all handlers.
type ErrorResponse struct {
	Error  string            `json:"error"`
	Fields map[string]string `json:"fields,omitempty"`
}

// RespondError writes a standardised error JSON response.
func RespondError(w http.ResponseWriter, status int, message string, fields map[string]string) {
	RespondJSON(w, status, ErrorResponse{Error: message, Fields: fields})
}
