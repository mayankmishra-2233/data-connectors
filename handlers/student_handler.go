package handlers

import (
	"net/http"

	"data-connectors/models"

	"github.com/gin-gonic/gin"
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
			"error": "Invalid request data",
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
