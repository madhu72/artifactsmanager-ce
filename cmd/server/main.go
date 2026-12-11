package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/madhu72/artifactsmanager-ce/internal/api"
	"github.com/madhu72/artifactsmanager-ce/internal/api/handlers"
	"github.com/madhu72/artifactsmanager-ce/internal/api/middleware"
	"github.com/madhu72/artifactsmanager-ce/internal/db"
	"github.com/madhu72/artifactsmanager-ce/internal/db/repositories"
	"github.com/madhu72/artifactsmanager-ce/internal/services"
	"github.com/madhu72/artifactsmanager-ce/internal/storage"
	"github.com/madhu72/artifactsmanager-ce/pkg/utils"
)

func main() {
	// Load configuration
	config, err := utils.LoadConfig("configs/config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize BadgerDB
	badgerDB, err := db.NewBadgerDB(config.Database.BadgerPath)
	if err != nil {
		log.Fatalf("Failed to initialize BadgerDB: %v", err)
	}
	defer badgerDB.Close()

	log.Println("Database connection established")

	// Create data directories
	if err := os.MkdirAll(config.Storage.FilePath, 0755); err != nil {
		log.Fatalf("Failed to create storage directory: %v", err)
	}

	// Initialize repositories
	userRepo := repositories.NewUserRepository(badgerDB)
	artifactRepo := repositories.NewArtifactRepository(badgerDB)
	blockchainRepo := repositories.NewBlockchainRepository(badgerDB)
	permissionRepo := repositories.NewPermissionRepository(badgerDB)
	amendmentRepo := repositories.NewAmendmentRepository(badgerDB)
	groupRepo := repositories.NewGroupRepository(badgerDB)
	commentRepo := repositories.NewCommentRepository(badgerDB)
	reactionRepo := repositories.NewReactionRepository(badgerDB)
	shareLinkRepo := repositories.NewShareableLinkRepository(badgerDB)

	// Initialize file storage
	fileStorage, err := storage.NewFileStorage(config.Storage.FilePath, config.Storage.MaxFileSizeMB)
	if err != nil {
		log.Fatalf("Failed to initialize file storage: %v", err)
	}
	log.Println("File storage initialized")

	// Initialize search service
	searchService, err := services.NewSearchService(config.Search.IndexPath)
	if err != nil {
		log.Fatalf("Failed to initialize search service: %v", err)
	}
	defer searchService.Close()
	log.Println("Search index initialized")

	// Get JWT durations
	tokenDuration, err := config.JWT.GetExpirationDuration()
	if err != nil {
		log.Fatalf("Invalid JWT expiration: %v", err)
	}

	refreshDuration, err := config.JWT.GetRefreshExpirationDuration()
	if err != nil {
		log.Fatalf("Invalid refresh token expiration: %v", err)
	}

	// Initialize services
	authService := services.NewAuthService(userRepo, config.JWT.Secret, tokenDuration, refreshDuration)
	blockchainService := services.NewBlockchainService(blockchainRepo, config.Blockchain.Difficulty)
	artifactService := services.NewArtifactService(artifactRepo, blockchainService, fileStorage, searchService)
	permissionService := services.NewPermissionService(permissionRepo, artifactRepo, blockchainService, groupRepo)
	amendmentService := services.NewAmendmentService(amendmentRepo, artifactRepo, fileStorage, blockchainService, permissionService)
	groupService := services.NewGroupService(groupRepo, userRepo)
	commentService := services.NewCommentService(commentRepo, userRepo)
	reactionService := services.NewReactionService(reactionRepo)
	shareLinkService := services.NewShareableLinkService(shareLinkRepo, artifactRepo, amendmentRepo, permissionService)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService)
	artifactHandler := handlers.NewArtifactHandler(artifactService, blockchainService, searchService)
	permissionHandler := handlers.NewPermissionHandler(permissionService, userRepo)
	amendmentHandler := handlers.NewAmendmentHandler(amendmentService)
	groupHandler := handlers.NewGroupHandler(groupService, userRepo)
	commentHandler := handlers.NewCommentHandler(commentService)
	reactionHandler := handlers.NewReactionHandler(reactionService)
	shareLinkHandler := handlers.NewShareableLinkHandler(shareLinkService)

	// Setup Gin router
	if config.Server.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	// Setup routes
	artifactAccess := middleware.ArtifactAccessMiddleware(permissionService, artifactRepo, amendmentRepo, commentRepo)
	api.SetupRoutes(router, config, authHandler, artifactHandler, permissionHandler, amendmentHandler, groupHandler, commentHandler, reactionHandler, shareLinkHandler, artifactAccess)

	// Start server
	serverAddr := config.Server.Host + ":" + config.Server.Port
	log.Printf("Server starting on %s", serverAddr)

	// Graceful shutdown
	go func() {
		if err := router.Run(serverAddr); err != nil {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")
	log.Println("Server exited")
}
