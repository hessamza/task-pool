package task

import (
	"crypto/rand"
	"encoding/hex"
	"time"
)

// Task status
type Status string

const (
	// Waiting to be processed
	PENDING Status = "pending"
	// Currently running
	RUNNING Status = "running"
	// Done
	COMPLETED Status = "completed"
	// Failed or cancelled
	FAILED Status = "failed"
)

// Task struct
type Task struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Duration    int       `json:"duration"` // seconds (1-5)
	Status      Status    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Generate a random task ID
func GenerateID() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// Random duration between 1-5 seconds
func randomDuration() int {
	b := make([]byte, 1)
	rand.Read(b)
	return int(b[0])%5 + 1
}
