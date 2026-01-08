package main

import (
	"approval-system/internal/config"
	"approval-system/internal/handler"
	"approval-system/internal/middleware"
	"approval-system/internal/repository"
	"approval-system/internal/router"
	"approval-system/internal/service"
	"approval-system/pkg/database"
	"approval-system/pkg/redis"
	"log"
	"os"
	"os/signal"
	"syscall"

	_ "approval-system/docs"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	fiberSwagger "github.com/swaggo/fiber-swagger"
)

// @title Workflow Approval System API
// @version 1.0
// @description REST API for managing workflow approval system with concurrency handling
// @termsOfService http://swagger.io/terms/

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:3000
// @BasePath /api/v1
// @schemes http https
func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize database
	db, err := database.NewPostgresDB(&cfg.Database)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer database.Close(db)

	// Initialize Redis
	redisClient, err := redis.NewRedisClient(&cfg.Redis)
	if err != nil {
		log.Fatalf("failed to connect to redis: %v", err)
	}
	defer redisClient.Close()

	// Initialize repositories
	workflowRepo := repository.NewWorkflowRepository(db)
	requestRepo := repository.NewRequestRepository(db)
	idempotencyRepo := repository.NewIdempotencyRepository(redisClient)

	// Initialize services
	workflowService := service.NewWorkflowService(workflowRepo)
	approvalService := service.NewApprovalService(requestRepo, workflowRepo)

	// Initialize handlers
	workflowHandler := handler.NewWorkflowHandler(workflowService)
	requestHandler := handler.NewRequestHandler(approvalService)

	// Initialize middleware
	idempotencyMiddleware := middleware.NewIdempotencyMiddleware(idempotencyRepo, cfg.Redis.IdempotencyTTL)

	// Initialize app
	app := fiber.New(fiber.Config{
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		ErrorHandler: customErrorHandler,
	})

	// Global middleware
	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New())

	// Swagger route
	app.Get("/swagger/*", fiberSwagger.WrapHandler)

	// Health check
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"service": "approval-system-system",
		})
	})

	// Setup routes
	r := router.NewRouter(workflowHandler, requestHandler, idempotencyMiddleware)
	r.Setup(app)

	// Graceful shutdown
	go func() {
		if err := app.Listen(":" + cfg.Server.Port); err != nil {
			log.Fatalf("failed to start server: %v", err)
		}
	}()

	log.Printf("server started on port %s", cfg.Server.Port)

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("shutting down server...")
	if err := app.Shutdown(); err != nil {
		log.Fatalf("failed to shutdown server: %v", err)
	}

	log.Println("server stopped")
}

func customErrorHandler(c *fiber.Ctx, err error) error {
	code := fiber.StatusInternalServerError
	message := "internal server error"

	if e, ok := err.(*fiber.Error); ok {
		code = e.Code
		message = e.Message
	}

	return c.Status(code).JSON(fiber.Map{
		"success": false,
		"error": fiber.Map{
			"code":    code,
			"message": message,
		},
	})
}
