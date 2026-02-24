# API Testing Guide - Ready to Use Commands

This file contains ready-to-use curl commands and Postman configurations for testing all APIs.

## 🚀 Prerequisites

1. Make sure the server is running:
   ```bash
   go run main.go
   ```

2. Server should be accessible at: `http://localhost:8080`

---

## 📋 API Endpoints

### 1. Health Check

**Endpoint:** `GET /health`

**cURL Command (Windows PowerShell):**
```powershell
curl http://localhost:8080/health
```

**cURL Command (Linux/Mac/Git Bash):**
```bash
curl http://localhost:8080/health
```

**Postman Configuration:**
- Method: `GET`
- URL: `http://localhost:8080/health`
- Headers: None
- Body: None

**Expected Response:**
```json
{
  "status": "ok"
}
```

---

### 2. Add Student

**Endpoint:** `POST /api/students`

**cURL Command (Windows PowerShell):**
```powershell
curl -X POST http://localhost:8080/api/students -H "Content-Type: application/json" -d "{\"name\":\"John Doe\",\"email\":\"john@example.com\",\"age\":20}"
```

**cURL Command (Windows CMD):**
```cmd
curl -X POST http://localhost:8080/api/students -H "Content-Type: application/json" -d "{\"name\":\"John Doe\",\"email\":\"john@example.com\",\"age\":20}"
```

**cURL Command (Linux/Mac/Git Bash):**
```bash
curl -X POST http://localhost:8080/api/students \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe","email":"john@example.com","age":20}'
```

**Postman Configuration:**
- Method: `POST`
- URL: `http://localhost:8080/api/students`
- Headers:
  - `Content-Type: application/json`
- Body (raw JSON):
  ```json
  {
    "name": "John Doe",
    "email": "john@example.com",
    "age": 20
  }
  ```

**Expected Response (201 Created):**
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

**More Examples:**

Add another student:
```powershell
curl -X POST http://localhost:8080/api/students -H "Content-Type: application/json" -d "{\"name\":\"Jane Smith\",\"email\":\"jane@example.com\",\"age\":22}"
```

Add student with different data:
```powershell
curl -X POST http://localhost:8080/api/students -H "Content-Type: application/json" -d "{\"name\":\"Alice Johnson\",\"email\":\"alice@example.com\",\"age\":19}"
```

---

### 3. Get All Students

**Endpoint:** `GET /api/students`

**cURL Command (Windows PowerShell/CMD):**
```powershell
curl http://localhost:8080/api/students
```

**cURL Command (Linux/Mac/Git Bash):**
```bash
curl http://localhost:8080/api/students
```

**Postman Configuration:**
- Method: `GET`
- URL: `http://localhost:8080/api/students`
- Headers: None
- Body: None

**Expected Response (200 OK):**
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

---

## 🧪 Complete Test Sequence

Run these commands in order to test the complete API flow:

### For Windows PowerShell:

```powershell
# Step 1: Check server health
curl http://localhost:8080/health

# Step 2: Add first student
curl -X POST http://localhost:8080/api/students -H "Content-Type: application/json" -d "{\"name\":\"John Doe\",\"email\":\"john@example.com\",\"age\":20}"

# Step 3: Add second student
curl -X POST http://localhost:8080/api/students -H "Content-Type: application/json" -d "{\"name\":\"Jane Smith\",\"email\":\"jane@example.com\",\"age\":22}"

# Step 4: Add third student
curl -X POST http://localhost:8080/api/students -H "Content-Type: application/json" -d "{\"name\":\"Bob Wilson\",\"email\":\"bob@example.com\",\"age\":21}"

# Step 5: Get all students
curl http://localhost:8080/api/students
```

### For Linux/Mac/Git Bash:

```bash
# Step 1: Check server health
curl http://localhost:8080/health

# Step 2: Add first student
curl -X POST http://localhost:8080/api/students \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe","email":"john@example.com","age":20}'

# Step 3: Add second student
curl -X POST http://localhost:8080/api/students \
  -H "Content-Type: application/json" \
  -d '{"name":"Jane Smith","email":"jane@example.com","age":22}'

# Step 4: Add third student
curl -X POST http://localhost:8080/api/students \
  -H "Content-Type: application/json" \
  -d '{"name":"Bob Wilson","email":"bob@example.com","age":21}'

# Step 5: Get all students
curl http://localhost:8080/api/students
```

---

## 🐛 Testing Error Cases

### Test Missing Required Fields

**cURL (Windows PowerShell):**
```powershell
# Missing name field
curl -X POST http://localhost:8080/api/students -H "Content-Type: application/json" -d "{\"email\":\"test@example.com\",\"age\":20}"

# Missing email field
curl -X POST http://localhost:8080/api/students -H "Content-Type: application/json" -d "{\"name\":\"Test User\",\"age\":20}"

# Missing age field
curl -X POST http://localhost:8080/api/students -H "Content-Type: application/json" -d "{\"name\":\"Test User\",\"email\":\"test@example.com\"}"
```

**Expected Response (400 Bad Request):**
```json
{
  "error": "Invalid request data",
  "details": "Key: 'Student.Name' Error:Field validation for 'Name' failed on the 'required' tag"
}
```

### Test Invalid JSON

**cURL (Windows PowerShell):**
```powershell
curl -X POST http://localhost:8080/api/students -H "Content-Type: application/json" -d "{\"name\":\"Test\""
```

**Expected Response:** Error about invalid JSON format

---

## 📝 Postman Collection JSON

You can import this JSON into Postman to get all requests pre-configured:

```json
{
  "info": {
    "name": "Student Management API",
    "schema": "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"
  },
  "item": [
    {
      "name": "Health Check",
      "request": {
        "method": "GET",
        "header": [],
        "url": {
          "raw": "http://localhost:8080/health",
          "protocol": "http",
          "host": ["localhost"],
          "port": "8080",
          "path": ["health"]
        }
      }
    },
    {
      "name": "Add Student",
      "request": {
        "method": "POST",
        "header": [
          {
            "key": "Content-Type",
            "value": "application/json"
          }
        ],
        "body": {
          "mode": "raw",
          "raw": "{\n  \"name\": \"John Doe\",\n  \"email\": \"john@example.com\",\n  \"age\": 20\n}"
        },
        "url": {
          "raw": "http://localhost:8080/api/students",
          "protocol": "http",
          "host": ["localhost"],
          "port": "8080",
          "path": ["api", "students"]
        }
      }
    },
    {
      "name": "Get All Students",
      "request": {
        "method": "GET",
        "header": [],
        "url": {
          "raw": "http://localhost:8080/api/students",
          "protocol": "http",
          "host": ["localhost"],
          "port": "8080",
          "path": ["api", "students"]
        }
      }
    }
  ]
}
```

**To import in Postman:**
1. Open Postman
2. Click "Import" button
3. Select "Raw text"
4. Paste the JSON above
5. Click "Import"

---

## 💡 Tips

1. **Pretty Print JSON Response:**
   - Add `| ConvertFrom-Json` in PowerShell to format JSON
   - Example: `curl http://localhost:8080/api/students | ConvertFrom-Json`

2. **Save Response to File:**
   ```powershell
   curl http://localhost:8080/api/students -o response.json
   ```

3. **Verbose Output (see headers):**
   ```powershell
   curl -v http://localhost:8080/api/students
   ```

4. **Using Invoke-WebRequest (PowerShell alternative):**
   ```powershell
   Invoke-WebRequest -Uri http://localhost:8080/api/students -Method GET | Select-Object -ExpandProperty Content
   ```

---

## ✅ Success Checklist

- [ ] Health check endpoint returns `{"status":"ok"}`
- [ ] Can add a student successfully (returns 201)
- [ ] Can retrieve all students (returns 200)
- [ ] Student ID is auto-incremented
- [ ] Missing required fields return 400 error
- [ ] Invalid JSON returns appropriate error

---

**Happy Testing! 🎉**
