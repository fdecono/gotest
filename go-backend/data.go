package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

const (
	dataFilePath = "data.json"

	taskStatusPending    = "pending"
	taskStatusInProgress = "in-progress"
	taskStatusCompleted  = "completed"

	emailPattern = `^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`
)

// Custom error types for better error handling and classification
var (
	ErrValidation  = errors.New("validation error")
	ErrNotFound    = errors.New("resource not found")
	ErrInternal    = errors.New("internal server error")
	ErrPersistence = errors.New("data persistence error")
)

// DataStore manages users and tasks with thread-safe operations and file persistence
type DataStore struct {
	mu         sync.RWMutex
	users      []User
	tasks      []Task
	filePath   string
	writeQueue chan writeRequest // Buffered channel for async writes
	stopChan   chan struct{}     // Channel for graceful shutdown
	writerDone chan struct{}     // Signals when writer goroutine has stopped
}

type persistentData struct {
	Users []User `json:"users"`
	Tasks []Task `json:"tasks"`
}

type writeRequest struct {
	data    persistentData
	errChan chan error
}

// NewDataStore creates a new DataStore instance with the specified file path for persistence.
// Starts a background goroutine for asynchronous file writes.
func NewDataStore(filePath string) *DataStore {
	ds := &DataStore{
		users:      []User{},
		tasks:      []Task{},
		filePath:   filePath,
		writeQueue: make(chan writeRequest, 100),
		stopChan:   make(chan struct{}),
		writerDone: make(chan struct{}),
	}

	go ds.startWriter()

	log.Printf("[INFO] DataStore initialized with async persistence (buffer: 100)")
	return ds
}

// getDefaultData returns seed data for initial database setup.
func getDefaultData() persistentData {
	return persistentData{
		Users: []User{
			{ID: 1, Name: "John Doe", Email: "john@example.com", Role: "developer"},
			{ID: 2, Name: "Jane Smith", Email: "jane@example.com", Role: "designer"},
			{ID: 3, Name: "Bob Johnson", Email: "bob@example.com", Role: "manager"},
		},
		Tasks: []Task{
			{ID: 1, Title: "Implement authentication", Status: "pending", UserID: 1},
			{ID: 2, Title: "Design user interface", Status: "in-progress", UserID: 2},
			{ID: 3, Title: "Review code changes", Status: "completed", UserID: 3},
		},
	}
}

var store *DataStore

// GetUsers returns all users in the data store.
func (ds *DataStore) GetUsers() []User {
	ds.mu.RLock()
	defer ds.mu.RUnlock()
	return ds.users
}

// GetUserByID retrieves a user by their ID, returns nil if not found
func (ds *DataStore) GetUserByID(id int) *User {
	ds.mu.RLock()
	defer ds.mu.RUnlock()
	for i := range ds.users {
		if ds.users[i].ID == id {
			return &ds.users[i]
		}
	}
	return nil
}

// LoadFromFile loads users and tasks from the persistent file
// Falls back to default data if file doesn't exist or is corrupted
func (ds *DataStore) LoadFromFile() error {
	ds.mu.Lock()
	defer ds.mu.Unlock()

	if _, err := os.Stat(ds.filePath); os.IsNotExist(err) {
		log.Printf("[INFO] Data file not found at %s, using default seed data", ds.filePath)
		defaultData := getDefaultData()
		ds.users = defaultData.Users
		ds.tasks = defaultData.Tasks
		return nil
	}

	data, err := os.ReadFile(ds.filePath)
	if err != nil {
		log.Printf("[WARN] Failed to read data file %s: %v, using default data", ds.filePath, err)
		defaultData := getDefaultData()
		ds.users = defaultData.Users
		ds.tasks = defaultData.Tasks
		return fmt.Errorf("%w: failed to read file: %v", ErrPersistence, err)
	}

	var persistData persistentData
	if err := json.Unmarshal(data, &persistData); err != nil {
		log.Printf("[WARN] Failed to parse data file %s: %v, using default data", ds.filePath, err)
		defaultData := getDefaultData()
		ds.users = defaultData.Users
		ds.tasks = defaultData.Tasks
		return fmt.Errorf("%w: invalid JSON format: %v", ErrPersistence, err)
	}

	ds.users = persistData.Users
	ds.tasks = persistData.Tasks
	log.Printf("[INFO] Successfully loaded %d users and %d tasks from %s", len(ds.users), len(ds.tasks), ds.filePath)
	return nil
}

// startWriter runs in a background goroutine and processes write requests asynchronously
func (ds *DataStore) startWriter() {
	defer close(ds.writerDone)

	for {
		select {
		case req := <-ds.writeQueue:
			err := ds.writeToFile(req.data)
			if req.errChan != nil {
				req.errChan <- err
				close(req.errChan)
			}
		case <-ds.stopChan:
			// Drain remaining writes before shutting down
			for {
				select {
				case req := <-ds.writeQueue:
					err := ds.writeToFile(req.data)
					if req.errChan != nil {
						req.errChan <- err
						close(req.errChan)
					}
				default:
					log.Printf("[INFO] Writer goroutine shutting down")
					return
				}
			}
		}
	}
}

// writeToFile performs the actual synchronous file write
// This is called by the background writer goroutine
func (ds *DataStore) writeToFile(data persistentData) error {
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		log.Printf("[ERROR] Failed to marshal data for file %s: %v", ds.filePath, err)
		return fmt.Errorf("%w: failed to serialize data: %v", ErrPersistence, err)
	}

	if err := os.WriteFile(ds.filePath, jsonData, 0644); err != nil {
		log.Printf("[ERROR] Failed to write data to file %s: %v", ds.filePath, err)
		return fmt.Errorf("%w: failed to write file: %v", ErrPersistence, err)
	}

	return nil
}

// saveToFile queues an asynchronous write operation
// Returns immediately without waiting for the write to complete
func (ds *DataStore) saveToFile() {
	ds.mu.RLock()
	data := persistentData{
		Users: ds.users,
		Tasks: ds.tasks,
	}
	ds.mu.RUnlock()

	// Non-blocking send to write queue
	select {
	case ds.writeQueue <- writeRequest{data: data, errChan: nil}:
	default:
		// Queue is full, log warning and fall back to blocking send
		log.Printf("[WARN] Write queue full, write may be delayed")
		ds.writeQueue <- writeRequest{data: data, errChan: nil}
	}
}

// Close gracefully shuts down the DataStore, flushing pending writes.
func (ds *DataStore) Close() error {
	log.Printf("[INFO] Shutting down DataStore, flushing pending writes...")
	close(ds.stopChan)
	<-ds.writerDone
	log.Printf("[INFO] DataStore shutdown complete")
	return nil
}

// testFileSystemWrite performs a synchronous write test for health checks
// This is used only by health check endpoints to verify file system writability
func (ds *DataStore) testFileSystemWrite() error {
	ds.mu.RLock()
	data := persistentData{
		Users: ds.users,
		Tasks: ds.tasks,
	}
	ds.mu.RUnlock()

	return ds.writeToFile(data)
}

// GetTasks retrieves tasks optionally filtered by status and/or userID
// Pass empty string to skip filtering on that parameter
func (ds *DataStore) GetTasks(status, userID string) []Task {
	ds.mu.RLock()
	defer ds.mu.RUnlock()

	var filtered []Task
	for _, task := range ds.tasks {
		matchStatus := status == "" || task.Status == status

		matchUserID := true
		if userID != "" {
			if id, err := strconv.Atoi(userID); err == nil {
				matchUserID = task.UserID == id
			} else {
				matchUserID = false
			}
		}

		if matchStatus && matchUserID {
			filtered = append(filtered, task)
		}
	}
	return filtered
}

// GetStats calculates and returns aggregate statistics about users and tasks.
func (ds *DataStore) GetStats() StatsResponse {
	ds.mu.RLock()
	defer ds.mu.RUnlock()

	var stats StatsResponse
	stats.Users.Total = len(ds.users)
	stats.Tasks.Total = len(ds.tasks)

	for _, task := range ds.tasks {
		switch task.Status {
		case taskStatusPending:
			stats.Tasks.Pending++
		case taskStatusInProgress:
			stats.Tasks.InProgress++
		case taskStatusCompleted:
			stats.Tasks.Completed++
		}
	}

	return stats
}

// CreateUser validates input and creates a new user with a unique ID.
func (ds *DataStore) CreateUser(name, email, role string) (*User, error) {
	if strings.TrimSpace(name) == "" {
		return nil, fmt.Errorf("%w: name is required", ErrValidation)
	}
	if strings.TrimSpace(email) == "" {
		return nil, fmt.Errorf("%w: email is required", ErrValidation)
	}
	if strings.TrimSpace(role) == "" {
		return nil, fmt.Errorf("%w: role is required", ErrValidation)
	}

	emailRegex := regexp.MustCompile(emailPattern)
	if !emailRegex.MatchString(email) {
		log.Printf("[WARN] Invalid email format attempted: %s", email)
		return nil, fmt.Errorf("%w: invalid email format", ErrValidation)
	}

	ds.mu.Lock()
	maxID := 0
	for _, user := range ds.users {
		if user.ID > maxID {
			maxID = user.ID
		}
	}

	newUser := &User{
		ID:    maxID + 1,
		Name:  strings.TrimSpace(name),
		Email: strings.TrimSpace(email),
		Role:  strings.TrimSpace(role),
	}

	ds.users = append(ds.users, *newUser)
	ds.mu.Unlock()

	ds.saveToFile()

	log.Printf("[INFO] Created new user: ID=%d, Name=%s, Email=%s", newUser.ID, newUser.Name, newUser.Email)
	return newUser, nil
}

// validateTaskStatus checks if the given status is one of the allowed values.
func validateTaskStatus(status string) error {
	validStatuses := []string{taskStatusPending, taskStatusInProgress, taskStatusCompleted}
	for _, validStatus := range validStatuses {
		if status == validStatus {
			return nil
		}
	}
	return fmt.Errorf("status must be one of: %s, %s, %s", taskStatusPending, taskStatusInProgress, taskStatusCompleted)
}

// CreateTask validates input and creates a new task with a unique ID.
// Verifies that the userID exists before creating the task.
func (ds *DataStore) CreateTask(title, status string, userID int) (*Task, error) {
	if strings.TrimSpace(title) == "" {
		return nil, fmt.Errorf("%w: title is required", ErrValidation)
	}

	// Validate status before acquiring lock
	if err := validateTaskStatus(status); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrValidation, err)
	}

	// Validate userId exists before acquiring lock
	if ds.GetUserByID(userID) == nil {
		log.Printf("[WARN] Attempted to create task with non-existent userID: %d", userID)
		return nil, fmt.Errorf("%w: userId %d does not exist", ErrValidation, userID)
	}

	ds.mu.Lock()
	maxID := 0
	for _, task := range ds.tasks {
		if task.ID > maxID {
			maxID = task.ID
		}
	}

	newTask := &Task{
		ID:     maxID + 1,
		Title:  strings.TrimSpace(title),
		Status: status,
		UserID: userID,
	}

	ds.tasks = append(ds.tasks, *newTask)
	ds.mu.Unlock()

	ds.saveToFile()

	log.Printf("[INFO] Created new task: ID=%d, Title=%s, UserID=%d, Status=%s", newTask.ID, newTask.Title, newTask.UserID, newTask.Status)
	return newTask, nil
}

// UpdateTask performs partial updates on a task identified by id
// Only non-nil pointer fields will be updated, allowing partial updates
// Validates status and userID before acquiring the write lock to prevent deadlocks
func (ds *DataStore) UpdateTask(id int, title *string, status *string, userID *int) (*Task, error) {
	// Validate status before acquiring lock
	if status != nil {
		if err := validateTaskStatus(*status); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrValidation, err)
		}
	}

	// Validate userId exists before acquiring lock
	if userID != nil {
		if ds.GetUserByID(*userID) == nil {
			log.Printf("[WARN] Attempted to update task %d with non-existent userID: %d", id, *userID)
			return nil, fmt.Errorf("%w: userId %d does not exist", ErrValidation, *userID)
		}
	}

	ds.mu.Lock()
	var taskIndex = -1
	for i, task := range ds.tasks {
		if task.ID == id {
			taskIndex = i
			break
		}
	}

	if taskIndex == -1 {
		ds.mu.Unlock()
		log.Printf("[WARN] Attempted to update non-existent task: %d", id)
		return nil, fmt.Errorf("%w: task with id %d not found", ErrNotFound, id)
	}

	task := &ds.tasks[taskIndex]

	// Track what changed for logging
	var changes []string
	if status != nil && task.Status != *status {
		changes = append(changes, fmt.Sprintf("status: %s -> %s", task.Status, *status))
		task.Status = *status
	}

	if userID != nil && task.UserID != *userID {
		changes = append(changes, fmt.Sprintf("userID: %d -> %d", task.UserID, *userID))
		task.UserID = *userID
	}

	if title != nil && task.Title != strings.TrimSpace(*title) {
		changes = append(changes, fmt.Sprintf("title: %s -> %s", task.Title, strings.TrimSpace(*title)))
		task.Title = strings.TrimSpace(*title)
	}

	ds.mu.Unlock()

	ds.saveToFile()

	if len(changes) > 0 {
		log.Printf("[INFO] Updated task %d: %v", id, strings.Join(changes, ", "))
	}

	return task, nil
}
