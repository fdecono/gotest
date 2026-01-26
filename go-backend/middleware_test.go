package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestResponseWriter(t *testing.T) {
	t.Run("captures status code", func(t *testing.T) {
		w := httptest.NewRecorder()
		rw := newResponseWriter(w)

		rw.WriteHeader(http.StatusNotFound)

		if rw.statusCode != http.StatusNotFound {
			t.Errorf("expected status code %d, got %d", http.StatusNotFound, rw.statusCode)
		}
	})

	t.Run("default status is 200", func(t *testing.T) {
		w := httptest.NewRecorder()
		rw := newResponseWriter(w)

		if rw.statusCode != http.StatusOK {
			t.Errorf("expected default status code %d, got %d", http.StatusOK, rw.statusCode)
		}
	})

	t.Run("captures error message", func(t *testing.T) {
		w := httptest.NewRecorder()
		rw := newResponseWriter(w)

		errMsg := "test error message"
		rw.setErrorMessage(errMsg)

		if rw.errorMessage != errMsg {
			t.Errorf("expected error message %q, got %q", errMsg, rw.errorMessage)
		}
	})

	t.Run("error message empty by default", func(t *testing.T) {
		w := httptest.NewRecorder()
		rw := newResponseWriter(w)

		if rw.errorMessage != "" {
			t.Errorf("expected empty error message, got %q", rw.errorMessage)
		}
	})
}

func TestErrorResponseFormat(t *testing.T) {
	server := setupTestServer(t)

	tests := []struct {
		name           string
		method         string
		path           string
		expectedStatus int
		expectInBody   string
	}{
		{
			name:           "method not allowed",
			method:         http.MethodPost,
			path:           "/health",
			expectedStatus: http.StatusMethodNotAllowed,
			expectInBody:   "Method not allowed",
		},
		{
			name:           "user not found",
			method:         http.MethodGet,
			path:           "/api/users/999",
			expectedStatus: http.StatusNotFound,
			expectInBody:   "User not found",
		},
		{
			name:           "invalid user ID",
			method:         http.MethodGet,
			path:           "/api/users/invalid",
			expectedStatus: http.StatusBadRequest,
			expectInBody:   "Invalid user ID",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var handler http.HandlerFunc
			switch {
			case strings.Contains(tt.path, "/health"):
				handler = server.handleHealth
			case strings.Contains(tt.path, "/api/users/"):
				handler = server.handleUserByID
			default:
				handler = server.handleUsers
			}

			req := httptest.NewRequest(tt.method, tt.path, nil)
			rr := httptest.NewRecorder()

			handler(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, rr.Code)
			}

			if !strings.Contains(rr.Body.String(), tt.expectInBody) {
				t.Errorf("expected body to contain %q, got %q", tt.expectInBody, rr.Body.String())
			}
		})
	}
}

func TestLoggingMiddleware(t *testing.T) {
	server := setupTestServer(t)

	t.Run("logs successful requests", func(t *testing.T) {
		handler := loggingMiddleware(server.handleHealth)
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		rr := httptest.NewRecorder()

		handler(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("expected status %d, got %d", http.StatusOK, rr.Code)
		}
	})

	t.Run("logs error requests", func(t *testing.T) {
		handler := loggingMiddleware(server.handleHealth)
		req := httptest.NewRequest(http.MethodPost, "/health", nil)
		rr := httptest.NewRecorder()

		handler(rr, req)

		if rr.Code != http.StatusMethodNotAllowed {
			t.Errorf("expected status %d, got %d", http.StatusMethodNotAllowed, rr.Code)
		}
	})

	t.Run("logs request duration", func(t *testing.T) {
		handler := loggingMiddleware(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
		})
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		rr := httptest.NewRecorder()

		handler(rr, req)

		if rr.Code != http.StatusOK {
			t.Errorf("expected status %d, got %d", http.StatusOK, rr.Code)
		}
	})

	t.Run("wraps responseWriter correctly", func(t *testing.T) {
		var capturedWriter http.ResponseWriter
		handler := loggingMiddleware(func(w http.ResponseWriter, r *http.Request) {
			capturedWriter = w
			w.WriteHeader(http.StatusCreated)
		})
		req := httptest.NewRequest(http.MethodPost, "/test", nil)
		rr := httptest.NewRecorder()

		handler(rr, req)

		if capturedWriter == nil {
			t.Fatal("handler was not called")
		}

		if _, ok := capturedWriter.(*responseWriter); !ok {
			t.Error("expected responseWriter wrapper")
		}

		if rr.Code != http.StatusCreated {
			t.Errorf("expected status %d, got %d", http.StatusCreated, rr.Code)
		}
	})
}

func TestMiddlewareIntegration(t *testing.T) {
	server := setupTestServer(t)

	tests := []struct {
		name           string
		method         string
		path           string
		body           string
		handler        http.HandlerFunc
		expectedStatus int
	}{
		{
			name:           "GET health with middleware",
			method:         http.MethodGet,
			path:           "/health",
			handler:        loggingMiddleware(server.handleHealth),
			expectedStatus: http.StatusOK,
		},
		{
			name:           "GET users with middleware",
			method:         http.MethodGet,
			path:           "/api/users",
			handler:        loggingMiddleware(server.handleUsers),
			expectedStatus: http.StatusOK,
		},
		{
			name:           "invalid method with middleware",
			method:         http.MethodDelete,
			path:           "/health",
			handler:        loggingMiddleware(server.handleHealth),
			expectedStatus: http.StatusMethodNotAllowed,
		},
		{
			name:           "POST users with valid data",
			method:         http.MethodPost,
			path:           "/api/users",
			body:           `{"name":"Test","email":"test@example.com","role":"dev"}`,
			handler:        loggingMiddleware(server.handleUsers),
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "POST users with invalid data",
			method:         http.MethodPost,
			path:           "/api/users",
			body:           `{"name":"","email":"test@example.com","role":"dev"}`,
			handler:        loggingMiddleware(server.handleUsers),
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var req *http.Request
			if tt.body != "" {
				req = httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
				req.Header.Set("Content-Type", "application/json")
			} else {
				req = httptest.NewRequest(tt.method, tt.path, nil)
			}
			rr := httptest.NewRecorder()

			tt.handler(rr, req)

			if rr.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, rr.Code)
			}
		})
	}
}

func TestErrorPropagation(t *testing.T) {
	server := setupTestServer(t)

	t.Run("error message propagates through middleware", func(t *testing.T) {
		handler := loggingMiddleware(server.handleUserByID)
		req := httptest.NewRequest(http.MethodGet, "/api/users/999", nil)
		rr := httptest.NewRecorder()

		handler(rr, req)

		if rr.Code != http.StatusNotFound {
			t.Errorf("expected status %d, got %d", http.StatusNotFound, rr.Code)
		}

		if !strings.Contains(rr.Body.String(), "User not found") {
			t.Errorf("expected error message in body, got %q", rr.Body.String())
		}
	})

	t.Run("validation errors propagate correctly", func(t *testing.T) {
		handler := loggingMiddleware(server.handleUsers)
		req := httptest.NewRequest(http.MethodPost, "/api/users", strings.NewReader(`{"name":""}`))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()

		handler(rr, req)

		if rr.Code != http.StatusBadRequest {
			t.Errorf("expected status %d, got %d", http.StatusBadRequest, rr.Code)
		}
	})
}

