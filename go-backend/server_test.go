package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func setupTestServer() *Server {
	testStore := &DataStore{
		users: []User{
			{ID: 1, Name: "John Doe", Email: "john@example.com", Role: "developer"},
			{ID: 2, Name: "Jane Smith", Email: "jane@example.com", Role: "designer"},
			{ID: 3, Name: "Bob Johnson", Email: "bob@example.com", Role: "manager"},
		},
		tasks: []Task{
			{ID: 1, Title: "Implement authentication", Status: "pending", UserID: 1},
			{ID: 2, Title: "Design user interface", Status: "in-progress", UserID: 2},
			{ID: 3, Title: "Review code changes", Status: "completed", UserID: 3},
		},
	}
	return NewServer(testStore)
}

func TestHandleHealth(t *testing.T) {
	server := setupTestServer()
	req, err := http.NewRequest("GET", "/health", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	server.handleHealth(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, status)
	}

	var response HealthResponse
	err = json.Unmarshal(rr.Body.Bytes(), &response)
	if err != nil {
		t.Errorf("Failed to parse response: %v", err)
	}

	if response.Status != "ok" {
		t.Errorf("Expected status 'ok', got '%s'", response.Status)
	}

	if response.Message != "Go backend is running" {
		t.Errorf("Expected message 'Go backend is running', got '%s'", response.Message)
	}

	contentType := rr.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Expected Content-Type 'application/json', got '%s'", contentType)
	}
}

func TestHandleHealthMethodNotAllowed(t *testing.T) {
	server := setupTestServer()
	req, err := http.NewRequest("POST", "/health", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	server.handleHealth(rr, req)

	if status := rr.Code; status != http.StatusMethodNotAllowed {
		t.Errorf("Expected status code %d, got %d", http.StatusMethodNotAllowed, status)
	}
}

func TestHandleUsers(t *testing.T) {
	server := setupTestServer()
	req, err := http.NewRequest("GET", "/api/users", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	server.handleUsers(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, status)
	}

	var response UsersResponse
	err = json.Unmarshal(rr.Body.Bytes(), &response)
	if err != nil {
		t.Errorf("Failed to parse response: %v", err)
	}

	if response.Count != 3 {
		t.Errorf("Expected count 3, got %d", response.Count)
	}

	if len(response.Users) != 3 {
		t.Errorf("Expected 3 users, got %d", len(response.Users))
	}

	contentType := rr.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Expected Content-Type 'application/json', got '%s'", contentType)
	}

	corsHeader := rr.Header().Get("Access-Control-Allow-Origin")
	if corsHeader != "*" {
		t.Errorf("Expected CORS header '*', got '%s'", corsHeader)
	}
}

func TestHandleUsersMethodNotAllowed(t *testing.T) {
	server := setupTestServer()
	req, err := http.NewRequest("POST", "/api/users", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	server.handleUsers(rr, req)

	if status := rr.Code; status != http.StatusMethodNotAllowed {
		t.Errorf("Expected status code %d, got %d", http.StatusMethodNotAllowed, status)
	}
}

func TestHandleUserByID(t *testing.T) {
	server := setupTestServer()
	req, err := http.NewRequest("GET", "/api/users/1", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	server.handleUserByID(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, status)
	}

	var user User
	err = json.Unmarshal(rr.Body.Bytes(), &user)
	if err != nil {
		t.Errorf("Failed to parse response: %v", err)
	}

	if user.ID != 1 {
		t.Errorf("Expected user ID 1, got %d", user.ID)
	}

	if user.Name != "John Doe" {
		t.Errorf("Expected name 'John Doe', got '%s'", user.Name)
	}
}

func TestHandleUserByIDNotFound(t *testing.T) {
	server := setupTestServer()
	req, err := http.NewRequest("GET", "/api/users/999", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	server.handleUserByID(rr, req)

	if status := rr.Code; status != http.StatusNotFound {
		t.Errorf("Expected status code %d, got %d", http.StatusNotFound, status)
	}
}

func TestHandleUserByIDInvalidID(t *testing.T) {
	server := setupTestServer()
	req, err := http.NewRequest("GET", "/api/users/invalid", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	server.handleUserByID(rr, req)

	if status := rr.Code; status != http.StatusBadRequest {
		t.Errorf("Expected status code %d, got %d", http.StatusBadRequest, status)
	}
}

func TestHandleUserByIDMethodNotAllowed(t *testing.T) {
	server := setupTestServer()
	req, err := http.NewRequest("POST", "/api/users/1", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	server.handleUserByID(rr, req)

	if status := rr.Code; status != http.StatusMethodNotAllowed {
		t.Errorf("Expected status code %d, got %d", http.StatusMethodNotAllowed, status)
	}
}

func TestHandleTasks(t *testing.T) {
	server := setupTestServer()
	req, err := http.NewRequest("GET", "/api/tasks", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	server.handleTasks(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, status)
	}

	var response TasksResponse
	err = json.Unmarshal(rr.Body.Bytes(), &response)
	if err != nil {
		t.Errorf("Failed to parse response: %v", err)
	}

	if response.Count != 3 {
		t.Errorf("Expected count 3, got %d", response.Count)
	}

	if len(response.Tasks) != 3 {
		t.Errorf("Expected 3 tasks, got %d", len(response.Tasks))
	}
}

func TestHandleTasksFilterByStatus(t *testing.T) {
	server := setupTestServer()
	req, err := http.NewRequest("GET", "/api/tasks?status=pending", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	server.handleTasks(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, status)
	}

	var response TasksResponse
	err = json.Unmarshal(rr.Body.Bytes(), &response)
	if err != nil {
		t.Errorf("Failed to parse response: %v", err)
	}

	if response.Count != 1 {
		t.Errorf("Expected count 1, got %d", response.Count)
	}

	if len(response.Tasks) > 0 && response.Tasks[0].Status != "pending" {
		t.Errorf("Expected pending status, got '%s'", response.Tasks[0].Status)
	}
}

func TestHandleTasksFilterByUserID(t *testing.T) {
	server := setupTestServer()
	req, err := http.NewRequest("GET", "/api/tasks?userId=1", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	server.handleTasks(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, status)
	}

	var response TasksResponse
	err = json.Unmarshal(rr.Body.Bytes(), &response)
	if err != nil {
		t.Errorf("Failed to parse response: %v", err)
	}

	if response.Count != 1 {
		t.Errorf("Expected count 1, got %d", response.Count)
	}

	if len(response.Tasks) > 0 && response.Tasks[0].UserID != 1 {
		t.Errorf("Expected userID 1, got %d", response.Tasks[0].UserID)
	}
}

func TestHandleTasksFilterByBoth(t *testing.T) {
	server := setupTestServer()
	req, err := http.NewRequest("GET", "/api/tasks?status=pending&userId=1", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	server.handleTasks(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, status)
	}

	var response TasksResponse
	err = json.Unmarshal(rr.Body.Bytes(), &response)
	if err != nil {
		t.Errorf("Failed to parse response: %v", err)
	}

	if response.Count != 1 {
		t.Errorf("Expected count 1, got %d", response.Count)
	}
}

func TestHandleTasksMethodNotAllowed(t *testing.T) {
	server := setupTestServer()
	req, err := http.NewRequest("POST", "/api/tasks", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	server.handleTasks(rr, req)

	if status := rr.Code; status != http.StatusMethodNotAllowed {
		t.Errorf("Expected status code %d, got %d", http.StatusMethodNotAllowed, status)
	}
}

func TestHandleStats(t *testing.T) {
	server := setupTestServer()
	req, err := http.NewRequest("GET", "/api/stats", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	server.handleStats(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, status)
	}

	var stats StatsResponse
	err = json.Unmarshal(rr.Body.Bytes(), &stats)
	if err != nil {
		t.Errorf("Failed to parse response: %v", err)
	}

	if stats.Users.Total != 3 {
		t.Errorf("Expected 3 total users, got %d", stats.Users.Total)
	}

	if stats.Tasks.Total != 3 {
		t.Errorf("Expected 3 total tasks, got %d", stats.Tasks.Total)
	}

	if stats.Tasks.Pending != 1 {
		t.Errorf("Expected 1 pending task, got %d", stats.Tasks.Pending)
	}

	if stats.Tasks.InProgress != 1 {
		t.Errorf("Expected 1 in-progress task, got %d", stats.Tasks.InProgress)
	}

	if stats.Tasks.Completed != 1 {
		t.Errorf("Expected 1 completed task, got %d", stats.Tasks.Completed)
	}
}

func TestHandleStatsMethodNotAllowed(t *testing.T) {
	server := setupTestServer()
	req, err := http.NewRequest("POST", "/api/stats", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	server.handleStats(rr, req)

	if status := rr.Code; status != http.StatusMethodNotAllowed {
		t.Errorf("Expected status code %d, got %d", http.StatusMethodNotAllowed, status)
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

func TestCORSHeaders(t *testing.T) {
	server := setupTestServer()

	endpoints := []struct {
		method string
		path   string
		fn     http.HandlerFunc
	}{
		{"GET", "/api/users", server.handleUsers},
		{"GET", "/api/users/1", server.handleUserByID},
		{"GET", "/api/tasks", server.handleTasks},
		{"GET", "/api/stats", server.handleStats},
	}

	for _, endpoint := range endpoints {
		t.Run(endpoint.path, func(t *testing.T) {
			req, err := http.NewRequest(endpoint.method, endpoint.path, nil)
			if err != nil {
				t.Fatal(err)
			}

			rr := httptest.NewRecorder()
			endpoint.fn(rr, req)

			corsHeader := rr.Header().Get("Access-Control-Allow-Origin")
			if corsHeader != "*" {
				t.Errorf("Expected CORS header '*' for %s, got '%s'", endpoint.path, corsHeader)
			}
		})
	}
}

func TestJSONContentType(t *testing.T) {
	server := setupTestServer()

	endpoints := []struct {
		method string
		path   string
		fn     http.HandlerFunc
	}{
		{"GET", "/health", server.handleHealth},
		{"GET", "/api/users", server.handleUsers},
		{"GET", "/api/users/1", server.handleUserByID},
		{"GET", "/api/tasks", server.handleTasks},
		{"GET", "/api/stats", server.handleStats},
	}

	for _, endpoint := range endpoints {
		t.Run(endpoint.path, func(t *testing.T) {
			req, err := http.NewRequest(endpoint.method, endpoint.path, nil)
			if err != nil {
				t.Fatal(err)
			}

			rr := httptest.NewRecorder()
			endpoint.fn(rr, req)

			contentType := rr.Header().Get("Content-Type")
			if contentType != "application/json" {
				t.Errorf("Expected Content-Type 'application/json' for %s, got '%s'", endpoint.path, contentType)
			}
		})
	}
}
