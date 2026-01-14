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
}

func NewServer(dataStore *DataStore) *Server {
	return &Server{
		dataStore: dataStore,
	}
}

// responseWriter wraps http.ResponseWriter to capture the status code and error message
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

func logAndSendError(w http.ResponseWriter, r *http.Request, message string, statusCode int) {
	if rw, ok := w.(*responseWriter); ok {
		rw.setErrorMessage(message)
	}
	http.Error(w, message, statusCode)
}

func (s *Server) setupRoutes() {
	http.HandleFunc("/health", loggingMiddleware(s.handleHealth))
	http.HandleFunc("/api/users", loggingMiddleware(s.handleUsers))
	http.HandleFunc("/api/users/", loggingMiddleware(s.handleUserByID))
	http.HandleFunc("/api/tasks", loggingMiddleware(s.handleTasks))
	http.HandleFunc("/api/tasks/", loggingMiddleware(s.handleTaskByID))
	http.HandleFunc("/api/stats", loggingMiddleware(s.handleStats))
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		logAndSendError(w, r, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	response := HealthResponse{
		Status:  "ok",
		Message: "Go backend is running",
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(response)
}

func (s *Server) handleUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	switch r.Method {
	case http.MethodGet:
		users := s.dataStore.GetUsers()
		response := UsersResponse{
			Users: users,
			Count: len(users),
		}
		json.NewEncoder(w).Encode(response)
	case http.MethodPost:
		var req CreateUserRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			logAndSendError(w, r, "Invalid JSON", http.StatusBadRequest)
			return
		}

		user, err := s.dataStore.CreateUser(req.Name, req.Email, req.Role)
		if err != nil {
			logAndSendError(w, r, err.Error(), http.StatusBadRequest)
			return
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(user)
	default:
		logAndSendError(w, r, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleUserByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		logAndSendError(w, r, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/users/")
	id, err := strconv.Atoi(path)
	if err != nil {
		logAndSendError(w, r, "Invalid user ID", http.StatusBadRequest)
		return
	}

	user := s.dataStore.GetUserByID(id)
	if user == nil {
		logAndSendError(w, r, "User not found", http.StatusNotFound)
		return
	}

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

		tasks := s.dataStore.GetTasks(status, userID)
		response := TasksResponse{
			Tasks: tasks,
			Count: len(tasks),
		}
		json.NewEncoder(w).Encode(response)
	case http.MethodPost:
		var req CreateTaskRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			logAndSendError(w, r, "Invalid JSON", http.StatusBadRequest)
			return
		}

		task, err := s.dataStore.CreateTask(req.Title, req.Status, req.UserID)
		if err != nil {
			logAndSendError(w, r, err.Error(), http.StatusBadRequest)
			return
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(task)
	default:
		logAndSendError(w, r, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleTaskByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		logAndSendError(w, r, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	path := strings.TrimPrefix(r.URL.Path, "/api/tasks/")
	id, err := strconv.Atoi(path)
	if err != nil {
		logAndSendError(w, r, "Invalid task ID", http.StatusBadRequest)
		return
	}

	var req UpdateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logAndSendError(w, r, "Invalid JSON", http.StatusBadRequest)
		return
	}

	task, err := s.dataStore.UpdateTask(id, req.Title, req.Status, req.UserID)
	if err != nil {
		if err.Error() == "task not found" {
			logAndSendError(w, r, err.Error(), http.StatusNotFound)
		} else {
			logAndSendError(w, r, err.Error(), http.StatusBadRequest)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(task)
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		logAndSendError(w, r, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	stats := s.dataStore.GetStats()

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
