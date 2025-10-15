package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/madhu72/artifactsmanager/internal/api"
	"github.com/madhu72/artifactsmanager/internal/api/handlers"
	"github.com/madhu72/artifactsmanager/internal/db"
	"github.com/madhu72/artifactsmanager/internal/db/repositories"
	"github.com/madhu72/artifactsmanager/internal/services"
	"github.com/madhu72/artifactsmanager/pkg/utils"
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
	// artifactRepo := repositories.NewArtifactRepository(badgerDB)
	// blockchainRepo := repositories.NewBlockchainRepository(badgerDB)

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

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService)

	// Setup Gin router
	if config.Server.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.Default()

	// Setup routes
	api.SetupRoutes(router, config, authHandler)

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
