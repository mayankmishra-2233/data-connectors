package handlers

import (
	"net/http"

	"data-connectors/models"

	"github.com/gin-gonic/gin"

	"strconv"
)

// In-memory storage for students (in production, use a database)
var students []models.Student
var nextID = 1

// AddStudent handles POST /api/students
// This endpoint adds a new student to the list
func AddStudent(c *gin.Context) {
	var newStudent models.Student

	// Bind JSON request body to Student struct
	if err := c.ShouldBindJSON(&newStudent); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request data",
			"details": err.Error(),
		})
		return
	}

	// Assign ID to the new student
	newStudent.ID = nextID
	nextID++

	// Add student to the list
	students = append(students, newStudent)

	// Return success response
	c.JSON(http.StatusCreated, gin.H{
		"message": "Student added successfully",
		"student": newStudent,
	})
}

// GetStudents handles GET /api/students
// This endpoint returns the list of all students
func GetStudents(c *gin.Context) {
	// Return the list of students
	c.JSON(http.StatusOK, gin.H{
		"count":    len(students),
		"students": students,
	})
}

func UpdateStudent(c *gin.Context) {
	// 1. Get the ID from the URL parameters
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid student ID format",
		})
		return
	}

	// 2. Bind the incoming JSON to a map for a partial update (PATCH)
	var updateData map[string]interface{}
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request data",
			"details": err.Error(),
		})
		return
	}

	// 3. Find the student in the slice and update only the provided fields
	for i, student := range students { // students is the in-memory slice
		if student.ID == id {
			// Apply partial updates if the keys exist in the JSON
			if name, ok := updateData["name"].(string); ok {
				students[i].Name = name
			}
			if email, ok := updateData["email"].(string); ok {
				students[i].Email = email
			}
			// JSON numbers decode to float64 in Go maps by default
			if age, ok := updateData["age"].(float64); ok {
				students[i].Age = int(age)
			}

			c.JSON(http.StatusOK, gin.H{
				"message": "Student updated successfully",
				"student": students[i],
			})
			return
		}
	}

	// 4. If the loop finishes without finding the ID, return a 404
	c.JSON(http.StatusNotFound, gin.H{
		"error": "Student not found",
	})
}
