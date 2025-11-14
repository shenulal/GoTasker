# GoTasker - Complete Setup Instructions

## 📋 Prerequisites

Before you begin, ensure you have the following installed:

### Required
- **Go 1.21 or higher** - [Download Go](https://go.dev/dl/)
- **Git** - [Download Git](https://git-scm.com/downloads)

### Optional (for Docker deployment)
- **Docker** - [Download Docker](https://www.docker.com/get-started)
- **Docker Compose** - Usually included with Docker Desktop

### Optional (for building on Windows)
- **GCC Compiler** (for SQLite CGO support)
  - Windows: [TDM-GCC](https://jmeubank.github.io/tdm-gcc/) or [MinGW](https://www.mingw-w64.org/)
  - macOS: Xcode Command Line Tools (`xcode-select --install`)
  - Linux: `sudo apt-get install build-essential` (Ubuntu/Debian)

## 🚀 Step-by-Step Setup

### Step 1: Verify Go Installation

```bash
go version
```

You should see output like: `go version go1.21.x ...`

### Step 2: Navigate to Project Directory

```bash
cd c:\Users\Shenu\Documents\augment-projects\GoTasker
```

### Step 3: Download Dependencies

```bash
go mod download
go mod tidy
```

This will download all required packages:
- `github.com/google/uuid` - UUID generation
- `github.com/gorilla/mux` - HTTP routing
- `github.com/mattn/go-sqlite3` - SQLite driver
- `github.com/stretchr/testify` - Testing utilities

### Step 4: Verify Installation

```bash
go mod verify
```

### Step 5: Run the Application

#### Option A: Run Directly
```bash
go run cmd/server/main.go
```

#### Option B: Run with Sample Data
```bash
# Windows (PowerShell)
$env:SEED_DATA="true"; go run cmd/server/main.go

# Windows (CMD)
set SEED_DATA=true && go run cmd/server/main.go

# Linux/macOS
SEED_DATA=true go run cmd/server/main.go
```

#### Option C: Build and Run Binary
```bash
# Build
go build -o bin/gotasker.exe cmd/server/main.go

# Run
./bin/gotasker.exe
```

### Step 6: Verify Server is Running

Open a new terminal and test:

```bash
# Health check
curl http://localhost:8080/health

# Expected output:
# {"status":"healthy"}
```

## 🧪 Running Tests

### Run All Tests
```bash
go test ./...
```

### Run Tests with Verbose Output
```bash
go test -v ./...
```

### Run Tests with Coverage
```bash
go test -v -race -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html
```

Then open `coverage.html` in your browser to see the coverage report.

### Run Specific Package Tests
```bash
# Test only the task package
go test -v ./internal/task/...

# Test only service
go test -v ./internal/task -run TestTaskService
```

## 🐳 Docker Setup (Alternative)

### Option 1: Docker Compose (Recommended)

```bash
# Build and start
docker-compose up -d

# View logs
docker-compose logs -f

# Stop
docker-compose down

# Stop and remove data
docker-compose down -v
```

### Option 2: Docker Build Manually

```bash
# Build image
docker build -t gotasker:latest .

# Run container
docker run -p 8080:8080 -e SEED_DATA=true gotasker:latest

# Run in background
docker run -d -p 8080:8080 --name gotasker gotasker:latest

# Stop container
docker stop gotasker
docker rm gotasker
```

## 📡 Testing the API

### Using curl

```bash
# Create a task
curl -X POST http://localhost:8080/api/v1/tasks \
  -H "Content-Type: application/json" \
  -d "{\"title\":\"Test Task\",\"description\":\"Testing the API\",\"due_time\":\"2025-11-20T15:00:00Z\"}"

# Get all tasks
curl http://localhost:8080/api/v1/tasks

# Get specific task (replace {id} with actual task ID)
curl http://localhost:8080/api/v1/tasks/{id}

# Update task
curl -X PUT http://localhost:8080/api/v1/tasks/{id} \
  -H "Content-Type: application/json" \
  -d "{\"status\":\"completed\"}"

# Delete task
curl -X DELETE http://localhost:8080/api/v1/tasks/{id}
```

### Using PowerShell (Windows)

```powershell
# Create a task
Invoke-RestMethod -Uri "http://localhost:8080/api/v1/tasks" `
  -Method POST `
  -ContentType "application/json" `
  -Body '{"title":"Test Task","description":"Testing","due_time":"2025-11-20T15:00:00Z"}'

# Get all tasks
Invoke-RestMethod -Uri "http://localhost:8080/api/v1/tasks" -Method GET
```

## 🔧 Configuration

### Environment Variables

Create a `.env` file (optional):
```bash
cp .env.example .env
```

Edit `.env`:
```env
SERVER_PORT=8080
SERVER_HOST=0.0.0.0
DB_DRIVER=sqlite3
DB_DSN=./gotasker.db
SEED_DATA=false
```

### Custom Port

```bash
# Windows (PowerShell)
$env:SERVER_PORT="8081"; go run cmd/server/main.go

# Linux/macOS
SERVER_PORT=8081 go run cmd/server/main.go
```

## 🐛 Troubleshooting

### Issue: "go: command not found"
**Solution**: Install Go from https://go.dev/dl/ and add it to your PATH

### Issue: "gcc: command not found" or CGO errors
**Solution**: Install a C compiler:
- Windows: Install TDM-GCC or MinGW
- macOS: Run `xcode-select --install`
- Linux: Run `sudo apt-get install build-essential`

### Issue: "port 8080 already in use"
**Solution**: Change the port or kill the process using port 8080
```bash
# Change port
SERVER_PORT=8081 go run cmd/server/main.go

# Or find and kill the process (Windows)
netstat -ano | findstr :8080
taskkill /PID <PID> /F
```

### Issue: "database is locked"
**Solution**: Ensure only one instance is running
```bash
# Delete the database and restart
rm gotasker.db
go run cmd/server/main.go
```

### Issue: Tests failing
**Solution**: Ensure all dependencies are installed
```bash
go mod download
go mod tidy
go test ./...
```

## 📚 Next Steps

1. ✅ Server is running on http://localhost:8080
2. ✅ Test the API endpoints
3. ✅ Check the logs to see reminder system in action
4. ✅ Explore the code in `internal/` directory
5. ✅ Read the comprehensive [README.md](README.md)
6. ✅ Modify and extend the application

## 🎯 Quick Commands Reference

```bash
# Development
go run cmd/server/main.go              # Run server
go test ./...                          # Run tests
go build -o bin/gotasker cmd/server    # Build binary

# With sample data
SEED_DATA=true go run cmd/server/main.go

# Docker
docker-compose up -d                   # Start with Docker
docker-compose down                    # Stop Docker

# Testing
go test -v ./...                       # Verbose tests
go test -race ./...                    # Race detection
go test -cover ./...                   # Coverage
```

## ✨ Success Indicators

You'll know everything is working when:
- ✅ Server starts without errors
- ✅ Health check returns `{"status":"healthy"}`
- ✅ You can create, read, update, and delete tasks
- ✅ Reminder logs appear when tasks are due
- ✅ All tests pass

## 📞 Getting Help

- Check [README.md](README.md) for detailed documentation
- Review [QUICKSTART.md](QUICKSTART.md) for quick reference
- See [PROJECT_SUMMARY.md](PROJECT_SUMMARY.md) for project overview

---

**Happy Coding! 🚀**

