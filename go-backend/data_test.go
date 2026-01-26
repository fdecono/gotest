package main

import (
	"os"
	"sync"
	"testing"
)

// setupDataStore creates a DataStore for testing with proper cleanup
func setupDataStore(t *testing.T) *DataStore {
	tmpFile, err := os.CreateTemp("", "test_data_*.json")
	if err != nil {
		t.Fatal(err)
	}
	tmpFile.Close()

	ds := NewDataStore(tmpFile.Name())

	t.Cleanup(func() {
		ds.Close()
		os.Remove(tmpFile.Name())
	})

	return ds
}

func TestGetUsers(t *testing.T) {
	ds := &DataStore{
		users: []User{
			{ID: 1, Name: "John Doe", Email: "john@example.com", Role: "developer"},
			{ID: 2, Name: "Jane Smith", Email: "jane@example.com", Role: "designer"},
		},
	}

	users := ds.GetUsers()

	if len(users) != 2 {
		t.Errorf("Expected 2 users, got %d", len(users))
	}

	if users[0].Name != "John Doe" {
		t.Errorf("Expected first user to be John Doe, got %s", users[0].Name)
	}
}

func TestGetUserByID(t *testing.T) {
	ds := &DataStore{
		users: []User{
			{ID: 1, Name: "John Doe", Email: "john@example.com", Role: "developer"},
			{ID: 2, Name: "Jane Smith", Email: "jane@example.com", Role: "designer"},
		},
	}

	user := ds.GetUserByID(1)

	if user == nil {
		t.Fatal("Expected user, got nil")
	}

	if user.Name != "John Doe" {
		t.Errorf("Expected John Doe, got %s", user.Name)
	}
}

func TestGetUserByIDNotFound(t *testing.T) {
	ds := &DataStore{
		users: []User{
			{ID: 1, Name: "John Doe", Email: "john@example.com", Role: "developer"},
		},
	}

	user := ds.GetUserByID(999)

	if user != nil {
		t.Errorf("Expected nil for non-existent user, got %v", user)
	}
}

func TestGetTasks(t *testing.T) {
	ds := &DataStore{
		tasks: []Task{
			{ID: 1, Title: "Task 1", Status: "pending", UserID: 1},
			{ID: 2, Title: "Task 2", Status: "in-progress", UserID: 2},
			{ID: 3, Title: "Task 3", Status: "completed", UserID: 1},
		},
	}

	tasks := ds.GetTasks("", "")

	if len(tasks) != 3 {
		t.Errorf("Expected 3 tasks, got %d", len(tasks))
	}
}

func TestGetTasksFilterByStatus(t *testing.T) {
	ds := &DataStore{
		tasks: []Task{
			{ID: 1, Title: "Task 1", Status: "pending", UserID: 1},
			{ID: 2, Title: "Task 2", Status: "in-progress", UserID: 2},
			{ID: 3, Title: "Task 3", Status: "completed", UserID: 1},
		},
	}

	tasks := ds.GetTasks("pending", "")

	if len(tasks) != 1 {
		t.Errorf("Expected 1 pending task, got %d", len(tasks))
	}

	if tasks[0].Status != "pending" {
		t.Errorf("Expected pending status, got %s", tasks[0].Status)
	}
}

func TestGetTasksFilterByUserID(t *testing.T) {
	ds := &DataStore{
		tasks: []Task{
			{ID: 1, Title: "Task 1", Status: "pending", UserID: 1},
			{ID: 2, Title: "Task 2", Status: "in-progress", UserID: 2},
			{ID: 3, Title: "Task 3", Status: "completed", UserID: 1},
		},
	}

	tasks := ds.GetTasks("", "1")

	if len(tasks) != 2 {
		t.Errorf("Expected 2 tasks for user 1, got %d", len(tasks))
	}

	for _, task := range tasks {
		if task.UserID != 1 {
			t.Errorf("Expected userID 1, got %d", task.UserID)
		}
	}
}

func TestGetStats(t *testing.T) {
	ds := &DataStore{
		users: []User{
			{ID: 1, Name: "John Doe", Email: "john@example.com", Role: "developer"},
			{ID: 2, Name: "Jane Smith", Email: "jane@example.com", Role: "designer"},
		},
		tasks: []Task{
			{ID: 1, Title: "Task 1", Status: "pending", UserID: 1},
			{ID: 2, Title: "Task 2", Status: "in-progress", UserID: 2},
			{ID: 3, Title: "Task 3", Status: "completed", UserID: 1},
			{ID: 4, Title: "Task 4", Status: "pending", UserID: 2},
		},
	}

	stats := ds.GetStats()

	if stats.Users.Total != 2 {
		t.Errorf("Expected 2 total users, got %d", stats.Users.Total)
	}

	if stats.Tasks.Total != 4 {
		t.Errorf("Expected 4 total tasks, got %d", stats.Tasks.Total)
	}

	if stats.Tasks.Pending != 2 {
		t.Errorf("Expected 2 pending tasks, got %d", stats.Tasks.Pending)
	}

	if stats.Tasks.InProgress != 1 {
		t.Errorf("Expected 1 in-progress task, got %d", stats.Tasks.InProgress)
	}

	if stats.Tasks.Completed != 1 {
		t.Errorf("Expected 1 completed task, got %d", stats.Tasks.Completed)
	}
}

func TestCreateUser(t *testing.T) {
	ds := setupDataStore(t)
	ds.users = []User{
		{ID: 1, Name: "Existing User", Email: "existing@example.com", Role: "developer"},
	}

	user, err := ds.CreateUser("Alice", "alice@example.com", "developer")
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if user == nil {
		t.Fatal("Expected user, got nil")
	}

	if user.ID != 2 {
		t.Errorf("Expected ID 2, got %d", user.ID)
	}

	if user.Name != "Alice" {
		t.Errorf("Expected name Alice, got %s", user.Name)
	}
}

func TestCreateUserValidation(t *testing.T) {
	ds := setupDataStore(t)
	ds.users = []User{}

	tests := []struct {
		name        string
		userName    string
		email       string
		role        string
		expectError bool
	}{
		{"empty name", "", "test@example.com", "developer", true},
		{"empty email", "Test", "", "developer", true},
		{"invalid email", "Test", "invalid", "developer", true},
		{"empty role", "Test", "test@example.com", "", true},
		{"valid user", "Test", "test@example.com", "developer", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ds.CreateUser(tt.userName, tt.email, tt.role)
			if tt.expectError && err == nil {
				t.Error("Expected error, got nil")
			}
			if !tt.expectError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
		})
	}
}

func TestCreateTask(t *testing.T) {
	ds := setupDataStore(t)
	ds.users = []User{
		{ID: 1, Name: "Test User", Email: "test@example.com", Role: "developer"},
	}
	ds.tasks = []Task{
		{ID: 1, Title: "Existing Task", Status: "pending", UserID: 1},
	}

	task, err := ds.CreateTask("New Task", "pending", 1)
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if task == nil {
		t.Fatal("Expected task, got nil")
	}

	if task.ID != 2 {
		t.Errorf("Expected ID 2, got %d", task.ID)
	}

	if task.Title != "New Task" {
		t.Errorf("Expected title 'New Task', got %s", task.Title)
	}
}

func TestCreateTaskValidation(t *testing.T) {
	ds := setupDataStore(t)
	ds.users = []User{{ID: 1, Name: "User 1"}}
	ds.tasks = []Task{}

	tests := []struct {
		name        string
		title       string
		status      string
		userID      int
		expectError bool
	}{
		{"empty title", "", "pending", 1, true},
		{"invalid status", "Task", "invalid", 1, true},
		{"non-existent user", "Task", "pending", 999, true},
		{"valid task", "Task", "pending", 1, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ds.CreateTask(tt.title, tt.status, tt.userID)
			if tt.expectError && err == nil {
				t.Error("Expected error, got nil")
			}
			if !tt.expectError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
		})
	}
}

func TestUpdateTask(t *testing.T) {
	ds := setupDataStore(t)
	ds.users = []User{
		{ID: 1, Name: "User 1"},
		{ID: 2, Name: "User 2"},
	}
	ds.tasks = []Task{
		{ID: 1, Title: "Original Task", Status: "pending", UserID: 1},
	}

	newTitle := "Updated Title"
	task, err := ds.UpdateTask(1, &newTitle, nil, nil)

	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if task.Title != "Updated Title" {
		t.Errorf("Expected title 'Updated Title', got %s", task.Title)
	}
}

func TestUpdateTaskNotFound(t *testing.T) {
	ds := setupDataStore(t)
	ds.users = []User{{ID: 1, Name: "User 1"}}
	ds.tasks = []Task{}

	newTitle := "Test"
	_, err := ds.UpdateTask(999, &newTitle, nil, nil)

	if err == nil {
		t.Error("Expected error for non-existent task")
	}
}

func TestDataStoreConcurrency(t *testing.T) {
	ds := &DataStore{
		users: []User{
			{ID: 1, Name: "John Doe", Email: "john@example.com", Role: "developer"},
		},
		tasks: []Task{
			{ID: 1, Title: "Task 1", Status: "pending", UserID: 1},
		},
	}

	var wg sync.WaitGroup
	iterations := 100

	for i := 0; i < iterations; i++ {
		wg.Add(4)

		go func() {
			defer wg.Done()
			ds.GetUsers()
		}()

		go func() {
			defer wg.Done()
			ds.GetUserByID(1)
		}()

		go func() {
			defer wg.Done()
			ds.GetTasks("", "")
		}()

		go func() {
			defer wg.Done()
			ds.GetStats()
		}()
	}

	wg.Wait()
}

func TestConcurrentWrites(t *testing.T) {
	ds := setupDataStore(t)
	ds.users = []User{
		{ID: 1, Name: "User 1", Email: "user1@example.com", Role: "developer"},
	}
	ds.tasks = []Task{}

	var wg sync.WaitGroup
	numGoroutines := 50

	// Test concurrent task creation
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			title := "Concurrent Task"
			_, err := ds.CreateTask(title, "pending", 1)
			if err != nil {
				t.Errorf("unexpected error creating task: %v", err)
			}
		}(i)
	}

	wg.Wait()

	// Verify all tasks were created
	tasks := ds.GetTasks("", "")
	if len(tasks) != numGoroutines {
		t.Errorf("expected %d tasks, got %d", numGoroutines, len(tasks))
	}

	// Verify unique IDs
	seenIDs := make(map[int]bool)
	for _, task := range tasks {
		if seenIDs[task.ID] {
			t.Errorf("duplicate task ID found: %d", task.ID)
		}
		seenIDs[task.ID] = true
	}
}

func TestConcurrentReadsAndWrites(t *testing.T) {
	ds := setupDataStore(t)
	ds.users = []User{
		{ID: 1, Name: "User 1", Email: "user1@example.com", Role: "developer"},
	}
	ds.tasks = []Task{
		{ID: 1, Title: "Task 1", Status: "pending", UserID: 1},
	}

	var wg sync.WaitGroup
	iterations := 50

	// Concurrent reads
	for i := 0; i < iterations; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ds.GetTasks("", "")
		}()
	}

	// Concurrent writes
	for i := 0; i < iterations; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			newStatus := "completed"
			ds.UpdateTask(1, nil, &newStatus, nil)
		}(i)
	}

	// Concurrent stats reads
	for i := 0; i < iterations; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ds.GetStats()
		}()
	}

	wg.Wait()
}

func TestCreateUserIDGeneration(t *testing.T) {
	ds := setupDataStore(t)
	ds.users = []User{
		{ID: 5, Name: "User 5", Email: "user5@example.com", Role: "developer"},
		{ID: 2, Name: "User 2", Email: "user2@example.com", Role: "developer"},
		{ID: 10, Name: "User 10", Email: "user10@example.com", Role: "developer"},
	}

	user, err := ds.CreateUser("New User", "new@example.com", "developer")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should get max ID + 1 = 11
	if user.ID != 11 {
		t.Errorf("expected ID 11, got %d", user.ID)
	}
}

func TestCreateTaskIDGeneration(t *testing.T) {
	ds := setupDataStore(t)
	ds.users = []User{
		{ID: 1, Name: "User 1", Email: "user1@example.com", Role: "developer"},
	}
	ds.tasks = []Task{
		{ID: 3, Title: "Task 3", Status: "pending", UserID: 1},
		{ID: 7, Title: "Task 7", Status: "pending", UserID: 1},
		{ID: 1, Title: "Task 1", Status: "pending", UserID: 1},
	}

	task, err := ds.CreateTask("New Task", "pending", 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should get max ID + 1 = 8
	if task.ID != 8 {
		t.Errorf("expected ID 8, got %d", task.ID)
	}
}

func TestUpdateTaskMultipleFields(t *testing.T) {
	ds := setupDataStore(t)
	ds.users = []User{
		{ID: 1, Name: "User 1"},
		{ID: 2, Name: "User 2"},
	}
	ds.tasks = []Task{
		{ID: 1, Title: "Original", Status: "pending", UserID: 1},
	}

	newTitle := "New Title"
	newStatus := "in-progress"
	newUserID := 2

	task, err := ds.UpdateTask(1, &newTitle, &newStatus, &newUserID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if task.Title != newTitle || task.Status != newStatus || task.UserID != newUserID {
		t.Errorf("expected all fields updated, got title=%q status=%q userID=%d",
			task.Title, task.Status, task.UserID)
	}
}

func TestGetTasksWithMultipleStatuses(t *testing.T) {
	ds := &DataStore{
		tasks: []Task{
			{ID: 1, Title: "Task 1", Status: "pending", UserID: 1},
			{ID: 2, Title: "Task 2", Status: "pending", UserID: 1},
			{ID: 3, Title: "Task 3", Status: "in-progress", UserID: 1},
			{ID: 4, Title: "Task 4", Status: "completed", UserID: 1},
			{ID: 5, Title: "Task 5", Status: "completed", UserID: 1},
			{ID: 6, Title: "Task 6", Status: "completed", UserID: 1},
		},
	}

	tests := []struct {
		status        string
		expectedCount int
	}{
		{"pending", 2},
		{"in-progress", 1},
		{"completed", 3},
	}

	for _, tt := range tests {
		tasks := ds.GetTasks(tt.status, "")
		if len(tasks) != tt.expectedCount {
			t.Errorf("status %q: expected %d tasks, got %d", tt.status, tt.expectedCount, len(tasks))
		}
	}
}

func TestValidateTaskStatusEdgeCases(t *testing.T) {
	tests := []struct {
		status      string
		expectError bool
	}{
		{"pending", false},
		{"in-progress", false},
		{"completed", false},
		{"PENDING", true},     // case sensitive
		{"Pending", true},     // case sensitive
		{" pending", true},    // no whitespace allowed
		{"pending ", true},    // no whitespace allowed
		{"", true},            // empty not allowed
		{"todo", true},        // invalid status
		{"done", true},        // invalid status
		{"in progress", true}, // space instead of hyphen
	}

	for _, tt := range tests {
		err := validateTaskStatus(tt.status)
		if tt.expectError && err == nil {
			t.Errorf("status %q: expected error, got nil", tt.status)
		}
		if !tt.expectError && err != nil {
			t.Errorf("status %q: expected no error, got %v", tt.status, err)
		}
	}
}
