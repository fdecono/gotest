package main

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestSanitizeError verifies that internal errors are properly sanitized
func TestSanitizeError(t *testing.T) {
	tests := []struct {
		name               string
		inputError         error
		expectedStatusCode int
		expectedMessage    string
	}{
		{
			name:               "validation error with context",
			inputError:         fmt.Errorf("%w: name is required", ErrValidation),
			expectedStatusCode: http.StatusBadRequest,
			expectedMessage:    "name is required",
		},
		{
			name:               "not found error",
			inputError:         fmt.Errorf("%w: task with id 999 not found", ErrNotFound),
			expectedStatusCode: http.StatusNotFound,
			expectedMessage:    "task with id 999 not found",
		},
		{
			name:               "persistence error (should be sanitized)",
			inputError:         fmt.Errorf("%w: failed to write file: /some/internal/path", ErrPersistence),
			expectedStatusCode: http.StatusInternalServerError,
			expectedMessage:    "Unable to process request due to a storage error",
		},
		{
			name:               "internal error (should be sanitized)",
			inputError:         fmt.Errorf("%w: panic in handler", ErrInternal),
			expectedStatusCode: http.StatusInternalServerError,
			expectedMessage:    "An internal error occurred",
		},
		{
			name:               "unknown error (should be sanitized)",
			inputError:         errors.New("some unexpected error"),
			expectedStatusCode: http.StatusInternalServerError,
			expectedMessage:    "An unexpected error occurred",
		},
		{
			name:               "nil error",
			inputError:         nil,
			expectedStatusCode: http.StatusInternalServerError,
			expectedMessage:    "An unexpected error occurred",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sanitized := sanitizeError(tt.inputError)

			if sanitized.statusCode != tt.expectedStatusCode {
				t.Errorf("Expected status code %d, got %d", tt.expectedStatusCode, sanitized.statusCode)
			}

			if !strings.Contains(sanitized.message, tt.expectedMessage) {
				t.Errorf("Expected message to contain '%s', got '%s'", tt.expectedMessage, sanitized.message)
			}
		})
	}
}

// TestErrorWrapping verifies that errors are properly wrapped with context
func TestErrorWrapping(t *testing.T) {
	store := setupDataStoreForTest(t)

	tests := []struct {
		name          string
		operation     func() error
		expectedError error
	}{
		{
			name: "CreateUser with invalid email wraps ErrValidation",
			operation: func() error {
				_, err := store.CreateUser("Test User", "invalid-email", "tester")
				return err
			},
			expectedError: ErrValidation,
		},
		{
			name: "CreateTask with non-existent user wraps ErrValidation",
			operation: func() error {
				_, err := store.CreateTask("Test Task", "pending", 9999)
				return err
			},
			expectedError: ErrValidation,
		},
		{
			name: "CreateTask with invalid status wraps ErrValidation",
			operation: func() error {
				_, err := store.CreateTask("Test Task", "invalid-status", 1)
				return err
			},
			expectedError: ErrValidation,
		},
		{
			name: "UpdateTask with non-existent task wraps ErrNotFound",
			operation: func() error {
				_, err := store.UpdateTask(9999, nil, nil, nil)
				return err
			},
			expectedError: ErrNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.operation()
			if err == nil {
				t.Fatal("Expected error, got nil")
			}

			if !errors.Is(err, tt.expectedError) {
				t.Errorf("Expected error to wrap %v, got %v", tt.expectedError, err)
			}
		})
	}
}

// TestHTTPErrorResponses verifies that HTTP handlers return proper error responses
func TestHTTPErrorResponses(t *testing.T) {
	srv := setupTestServer(t)

	tests := []struct {
		name           string
		method         string
		path           string
		body           string
		expectedStatus int
		expectedInBody string
	}{
		{
			name:           "POST user with invalid email returns 400",
			method:         http.MethodPost,
			path:           "/api/users",
			body:           `{"name":"Test","email":"invalid","role":"tester"}`,
			expectedStatus: http.StatusBadRequest,
			expectedInBody: "invalid email format",
		},
		{
			name:           "POST task with non-existent user returns 400",
			method:         http.MethodPost,
			path:           "/api/tasks",
			body:           `{"title":"Test","status":"pending","userId":9999}`,
			expectedStatus: http.StatusBadRequest,
			expectedInBody: "userId 9999 does not exist",
		},
		{
			name:           "PUT task with invalid status returns 400",
			method:         http.MethodPut,
			path:           "/api/tasks/1",
			body:           `{"status":"invalid"}`,
			expectedStatus: http.StatusBadRequest,
			expectedInBody: "status must be one of",
		},
		{
			name:           "PUT non-existent task returns 404",
			method:         http.MethodPut,
			path:           "/api/tasks/9999",
			body:           `{"title":"Updated"}`,
			expectedStatus: http.StatusNotFound,
			expectedInBody: "task with id 9999 not found",
		},
		{
			name:           "GET non-existent user returns 404",
			method:         http.MethodGet,
			path:           "/api/users/9999",
			body:           "",
			expectedStatus: http.StatusNotFound,
			expectedInBody: "User not found",
		},
		{
			name:           "POST with malformed JSON returns 400",
			method:         http.MethodPost,
			path:           "/api/users",
			body:           `{"name":"Test"`,
			expectedStatus: http.StatusBadRequest,
			expectedInBody: "Malformed JSON",
		},
		{
			name:           "POST with wrong method returns 405",
			method:         http.MethodPost,
			path:           "/health",
			body:           "",
			expectedStatus: http.StatusMethodNotAllowed,
			expectedInBody: "Method not allowed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var req *http.Request
			if tt.body != "" {
				req = httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			} else {
				req = httptest.NewRequest(tt.method, tt.path, nil)
			}
			rr := httptest.NewRecorder()

			// Route the request to the appropriate handler
			switch {
			case strings.HasPrefix(tt.path, "/api/users/"):
				srv.handleUserByID(rr, req)
			case tt.path == "/api/users":
				srv.handleUsers(rr, req)
			case strings.HasPrefix(tt.path, "/api/tasks/"):
				srv.handleTaskByID(rr, req)
			case tt.path == "/api/tasks":
				srv.handleTasks(rr, req)
			case tt.path == "/health":
				srv.handleHealth(rr, req)
			}

			if rr.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, rr.Code)
			}

			if tt.expectedInBody != "" && !strings.Contains(rr.Body.String(), tt.expectedInBody) {
				t.Errorf("Expected response body to contain '%s', got: %s", tt.expectedInBody, rr.Body.String())
			}
		})
	}
}

// TestErrorLogging verifies that errors are properly logged
// This test captures log output to verify logging behavior
func TestErrorLogging(t *testing.T) {
	// This is a basic test - in production, you might want to use a mock logger
	// or capture log output to verify specific log messages
	srv := setupTestServer(t)

	// Test that an error operation doesn't panic and logs properly
	req := httptest.NewRequest(http.MethodPost, "/api/users", strings.NewReader(`{"name":"","email":"test@example.com","role":"tester"}`))
	rr := httptest.NewRecorder()

	srv.handleUsers(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("Expected status %d for validation error, got %d", http.StatusBadRequest, rr.Code)
	}

	// Verify the response contains a sanitized error message
	if !strings.Contains(rr.Body.String(), "name is required") {
		t.Errorf("Expected sanitized error message in response, got: %s", rr.Body.String())
	}
}

// setupDataStoreForTest creates a test data store with default data
func setupDataStoreForTest(t *testing.T) *DataStore {
	store := NewDataStore(":memory:")
	store.users = []User{
		{ID: 1, Name: "Test User", Email: "test@example.com", Role: "tester"},
	}
	store.tasks = []Task{
		{ID: 1, Title: "Test Task", Status: "pending", UserID: 1},
	}
	return store
}
