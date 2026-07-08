package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"learning_go/internal/config"
	"learning_go/internal/database"
	"learning_go/internal/handler"
	"learning_go/internal/middleware"
	"learning_go/internal/repository"
	"learning_go/internal/router"
	"learning_go/internal/service"
)

func main() {
	// Initialize structured logger (JSON output for production, simple for local, let's use Text format)
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug}))
	slog.SetDefault(logger)

	slog.Info("Starting Go API backend...")

	// 1. Load config
	cfg := config.LoadConfig()

	// 2. Initialize database
	db, err := database.InitDB(cfg.DBPath)
	if err != nil {
		slog.Error("Failed to initialize database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	// 3. Initialize Repositories
	userRepo := repository.NewUserRepository(db)
	taskRepo := repository.NewTaskRepository(db)

	// 4. Initialize Services
	userService := service.NewUserService(userRepo, cfg)
	taskService := service.NewTaskService(taskRepo)

	// 5. Initialize Handlers
	userHandler := handler.NewUserHandler(userService)
	taskHandler := handler.NewTaskHandler(taskService)

	// 6. Setup Router
	mux := http.NewServeMux()
	router.RegisterRoutes(mux, cfg, userHandler, taskHandler)

	// 7. Apply global middleware (Recovery -> CORS -> Logger -> Router)
	var mainHandler http.Handler = mux
	mainHandler = middleware.CORSMiddleware(mainHandler)
	mainHandler = middleware.LoggerMiddleware(mainHandler)
	mainHandler = middleware.RecoveryMiddleware(mainHandler)

	// 8. Configure HTTP Server
	serverAddr := fmt.Sprintf(":%s", cfg.Port)
	server := &http.Server{
		Addr:         serverAddr,
		Handler:      mainHandler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// 9. Startup HTTP Server with Graceful Shutdown support
	serverCtx, serverStopCtx := context.WithCancel(context.Background())

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	
	go func() {
		<-sigChan
		slog.Info("Shutdown signal received, shutting down gracefully...")
		
		// Attempt graceful shutdown within 15 seconds
		shutdownCtx, shutdownCancel := context.WithTimeout(serverCtx, 15*time.Second)
		defer shutdownCancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			slog.Error("Graceful shutdown failed, forcing shutdown", "error", err)
		}
		serverStopCtx()
	}()

	slog.Info("HTTP Server is listening", "address", serverAddr)
	err = server.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		slog.Error("HTTP Server execution failed", "error", err)
		os.Exit(1)
	}

	// Wait for shutdown to complete
	<-serverCtx.Done()
	slog.Info("Server stopped cleanly. Goodbye.")
}
