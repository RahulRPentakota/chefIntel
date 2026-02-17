package main

import (
	"log"

	"github.com/gin-gonic/gin"
	"chefintel/backend/api"
	"chefintel/backend/config"
	"chefintel/backend/middleware"
)

func main() {
	// Load configuration
	config.LoadConfig()

	// Connect to database
	if err := config.ConnectDB(); err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer config.DisconnectDB()

	// Setup router
	r := gin.Default()

	// CORS middleware
	r.Use(middleware.CORSMiddleware())

	// Setup routes
	api.SetupRoutes(r)

	// Start server
	log.Printf("Server starting on port %s", config.AppConfig.Port)
	if err := r.Run(":" + config.AppConfig.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
