package routes

import (
	"github.com/gin-gonic/gin"
	"golang-crud-project/controllers"
)

func UserRoutes(router *gin.Engine) {
	// User CRUD routes
	userGroup := router.Group("/api/v1/users")
	{
		userGroup.POST("", controllers.CreateUser)           // Create user
		userGroup.GET("", controllers.GetAllUsers)           // Get all users
		userGroup.GET("/search", controllers.SearchUsers)    // Search users
		userGroup.GET("/:id", controllers.GetUserByID)       // Get user by ID
		userGroup.PUT("/:id", controllers.UpdateUser)        // Update user
		userGroup.DELETE("/:id", controllers.DeleteUser)     // Delete user
	}
}
