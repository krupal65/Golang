package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"golang-crud-project/config"
	"golang-crud-project/models"
)

// CreateUser - POST /users
func CreateUser(c *gin.Context) {
	var user models.User

	// Bind JSON to user struct
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Create user in database
	if err := config.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to create user",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "User created successfully",
		"data":    user,
	})
}

// GetAllUsers - GET /users
func GetAllUsers(c *gin.Context) {
	var users []models.User

	// Fetch all users from database
	if err := config.DB.Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to fetch users",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Users fetched successfully",
		"count":   len(users),
		"data":    users,
	})
}

// GetUserByID - GET /users/:id
func GetUserByID(c *gin.Context) {
	var user models.User
	id := c.Param("id")

	// Find user by ID
	if err := config.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "User not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "User fetched successfully",
		"data":    user,
	})
}

// UpdateUser - PUT /users/:id
func UpdateUser(c *gin.Context) {
	var user models.User
	id := c.Param("id")

	// Check if user exists
	if err := config.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "User not found",
		})
		return
	}

	// Bind updated data
	var updateData models.User
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Update user in database
	if err := config.DB.Model(&user).Updates(updateData).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to update user",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "User updated successfully",
		"data":    user,
	})
}

// DeleteUser - DELETE /users/:id
func DeleteUser(c *gin.Context) {
	var user models.User
	id := c.Param("id")

	// Check if user exists
	if err := config.DB.First(&user, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "User not found",
		})
		return
	}

	// Delete user from database
	if err := config.DB.Delete(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to delete user",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "User deleted successfully",
		"id":      id,
	})
}

// SearchUsers - GET /users/search?name=xyz
func SearchUsers(c *gin.Context) {
	var users []models.User
	name := c.Query("name")
	email := c.Query("email")
	city := c.Query("city")
	ageStr := c.Query("age")

	query := config.DB

	// Add filters based on query parameters
	if name != "" {
		query = query.Where("name ILIKE ?", "%"+name+"%")
	}
	if email != "" {
		query = query.Where("email ILIKE ?", "%"+email+"%")
	}
	if city != "" {
		query = query.Where("city ILIKE ?", "%"+city+"%")
	}
	if ageStr != "" {
		age, err := strconv.Atoi(ageStr)
		if err == nil {
			query = query.Where("age = ?", age)
		}
	}

	if err := query.Find(&users).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to search users",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Search completed",
		"count":   len(users),
		"data":    users,
	})
}
