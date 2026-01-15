package main

import (
	"encoding/json"
	"io"
	"net/http"
)

const maxRequestBodySize = 1 << 20 // 1 MB

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Code    int    `json:"code"`
}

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

func requestSizeLimitMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.ContentLength > maxRequestBodySize {
			sendErrorResponse(w, r, "Request body too large (max 1MB)", http.StatusRequestEntityTooLarge)
			return
		}

		r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodySize)
		next(w, r)
	}
}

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
				errorMessage = "Malformed JSON at position " + string(rune(syntaxErr.Offset))
			} else {
				unmarshalErr, isUnmarshalErr := err.(*json.UnmarshalTypeError)
				if isUnmarshalErr {
					errorMessage = "Invalid value for field '" + unmarshalErr.Field + "'"
				} else {
					errorMessage = "Invalid JSON: " + err.Error()
				}
			}
		}

		sendErrorResponse(w, r, errorMessage, http.StatusBadRequest)
		return false
	}

	if decoder.More() {
		sendErrorResponse(w, r, "Request body contains multiple JSON objects", http.StatusBadRequest)
		return false
	}

	return true
}
