package task

import (
	"context"
	"sync"
	"testing"
	"time"
)

const (
	TestTaskTitle       = "Test Task"
	TestTaskDescription = "Test Description"
	TestTaskDuration    = 1
)

// waitForStatus waits for a task to reach a specific status with a timeout
func waitForStatus(store *Store, taskID string, status Status, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		t, _ := store.Get(taskID)

		if t.Status == status {
			return true
		}

		time.Sleep(50 * time.Millisecond)
	}

	return false
}

func TestWorker_ProcessTask(t *testing.T) {
	pool := NewPool(1)
	store := NewStore()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	task := store.Create(TestTaskTitle, TestTaskDescription)
	task.Duration = TestTaskDuration

	// Verify initial status
	retrieved, _ := store.Get(task.ID)
	if retrieved.Status != PENDING {
		t.Errorf("Expected initial status PENDING, got %v", retrieved.Status)
	}

	if err := pool.Add(task); err != nil {
		t.Fatalf("add task failed: %v", err)
	}

	worker := NewWorker(1, pool, store, ctx)
	go worker.Start()

	// Wait for task completion
	if !waitForStatus(store, task.ID, COMPLETED, 3*time.Second) {
		result, _ := store.Get(task.ID)
		t.Fatalf("expected COMPLETED, got %v", result.Status)
	}
}

func TestWorker_StatusTransitions(t *testing.T) {
	pool := NewPool(1)
	store := NewStore()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	task := store.Create(TestTaskTitle, TestTaskDescription)
	task.Duration = TestTaskDuration

	pool.Add(task)

	worker := NewWorker(1, pool, store, ctx)
	go worker.Start()

	// Wait for RUNNING status
	if !waitForStatus(store, task.ID, RUNNING, 2*time.Second) {
		t.Error("Task should transition to RUNNING status")
	}

	// Wait for COMPLETED status
	if !waitForStatus(store, task.ID, COMPLETED, 2*time.Second) {
		result, _ := store.Get(task.ID)
		t.Fatalf("Expected COMPLETED status, got %v", result.Status)
	}
}

func TestWorker_ProcessMultipleTasks(t *testing.T) {
	pool := NewPool(5)
	store := NewStore()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	tasks := make([]*Task, 5)
	for i := 0; i < 5; i++ {
		task := store.Create(TestTaskTitle, TestTaskDescription)
		task.Duration = TestTaskDuration
		tasks[i] = task
		if err := pool.Add(task); err != nil {
			t.Fatal(err)
		}
	}

	worker := NewWorker(1, pool, store, ctx)
	go worker.Start()

	// Wait for all tasks to complete with polling
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		allCompleted := true
		for _, task := range tasks {
			result, _ := store.Get(task.ID)
			if result.Status != COMPLETED {
				allCompleted = false
				break
			}
		}
		if allCompleted {
			return // Success
		}
		time.Sleep(200 * time.Millisecond)
	}

	// Check which tasks failed
	for _, task := range tasks {
		result, _ := store.Get(task.ID)
		if result.Status != COMPLETED {
			t.Errorf("task %s not completed, status: %v", task.ID, result.Status)
		}
	}
}

func TestWorker_ConcurrentWorkers(t *testing.T) {
	pool := NewPool(10)
	store := NewStore()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Create multiple tasks
	numTasks := 10
	tasks := make([]*Task, numTasks)
	for i := 0; i < numTasks; i++ {
		task := store.Create(TestTaskTitle, TestTaskDescription)
		task.Duration = TestTaskDuration
		tasks[i] = task
		pool.Add(task)
	}

	// Start multiple workers concurrently
	numWorkers := 3
	var wg sync.WaitGroup
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			worker := NewWorker(id, pool, store, ctx)
			worker.Start()
		}(i + 1)
	}

	// Wait for all tasks to complete
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		allCompleted := true
		for _, task := range tasks {
			result, _ := store.Get(task.ID)
			if result.Status != COMPLETED {
				allCompleted = false
				break
			}
		}
		if allCompleted {
			// Close pool so workers can exit when pool.Get() returns false
			pool.Close()
			// Cancel context to stop workers
			cancel()
			wg.Wait()
			return // Success
		}
		time.Sleep(200 * time.Millisecond)
	}

	// Close pool and cancel context
	pool.Close()
	cancel()
	wg.Wait()

	// Check which tasks failed
	for _, task := range tasks {
		result, _ := store.Get(task.ID)
		if result.Status != COMPLETED {
			t.Errorf("task %s not completed, status: %v", task.ID, result.Status)
		}
	}
}

func TestWorker_GracefulShutdown(t *testing.T) {
	pool := NewPool(1)
	store := NewStore()
	ctx, cancel := context.WithCancel(context.Background())

	task := store.Create(TestTaskTitle, TestTaskDescription)
	task.Duration = 5
	pool.Add(task)

	worker := NewWorker(1, pool, store, ctx)

	done := make(chan struct{})
	go func() {
		worker.Start()
		close(done)
	}()

	// Wait for task to start processing (RUNNING status)
	if !waitForStatus(store, task.ID, RUNNING, 1*time.Second) {
		result, _ := store.Get(task.ID)
		t.Logf("Task status: %v (expected RUNNING or COMPLETED)", result.Status)
	}

	cancel()

	select {
	case <-done:
		// Worker stopped successfully
		// Verify task was marked as FAILED due to cancellation
		result, _ := store.Get(task.ID)
		if result.Status != FAILED {
			t.Errorf("Expected task status FAILED after cancellation, got %v", result.Status)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("worker did not stop on context cancel")
	}
}

func TestWorker_CancelBeforeTask(t *testing.T) {
	pool := NewPool(10)
	store := NewStore()
	ctx, cancel := context.WithCancel(context.Background())

	// Cancel context immediately (before worker gets any tasks)
	cancel()

	worker := NewWorker(1, pool, store, ctx)

	done := make(chan struct{})
	go func() {
		worker.Start()
		close(done)
	}()

	// Worker should exit immediately due to cancelled context
	select {
	case <-done:
		// Worker stopped successfully
	case <-time.After(1 * time.Second):
		t.Fatal("worker did not stop on context cancel before getting tasks")
	}
}
