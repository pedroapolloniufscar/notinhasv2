package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"notinhas/backend/internal/config"
	"notinhas/backend/internal/db"
	"notinhas/backend/internal/handler"
	appmiddleware "notinhas/backend/internal/middleware"
	"notinhas/backend/internal/messaging"
	"notinhas/backend/internal/repository"
	"notinhas/backend/internal/service"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	ctx := context.Background()
	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		logger.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	var sender messaging.Sender
	if cfg.WhatsAppUseMock {
		sender = &messaging.MockSender{Logger: logger}
	}
	// Phase 2: replace sender with messaging.NewCloudAPISender(cfg) when ready

	// Repositories
	compRepo := repository.NewCompanyRepository(pool)
	userRepo := repository.NewUserRepository(pool)
	consentRepo := repository.NewConsentRepository(pool)

	// Services
	authSvc := service.NewAuthService(
		compRepo, userRepo, consentRepo,
		cfg.JWTSecret, cfg.JWTExpiryHours,
		cfg.TermsVersion, cfg.PolicyVersion,
	)
	userSvc := service.NewUserService(userRepo, sender)

	// Handlers
	authHandler := handler.NewAuthHandler(authSvc)
	userHandler := handler.NewUserHandler(userSvc)

	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(appmiddleware.CORS)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"status":"ok"}`)
	})

	// Auth routes (public)
	r.Post("/api/v1/auth/register", authHandler.Register)
	r.Post("/api/v1/auth/login", authHandler.Login)
	r.Post("/api/v1/auth/logout", authHandler.Logout)

	// Protected routes
	r.Group(func(r chi.Router) {
		r.Use(appmiddleware.JWTAuth(cfg.JWTSecret))
		r.Use(appmiddleware.RequireAdmin)

		r.Get("/api/v1/users", userHandler.ListUsers)
		r.Post("/api/v1/users", userHandler.InviteUser)
		r.Patch("/api/v1/users/{id}", userHandler.UpdateUserStatus)
		r.Delete("/api/v1/users/{id}", userHandler.RemoveUser)
	})

	addr := ":" + cfg.Port
	logger.Info("starting server", "addr", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		logger.Error("server error", "error", err)
		os.Exit(1)
	}
}
