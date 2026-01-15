package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type Server struct {
	dataStore *DataStore
	cache     *Cache
}

func NewServer(dataStore *DataStore) *Server {
	return &Server{
		dataStore: dataStore,
		cache:     NewCache(),
	}
}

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

func (s *Server) setupRoutes() {
	http.HandleFunc("/health", loggingMiddleware(s.handleHealth))
	http.HandleFunc("/api/users", loggingMiddleware(requestSizeLimitMiddleware(s.handleUsers)))
	http.HandleFunc("/api/users/", loggingMiddleware(s.handleUserByID))
	http.HandleFunc("/api/tasks", loggingMiddleware(requestSizeLimitMiddleware(s.handleTasks)))
	http.HandleFunc("/api/tasks/", loggingMiddleware(requestSizeLimitMiddleware(s.handleTaskByID)))
	http.HandleFunc("/api/stats", loggingMiddleware(s.handleStats))
	http.HandleFunc("/api/cache/stats", loggingMiddleware(s.handleCacheStats))
}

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

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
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

	dataStoreCheck := s.checkDataStore()
	fileSystemCheck := s.checkFileSystem()
	cacheCheck := s.checkCache()

	overallStatus := "ready"
	statusCode := http.StatusOK

	if dataStoreCheck.Status != "healthy" || fileSystemCheck.Status != "healthy" {
		overallStatus = "not_ready"
		statusCode = http.StatusServiceUnavailable
	}

	return HealthResponse{
		Status:  overallStatus,
		Version: version,
		Uptime:  uptime,
		Checks: HealthChecks{
			DataStore:  dataStoreCheck,
			FileSystem: fileSystemCheck,
			Cache:      cacheCheck,
		},
	}, statusCode
}

func (s *Server) fullHealthCheck() (HealthResponse, int) {
	uptime := time.Since(startTime).Round(time.Second).String()

	dataStoreCheck := s.checkDataStore()
	fileSystemCheck := s.checkFileSystem()
	cacheCheck := s.checkCache()

	overallStatus := "healthy"
	statusCode := http.StatusOK

	if dataStoreCheck.Status != "healthy" || fileSystemCheck.Status != "healthy" || cacheCheck.Status != "healthy" {
		overallStatus = "unhealthy"
		statusCode = http.StatusServiceUnavailable
	}

	return HealthResponse{
		Status:  overallStatus,
		Version: version,
		Uptime:  uptime,
		Checks: HealthChecks{
			DataStore:  dataStoreCheck,
			FileSystem: fileSystemCheck,
			Cache:      cacheCheck,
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
	err := s.dataStore.saveToFile()
	if err != nil {
		return ComponentHealth{
			Status:  "unhealthy",
			Message: "File system not writable: " + err.Error(),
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

func (s *Server) handleUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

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
			sendErrorResponse(w, r, err.Error(), http.StatusBadRequest)
			return
		}

		s.cache.InvalidatePattern("users:")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(user)
	default:
		sendErrorResponse(w, r, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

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
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Access-Control-Allow-Origin", "*")
		json.NewEncoder(w).Encode(cached)
		return
	}

	user := s.dataStore.GetUserByID(id)
	if user == nil {
		sendErrorResponse(w, r, "User not found", http.StatusNotFound)
		return
	}

	s.cache.Set(cacheKey, user)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(user)
}

func (s *Server) handleTasks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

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
			sendErrorResponse(w, r, err.Error(), http.StatusBadRequest)
			return
		}

		s.cache.InvalidatePattern("tasks:")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(task)
	default:
		sendErrorResponse(w, r, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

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
		if err.Error() == "task not found" {
			sendErrorResponse(w, r, err.Error(), http.StatusNotFound)
		} else {
			sendErrorResponse(w, r, err.Error(), http.StatusBadRequest)
		}
		return
	}

	s.cache.InvalidatePattern("tasks:")
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(task)
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		sendErrorResponse(w, r, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	stats := s.dataStore.GetStats()

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(stats)
}

func (s *Server) handleCacheStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		sendErrorResponse(w, r, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	stats := s.cache.GetStats()

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(stats)
}

func (s *Server) Start(port string) {
	s.setupRoutes()

	if port == "" {
		port = defaultPort
	}

	log.Printf("Go backend server starting on http://localhost:%s", port)
	log.Printf("Serving data directly from Go backend")

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
