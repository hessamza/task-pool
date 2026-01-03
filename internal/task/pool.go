package task

import (
	"errors"
	"sync"
)

// Pool errors
var (
	ErrPoolFull   = errors.New("task pool is full")
	ErrPoolClosed = errors.New("task pool is closed")
)

// Task pool with bounded queue
type Pool struct {
	mu     sync.Mutex
	tasks  chan *Task
	closed bool
	wg     sync.WaitGroup
}

// Create a new pool
func NewPool(capacity int) *Pool {
	return &Pool{
		tasks: make(chan *Task, capacity),
	}
}

// Add a task to the pool
// Returns ErrPoolFull if the pool is at capacity, ErrPoolClosed if the pool has been closed.
// Uses a non-blocking send to prevent callers from waiting indefinitely when the pool is full.
func (p *Pool) Add(task *Task) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.closed {
		return ErrPoolClosed
	}

	// Try to send, don't block
	select {
	case p.tasks <- task:
		p.wg.Add(1)
		return nil
	default:
		return ErrPoolFull
	}
}

// Get a task from the pool.
// Returns (nil, false) when the pool is closed and empty.
func (p *Pool) Get() (*Task, bool) {
	task, ok := <-p.tasks
	return task, ok
}

// Close the pool to new tasks.
// This closes the task channel, which will cause Get() to return false once all pending tasks are consumed.
// Workers can still process tasks they've already retrieved, but no new tasks can be added.
func (p *Pool) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()

	if !p.closed {
		close(p.tasks)
		p.closed = true
	}
}

// Wait for all tasks to finish
func (p *Pool) Wait() {
	p.wg.Wait()
}

// Current pool size
// TODO: This might be slightly inaccurate under high concurrency, but good enough for now
func (p *Pool) Size() int {
	return len(p.tasks)
}

// Check if pool is closed
func (p *Pool) IsClosed() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.closed
}

// Mark task as done (call after processing)
func (p *Pool) Done() {
	p.wg.Done()
}
