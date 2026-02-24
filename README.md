# Go Gin Framework - Student Management API

A clean and well-structured Go project using the Gin web framework. This project demonstrates how to build RESTful APIs with proper project organization.

## 📁 Project Structure

```
data-connectors/
│
├── main.go                 # Application entry point
├── go.mod                  # Go module file (dependencies)
├── go.sum                  # Dependency checksums (auto-generated)
│
├── models/                 # Data models/structures
│   └── student.go         # Student data model
│
├── handlers/               # API request handlers (business logic)
│   └── student_handler.go # Student-related API handlers
│
├── routes/                 # Route definitions
│   └── routes.go          # All API routes configuration
│
└── README.md              # This file
```

## 📂 Folder Structure Explained

### `main.go`
- **Purpose**: Entry point of the application
- **What it does**: 
  - Initializes the Gin router
  - Sets up all routes
  - Starts the HTTP server
- **Why here**: This is the standard location for the main entry point in Go projects

### `models/` folder
- **Purpose**: Contains data structures/models
- **What goes here**: 
  - Struct definitions (like Student, User, Product, etc.)
  - Data validation tags
  - Model-related constants
- **Why separate**: Keeps data structures organized and reusable across the application

### `handlers/` folder
- **Purpose**: Contains API request handlers (controller logic)
- **What goes here**: 
  - Functions that handle HTTP requests
  - Business logic for processing requests
  - Response formatting
- **Why separate**: Separates routing from business logic, making code more maintainable

### `routes/` folder
- **Purpose**: Defines all API endpoints and their mappings
- **What goes here**: 
  - Route definitions
  - URL path configurations
  - HTTP method mappings (GET, POST, PUT, DELETE, etc.)
- **Why separate**: Centralizes all routing logic, making it easy to see all available endpoints

## 🚀 Getting Started

### Prerequisites
- Go 1.21 or higher installed on your system
- Basic knowledge of Go programming

### Installation Steps

1. **Clone or navigate to the project directory**
   ```bash
   cd data-connectors
   ```

2. **Initialize Go module** (if not already done)
   ```bash
   go mod init data-connectors
   ```

3. **Install dependencies**
   ```bash
   go mod tidy
   ```
   This command will download the Gin framework and other dependencies.

4. **Run the application**
   ```bash
   go run main.go
   ```

5. **Server will start on** `http://localhost:8080`

## 📡 API Endpoints

### 1. Add Student
- **Method**: `POST`
- **URL**: `http://localhost:8080/api/students`
- **Request Body**:
  ```json
  {
    "name": "John Doe",
    "email": "john@example.com",
    "age": 20
  }
  ```
- **Response** (201 Created):
  ```json
  {
    "message": "Student added successfully",
    "student": {
      "id": 1,
      "name": "John Doe",
      "email": "john@example.com",
      "age": 20
    }
  }
  ```

### 2. Get Students List
- **Method**: `GET`
- **URL**: `http://localhost:8080/api/students`
- **Response** (200 OK):
  ```json
  {
    "count": 2,
    "students": [
      {
        "id": 1,
        "name": "John Doe",
        "email": "john@example.com",
        "age": 20
      },
      {
        "id": 2,
        "name": "Jane Smith",
        "email": "jane@example.com",
        "age": 22
      }
    ]
  }
  ```

### 3. Health Check
- **Method**: `GET`
- **URL**: `http://localhost:8080/health`
- **Response** (200 OK):
  ```json
  {
    "status": "ok"
  }
  ```

## 🧪 Testing the APIs

### Using cURL (Command Line)

#### 1. Add a Student (POST)

**For Windows PowerShell:**
```powershell
curl -X POST http://localhost:8080/api/students -H "Content-Type: application/json" -d "{\"name\":\"John Doe\",\"email\":\"john@example.com\",\"age\":20}"
```

**For Windows CMD:**
```cmd
curl -X POST http://localhost:8080/api/students -H "Content-Type: application/json" -d "{\"name\":\"John Doe\",\"email\":\"john@example.com\",\"age\":20}"
```

**For Linux/Mac/Git Bash:**
```bash
curl -X POST http://localhost:8080/api/students \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe","email":"john@example.com","age":20}'
```

**Expected Response:**
```json
{
  "message": "Student added successfully",
  "student": {
    "id": 1,
    "name": "John Doe",
    "email": "john@example.com",
    "age": 20
  }
}
```

#### 2. Get All Students (GET)

**For Windows PowerShell/CMD:**
```powershell
curl http://localhost:8080/api/students
```

**For Linux/Mac/Git Bash:**
```bash
curl http://localhost:8080/api/students
```

**Expected Response:**
```json
{
  "count": 1,
  "students": [
    {
      "id": 1,
      "name": "John Doe",
      "email": "john@example.com",
      "age": 20
    }
  ]
}
```

#### 3. Health Check (GET)

**For Windows PowerShell/CMD:**
```powershell
curl http://localhost:8080/health
```

**For Linux/Mac/Git Bash:**
```bash
curl http://localhost:8080/health
```

**Expected Response:**
```json
{
  "status": "ok"
}
```

### Using Postman

1. **Create a new request for Add Student:**
   - Method: `POST`
   - URL: `http://localhost:8080/api/students`
   - Headers: 
     - Key: `Content-Type`
     - Value: `application/json`
   - Body (raw JSON):
     ```json
     {
       "name": "John Doe",
       "email": "john@example.com",
       "age": 20
     }
     ```

2. **Create a new request for Get Students:**
   - Method: `GET`
   - URL: `http://localhost:8080/api/students`
   - No body required

3. **Create a new request for Health Check:**
   - Method: `GET`
   - URL: `http://localhost:8080/health`
   - No body required

### Using Thunder Client (VS Code Extension)

1. Install Thunder Client extension in VS Code
2. Create new requests following the same configuration as Postman above
3. Save requests in a collection for easy testing

### Quick Test Sequence

Run these commands in order to test the complete flow:

```bash
# 1. Check if server is running
curl http://localhost:8080/health

# 2. Add first student
curl -X POST http://localhost:8080/api/students -H "Content-Type: application/json" -d "{\"name\":\"John Doe\",\"email\":\"john@example.com\",\"age\":20}"

# 3. Add second student
curl -X POST http://localhost:8080/api/students -H "Content-Type: application/json" -d "{\"name\":\"Jane Smith\",\"email\":\"jane@example.com\",\"age\":22}"

# 4. Get all students
curl http://localhost:8080/api/students
```

> **Note:** For Windows PowerShell, use double quotes and escape inner quotes with backslash. For Windows CMD, use double quotes and escape with backslash. For Linux/Mac, use single quotes for the JSON body.

## 📝 How to Extend This Project

### Adding a New API Endpoint

1. **Add handler function** in `handlers/student_handler.go`:
   ```go
   func GetStudentByID(c *gin.Context) {
       // Your logic here
   }
   ```

2. **Add route** in `routes/routes.go`:
   ```go
   students.GET("/:id", handlers.GetStudentByID)
   ```

### Adding a New Model

1. Create a new file in `models/` folder, e.g., `models/course.go`
2. Define your struct with JSON tags
3. Use it in your handlers

### Adding a New Feature (e.g., Courses)

1. Create `models/course.go` - define Course struct
2. Create `handlers/course_handler.go` - add course handlers
3. Add routes in `routes/routes.go` - create `/api/courses` routes

## 🏗️ Project Architecture

```
Request Flow:
Client → Router (routes/) → Handler (handlers/) → Model (models/) → Response
```

1. **Client** sends HTTP request
2. **Router** (`routes/routes.go`) matches the URL and method
3. **Handler** (`handlers/`) processes the request, uses models
4. **Model** (`models/`) defines data structure
5. **Handler** sends JSON response back to client

## 🔧 Common Go Commands

```bash
# Run the application
go run main.go

# Build executable
go build -o app.exe

# Run executable
./app.exe

# Download dependencies
go mod download

# Clean dependencies
go mod tidy

# Run tests (if you have test files)
go test ./...

# Format code
go fmt ./...

# Check for issues
go vet ./...
```

## 📚 Key Concepts for Beginners

### Why This Structure?

1. **Separation of Concerns**: Each folder has a specific purpose
   - Models = Data
   - Handlers = Logic
   - Routes = Configuration

2. **Maintainability**: Easy to find and modify code
   - Need to change a route? Go to `routes/`
   - Need to change business logic? Go to `handlers/`
   - Need to change data structure? Go to `models/`

3. **Scalability**: Easy to add new features
   - Add new models, handlers, and routes following the same pattern

### Go Module System

- `go.mod`: Defines your project module name and dependencies
- `go.sum`: Ensures dependency integrity (auto-generated)
- Always run `go mod tidy` after adding new imports

### Gin Framework Basics

- **Router**: Maps URLs to handler functions
- **Context**: Contains request/response data
- **Groups**: Organize related routes (like `/api/students`)

## 🎯 Next Steps

To make this production-ready, consider adding:

1. **Database Integration**: Replace in-memory storage with a database (PostgreSQL, MySQL, etc.)
2. **Error Handling**: More robust error handling and logging
3. **Validation**: Enhanced input validation
4. **Authentication**: JWT or OAuth for securing APIs
5. **Testing**: Unit tests and integration tests
6. **Configuration**: Environment variables for settings
7. **Middleware**: CORS, logging, rate limiting

## 📖 Resources

- [Go Official Documentation](https://go.dev/doc/)
- [Gin Framework Documentation](https://gin-gonic.com/docs/)
- [Go by Example](https://gobyexample.com/)

## 🤝 Contributing

Feel free to extend this project and add more features following the same clean structure!

---

**Happy Coding! 🚀**
