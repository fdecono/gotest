package main

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

// DataStore holds all application data
type DataStore struct {
	mu    sync.RWMutex
	users []User
	tasks []Task
}

var store = &DataStore{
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

func (ds *DataStore) GetUsers() []User {
	ds.mu.RLock()
	defer ds.mu.RUnlock()
	return ds.users
}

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

func (ds *DataStore) AddUser(user User) User {
	ds.mu.Lock()
	defer ds.mu.Unlock()
	ds.users = append(ds.users, user)
	return user
}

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

func (ds *DataStore) GetStats() StatsResponse {
	ds.mu.RLock()
	defer ds.mu.RUnlock()

	var stats StatsResponse
	stats.Users.Total = len(ds.users)
	stats.Tasks.Total = len(ds.tasks)

	for _, task := range ds.tasks {
		switch task.Status {
		case "pending":
			stats.Tasks.Pending++
		case "in-progress":
			stats.Tasks.InProgress++
		case "completed":
			stats.Tasks.Completed++
		}
	}

	return stats
}

func (ds *DataStore) CreateUser(name, email, role string) (*User, error) {
	if strings.TrimSpace(name) == "" {
		return nil, errors.New("name is required")
	}
	if strings.TrimSpace(email) == "" {
		return nil, errors.New("email is required")
	}
	if strings.TrimSpace(role) == "" {
		return nil, errors.New("role is required")
	}

	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(email) {
		return nil, errors.New("invalid email format")
	}

	ds.mu.Lock()
	defer ds.mu.Unlock()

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

	return newUser, nil
}

// validateTaskStatus validates that the status is one of the allowed values
func validateTaskStatus(status string) error {
	validStatuses := []string{"pending", "in-progress", "completed"}
	for _, validStatus := range validStatuses {
		if status == validStatus {
			return nil
		}
	}
	return errors.New("status must be one of: pending, in-progress, completed")
}

func (ds *DataStore) CreateTask(title, status string, userID int) (*Task, error) {
	if strings.TrimSpace(title) == "" {
		return nil, errors.New("title is required")
	}

	if err := validateTaskStatus(status); err != nil {
		return nil, err
	}

	if ds.GetUserByID(userID) == nil {
		return nil, errors.New("userId does not exist")
	}

	ds.mu.Lock()
	defer ds.mu.Unlock()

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

	return newTask, nil
}

func (ds *DataStore) UpdateTask(id int, title *string, status *string, userID *int) (*Task, error) {
	// Make these validations before acquiring the lock.
	if status != nil {
		if err := validateTaskStatus(*status); err != nil {
			return nil, err
		}
	}

	if userID != nil {
		if ds.GetUserByID(*userID) == nil {
			return nil, errors.New("userId does not exist")
		}
	}

	ds.mu.Lock()
	defer ds.mu.Unlock()

	var taskIndex = -1
	for i, task := range ds.tasks {
		if task.ID == id {
			taskIndex = i
			break
		}
	}

	if taskIndex == -1 {
		return nil, errors.New("task not found")
	}

	task := &ds.tasks[taskIndex]

	if status != nil {
		task.Status = *status
	}

	if userID != nil {
		task.UserID = *userID
	}

	if title != nil {
		task.Title = strings.TrimSpace(*title)
	}

	return task, nil
}
