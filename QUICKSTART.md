# GoTasker Quick Start Guide 🚀

Get up and running with GoTasker in 5 minutes!

## Option 1: Run Locally (Recommended for Development)

### Step 1: Install Go
Make sure you have Go 1.21+ installed:
```bash
go version
```

### Step 2: Clone and Setup
```bash
# Clone the repository
git clone https://github.com/shenulal/gotasker.git
cd gotasker

# Download dependencies
go mod download
```

### Step 3: Run the Application
```bash
# Run with sample data
SEED_DATA=true go run cmd/server/main.go

# Or without sample data
go run cmd/server/main.go
```

The server will start on `http://localhost:8080`

### Step 4: Test the API
```bash
# Health check
curl http://localhost:8080/health

# Get all tasks
curl http://localhost:8080/api/v1/tasks

# Create a new task
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "My First Task",
    "description": "Testing GoTasker API",
    "due_time": "2025-11-20T15:00:00Z"
  }'
```

## Option 2: Run with Docker

### Step 1: Build and Run
```bash
# Using Docker Compose (easiest)
docker-compose up -d

# Or build manually
docker build -t gotasker:latest .
docker run -p 8080:8080 -e SEED_DATA=true gotasker:latest
```

### Step 2: Test the API
```bash
curl http://localhost:8080/health
curl http://localhost:8080/api/v1/tasks
```

### Step 3: Stop the Container
```bash
docker-compose down
```

## Option 3: Using Makefile

```bash
# View all commands
make help

# Run with sample data
make run-seed

# Run tests
make test

# Build binary
make build

# Run with Docker
make docker-run
```

## What to Try Next

1. **Create a task with a near-future due time** to see the reminder system in action:
```bash
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d "{
    \"title\": \"Test Reminder\",
    \"description\": \"This will trigger in 10 seconds\",
    \"due_time\": \"$(date -u -d '+10 seconds' +%Y-%m-%dT%H:%M:%SZ)\"
  }"
```

Watch the server logs to see the reminder fire!

2. **Update a task status**:
```bash
curl -X PUT http://localhost:8080/api/v1/tasks/{task-id} \
  -H "Content-Type: application/json" \
  -d '{"status": "completed"}'
```

3. **Run the tests**:
```bash
make test
# or
go test -v ./...
```

## Troubleshooting

**Port 8080 already in use?**
```bash
SERVER_PORT=8081 go run cmd/server/main.go
```

**Database errors?**
Delete the database file and restart:
```bash
rm gotasker.db
go run cmd/server/main.go
```

**CGO errors on Windows?**
Install MinGW or TDM-GCC for SQLite support.

## Next Steps

- Read the full [README.md](README.md) for detailed documentation
- Explore the code structure in `internal/`
- Check out the tests in `*_test.go` files
- Modify and extend the API with your own features!

---

**Need help?** Check the [README.md](README.md) or open an issue on GitHub.

