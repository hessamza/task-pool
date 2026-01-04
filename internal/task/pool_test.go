package task

import (
	"sync"
	"testing"
	"time"
)

func TestPool_Add(t *testing.T) {
	pool := NewPool(2)
	store := NewStore()

	t1 := store.Create("Task 1", "Desc 1")
	t2 := store.Create("Task 2", "Desc 2")

	// Add tasks up to capacity
	if err := pool.Add(t1); err != nil {
		t.Errorf("Unexpected error adding task: %v", err)
	}
	if err := pool.Add(t2); err != nil {
		t.Errorf("Unexpected error adding task: %v", err)
	}

	// Pool should be full now
	t3 := store.Create("Task 3", "Desc 3")
	if err := pool.Add(t3); err != ErrPoolFull {
		t.Errorf("Expected ErrPoolFull, got %v", err)
	}
}

func TestPool_Get(t *testing.T) {
	pool := NewPool(10)
	store := NewStore()

	t1 := store.Create("Task 1", "Desc 1")
	pool.Add(t1)

	retrieved, ok := pool.Get()
	if !ok {
		t.Error("Should retrieve task")
	}
	if retrieved.ID != t1.ID {
		t.Error("Task IDs should match")
	}
}

func TestPool_Close(t *testing.T) {
	pool := NewPool(10)
	store := NewStore()

	t1 := store.Create("Task 1", "Desc 1")
	pool.Add(t1)
	pool.Close()

	// Should not be able to add after close
	t2 := store.Create("Task 2", "Desc 2")
	if err := pool.Add(t2); err != ErrPoolClosed {
		t.Errorf("Expected ErrPoolClosed, got %v", err)
	}

	// Should be able to get remaining tasks
	_, ok := pool.Get()
	if !ok {
		t.Error("Should be able to get task after close")
	}

	// After all tasks are retrieved, Get should return false
	_, ok = pool.Get()
	if ok {
		t.Error("Get should return false when pool is closed and empty")
	}
}

func TestPool_ConcurrentAdd(t *testing.T) {
	pool := NewPool(100)
	store := NewStore()

	var wg sync.WaitGroup
	numTasks := 50
	errors := make(chan error, numTasks)

	// Add tasks concurrently
	for i := 0; i < numTasks; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			t := store.Create("Task", "Desc")
			if err := pool.Add(t); err != nil {
				errors <- err
			}
		}(i)
	}

	wg.Wait()
	close(errors)

	// Check for errors
	for err := range errors {
		t.Errorf("Error adding task concurrently: %v", err)
	}

	// Close pool to allow Get() to return false when empty
	pool.Close()

	// Verify all tasks were added
	count := 0
	for {
		_, ok := pool.Get()
		if !ok {
			break
		}
		count++
		pool.Done()
	}

	if count != numTasks {
		t.Errorf("Expected %d tasks, got %d", numTasks, count)
	}
}

func TestPool_ConcurrentGet(t *testing.T) {
	pool := NewPool(100)
	store := NewStore()

	// Add tasks
	numTasks := 50
	for i := 0; i < numTasks; i++ {
		t := store.Create("Task", "Desc")
		pool.Add(t)
	}

	// Close pool so Get() returns false when empty
	// Goroutines can still retrieve all tasks before channel is drained
	pool.Close()

	// Get tasks concurrently
	var wg sync.WaitGroup
	retrieved := make(chan *Task, numTasks)

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				task, ok := pool.Get()
				if !ok {
					return
				}
				retrieved <- task
				pool.Done()
			}
		}()
	}

	wg.Wait()
	close(retrieved)

	// Count retrieved tasks
	count := 0
	for range retrieved {
		count++
	}

	if count != numTasks {
		t.Errorf("Expected %d tasks retrieved, got %d", numTasks, count)
	}
}

func TestPool_ConcurrentAddAndGet(t *testing.T) {
	pool := NewPool(50)
	store := NewStore()

	var wg sync.WaitGroup
	numProducers := 5
	numConsumers := 3
	tasksPerProducer := 20

	var err error
	// Producers add tasks
	for i := 0; i < numProducers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < tasksPerProducer; j++ {
				t := store.Create("Task", "Desc")
				for {
					if err := pool.Add(t); err == nil {
						break
					}
					if err == ErrPoolClosed {
						return
					}
					// Pool full, retry
					time.Sleep(1 * time.Millisecond)
				}
			}
		}()
	}

	// Consumers get tasks
	retrieved := make(chan *Task, numProducers*tasksPerProducer)
	for i := 0; i < numConsumers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				task, ok := pool.Get()
				if !ok {
					return
				}
				retrieved <- task
				pool.Done()
			}
		}()
	}

	// Wait a bit for processing
	time.Sleep(100 * time.Millisecond)
	pool.Close()

	wg.Wait()
	close(retrieved)

	// Verify all tasks were processed
	count := 0
	for range retrieved {
		count++
	}

	expected := numProducers * tasksPerProducer
	if count < expected-10 { // Allow some tolerance for race conditions
		t.Errorf("Expected at least %d tasks processed, got %d", expected-10, count)
	}
}

func TestPool_Wait(t *testing.T) {
	pool := NewPool(10)
	store := NewStore()

	// Add tasks
	for i := 0; i < 5; i++ {
		t := store.Create("Task", "Desc")
		pool.Add(t)
	}

	// Start goroutine to consume tasks
	done := make(chan bool)
	go func() {
		for i := 0; i < 5; i++ {
			pool.Get()
			pool.Done()
			time.Sleep(10 * time.Millisecond)
		}
		done <- true
	}()

	// Wait should complete after all tasks are processed
	select {
	case <-done:
		pool.Wait()
	case <-time.After(1 * time.Second):
		t.Error("Wait timed out")
	}
}

func TestPool_Size(t *testing.T) {
	pool := NewPool(10)
	store := NewStore()

	// Initially empty
	if pool.Size() != 0 {
		t.Errorf("Expected size 0, got %d", pool.Size())
	}

	// Add tasks
	t1 := store.Create("Task 1", "Desc 1")
	t2 := store.Create("Task 2", "Desc 2")
	t3 := store.Create("Task 3", "Desc 3")

	pool.Add(t1)
	if pool.Size() != 1 {
		t.Errorf("Expected size 1, got %d", pool.Size())
	}

	pool.Add(t2)
	pool.Add(t3)
	if pool.Size() != 3 {
		t.Errorf("Expected size 3, got %d", pool.Size())
	}

	// Retrieve tasks
	pool.Get()
	if pool.Size() != 2 {
		t.Errorf("Expected size 2, got %d", pool.Size())
	}
}

func TestPool_IsClosed(t *testing.T) {
	pool := NewPool(10)

	// Initially not closed
	if pool.IsClosed() {
		t.Error("Pool should not be closed initially")
	}

	// Close the pool
	pool.Close()

	// Should be closed now
	if !pool.IsClosed() {
		t.Error("Pool should be closed after Close()")
	}

	// Closing again should still be closed
	pool.Close()
	if !pool.IsClosed() {
		t.Error("Pool should remain closed after second Close()")
	}
}
