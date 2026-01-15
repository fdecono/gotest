package main

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
)

const dataFilePath = "data.json"

type DataStore struct {
	mu       sync.RWMutex
	users    []User
	tasks    []Task
	filePath string
}

type persistentData struct {
	Users []User `json:"users"`
	Tasks []Task `json:"tasks"`
}

func NewDataStore(filePath string) *DataStore {
	ds := &DataStore{
		users:    []User{},
		tasks:    []Task{},
		filePath: filePath,
	}
	return ds
}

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

func (ds *DataStore) LoadFromFile() error {
	ds.mu.Lock()
	defer ds.mu.Unlock()

	if _, err := os.Stat(ds.filePath); os.IsNotExist(err) {
		log.Printf("Data file not found, using default data")
		defaultData := getDefaultData()
		ds.users = defaultData.Users
		ds.tasks = defaultData.Tasks
		return nil
	}

	data, err := os.ReadFile(ds.filePath)
	if err != nil {
		log.Printf("Error reading data file: %v, using default data", err)
		defaultData := getDefaultData()
		ds.users = defaultData.Users
		ds.tasks = defaultData.Tasks
		return nil
	}

	var persistData persistentData
	if err := json.Unmarshal(data, &persistData); err != nil {
		log.Printf("Error parsing data file: %v, using default data", err)
		defaultData := getDefaultData()
		ds.users = defaultData.Users
		ds.tasks = defaultData.Tasks
		return nil
	}

	ds.users = persistData.Users
	ds.tasks = persistData.Tasks
	log.Printf("Loaded %d users and %d tasks from file", len(ds.users), len(ds.tasks))
	return nil
}

func (ds *DataStore) saveToFile() error {
	ds.mu.RLock()
	data := persistentData{
		Users: ds.users,
		Tasks: ds.tasks,
	}
	ds.mu.RUnlock()

	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		log.Printf("Error marshaling data: %v", err)
		return err
	}

	if err := os.WriteFile(ds.filePath, jsonData, 0644); err != nil {
		log.Printf("Error writing data file: %v", err)
		return err
	}

	return nil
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

	if err := ds.saveToFile(); err != nil {
		log.Printf("Warning: Failed to save data to file: %v", err)
	}

	return newUser, nil
}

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

	if err := ds.saveToFile(); err != nil {
		log.Printf("Warning: Failed to save data to file: %v", err)
	}

	return newTask, nil
}

func (ds *DataStore) UpdateTask(id int, title *string, status *string, userID *int) (*Task, error) {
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
	var taskIndex = -1
	for i, task := range ds.tasks {
		if task.ID == id {
			taskIndex = i
			break
		}
	}

	if taskIndex == -1 {
		ds.mu.Unlock()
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

	ds.mu.Unlock()

	if err := ds.saveToFile(); err != nil {
		log.Printf("Warning: Failed to save data to file: %v", err)
	}

	return task, nil
}
