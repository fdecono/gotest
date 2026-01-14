package main

import (
	"sync"
	"testing"
)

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
	ds := &DataStore{
		users: []User{
			{ID: 1, Name: "Existing User", Email: "existing@example.com", Role: "developer"},
		},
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
	ds := &DataStore{users: []User{}}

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
	ds := &DataStore{
		users: []User{
			{ID: 1, Name: "Test User", Email: "test@example.com", Role: "developer"},
		},
		tasks: []Task{
			{ID: 1, Title: "Existing Task", Status: "pending", UserID: 1},
		},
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
	ds := &DataStore{
		users: []User{{ID: 1, Name: "User 1"}},
		tasks: []Task{},
	}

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
	ds := &DataStore{
		users: []User{
			{ID: 1, Name: "User 1"},
			{ID: 2, Name: "User 2"},
		},
		tasks: []Task{
			{ID: 1, Title: "Original Task", Status: "pending", UserID: 1},
		},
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
	ds := &DataStore{
		users: []User{{ID: 1, Name: "User 1"}},
		tasks: []Task{},
	}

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
