# GoTasker 📝

A production-quality Task Management REST API built with Go, demonstrating modern Go development practices including concurrency, clean architecture, and comprehensive testing.

## 🎯 Project Overview

GoTasker is a minimal yet complete REST API for managing tasks. It showcases essential Go concepts and best practices:

- **Clean Architecture**: Separation of concerns with layered architecture
- **Concurrency**: Goroutines and channels for task reminders
- **RESTful API**: Standard HTTP methods and status codes
- **Database**: SQLite with repository pattern
- **Testing**: Comprehensive unit tests with mocks
- **Docker**: Containerized deployment
- **Middleware**: Request logging and panic recovery

## 🏗️ Architecture

### Project Structure

```
gotasker/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go            # Configuration management
│   ├── database/
│   │   └── db.go                # Database connection and migrations
│   ├── middleware/
│   │   ├── logger.go            # Request logging middleware
│   │   └── recovery.go          # Panic recovery middleware
│   ├── router/
│   │   └── router.go            # HTTP router setup
│   └── task/
│       ├── errors.go            # Domain errors
│       ├── handler.go           # HTTP handlers
│       ├── handler_test.go      # Handler tests
│       ├── model.go             # Task model and DTOs
│       ├── reminder.go          # Reminder system (concurrency)
│       ├── reminder_test.go     # Reminder tests
│       ├── repository.go        # Data access layer
│       ├── service.go           # Business logic layer
│       └── service_test.go      # Service tests
├── pkg/
│   └── response/
│       └── response.go          # HTTP response helpers
├── .dockerignore
├── .env.example
├── .gitignore
├── docker-compose.yml
├── Dockerfile
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

### Architecture Layers

1. **HTTP Layer** (`handler.go`): Handles HTTP requests/responses
2. **Business Logic Layer** (`service.go`): Implements business rules
3. **Data Access Layer** (`repository.go`): Database operations
4. **Domain Layer** (`model.go`): Core entities and types

## 🚀 Features

### Task Management

- ✅ Create tasks with title, description, and due time
- ✅ List all tasks
- ✅ Get task by ID
- ✅ Update task details
- ✅ Delete tasks
- ✅ Task status tracking (pending/completed)

### Concurrency Features

The reminder system demonstrates Go's concurrency primitives:

- **Goroutines**: Each task with a future due time spawns a goroutine
- **Channels**: Reminders are sent through a buffered channel
- **Worker Pattern**: Background worker processes reminder messages
- **Graceful Shutdown**: Proper cleanup of goroutines and channels

```go
// When a task is created, a goroutine is spawned
go func() {
    timer := time.NewTimer(duration)
    select {
    case <-timer.C:
        reminderChan <- ReminderMessage{...}
    case <-stopChan:
        return
    }
}()
```

## 📡 API Endpoints

### Base URL
```
http://localhost:8080/api/v1
```

### Endpoints

#### 1. Create Task
```http
POST /api/v1/tasks
Content-Type: application/json

{
  "title": "Complete project documentation",
  "description": "Write comprehensive README and API docs",
  "due_time": "2025-11-16T15:00:00Z"
}
```

**Response (201 Created):**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "title": "Complete project documentation",
  "description": "Write comprehensive README and API docs",
  "due_time": "2025-11-16T15:00:00Z",
  "status": "pending",
  "created_at": "2025-11-14T10:00:00Z",
  "updated_at": "2025-11-14T10:00:00Z"
}
```

#### 2. Get All Tasks
```http
GET /api/v1/tasks
```

**Response (200 OK):**
```json
{
  "tasks": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "title": "Complete project documentation",
      "description": "Write comprehensive README and API docs",
      "due_time": "2025-11-16T15:00:00Z",
      "status": "pending",
      "created_at": "2025-11-14T10:00:00Z",
      "updated_at": "2025-11-14T10:00:00Z"
    }
  ],
  "count": 1
}
```

#### 3. Get Task by ID
```http
GET /api/v1/tasks/{id}
```

**Response (200 OK):**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "title": "Complete project documentation",
  "description": "Write comprehensive README and API docs",
  "due_time": "2025-11-16T15:00:00Z",
  "status": "pending",
  "created_at": "2025-11-14T10:00:00Z",
  "updated_at": "2025-11-14T10:00:00Z"
}
```

#### 4. Update Task
```http
PUT /api/v1/tasks/{id}
Content-Type: application/json

{
  "title": "Updated title",
  "status": "completed"
}
```

**Response (200 OK):**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "title": "Updated title",
  "description": "Write comprehensive README and API docs",
  "due_time": "2025-11-16T15:00:00Z",
  "status": "completed",
  "created_at": "2025-11-14T10:00:00Z",
  "updated_at": "2025-11-14T10:30:00Z"
}
```

#### 5. Delete Task
```http
DELETE /api/v1/tasks/{id}
```

**Response (200 OK):**
```json
{
  "message": "Task deleted successfully"
}
```

#### 6. Health Check
```http
GET /health
```

**Response (200 OK):**
```json
{
  "status": "healthy"
}
```

## 🛠️ Setup Instructions

### Prerequisites

- Go 1.21 or higher
- Docker (optional, for containerized deployment)
- Make (optional, for using Makefile commands)

### Local Development Setup

1. **Clone the repository**
```bash
git clone https://github.com/shenulal/gotasker.git
cd gotasker
```

2. **Install dependencies**
```bash
go mod download
# or
make deps
```

3. **Configure environment variables** (optional)
```bash
cp .env.example .env
# Edit .env with your preferred settings
```

4. **Run the application**
```bash
go run cmd/server/main.go
# or
make run
```

5. **Run with sample data**
```bash
SEED_DATA=true go run cmd/server/main.go
# or
make run-seed
```

The server will start on `http://localhost:8080`

### Using Makefile

```bash
# View all available commands
make help

# Build the binary
make build

# Run the application
make run

# Run tests
make test

# Run tests with coverage
make test-cover

# Clean build artifacts
make clean
```

## 🐳 Docker Deployment

### Build and Run with Docker

```bash
# Build Docker image
docker build -t gotasker:latest .

# Run container
docker run -p 8080:8080 -e SEED_DATA=true gotasker:latest
```

### Using Docker Compose

```bash
# Start the application
docker-compose up -d

# View logs
docker-compose logs -f

# Stop the application
docker-compose down

# Stop and remove volumes
docker-compose down -v
```

Or use the Makefile:
```bash
make docker-build
make docker-run
make docker-stop
```

## 🧪 Testing

### Run All Tests
```bash
go test ./...
# or
make test
```

### Run Tests with Coverage
```bash
go test -v -race -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
# or
make test-cover
```

### Test Structure

- **Service Tests** (`service_test.go`): Business logic with mocked repository
- **Handler Tests** (`handler_test.go`): HTTP handlers with mocked service
- **Reminder Tests** (`reminder_test.go`): Concurrency and goroutine behavior

### Table-Driven Tests Example

```go
tests := []struct {
    name        string
    request     *CreateTaskRequest
    setupMock   func(*MockRepository)
    expectError bool
}{
    {
        name: "successful task creation",
        request: &CreateTaskRequest{
            Title:   "Test Task",
            DueTime: time.Now().Add(24 * time.Hour),
        },
        setupMock: func(m *MockRepository) {
            m.On("Create", mock.Anything, mock.AnythingOfType("*task.Task")).Return(nil)
        },
        expectError: false,
    },
    // More test cases...
}
```


## 🔄 Concurrency Implementation Details

### How Reminders Work

1. **Task Creation**: When a task is created with a future `due_time`, the service schedules a reminder
2. **Goroutine Spawning**: A new goroutine is spawned that sleeps until the due time
3. **Channel Communication**: When the time arrives, a message is sent to the reminder channel
4. **Worker Processing**: A background worker listens to the channel and processes reminders
5. **Graceful Shutdown**: All goroutines are properly cleaned up on application shutdown

### Key Concurrency Concepts Demonstrated

- **Goroutines**: Lightweight threads for concurrent execution
- **Channels**: Safe communication between goroutines
- **Select Statement**: Multiplexing channel operations
- **WaitGroups**: Synchronizing goroutine completion
- **Context**: Cancellation and timeout handling
- **Buffered Channels**: Non-blocking message passing

### Code Example

```go
// ReminderManager manages concurrent reminders
type ReminderManager struct {
    reminderChan chan ReminderMessage
    stopChan     chan struct{}
    wg           sync.WaitGroup
}

// Worker goroutine processes reminders
func (rm *ReminderManager) reminderWorker() {
    defer rm.wg.Done()
    for {
        select {
        case msg := <-rm.reminderChan:
            rm.processReminder(msg)
        case <-rm.stopChan:
            return
        }
    }
}

// Schedule spawns a goroutine for each task
func (rm *ReminderManager) ScheduleReminder(task *Task) {
    rm.wg.Add(1)
    go func() {
        defer rm.wg.Done()
        timer := time.NewTimer(time.Until(task.DueTime))
        defer timer.Stop()

        select {
        case <-timer.C:
            rm.reminderChan <- ReminderMessage{...}
        case <-rm.stopChan:
            return
        }
    }()
}
```

## 📊 Database Schema

### Tasks Table

```sql
CREATE TABLE tasks (
    id TEXT PRIMARY KEY,
    title TEXT NOT NULL,
    description TEXT,
    due_time DATETIME NOT NULL,
    status TEXT NOT NULL CHECK(status IN ('pending', 'completed')),
    created_at DATETIME NOT NULL,
    updated_at DATETIME NOT NULL
);

CREATE INDEX idx_tasks_status ON tasks(status);
CREATE INDEX idx_tasks_due_time ON tasks(due_time);
CREATE INDEX idx_tasks_created_at ON tasks(created_at);
```

## 🔧 Configuration

Configuration is managed through environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `SERVER_PORT` | `8080` | HTTP server port |
| `SERVER_HOST` | `0.0.0.0` | HTTP server host |
| `DB_DRIVER` | `sqlite3` | Database driver |
| `DB_DSN` | `./gotasker.db` | Database connection string |
| `SEED_DATA` | `false` | Seed sample data on startup |

## 🎓 Go Concepts Demonstrated

### Core Language Features
- ✅ Structs and interfaces
- ✅ Methods and receivers
- ✅ Error handling
- ✅ Pointers
- ✅ Packages and modules
- ✅ Type assertions

### Concurrency
- ✅ Goroutines
- ✅ Channels (buffered and unbuffered)
- ✅ Select statements
- ✅ WaitGroups
- ✅ Mutexes (in responseWriter)
- ✅ Context for cancellation

### Standard Library
- ✅ `net/http` - HTTP server and client
- ✅ `encoding/json` - JSON encoding/decoding
- ✅ `database/sql` - Database operations
- ✅ `time` - Time manipulation
- ✅ `context` - Request context
- ✅ `log` - Logging

### Design Patterns
- ✅ Repository pattern
- ✅ Dependency injection
- ✅ Middleware pattern
- ✅ Factory pattern
- ✅ Worker pool pattern

### Testing
- ✅ Table-driven tests
- ✅ Mocking with testify
- ✅ HTTP testing with httptest
- ✅ Test coverage
- ✅ Race detection

## 🚦 Example Usage

### Create a Task
```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Learn Go concurrency",
    "description": "Study goroutines and channels",
    "due_time": "2025-11-20T15:00:00Z"
  }'
```

### Get All Tasks
```bash
curl http://localhost:8080/api/v1/tasks
```

### Get Task by ID
```bash
curl http://localhost:8080/api/v1/tasks/{task-id}
```

### Update Task
```bash
curl -X PUT http://localhost:8080/api/v1/tasks/{task-id} \
  -H "Content-Type: application/json" \
  -d '{
    "status": "completed"
  }'
```

### Delete Task
```bash
curl -X DELETE http://localhost:8080/api/v1/tasks/{task-id}
```

## 📝 Development Notes

### Adding New Features

1. **Model**: Define entities in `internal/task/model.go`
2. **Repository**: Add data access methods in `internal/task/repository.go`
3. **Service**: Implement business logic in `internal/task/service.go`
4. **Handler**: Create HTTP handlers in `internal/task/handler.go`
5. **Router**: Register routes in `internal/router/router.go`
6. **Tests**: Write tests for each layer

### Code Organization

- `cmd/`: Application entry points
- `internal/`: Private application code
- `pkg/`: Public reusable packages
- `*_test.go`: Test files alongside source

## 🐛 Troubleshooting

### Database Locked Error
If you see "database is locked" errors, ensure only one instance is running.

### Port Already in Use
Change the port using the `SERVER_PORT` environment variable:
```bash
SERVER_PORT=8081 go run cmd/server/main.go
```

### CGO Errors
SQLite requires CGO. Ensure you have a C compiler installed:
- **Linux**: `gcc`
- **macOS**: Xcode Command Line Tools
- **Windows**: MinGW or TDM-GCC

## 📚 Learning Resources

- [Go Documentation](https://go.dev/doc/)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go by Example](https://gobyexample.com/)
- [Go Concurrency Patterns](https://go.dev/blog/pipelines)

## 📄 License

This project is created for educational purposes.

## 👤 Author

**Shenulal Bhaskaran**
- GitHub: [@shenulal](https://github.com/shenulal)

## 🙏 Acknowledgments

- Built with [Gorilla Mux](https://github.com/gorilla/mux) for routing
- Uses [SQLite](https://www.sqlite.org/) for data persistence
- Testing with [Testify](https://github.com/stretchr/testify)
- UUID generation with [Google UUID](https://github.com/google/uuid)

---

**Happy Coding! 🚀**


