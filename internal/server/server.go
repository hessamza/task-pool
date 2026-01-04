package server

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"github.com/hessamza/task-pool/internal/task"
)

// HTTP server for task pool API
type Server struct {
	taskPool  *task.Pool
	taskStore *task.Store
}

// Create a new server
func NewServer(taskPool *task.Pool, taskStore *task.Store) *Server {
	return &Server{
		taskPool:  taskPool,
		taskStore: taskStore,
	}
}

// HTTP handler
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimSuffix(r.URL.Path, "/")

	switch {
	case r.Method == http.MethodPost && path == "/tasks":
		s.handleCreateTask(w, r)
	case r.Method == http.MethodGet && path == "/tasks":
		s.handleListTasks(w, r)
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/tasks/"):
		s.handleGetTask(w, r)
	default:
		http.NotFound(w, r)
	}
}

// Request/response types
type CreateTaskRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type CreateTaskResponse struct {
	ID     string      `json:"id"`
	Status task.Status `json:"status"`
}

// POST /tasks
func (s *Server) handleCreateTask(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Content-Type") != "application/json" {
		http.Error(w, "Content-Type must be application/json", http.StatusBadRequest)
		return
	}

	var request CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	if request.Title == "" {
		http.Error(w, "title is required", http.StatusBadRequest)
		return
	}

	// Create the task and add it to the pool.
	// If the pool is full, return 503. This prevents unbounded growth and allows
	// clients to retry or implement backoff strategies.
	newTask := s.taskStore.Create(request.Title, request.Description)

	if err := s.taskPool.Add(newTask); err != nil {
		if err == task.ErrPoolFull {
			http.Error(w, "Task pool is full", http.StatusServiceUnavailable)
			return
		}
		if err == task.ErrPoolClosed {
			http.Error(w, "Task pool is closed", http.StatusServiceUnavailable)
			return
		}
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	log.Printf("Task %s added to pool: %s", newTask.ID, newTask.Title)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	// TODO: Handle json.Encode errors properly (log at least)
	_ = json.NewEncoder(w).Encode(CreateTaskResponse{
		ID:     newTask.ID,
		Status: newTask.Status,
	})
}

// GET /tasks/<id>
func (s *Server) handleGetTask(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/tasks/")
	if path == "" {
		http.Error(w, "Task ID is required", http.StatusBadRequest)
		return
	}

	task, found := s.taskStore.Get(path)
	if !found {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(task)
}

// GET /tasks
func (s *Server) handleListTasks(w http.ResponseWriter, _ *http.Request) {
	tasks := s.taskStore.GetAll()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"tasks": tasks,
		"count": len(tasks),
	})
}
