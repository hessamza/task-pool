package task

import (
	"testing"
)

func TestStore_Create(t *testing.T) {
	store := NewStore()
	task := store.Create("Test Task", "Test Description")

	if task.ID == "" {
		t.Error("Task ID should not be empty")
	}
	if task.Title != "Test Task" {
		t.Errorf("Expected title 'Test Task', got '%s'", task.Title)
	}
	if task.Description != "Test Description" {
		t.Errorf("Expected description 'Test Description', got '%s'", task.Description)
	}
	if task.Status != PENDING {
		t.Errorf("Expected status PENDING, got %v", task.Status)
	}
	if task.Duration < 1 || task.Duration > 5 {
		t.Errorf("Expected duration between 1-5, got %d", task.Duration)
	}
	if task.CreatedAt.IsZero() {
		t.Error("CreatedAt should be set")
	}
}

func TestStore_Get(t *testing.T) {
	store := NewStore()
	created := store.Create("Test", "Desc")

	retrieved, ok := store.Get(created.ID)
	if !ok {
		t.Fatal("Task should be found")
	}
	if retrieved.ID != created.ID {
		t.Error("Task IDs should match")
	}
	if retrieved.Title != created.Title {
		t.Error("Task titles should match")
	}

	// Test non-existent task
	_, ok = store.Get("nonexistent")
	if ok {
		t.Error("Non-existent task should not be found")
	}
}

func TestStore_UpdateStatus(t *testing.T) {
	store := NewStore()
	task := store.Create("Test", "Desc")

	// Update to RUNNING
	updated := store.UpdateStatus(task.ID, RUNNING)
	if !updated {
		t.Error("UpdateStatus should return true for existing task")
	}

	retrieved, _ := store.Get(task.ID)
	if retrieved.Status != RUNNING {
		t.Errorf("Expected status RUNNING, got %v", retrieved.Status)
	}

	// Update to COMPLETED
	store.UpdateStatus(task.ID, COMPLETED)
	retrieved, _ = store.Get(task.ID)
	if retrieved.Status != COMPLETED {
		t.Errorf("Expected status COMPLETED, got %v", retrieved.Status)
	}

	// Test updating non-existent task
	updated = store.UpdateStatus("nonexistent", RUNNING)
	if updated {
		t.Error("UpdateStatus should return false for non-existent task")
	}
}

func TestStore_GetAll(t *testing.T) {
	store := NewStore()
	store.Create("Task 1", "Desc 1")
	store.Create("Task 2", "Desc 2")
	store.Create("Task 3", "Desc 3")

	tasks := store.GetAll()
	if len(tasks) != 3 {
		t.Errorf("Expected 3 tasks, got %d", len(tasks))
	}
}

func TestStore_StatusTransition(t *testing.T) {
	store := NewStore()
	task := store.Create("Test Task", "Test Description")

	// Check initial status
	if task.Status != PENDING {
		t.Errorf("Expected initial status PENDING, got %v", task.Status)
	}

	// Transition to RUNNING
	store.UpdateStatus(task.ID, RUNNING)
	task, _ = store.Get(task.ID)
	if task.Status != RUNNING {
		t.Errorf("Expected status RUNNING, got %v", task.Status)
	}

	// Transition to COMPLETED
	store.UpdateStatus(task.ID, COMPLETED)
	task, _ = store.Get(task.ID)
	if task.Status != COMPLETED {
		t.Errorf("Expected status COMPLETED, got %v", task.Status)
	}

	// Verify UpdatedAt is being updated
	if task.UpdatedAt.IsZero() {
		t.Error("UpdatedAt should be set after status update")
	}
}
