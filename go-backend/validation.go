package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
)

const maxRequestBodySize = 1 << 20

// ErrorResponse provides a consistent error format for all API responses.
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Code    int    `json:"code"`
}

// newErrorResponse creates a structured error response with appropriate error type.
func newErrorResponse(message string, code int) ErrorResponse {
	errorType := "Bad Request"
	switch code {
	case http.StatusNotFound:
		errorType = "Not Found"
	case http.StatusMethodNotAllowed:
		errorType = "Method Not Allowed"
	case http.StatusInternalServerError:
		errorType = "Internal Server Error"
	case http.StatusRequestEntityTooLarge:
		errorType = "Request Entity Too Large"
	}

	return ErrorResponse{
		Error:   errorType,
		Message: message,
		Code:    code,
	}
}

// requestSizeLimitMiddleware enforces a maximum request body size to prevent abuse.
func requestSizeLimitMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > maxRequestBodySize {
			log.Printf("[WARN] Request body too large: %d bytes (max %d) - Method: %s, Path: %s",
				r.ContentLength, maxRequestBodySize, r.Method, r.URL.Path)
			sendErrorResponse(w, r, "Request body too large (max 1MB)", http.StatusRequestEntityTooLarge)
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodySize)
		next(w, r)
	}
}

// sendErrorResponse sends a JSON error response and logs it for the middleware.
func sendErrorResponse(w http.ResponseWriter, r *http.Request, message string, statusCode int) {
	errResp := newErrorResponse(message, statusCode)

	if rw, ok := w.(*responseWriter); ok {
		rw.setErrorMessage(message)
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(errResp)
}

// parseJSONBody decodes and validates JSON request bodies.
// Returns true on success, false on error (error response already sent).
// Provides detailed error messages for malformed JSON.
func parseJSONBody(w http.ResponseWriter, r *http.Request, target interface{}) bool {
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	err := decoder.Decode(target)
	if err != nil {
		var errorMessage string

		switch {
		case err == io.EOF:
			errorMessage = "Request body is empty"
		case err == io.ErrUnexpectedEOF:
			errorMessage = "Malformed JSON: unexpected end of input"
		default:
			syntaxErr, isSyntaxErr := err.(*json.SyntaxError)
			if isSyntaxErr {
				errorMessage = fmt.Sprintf("Malformed JSON at position %d", syntaxErr.Offset)
			} else {
				unmarshalErr, isUnmarshalErr := err.(*json.UnmarshalTypeError)
				if isUnmarshalErr {
					errorMessage = fmt.Sprintf("Invalid value for field '%s': expected %s, got %s",
						unmarshalErr.Field, unmarshalErr.Type.String(), unmarshalErr.Value)
				} else {
					errorMessage = "Invalid JSON: " + err.Error()
				}
			}
		}

		log.Printf("[WARN] JSON parsing error - Method: %s, Path: %s, Error: %s", r.Method, r.URL.Path, errorMessage)
		sendErrorResponse(w, r, errorMessage, http.StatusBadRequest)
		return false
	}

	if decoder.More() {
		log.Printf("[WARN] Multiple JSON objects in request body - Method: %s, Path: %s", r.Method, r.URL.Path)
		sendErrorResponse(w, r, "Request body contains multiple JSON objects", http.StatusBadRequest)
		return false
	}

	return true
}
