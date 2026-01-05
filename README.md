# Task Pool System

A simple RESTful API in Go that manages a task pool with concurrent workers. Submit tasks via HTTP POST, and they get processed by a worker pool. Includes graceful shutdown and task status tracking.

## Features

- **RESTful API** for task management
- **Concurrent task processing** with configurable worker pool
- **Task state machine** (pending → running → completed/failed)
- **Graceful shutdown** - waits for all workers to finish pending tasks
- **Thread-safe** operations with proper synchronization
- **Configurable** workers and pool size via environment variables or flags
- **Comprehensive logging** of key events
- **Docker support** for easy deployment

## Requirements

- Go 1.21 or higher (for local development)
- Docker (optional, for containerized deployment)

## Installation

### Using Go

```bash
# Clone the repository
git clone <repository-url>
cd task-pool

# Install dependencies
go mod download

# Build the application
go build -o task-pool ./cmd/task-pool
```

### Using Docker

```bash
# Build the Docker image
docker build -t task-pool .

# Or pull from registry if available
docker pull <registry>/task-pool
```

## Configuration

The system can be configured via environment variables or command-line flags:

| Variable/Flag | Description | Default |
|--------------|-------------|---------|
| `WORKERS` / `-workers` | Number of worker goroutines | 5 |
| `POOL_SIZE` / `-pool-size` | Maximum pool size (pending tasks) | 10 |
| `PORT` / `-port` | Server port | 8080 |

**Note:** A `.env.example` file is intentionally omitted as it would be over-engineering for this simple project. With only 3 environment variables that are already documented here and have clear defaults in the code, a separate `.env` file template is unnecessary.

## Running the Server

### Local Development

```bash
# Run with default settings
go run ./cmd/task-pool/main.go

# Or use the built binary
./task-pool

# With custom configuration
go run ./cmd/task-pool/main.go -workers 10 -pool-size 20 -port 8080
```

### Using Environment Variables

```bash
export WORKERS=10
export POOL_SIZE=20
export PORT=8080
go run ./cmd/task-pool/main.go
```

### Docker

```bash
# Run with default settings
docker run -p 8080:8080 task-pool

# With custom environment variables
docker run -p 8080:8080 \
  -e WORKERS=10 \
  -e POOL_SIZE=20 \
  -e PORT=8080 \
  task-pool

# With custom flags
docker run -p 8080:8080 task-pool -workers 10 -pool-size 20 -port 8080
```

## API Endpoints

### POST /tasks

Submit a new task to the pool.

**Request:**
```bash
curl -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "My Task",
    "description": "Task description"
  }'
```

**Response:**
```json
{
  "id": "a91d9f41cdda4a0bf93c7b5eebd98b89",
  "status": "pending"
}
```

**Status Codes:**
- `201 Created` - Task successfully added to pool
- `400 Bad Request` - Invalid JSON or missing required fields
- `503 Service Unavailable` - Task pool is full or closed

### GET /tasks/<id>

Retrieve the status of a specific task.

**Request:**
```bash
curl http://localhost:8080/tasks/a91d9f41cdda4a0bf93c7b5eebd98b89
```

**Response:**
```json
{
  "id": "a91d9f41cdda4a0bf93c7b5eebd98b89",
  "title": "My Task",
  "description": "Task description",
  "status": "running",
  "duration": 3,
  "created_at": "2024-01-02T23:45:44Z",
  "updated_at": "2024-01-02T23:45:44Z"
}
```

**Status Codes:**
- `200 OK` - Task found
- `404 Not Found` - Task ID does not exist

### GET /tasks

List all tasks and their statuses.

**Request:**
```bash
curl http://localhost:8080/tasks
```

**Response:**
```json
{
  "tasks": [
    {
      "id": "a91d9f41cdda4a0bf93c7b5eebd98b89",
      "title": "My Task",
      "description": "Task description",
      "status": "completed",
      "duration": 3,
      "created_at": "2024-01-02T23:45:44Z",
      "updated_at": "2024-01-02T23:45:47Z"
    }
  ],
  "count": 1
}
```

**Status Codes:**
- `200 OK` - Success

## Task States

Tasks progress through the following states:

- **`pending`** - Task is in the pool waiting to be processed
- **`running`** - Task is currently being processed by a worker
- **`completed`** - Task has been completed successfully
- **`failed`** - Task was cancelled/interrupted (e.g., during graceful shutdown)

## Example Workflow

1. **Submit a task:**
   ```bash
   curl -X POST http://localhost:8080/tasks \
     -H "Content-Type: application/json" \
     -d '{"title": "Process Data", "description": "Process user data"}'
   ```
   
   Response: `{"id": "abc123", "status": "pending"}`

2. **Check task status:**
   ```bash
   curl http://localhost:8080/tasks/abc123
   ```
   
   Initially: `{"status": "pending", ...}`
   
   After processing starts: `{"status": "running", ...}`
   
   After completion: `{"status": "completed", ...}`

3. **List all tasks:**
   ```bash
   curl http://localhost:8080/tasks
   ```

## Testing

Run the test suite:

```bash
# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Run tests with race detector
go test -race ./...

# Run tests with coverage
go test -cover ./...

# Run specific test
go test -v ./internal/task -run TestWorker_ProcessTask
```

## Graceful Shutdown

The server supports graceful shutdown via SIGINT or SIGTERM. When shutdown is initiated:

1. The task pool is closed to new tasks
2. Workers finish processing current tasks (with context cancellation support)
3. The HTTP server stops accepting new connections
4. The server shuts down after all tasks are completed (with a 30-second timeout)

To stop the server gracefully:

```bash
# Send SIGINT (Ctrl+C) or SIGTERM
kill -SIGINT <pid>
# or
docker stop <container-id>
```

## Assumptions

1. **Task Duration**: Task processing duration is randomly generated between 1-5 seconds to simulate variable work loads.

2. **Task IDs**: Task IDs are generated using cryptographically secure random bytes (16 bytes, hex-encoded).

3. **In-Memory Storage**: Tasks are stored in-memory. Restarting the server will lose all task data.

4. **FIFO Processing**: Tasks are processed in FIFO (First-In-First-Out) order from the pool.

5. **Bounded Pool**: The pool has a maximum size to prevent unbounded growth. If the pool is full, new task submissions will return `503 Service Unavailable`.

6. **Concurrent Safety**: All operations are thread-safe using mutexes and channels for synchronization.

7. **Timestamps**: All timestamps are in UTC.

8. **Task Cancellation**: If a task is cancelled during processing (e.g., during graceful shutdown), it is marked as `failed` status.

9. **No Persistence**: Tasks are not persisted to disk. This is an in-memory system for demonstration purposes.

10. **Single Instance**: The system is designed for single-instance deployment. For distributed systems, additional coordination mechanisms would be needed.

## Architecture

```
┌─────────────┐
│   Client    │
│  (HTTP API) │
└──────┬──────┘
       │
       ▼
┌─────────────┐
│   Server    │
│  (REST API) │
└──────┬──────┘
       │
       ├──────────────┐
       ▼              ▼
┌──────────┐    ┌──────────┐
│   Pool   │    │  Store   │
│ (Queue)  │    │ (Memory) │
└────┬─────┘    └──────────┘
     │
     ▼
┌──────────┐
│ Workers  │
│ (Pool)   │
└──────────┘
```

- **Server**: Handles HTTP requests and routes to appropriate handlers
- **Pool**: Manages a bounded queue of pending tasks
- **Store**: Thread-safe in-memory storage for task metadata
- **Workers**: Concurrent goroutines that process tasks from the pool

## License

MIT

## Notes

This is an in-memory implementation. For production use, you'd want to add persistence, metrics, and possibly distributed coordination for multi-instance deployments.

## Future Improvements

- Add database persistence for tasks
- Implement metrics/monitoring (Prometheus, etc.)
- Add task retry logic
- Support for task priorities
- Rate limiting on API endpoints

