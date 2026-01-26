package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	contentTypeJSON = "application/json"
	corsAllowAll    = "*"
)

// Server handles HTTP requests with data storage and caching
type Server struct {
	dataStore *DataStore
	cache     *Cache
}

// NewServer creates a new HTTP server with the given data store.
func NewServer(dataStore *DataStore) *Server {
	return &Server{
		dataStore: dataStore,
		cache:     NewCache(),
	}
}

// sanitizedError holds the user-facing error message and HTTP status code.
type sanitizedError struct {
	message    string
	statusCode int
}

// sanitizeError converts internal errors to user-friendly messages.
// This prevents exposing internal implementation details to clients.
func sanitizeError(err error) sanitizedError {
	if err == nil {
		return sanitizedError{
			message:    "An unexpected error occurred",
			statusCode: http.StatusInternalServerError,
		}
	}

	if errors.Is(err, ErrValidation) {
		// Extract the actual validation message
		errMsg := err.Error()
		if idx := strings.Index(errMsg, ": "); idx != -1 {
			return sanitizedError{
				message:    errMsg[idx+2:], // Remove "validation error: " prefix
				statusCode: http.StatusBadRequest,
			}
		}
		return sanitizedError{
			message:    "Invalid request data",
			statusCode: http.StatusBadRequest,
		}
	}

	if errors.Is(err, ErrNotFound) {
		// Extract the actual not found message
		errMsg := err.Error()
		if idx := strings.Index(errMsg, ": "); idx != -1 {
			return sanitizedError{
				message:    errMsg[idx+2:], // Remove "resource not found: " prefix
				statusCode: http.StatusNotFound,
			}
		}
		return sanitizedError{
			message:    "Resource not found",
			statusCode: http.StatusNotFound,
		}
	}

	// Check for persistence errors - don't expose file system details
	if errors.Is(err, ErrPersistence) {
		log.Printf("[ERROR] Persistence error (sanitized for client): %v", err)
		return sanitizedError{
			message:    "Unable to process request due to a storage error",
			statusCode: http.StatusInternalServerError,
		}
	}

	// Check for internal errors - don't expose details
	if errors.Is(err, ErrInternal) {
		log.Printf("[ERROR] Internal error (sanitized for client): %v", err)
		return sanitizedError{
			message:    "An internal error occurred",
			statusCode: http.StatusInternalServerError,
		}
	}

	log.Printf("[ERROR] Unexpected error (sanitized for client): %v", err)
	return sanitizedError{
		message:    "An unexpected error occurred",
		statusCode: http.StatusInternalServerError,
	}
}

// sendSanitizedError sends a sanitized error response to the client.
// The actual logging is handled by loggingMiddleware to avoid duplicate logs.
func sendSanitizedError(w http.ResponseWriter, r *http.Request, err error, context string) {
	sanitized := sanitizeError(err)

	// For internal/persistence errors, log the full error details for debugging (client only sees sanitized message)
	if errors.Is(err, ErrInternal) || errors.Is(err, ErrPersistence) {
		log.Printf("[DEBUG] %s - Full error: %v", context, err)
	}

	sendErrorResponse(w, r, sanitized.message, sanitized.statusCode)
}

// setJSONResponseHeaders sets standard headers for JSON API responses.
func setJSONResponseHeaders(w http.ResponseWriter) {
	w.Header().Set("Content-Type", contentTypeJSON)
	w.Header().Set("Access-Control-Allow-Origin", corsAllowAll)
}

// responseWriter wraps http.ResponseWriter to capture status codes and error messages for logging
type responseWriter struct {
	http.ResponseWriter
	statusCode   int
	errorMessage string
}

func newResponseWriter(w http.ResponseWriter) *responseWriter {
	return &responseWriter{
		ResponseWriter: w,
		statusCode:     http.StatusOK,
		errorMessage:   "",
	}
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func (rw *responseWriter) setErrorMessage(msg string) {
	rw.errorMessage = msg
}

// loggingMiddleware logs all HTTP requests with method, path, status code, duration, and error messages
func loggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		wrappedWriter := newResponseWriter(w)

		next(wrappedWriter, r)

		duration := time.Since(start)

		if wrappedWriter.statusCode >= 400 {
			log.Printf("[ERROR] [%s] %s - Status: %d - Duration: %v - ErrorMessage: %s",
				r.Method,
				r.URL.Path,
				wrappedWriter.statusCode,
				duration,
				wrappedWriter.errorMessage,
			)
		} else {
			log.Printf("[%s] %s - Status: %d - Duration: %v",
				r.Method,
				r.URL.Path,
				wrappedWriter.statusCode,
				duration,
			)
		}
	}
}

// setupRoutes registers all HTTP endpoints with their handlers and middleware.
func (s *Server) setupRoutes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", loggingMiddleware(s.handleHealth))
	mux.HandleFunc("/api/users", loggingMiddleware(requestSizeLimitMiddleware(s.handleUsers)))
	mux.HandleFunc("/api/users/", loggingMiddleware(s.handleUserByID))
	mux.HandleFunc("/api/tasks", loggingMiddleware(requestSizeLimitMiddleware(s.handleTasks)))
	mux.HandleFunc("/api/tasks/", loggingMiddleware(requestSizeLimitMiddleware(s.handleTaskByID)))
	mux.HandleFunc("/api/stats", loggingMiddleware(s.handleStats))
	mux.HandleFunc("/api/cache/stats", loggingMiddleware(s.handleCacheStats))
	return mux
}

// handleHealth provides system health information with support for different check types.
// Query parameter "type" can be: "live", "ready", or omitted for full health check.
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		sendErrorResponse(w, r, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	checkType := r.URL.Query().Get("type")

	var response HealthResponse
	var statusCode int

	switch checkType {
	case "live":
		response, statusCode = s.livenessCheck()
	case "ready":
		response, statusCode = s.readinessCheck()
	default:
		response, statusCode = s.fullHealthCheck()
	}

	setJSONResponseHeaders(w)
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)
}

func (s *Server) livenessCheck() (HealthResponse, int) {
	uptime := time.Since(startTime).Round(time.Second).String()

	return HealthResponse{
		Status:  "up",
		Version: version,
		Uptime:  uptime,
		Checks:  HealthChecks{},
	}, http.StatusOK
}

func (s *Server) readinessCheck() (HealthResponse, int) {
	uptime := time.Since(startTime).Round(time.Second).String()

	// Run health checks in parallel for faster response
	type checkResult struct {
		dataStore  ComponentHealth
		fileSystem ComponentHealth
		cache      ComponentHealth
	}

	resultChan := make(chan checkResult, 1)

	go func() {
		var wg sync.WaitGroup
		var result checkResult

		wg.Add(3)

		// Check data store in parallel
		go func() {
			defer wg.Done()
			result.dataStore = s.checkDataStore()
		}()

		// Check file system in parallel
		go func() {
			defer wg.Done()
			result.fileSystem = s.checkFileSystem()
		}()

		// Check cache in parallel
		go func() {
			defer wg.Done()
			result.cache = s.checkCache()
		}()

		wg.Wait()
		resultChan <- result
	}()

	result := <-resultChan

	overallStatus := "ready"
	statusCode := http.StatusOK

	if result.dataStore.Status != "healthy" || result.fileSystem.Status != "healthy" {
		overallStatus = "not_ready"
		statusCode = http.StatusServiceUnavailable
	}

	return HealthResponse{
		Status:  overallStatus,
		Version: version,
		Uptime:  uptime,
		Checks: HealthChecks{
			DataStore:  result.dataStore,
			FileSystem: result.fileSystem,
			Cache:      result.cache,
		},
	}, statusCode
}

func (s *Server) fullHealthCheck() (HealthResponse, int) {
	uptime := time.Since(startTime).Round(time.Second).String()

	// Run health checks in parallel for faster response
	type checkResult struct {
		dataStore  ComponentHealth
		fileSystem ComponentHealth
		cache      ComponentHealth
	}

	resultChan := make(chan checkResult, 1)

	go func() {
		var wg sync.WaitGroup
		var result checkResult

		wg.Add(3)

		// Check data store in parallel
		go func() {
			defer wg.Done()
			result.dataStore = s.checkDataStore()
		}()

		// Check file system in parallel
		go func() {
			defer wg.Done()
			result.fileSystem = s.checkFileSystem()
		}()

		// Check cache in parallel
		go func() {
			defer wg.Done()
			result.cache = s.checkCache()
		}()

		wg.Wait()
		resultChan <- result
	}()

	result := <-resultChan

	overallStatus := "healthy"
	statusCode := http.StatusOK

	if result.dataStore.Status != "healthy" || result.fileSystem.Status != "healthy" || result.cache.Status != "healthy" {
		overallStatus = "unhealthy"
		statusCode = http.StatusServiceUnavailable
	}

	return HealthResponse{
		Status:  overallStatus,
		Version: version,
		Uptime:  uptime,
		Checks: HealthChecks{
			DataStore:  result.dataStore,
			FileSystem: result.fileSystem,
			Cache:      result.cache,
		},
	}, statusCode
}

func (s *Server) checkDataStore() ComponentHealth {
	defer func() {
		if r := recover(); r != nil {
			// Panic occurred, data store is not accessible
		}
	}()

	if s.dataStore == nil {
		return ComponentHealth{
			Status:  "unhealthy",
			Message: "Data store not initialized",
		}
	}

	users := s.dataStore.GetUsers()
	if len(users) >= 0 {
		return ComponentHealth{
			Status:  "healthy",
			Message: "Data store accessible",
		}
	}

	return ComponentHealth{
		Status:  "unhealthy",
		Message: "Data store not accessible",
	}
}

func (s *Server) checkFileSystem() ComponentHealth {
	// Test file system writability with synchronous write
	err := s.dataStore.testFileSystemWrite()
	if err != nil {
		return ComponentHealth{
			Status:  "unhealthy",
			Message: "File system not writable",
		}
	}
	return ComponentHealth{
		Status:  "healthy",
		Message: "File system accessible",
	}
}

func (s *Server) checkCache() ComponentHealth {
	defer func() {
		if r := recover(); r != nil {
			// Panic occurred, cache is not accessible
		}
	}()

	if s.cache == nil {
		return ComponentHealth{
			Status:  "unhealthy",
			Message: "Cache not initialized",
		}
	}

	stats := s.cache.GetStats()
	if stats.TotalEntries >= 0 {
		return ComponentHealth{
			Status:  "healthy",
			Message: "Cache operational",
		}
	}

	return ComponentHealth{
		Status:  "unhealthy",
		Message: "Cache not responding",
	}
}

// handleUsers manages user resources (GET all users, POST new user).
func (s *Server) handleUsers(w http.ResponseWriter, r *http.Request) {
	setJSONResponseHeaders(w)

	switch r.Method {
	case http.MethodGet:
		cacheKey := "users:all"
		if cached, found := s.cache.Get(cacheKey); found {
			json.NewEncoder(w).Encode(cached)
			return
		}

		users := s.dataStore.GetUsers()
		response := UsersResponse{
			Users: users,
			Count: len(users),
		}
		s.cache.Set(cacheKey, response)
		json.NewEncoder(w).Encode(response)
	case http.MethodPost:
		var req CreateUserRequest
		if !parseJSONBody(w, r, &req) {
			return
		}

		user, err := s.dataStore.CreateUser(req.Name, req.Email, req.Role)
		if err != nil {
			sendSanitizedError(w, r, err, "Failed to create user")
			return
		}

		s.cache.InvalidatePattern("users:")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(user)
		log.Printf("[INFO] Successfully created user: ID=%d, Email=%s", user.ID, user.Email)
	default:
		sendErrorResponse(w, r, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleUserByID retrieves a single user by ID from the URL path.
func (s *Server) handleUserByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		sendErrorResponse(w, r, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/users/")
	id, err := strconv.Atoi(path)
	if err != nil {
		sendErrorResponse(w, r, "Invalid user ID", http.StatusBadRequest)
		return
	}

	cacheKey := "users:" + strconv.Itoa(id)
	if cached, found := s.cache.Get(cacheKey); found {
		setJSONResponseHeaders(w)
		json.NewEncoder(w).Encode(cached)
		return
	}

	user := s.dataStore.GetUserByID(id)
	if user == nil {
		sendErrorResponse(w, r, "User not found", http.StatusNotFound)
		return
	}

	s.cache.Set(cacheKey, user)
	setJSONResponseHeaders(w)
	json.NewEncoder(w).Encode(user)
}

// handleTasks manages task resources (GET all/filtered tasks, POST new task).
func (s *Server) handleTasks(w http.ResponseWriter, r *http.Request) {
	setJSONResponseHeaders(w)

	switch r.Method {
	case http.MethodGet:
		status := r.URL.Query().Get("status")
		userID := r.URL.Query().Get("userId")

		cacheKey := "tasks:status=" + status + ":userId=" + userID
		if cached, found := s.cache.Get(cacheKey); found {
			json.NewEncoder(w).Encode(cached)
			return
		}

		tasks := s.dataStore.GetTasks(status, userID)
		response := TasksResponse{
			Tasks: tasks,
			Count: len(tasks),
		}
		s.cache.Set(cacheKey, response)
		json.NewEncoder(w).Encode(response)
	case http.MethodPost:
		var req CreateTaskRequest
		if !parseJSONBody(w, r, &req) {
			return
		}

		task, err := s.dataStore.CreateTask(req.Title, req.Status, req.UserID)
		if err != nil {
			sendSanitizedError(w, r, err, "Failed to create task")
			return
		}

		s.cache.InvalidatePattern("tasks:")
		s.cache.InvalidatePattern("stats:")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(task)
		log.Printf("[INFO] Successfully created task: ID=%d, Title=%s", task.ID, task.Title)
	default:
		sendErrorResponse(w, r, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleTaskByID updates a task identified by ID in the URL path (PUT method).
func (s *Server) handleTaskByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		sendErrorResponse(w, r, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/tasks/")
	id, err := strconv.Atoi(path)
	if err != nil {
		sendErrorResponse(w, r, "Invalid task ID", http.StatusBadRequest)
		return
	}

	var req UpdateTaskRequest
	if !parseJSONBody(w, r, &req) {
		return
	}

	task, err := s.dataStore.UpdateTask(id, req.Title, req.Status, req.UserID)
	if err != nil {
		sendSanitizedError(w, r, err, fmt.Sprintf("Failed to update task %d", id))
		return
	}

	s.cache.InvalidatePattern("tasks:")
	s.cache.InvalidatePattern("stats:")
	setJSONResponseHeaders(w)
	json.NewEncoder(w).Encode(task)
	log.Printf("[INFO] Successfully updated task: ID=%d", task.ID)
}

// handleStats returns aggregate statistics about users and tasks.
func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		sendErrorResponse(w, r, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	stats := s.dataStore.GetStats()

	setJSONResponseHeaders(w)
	json.NewEncoder(w).Encode(stats)
}

// handleCacheStats returns cache performance metrics (hits, misses, hit rate).
func (s *Server) handleCacheStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		sendErrorResponse(w, r, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	stats := s.cache.GetStats()

	setJSONResponseHeaders(w)
	json.NewEncoder(w).Encode(stats)
}
