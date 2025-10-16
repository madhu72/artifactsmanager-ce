package api

import (
	"github.com/gin-gonic/gin"
	"github.com/madhu72/artifactsmanager/internal/api/handlers"
	"github.com/madhu72/artifactsmanager/internal/api/middleware"
	"github.com/madhu72/artifactsmanager/pkg/utils"
)

func SetupRoutes(router *gin.Engine, config *utils.Config, authHandler *handlers.AuthHandler, artifactHandler *handlers.ArtifactHandler, permissionHandler *handlers.PermissionHandler, amendmentHandler *handlers.AmendmentHandler) {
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

			// Artifact routes
			artifacts := protected.Group("/artifacts")
			{
				artifacts.POST("", artifactHandler.CreateArtifact)
				artifacts.GET("", artifactHandler.GetArtifacts)
				artifacts.GET("/stats", artifactHandler.GetArtifactStats)
				artifacts.GET("/:id", artifactHandler.GetArtifact)
				artifacts.PUT("/:id", artifactHandler.UpdateArtifact)
				artifacts.DELETE("/:id", artifactHandler.DeleteArtifact)
				artifacts.PUT("/:id/metadata", artifactHandler.UpdateArtifactMetadata)
				artifacts.GET("/:id/download", artifactHandler.DownloadArtifact)

				// Version and history routes
				artifacts.GET("/:id/history", artifactHandler.GetArtifactHistory)
				artifacts.GET("/:id/version/:version", artifactHandler.GetArtifactVersion)
				artifacts.GET("/:id/verify", artifactHandler.VerifyArtifact)

				// Blockchain routes
				artifacts.GET("/:id/chain", artifactHandler.GetArtifactChain)
				artifacts.GET("/:id/chain/validate", artifactHandler.ValidateArtifactChain)
				artifacts.GET("/:id/chain/diagnostics", artifactHandler.GetChainDiagnostics)

				// Permission/Sharing routes
				artifacts.POST("/:id/share", permissionHandler.ShareArtifact)
				artifacts.GET("/:id/permissions", permissionHandler.GetArtifactPermissions)
				artifacts.DELETE("/:id/permissions/:user_id", permissionHandler.RevokePermission)
				artifacts.GET("/:id/check-permission", permissionHandler.CheckPermission)

				// Amendment routes
				artifacts.POST("/:id/amendments", amendmentHandler.ProposeAmendment)
				artifacts.GET("/:id/amendments", amendmentHandler.GetAmendments)
				artifacts.GET("/:id/amendments/:amendment_id", amendmentHandler.GetAmendment)
				artifacts.POST("/:id/amendments/:amendment_id/approve", amendmentHandler.ApproveAmendment)
				artifacts.POST("/:id/amendments/:amendment_id/reject", amendmentHandler.RejectAmendment)
				artifacts.DELETE("/:id/amendments/:amendment_id", amendmentHandler.DeleteAmendment)
			}

			// Shared artifacts
			protected.GET("/shared", permissionHandler.GetSharedArtifacts)
		}
	}
}
