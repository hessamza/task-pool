package task

import (
	"sync"
	"time"
)

// In-memory task store
type Store struct {
	mu    sync.RWMutex
	tasks map[string]*Task
}

// Create a new store
func NewStore() *Store {
	return &Store{
		tasks: make(map[string]*Task),
	}
}

// Create and store a new task.
// Generates a unique ID, sets initial status to PENDING, and assigns a random duration.
func (s *Store) Create(title, description string) *Task {
	s.mu.Lock()
	defer s.mu.Unlock()

	id := GenerateID()
	now := time.Now()

	t := &Task{
		ID:          id,
		Title:       title,
		Description: description,
		Duration:    randomDuration(),
		Status:      PENDING,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	s.tasks[id] = t
	return t
}

// Get a task by ID.
// Returns a copy of the task to prevent external modifications that could cause race conditions.
// The copy is created while holding the read lock, ensuring thread-safety.
func (s *Store) Get(id string) (*Task, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, found := s.tasks[id]
	if !found {
		return nil, false
	}

	// Return copy to avoid races
	taskCopy := *task
	return &taskCopy, true
}

// Get all tasks (returns copies)
// TODO: Add pagination/filtering for large datasets
func (s *Store) GetAll() []*Task {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tasks := make([]*Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		taskCopy := *t
		tasks = append(tasks, &taskCopy)
	}
	return tasks
}

// Update task status
func (s *Store) UpdateStatus(id string, newStatus Status) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	t, ok := s.tasks[id]
	if !ok {
		return false
	}

	t.Status = newStatus
	t.UpdatedAt = time.Now()
	return true
}
