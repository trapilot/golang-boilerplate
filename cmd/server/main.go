package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"go-web-app/internal/delivery/http/handler"
	"go-web-app/internal/delivery/http/middleware"
	"go-web-app/internal/domain/service"
	"go-web-app/pkg/config"
	"go-web-app/pkg/http"

	"github.com/gin-gonic/gin"
	_ "github.com/go-sql-driver/mysql"
)

var (
	configPath = flag.String("config", "configs/config.yaml", "Path to configuration file")
	version    = "1.0.0"
	buildTime  = "unknown"
	gitCommit  = "unknown"
)

// Handlers holds all handler instances
type Handlers struct {
	User   *handler.UserHandler
	Member *handler.MemberHandler
	// TODO: Add other handlers
}

func main() {
	flag.Parse()

	// Print version information
	fmt.Printf("Go Web App with DDD Architecture\n")
	fmt.Printf("Version: %s\n", version)
	fmt.Printf("Build Time: %s\n", buildTime)
	fmt.Printf("Git Commit: %s\n", gitCommit)
	fmt.Printf("Config Path: %s\n", *configPath)
	fmt.Println()

	// Load configuration
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Set version information in config
	cfg.App.Version = version
	cfg.App.BuildTime = buildTime
	cfg.App.GitCommit = gitCommit

	// Initialize server with all dependencies
	srv := http.NewServer(cfg).
		InitValidator().
		InitTranslator().
		InitCache().
		InitDatabase().
		InitEvents().
		InitMetrics().
		InitTracing().
		InitAuth()

	srv.SetupRoutes(func(router *gin.Engine) *gin.Engine {

		db, _ := srv.GetDB()
		cache, _ := srv.GetCache()
		authService, _ := srv.GetAuth()

		handlers := &Handlers{
			User: handler.NewUserHandler(
				service.NewUserService(db, cache, authService),
			),
			Member: handler.NewMemberHandler(
				service.NewMemberService(db, cache, authService),
			),
			// TODO: Initialize other handlers
		}

		// API routes
		v1 := router.Group("/api/v1")
		v1.Use(middleware.LoggingMiddleware())
		{
			// User routes
			users := v1.Group("/users")
			{
				users.POST("", handlers.User.CreateUser)
				// users.GET("", handlers.User.GetUsers)
				users.GET("/:id", handlers.User.GetUser)
				// users.PUT("/:id", handlers.User.UpdateUser)
				// users.DELETE("/:id", handlers.User.DeleteUser)
				// users.POST("/:id/change-password", handlers.User.ChangePassword)
				// users.POST("/:id/verify-email", handlers.User.VerifyEmail)
				// users.POST("/:id/verify-phone", handlers.User.VerifyPhone)
			}

			// Auth routes
			// auth := v1.Group("/auth")
			// {
			// 	auth.POST("/login", handlers.User.Login)
			// }

			// TODO: Add other domain routes (members, products, orders, etc.)
		}

		return router
	})

	// Start server
	ctx := context.Background()
	if err := srv.Start(ctx); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
