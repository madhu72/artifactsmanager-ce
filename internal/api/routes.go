package api

import (
	"github.com/gin-gonic/gin"
	"github.com/madhu72/artifactsmanager-ce/internal/api/handlers"
	"github.com/madhu72/artifactsmanager-ce/internal/api/middleware"
	"github.com/madhu72/artifactsmanager-ce/pkg/utils"
)

func SetupRoutes(router *gin.Engine, config *utils.Config, authHandler *handlers.AuthHandler, artifactHandler *handlers.ArtifactHandler, permissionHandler *handlers.PermissionHandler, amendmentHandler *handlers.AmendmentHandler, groupHandler *handlers.GroupHandler, commentHandler *handlers.CommentHandler, reactionHandler *handlers.ReactionHandler, linkHandler *handlers.ShareableLinkHandler, artifactAccess gin.HandlerFunc) {
	// Apply global middleware
	router.Use(middleware.CORSMiddleware(config.CORS.AllowedOrigins))
	router.Use(middleware.LoggerMiddleware())

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Public shareable link routes (NO AUTH)
	router.GET("/share/:token", linkHandler.DownloadViaLink)
	router.GET("/share/:token/info", linkHandler.GetLinkInfo)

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

			// User routes
			protected.GET("/users/:id", authHandler.GetUser)

			// Artifact routes
			artifacts := protected.Group("/artifacts")
			artifacts.Use(artifactAccess)
			{
				artifacts.POST("", artifactHandler.CreateArtifact)
				artifacts.GET("", artifactHandler.GetArtifacts)
				artifacts.GET("/stats", artifactHandler.GetArtifactStats)
				artifacts.GET("/search", artifactHandler.SearchArtifactsAdvanced)
				artifacts.GET("/autocomplete", artifactHandler.AutoCompleteArtifacts)
				artifacts.GET("/search-stats", artifactHandler.GetSearchStats)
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
				artifacts.POST("/:id/share-by-email", permissionHandler.ShareArtifactByEmail)
				artifacts.POST("/:id/share-with-group", permissionHandler.ShareArtifactWithGroup)
				artifacts.GET("/:id/permissions", permissionHandler.GetArtifactPermissions)
				artifacts.DELETE("/:id/permissions/:user_id", permissionHandler.RevokePermission)
				artifacts.GET("/:id/check-permission", permissionHandler.CheckPermission)

				// Amendment routes
				artifacts.POST("/:id/amendments", amendmentHandler.ProposeAmendment)
				artifacts.GET("/:id/amendments", amendmentHandler.GetAmendments)
				artifacts.GET("/:id/amendments/:amendment_id", amendmentHandler.GetAmendment)
				artifacts.GET("/:id/amendments/:amendment_id/download", amendmentHandler.DownloadAmendment)
				artifacts.POST("/:id/amendments/:amendment_id/approve", amendmentHandler.ApproveAmendment)
				artifacts.POST("/:id/amendments/:amendment_id/reject", amendmentHandler.RejectAmendment)
				artifacts.DELETE("/:id/amendments/:amendment_id", amendmentHandler.DeleteAmendment)

				// Comment routes
				artifacts.POST("/:id/comments", commentHandler.CreateComment)
				artifacts.GET("/:id/comments", commentHandler.GetArtifactComments)
				artifacts.GET("/:id/comments/:comment_id", commentHandler.GetComment)
				artifacts.PUT("/:id/comments/:comment_id", commentHandler.UpdateComment)
				artifacts.DELETE("/:id/comments/:comment_id", commentHandler.DeleteComment)
				artifacts.GET("/:id/comments/:comment_id/replies", commentHandler.GetCommentReplies)

				// Reaction routes
				artifacts.POST("/:id/reactions", reactionHandler.AddReaction)
				artifacts.DELETE("/:id/reactions", reactionHandler.RemoveReaction)
				artifacts.GET("/:id/reactions", reactionHandler.GetArtifactReactionSummary)

				// Shareable link routes
				artifacts.POST("/:id/share-links", linkHandler.CreateLink)
				artifacts.GET("/:id/share-links", linkHandler.GetArtifactLinks)
			}

			// Group routes
			groups := protected.Group("/groups")
			{
				groups.POST("", groupHandler.CreateGroup)
				groups.GET("", groupHandler.GetUserGroups)
				groups.GET("/:id", groupHandler.GetGroup)
				groups.PUT("/:id", groupHandler.UpdateGroup)
				groups.DELETE("/:id", groupHandler.DeleteGroup)
				groups.POST("/:id/members", groupHandler.AddMember)
				groups.DELETE("/:id/members/:user_id", groupHandler.RemoveMember)
			}

			// Shared artifacts
			protected.GET("/shared", permissionHandler.GetSharedArtifacts)

			// Shareable link management
			protected.GET("/my-share-links", linkHandler.GetUserLinks)
			protected.POST("/share-links/:link_id/revoke", linkHandler.RevokeLink)
			protected.POST("/share-links/:link_id/reactivate", linkHandler.ReactivateLink)
			protected.DELETE("/share-links/:link_id", linkHandler.DeleteLink)
		}
	}
}
