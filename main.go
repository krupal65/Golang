package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"golang-crud-project/config"
	"golang-crud-project/routes"
)

func main() {
	// Database connection
	config.ConnectDB()

	// Gin router setup
	router := gin.Default()

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "OK",
			"message": "Server is running",
		})
	})

	// API routes
	routes.UserRoutes(router)

	// Server start
	log.Println("Server starting on port 8080...")
	if err := router.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
