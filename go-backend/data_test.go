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

func TestGetUsersEmpty(t *testing.T) {
	ds := &DataStore{
		users: []User{},
	}

	users := ds.GetUsers()

	if len(users) != 0 {
		t.Errorf("Expected 0 users, got %d", len(users))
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
	if user.Email != "john@example.com" {
		t.Errorf("Expected john@example.com, got %s", user.Email)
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

func TestGetUserByIDEmptyStore(t *testing.T) {
	ds := &DataStore{
		users: []User{},
	}

	user := ds.GetUserByID(1)

	if user != nil {
		t.Errorf("Expected nil for empty store, got %v", user)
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

func TestGetTasksFilterByBoth(t *testing.T) {
	ds := &DataStore{
		tasks: []Task{
			{ID: 1, Title: "Task 1", Status: "pending", UserID: 1},
			{ID: 2, Title: "Task 2", Status: "pending", UserID: 2},
			{ID: 3, Title: "Task 3", Status: "completed", UserID: 1},
		},
	}

	tasks := ds.GetTasks("pending", "1")

	if len(tasks) != 1 {
		t.Errorf("Expected 1 task, got %d", len(tasks))
	}

	if tasks[0].Status != "pending" || tasks[0].UserID != 1 {
		t.Errorf("Expected pending task for user 1, got status=%s userID=%d", tasks[0].Status, tasks[0].UserID)
	}
}

func TestGetTasksInvalidUserID(t *testing.T) {
	ds := &DataStore{
		tasks: []Task{
			{ID: 1, Title: "Task 1", Status: "pending", UserID: 1},
		},
	}

	tasks := ds.GetTasks("", "invalid")

	if len(tasks) != 0 {
		t.Errorf("Expected 0 tasks for invalid userID, got %d", len(tasks))
	}
}

func TestGetTasksNoMatch(t *testing.T) {
	ds := &DataStore{
		tasks: []Task{
			{ID: 1, Title: "Task 1", Status: "pending", UserID: 1},
		},
	}

	tasks := ds.GetTasks("completed", "")

	if len(tasks) != 0 {
		t.Errorf("Expected 0 tasks, got %d", len(tasks))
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

func TestGetStatsEmpty(t *testing.T) {
	ds := &DataStore{
		users: []User{},
		tasks: []Task{},
	}

	stats := ds.GetStats()

	if stats.Users.Total != 0 {
		t.Errorf("Expected 0 users, got %d", stats.Users.Total)
	}

	if stats.Tasks.Total != 0 {
		t.Errorf("Expected 0 tasks, got %d", stats.Tasks.Total)
	}
}

func TestGetStatsUnknownStatus(t *testing.T) {
	ds := &DataStore{
		tasks: []Task{
			{ID: 1, Title: "Task 1", Status: "unknown", UserID: 1},
		},
	}

	stats := ds.GetStats()

	if stats.Tasks.Total != 1 {
		t.Errorf("Expected 1 total task, got %d", stats.Tasks.Total)
	}

	if stats.Tasks.Pending != 0 || stats.Tasks.InProgress != 0 || stats.Tasks.Completed != 0 {
		t.Errorf("Expected all status counts to be 0 for unknown status")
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

	// Test concurrent reads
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
