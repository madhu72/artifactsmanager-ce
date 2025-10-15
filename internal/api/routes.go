package api

import (
	"github.com/gin-gonic/gin"
	"github.com/madhu72/artifactsmanager/internal/api/handlers"
	"github.com/madhu72/artifactsmanager/internal/api/middleware"
	"github.com/madhu72/artifactsmanager/pkg/utils"
)

func SetupRoutes(router *gin.Engine, config *utils.Config, authHandler *handlers.AuthHandler) {
	// Apply global middleware
	router.Use(middleware.CORSMiddleware(config.CORS.AllowedOrigins))
	router.Use(middleware.LoggerMiddleware())

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// API v1
	v1 := router.Group("/api/v1")
	{
		// Auth routes (public)
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/refresh", authHandler.RefreshToken)
		}

		// Protected routes
		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware(config.JWT.Secret))
		{
			// User profile routes
			protected.GET("/auth/me", authHandler.GetMe)
			protected.PUT("/auth/profile", authHandler.UpdateProfile)
			protected.POST("/auth/change-password", authHandler.ChangePassword)

			// Artifact routes (to be implemented in Phase 2)
			// artifacts := protected.Group("/artifacts")
			// {
			// 	artifacts.POST("", artifactHandler.Create)
			// 	artifacts.GET("", artifactHandler.List)
			// 	artifacts.GET("/:id", artifactHandler.Get)
			// 	// ... more routes
			// }
		}
	}
}
