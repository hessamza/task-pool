package task

import (
	"context"
	"log"
	"time"
)

// Worker processes tasks from the pool
type Worker struct {
	id    int
	pool  *Pool
	store *Store
	ctx   context.Context
}

// NewWorker creates a new worker
func NewWorker(id int, pool *Pool, store *Store, ctx context.Context) *Worker {
	return &Worker{
		id:    id,
		pool:  pool,
		store: store,
		ctx:   ctx,
	}
}

// Start the worker loop.
// Continuously pulls tasks from the pool and processes them. The worker will exit when:
// - The context is cancelled (graceful shutdown)
// - The pool is closed and all tasks have been consumed
// Each task goes through: pending -> running -> completed/failed
func (w *Worker) Start() {
	log.Printf("Worker %d started", w.id)
	defer log.Printf("Worker %d stopped", w.id)

	for {
		select {
		case <-w.ctx.Done():
			return
		default:
			task, ok := w.pool.Get()
			if !ok {
				// Pool closed and empty
				return
			}

			// Mark as running
			w.store.UpdateStatus(task.ID, RUNNING)
			log.Printf("Worker %d started task %s: %s", w.id, task.ID, task.Title)

			// Do the work (with cancellation support)
			// Using select here lets us interrupt tasks during graceful shutdown.
			// If the context is cancelled while a task is running, we mark it as failed
			// and exit cleanly rather than waiting for the full duration.
			// TODO: Replace with actual task execution logic
			select {
			case <-time.After(time.Duration(task.Duration) * time.Second):
				// Done
				w.store.UpdateStatus(task.ID, COMPLETED)
				log.Printf("Worker %d completed task %s: %s", w.id, task.ID, task.Title)
				w.pool.Done()
			case <-w.ctx.Done():
				// Cancelled, mark as failed
				w.store.UpdateStatus(task.ID, FAILED)
				log.Printf("Worker %d cancelled task %s: %s", w.id, task.ID, task.Title)
				w.pool.Done()
				return
			}
		}
	}
}
