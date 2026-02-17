package api

import (
	"chefintel/backend/handlers"
	"chefintel/backend/middleware"
	"chefintel/backend/models"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	// Auth routes (public)
	auth := r.Group("/api/auth")
	{
		auth.POST("/register", handlers.Register)
		auth.POST("/login", handlers.Login)
	}

	// Protected routes
	api := r.Group("/api")
	api.Use(middleware.AuthMiddleware())
	{
		// Order routes
		orders := api.Group("/orders")
		{
			orders.GET("", handlers.GetOrders)
			orders.GET("/:id", handlers.GetOrder)
			orders.POST("", middleware.RoleMiddleware(models.RoleFrontDesk, models.RoleAdmin), handlers.CreateOrder)
			orders.PUT("/:id", handlers.UpdateOrder)
		}

		// KOT routes (kitchen)
		kots := api.Group("/kots")
		kots.Use(middleware.RoleMiddleware(models.RoleKitchen, models.RoleAdmin))
		{
			kots.GET("", handlers.GetKOTs)
			kots.GET("/:id", handlers.GetKOT)
			kots.PUT("/:id/status", handlers.UpdateKOTStatus)
		}
	}
}
