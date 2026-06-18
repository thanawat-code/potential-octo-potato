package httpserver

import (
	"encoding/json"
	"log"
	"net/http"
)

// ErrorResponse represents a structured error format for the API.
type ErrorResponse struct {
	Error string `json:"error"`
}

// JSON encodes data into JSON and writes it to the response with the given status code.
// It fails loudly and logs the error if encoding fails.
func JSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("JSON encoding failed: %v", err)
	}
}

// Error formats a standard error JSON response.
func Error(w http.ResponseWriter, status int, message string) {
	JSON(w, status, ErrorResponse{Error: message})
}
