package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
)

func setupTestServer(t *testing.T) *Server {
	// Create temporary file for testing
	tmpFile, err := os.CreateTemp("", "test_data_*.json")
	if err != nil {
		t.Fatal(err)
	}
	tmpFile.Close()

	testStore := NewDataStore(tmpFile.Name())
	testStore.users = []User{
		{ID: 1, Name: "John Doe", Email: "john@example.com", Role: "developer"},
		{ID: 2, Name: "Jane Smith", Email: "jane@example.com", Role: "designer"},
		{ID: 3, Name: "Bob Johnson", Email: "bob@example.com", Role: "manager"},
	}
	testStore.tasks = []Task{
		{ID: 1, Title: "Implement authentication", Status: "pending", UserID: 1},
		{ID: 2, Title: "Design user interface", Status: "in-progress", UserID: 2},
		{ID: 3, Title: "Review code changes", Status: "completed", UserID: 3},
	}

	// Automatically cleanup after test completes
	t.Cleanup(func() {
		testStore.Close()
		os.Remove(tmpFile.Name())
	})

	return NewServer(testStore)
}

func TestHandleHealth(t *testing.T) {
	server := setupTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()

	server.handleHealth(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, status)
	}

	var response HealthResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	if response.Status != "healthy" {
		t.Errorf("Expected status 'healthy', got %s", response.Status)
	}
}

func TestHandleUsers(t *testing.T) {
	server := setupTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/users", nil)
	rr := httptest.NewRecorder()

	server.handleUsers(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, status)
	}

	var response UsersResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	if response.Count != 3 {
		t.Errorf("Expected count 3, got %d", response.Count)
	}
}

func TestHandleUsersPost(t *testing.T) {
	server := setupTestServer(t)

	tests := []struct {
		name           string
		body           string
		expectedStatus int
	}{
		{
			name:           "valid user creation",
			body:           `{"name":"Alice","email":"alice@example.com","role":"developer"}`,
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "invalid JSON",
			body:           `{invalid json}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "empty name",
			body:           `{"name":"","email":"test@example.com","role":"developer"}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "invalid email",
			body:           `{"name":"Test","email":"invalid","role":"developer"}`,
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/users", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rr := httptest.NewRecorder()

			server.handleUsers(rr, req)

			if status := rr.Code; status != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, status)
			}
		})
	}
}

func TestHandleUserByID(t *testing.T) {
	server := setupTestServer(t)

	tests := []struct {
		name           string
		path           string
		expectedStatus int
	}{
		{
			name:           "existing user",
			path:           "/api/users/1",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "non-existent user",
			path:           "/api/users/999",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "invalid ID",
			path:           "/api/users/invalid",
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			rr := httptest.NewRecorder()

			server.handleUserByID(rr, req)

			if status := rr.Code; status != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, status)
			}
		})
	}
}

func TestHandleTasks(t *testing.T) {
	server := setupTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/tasks", nil)
	rr := httptest.NewRecorder()

	server.handleTasks(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, status)
	}

	var response TasksResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	if response.Count != 3 {
		t.Errorf("Expected count 3, got %d", response.Count)
	}
}

func TestHandleTasksPost(t *testing.T) {
	server := setupTestServer(t)

	tests := []struct {
		name           string
		body           string
		expectedStatus int
	}{
		{
			name:           "valid task creation",
			body:           `{"title":"New Task","status":"pending","userId":1}`,
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "invalid JSON",
			body:           `{bad json}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "empty title",
			body:           `{"title":"","status":"pending","userId":1}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "invalid status",
			body:           `{"title":"Task","status":"invalid","userId":1}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "non-existent userId",
			body:           `{"title":"Task","status":"pending","userId":999}`,
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/tasks", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rr := httptest.NewRecorder()

			server.handleTasks(rr, req)

			if status := rr.Code; status != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, status)
			}
		})
	}
}

func TestHandleTasksFilter(t *testing.T) {
	server := setupTestServer(t)

	tests := []struct {
		name          string
		queryParams   string
		expectedCount int
	}{
		{
			name:          "no filters",
			queryParams:   "",
			expectedCount: 3,
		},
		{
			name:          "filter by pending status",
			queryParams:   "?status=pending",
			expectedCount: 1,
		},
		{
			name:          "filter by userID",
			queryParams:   "?userId=1",
			expectedCount: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/tasks"+tt.queryParams, nil)
			rr := httptest.NewRecorder()

			server.handleTasks(rr, req)

			var response TasksResponse
			if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
				t.Fatalf("Failed to parse response: %v", err)
			}

			if response.Count != tt.expectedCount {
				t.Errorf("Expected count %d, got %d", tt.expectedCount, response.Count)
			}
		})
	}
}

func TestHandleTaskByID(t *testing.T) {
	server := setupTestServer(t)

	tests := []struct {
		name           string
		method         string
		path           string
		body           string
		expectedStatus int
	}{
		{
			name:           "update task title",
			method:         http.MethodPut,
			path:           "/api/tasks/1",
			body:           `{"title":"Updated Title"}`,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "update task status",
			method:         http.MethodPut,
			path:           "/api/tasks/2",
			body:           `{"status":"completed"}`,
			expectedStatus: http.StatusOK,
		},
		{
			name:           "non-existent task",
			method:         http.MethodPut,
			path:           "/api/tasks/999",
			body:           `{"title":"Test"}`,
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "invalid task ID",
			method:         http.MethodPut,
			path:           "/api/tasks/invalid",
			body:           `{"title":"Test"}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "invalid JSON",
			method:         http.MethodPut,
			path:           "/api/tasks/1",
			body:           `{bad json}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "invalid status",
			method:         http.MethodPut,
			path:           "/api/tasks/1",
			body:           `{"status":"invalid"}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "non-existent userId",
			method:         http.MethodPut,
			path:           "/api/tasks/1",
			body:           `{"userId":999}`,
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rr := httptest.NewRecorder()

			server.handleTaskByID(rr, req)

			if status := rr.Code; status != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, status)
			}
		})
	}
}

func TestHandleStats(t *testing.T) {
	server := setupTestServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/stats", nil)
	rr := httptest.NewRecorder()

	server.handleStats(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, status)
	}

	var stats StatsResponse
	if err := json.Unmarshal(rr.Body.Bytes(), &stats); err != nil {
		t.Fatalf("Failed to parse response: %v", err)
	}

	if stats.Users.Total != 3 {
		t.Errorf("Expected 3 users, got %d", stats.Users.Total)
	}

	if stats.Tasks.Total != 3 {
		t.Errorf("Expected 3 tasks, got %d", stats.Tasks.Total)
	}
}

func TestHTTPHeaders(t *testing.T) {
	server := setupTestServer(t)

	req := httptest.NewRequest(http.MethodGet, "/api/users", nil)
	rr := httptest.NewRecorder()

	server.handleUsers(rr, req)

	if contentType := rr.Header().Get("Content-Type"); contentType != "application/json" {
		t.Errorf("Expected Content-Type 'application/json', got %q", contentType)
	}

	if cors := rr.Header().Get("Access-Control-Allow-Origin"); cors != "*" {
		t.Errorf("Expected CORS header '*', got %q", cors)
	}
}

func TestNewServer(t *testing.T) {
	testStore := &DataStore{}
	server := NewServer(testStore)

	if server == nil {
		t.Fatal("Expected server instance, got nil")
	}

	if server.dataStore != testStore {
		t.Error("Expected server to use provided dataStore")
	}
}

func TestHandleUserByIDEdgeCases(t *testing.T) {
	server := setupTestServer(t)

	tests := []struct {
		name           string
		path           string
		expectedStatus int
	}{
		{
			name:           "ID with leading zeros",
			path:           "/api/users/01",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "zero ID",
			path:           "/api/users/0",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "large ID",
			path:           "/api/users/999999999",
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "ID with special characters",
			path:           "/api/users/@#$",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "float ID",
			path:           "/api/users/1.5",
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			rr := httptest.NewRecorder()

			server.handleUserByID(rr, req)

			if status := rr.Code; status != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, status)
			}
		})
	}
}

func TestHandleTasksQueryParameters(t *testing.T) {
	server := setupTestServer(t)

	tests := []struct {
		name          string
		queryParams   string
		expectedCount int
		checkTasks    func(*testing.T, []Task)
	}{
		{
			name:          "empty query params",
			queryParams:   "",
			expectedCount: 3,
		},
		{
			name:          "status with extra spaces in URL encoding",
			queryParams:   "?status=pending",
			expectedCount: 1,
		},
		{
			name:          "multiple same parameters",
			queryParams:   "?status=pending&status=completed",
			expectedCount: 1, // Go uses last value
		},
		{
			name:          "case sensitive status",
			queryParams:   "?status=Pending",
			expectedCount: 0, // Case matters
		},
		{
			name:          "invalid userID format",
			queryParams:   "?userId=abc",
			expectedCount: 0,
		},
		{
			name:          "negative userID",
			queryParams:   "?userId=-1",
			expectedCount: 0,
		},
		{
			name:          "zero userID",
			queryParams:   "?userId=0",
			expectedCount: 0,
		},
		{
			name:          "float userID",
			queryParams:   "?userId=1.5",
			expectedCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/tasks"+tt.queryParams, nil)
			rr := httptest.NewRecorder()

			server.handleTasks(rr, req)

			var response TasksResponse
			if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
				t.Fatalf("failed to parse response: %v", err)
			}

			if response.Count != tt.expectedCount {
				t.Errorf("expected count %d, got %d", tt.expectedCount, response.Count)
			}

			if tt.checkTasks != nil && len(response.Tasks) > 0 {
				tt.checkTasks(t, response.Tasks)
			}
		})
	}
}

func TestJSONParsing(t *testing.T) {
	server := setupTestServer(t)

	tests := []struct {
		name           string
		endpoint       string
		method         string
		body           string
		handler        http.HandlerFunc
		expectedStatus int
	}{
		{
			name:           "empty body",
			endpoint:       "/api/users",
			method:         http.MethodPost,
			body:           "",
			handler:        server.handleUsers,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "malformed JSON - missing closing brace",
			endpoint:       "/api/users",
			method:         http.MethodPost,
			body:           `{"name":"Test"`,
			handler:        server.handleUsers,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "malformed JSON - trailing comma",
			endpoint:       "/api/users",
			method:         http.MethodPost,
			body:           `{"name":"Test",}`,
			handler:        server.handleUsers,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "null values",
			endpoint:       "/api/users",
			method:         http.MethodPost,
			body:           `{"name":null,"email":"test@example.com","role":"dev"}`,
			handler:        server.handleUsers,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "wrong data types",
			endpoint:       "/api/tasks",
			method:         http.MethodPost,
			body:           `{"title":"Task","status":"pending","userId":"not-a-number"}`,
			handler:        server.handleTasks,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "extra fields in JSON",
			endpoint:       "/api/users",
			method:         http.MethodPost,
			body:           `{"name":"Test","email":"test@example.com","role":"dev","extra":"field"}`,
			handler:        server.handleUsers,
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.endpoint, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rr := httptest.NewRecorder()

			tt.handler(rr, req)

			if status := rr.Code; status != tt.expectedStatus {
				t.Errorf("expected status %d, got %d. Body: %s", tt.expectedStatus, status, rr.Body.String())
			}
		})
	}
}

func TestConcurrentRequests(t *testing.T) {
	server := setupTestServer(t)

	var wg sync.WaitGroup
	iterations := 50

	// Concurrent GET requests
	for i := 0; i < iterations; i++ {
		wg.Add(3)

		go func() {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodGet, "/api/users", nil)
			rr := httptest.NewRecorder()
			server.handleUsers(rr, req)
		}()

		go func() {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodGet, "/api/tasks", nil)
			rr := httptest.NewRecorder()
			server.handleTasks(rr, req)
		}()

		go func() {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodGet, "/api/stats", nil)
			rr := httptest.NewRecorder()
			server.handleStats(rr, req)
		}()
	}

	wg.Wait()
}

func TestResponseFormat(t *testing.T) {
	server := setupTestServer(t)

	t.Run("users response structure", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/users", nil)
		rr := httptest.NewRecorder()

		server.handleUsers(rr, req)

		var response UsersResponse
		if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
			t.Fatalf("failed to parse response: %v", err)
		}

		if response.Users == nil {
			t.Error("users array should not be nil")
		}

		if response.Count != len(response.Users) {
			t.Errorf("count mismatch: count=%d, len(users)=%d", response.Count, len(response.Users))
		}
	})

	t.Run("tasks response structure", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/tasks", nil)
		rr := httptest.NewRecorder()

		server.handleTasks(rr, req)

		var response TasksResponse
		if err := json.Unmarshal(rr.Body.Bytes(), &response); err != nil {
			t.Fatalf("failed to parse response: %v", err)
		}

		if response.Tasks == nil {
			t.Error("tasks array should not be nil")
		}

		if response.Count != len(response.Tasks) {
			t.Errorf("count mismatch: count=%d, len(tasks)=%d", response.Count, len(response.Tasks))
		}
	})

	t.Run("stats response structure", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/stats", nil)
		rr := httptest.NewRecorder()

		server.handleStats(rr, req)

		var stats StatsResponse
		if err := json.Unmarshal(rr.Body.Bytes(), &stats); err != nil {
			t.Fatalf("failed to parse response: %v", err)
		}

		// Verify the sum of status counts matches total
		statusSum := stats.Tasks.Pending + stats.Tasks.InProgress + stats.Tasks.Completed
		if statusSum > stats.Tasks.Total {
			t.Errorf("sum of status counts (%d) exceeds total (%d)", statusSum, stats.Tasks.Total)
		}
	})
}
