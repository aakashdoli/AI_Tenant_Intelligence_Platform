package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/tenantiq/backend/internal/config"
	"github.com/tenantiq/backend/internal/database"
	"github.com/tenantiq/backend/internal/handlers"
	"github.com/tenantiq/backend/internal/models"
	"github.com/tenantiq/backend/internal/repositories"
	"github.com/tenantiq/backend/internal/services"
	"github.com/tenantiq/backend/middleware"
	"github.com/tenantiq/backend/routes"
	"go.uber.org/zap"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic("configuration error: " + err.Error())
	}

	var log *zap.Logger
	if cfg.Server.Mode == "production" {
		log, _ = zap.NewProduction()
	} else {
		log, _ = zap.NewDevelopment()
	}
	defer log.Sync() //nolint:errcheck

	gin.SetMode(cfg.Server.Mode)

	// ── Databases ────────────────────────────────────────────────
	db, err := database.NewPostgres(cfg)
	if err != nil {
		log.Fatal("PostgreSQL connection failed", zap.Error(err))
	}

	redisClient, err := database.NewRedis(cfg)
	if err != nil {
		log.Fatal("Redis connection failed", zap.Error(err))
	}

	// ── Migrations ───────────────────────────────────────────────
	if err := db.AutoMigrate(
		&models.Tenant{},
		&models.User{},
		&models.Document{},
		&models.Chat{},
		&models.Message{},
	); err != nil {
		log.Fatal("Auto-migration failed", zap.Error(err))
	}

	// ── Repositories ─────────────────────────────────────────────
	userRepo := repositories.NewUserRepository(db)
	chatRepo := repositories.NewChatRepository(db)
	docRepo := repositories.NewDocumentRepository(db)

	// ── Services ─────────────────────────────────────────────────
	authSvc := services.NewAuthService(userRepo, cfg, log)
	aiClient := services.NewAIClient(cfg, log)
	chatSvc := services.NewChatService(chatRepo, redisClient, aiClient, cfg, log)
	docSvc := services.NewDocumentService(docRepo, aiClient, cfg, log)

	// ── Handlers ─────────────────────────────────────────────────
	authHandler := handlers.NewAuthHandler(authSvc, log)
	chatHandler := handlers.NewChatHandler(chatSvc, log)
	docHandler := handlers.NewDocumentHandler(docSvc, log)
	healthHandler := handlers.NewHealthHandler(db, redisClient, log)
	metricsHandler := handlers.NewMetricsHandler(chatRepo, docRepo, log)

	// ── Middleware ────────────────────────────────────────────────
	authMiddleware := middleware.NewAuthMiddleware(authSvc, log)
	rateLimiter := middleware.NewRateLimiter(cfg)
	requestID := middleware.NewRequestID()
	logger := middleware.NewLogger(log)
	cors := middleware.NewCORS(cfg)

	// ── Router ───────────────────────────────────────────────────
	router := routes.Setup(
		authHandler,
		chatHandler,
		docHandler,
		healthHandler,
		metricsHandler,
		authMiddleware,
		rateLimiter,
		requestID,
		logger,
		cors,
	)

	// ── HTTP Server ───────────────────────────────────────────────
	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		log.Info("TenantIQ API Gateway starting", zap.String("port", cfg.Server.Port), zap.String("mode", cfg.Server.Mode))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Server error", zap.Error(err))
		}
	}()

	// ── Graceful Shutdown ─────────────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("Shutdown signal received, draining connections...")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Graceful shutdown failed", zap.Error(err))
	}

	log.Info("Server stopped cleanly")
}
