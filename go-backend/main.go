package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const (
	defaultPort = "8080"
	version     = "1.0.0"
)

var startTime time.Time

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

type Task struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"` // One of: pending, in-progress, completed
	UserID int    `json:"userId"`
}

type UsersResponse struct {
	Users []User `json:"users"`
	Count int    `json:"count"`
}

type TasksResponse struct {
	Tasks []Task `json:"tasks"`
	Count int    `json:"count"`
}

type StatsResponse struct {
	Users struct {
		Total int `json:"total"`
	} `json:"users"`
	Tasks struct {
		Total      int `json:"total"`
		Pending    int `json:"pending"`
		InProgress int `json:"inProgress"`
		Completed  int `json:"completed"`
	} `json:"tasks"`
}

type HealthResponse struct {
	Status  string       `json:"status"`
	Version string       `json:"version"`
	Uptime  string       `json:"uptime"`
	Checks  HealthChecks `json:"checks"`
}

type HealthChecks struct {
	DataStore  ComponentHealth `json:"dataStore"`
	FileSystem ComponentHealth `json:"fileSystem"`
	Cache      ComponentHealth `json:"cache"`
}

type ComponentHealth struct {
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}

type CreateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

type CreateTaskRequest struct {
	Title  string `json:"title"`
	Status string `json:"status"`
	UserID int    `json:"userId"`
}

type UpdateTaskRequest struct {
	Title  *string `json:"title,omitempty"`
	Status *string `json:"status,omitempty"`
	UserID *int    `json:"userId,omitempty"`
}

func main() {
	startTime = time.Now()
	log.Printf("[INFO] Starting server version %s", version)

	dataFilePath := getEnvOrDefault("DATA_FILE_PATH", dataFilePath)
	log.Printf("[INFO] Initializing data store with file: %s", dataFilePath)
	store = NewDataStore(dataFilePath)

	if err := store.LoadFromFile(); err != nil {
		log.Printf("[WARN] Error loading data: %v", err)
		log.Printf("[INFO] Continuing with default/fallback data")
	}

	port := getEnvOrDefault("PORT", defaultPort)
	log.Printf("[INFO] Server will listen on port %s", port)

	srv := NewServer(store)
	log.Printf("[INFO] All components initialized successfully")

	httpServer := &http.Server{
		Addr:    ":" + port,
		Handler: srv.setupRoutes(),
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Printf("[INFO] Go backend server starting on http://localhost:%s", port)
		log.Printf("[INFO] Serving data directly from Go backend")
		log.Printf("[INFO] Available endpoints:")
		log.Printf("[INFO]   - GET  /health (health check)")
		log.Printf("[INFO]   - GET  /api/users (list users)")
		log.Printf("[INFO]   - POST /api/users (create user)")
		log.Printf("[INFO]   - GET  /api/users/:id (get user)")
		log.Printf("[INFO]   - GET  /api/tasks (list tasks)")
		log.Printf("[INFO]   - POST /api/tasks (create task)")
		log.Printf("[INFO]   - PUT  /api/tasks/:id (update task)")
		log.Printf("[INFO]   - GET  /api/stats (get statistics)")
		log.Printf("[INFO]   - GET  /api/cache/stats (get cache statistics)")

		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("[FATAL] Server failed to start: %v", err)
		}
	}()

	<-sigChan
	log.Printf("[INFO] Shutdown signal received, initiating graceful shutdown...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		log.Printf("[ERROR] HTTP server shutdown error: %v", err)
	}

	if err := store.Close(); err != nil {
		log.Printf("[ERROR] DataStore shutdown error: %v", err)
	}

	log.Printf("[INFO] Server shutdown complete")
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
