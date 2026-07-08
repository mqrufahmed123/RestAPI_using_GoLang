package router

import (
	"net/http"

	"learning_go/internal/config"
	"learning_go/internal/handler"
	"learning_go/internal/middleware"
)

func RegisterRoutes(
	mux *http.ServeMux,
	cfg *config.Config,
	userHandler *handler.UserHandler,
	taskHandler *handler.TaskHandler,
) {
	authMw := middleware.AuthMiddleware(cfg)

	// --- Public Auth Routes ---
	mux.HandleFunc("POST /api/auth/register", userHandler.Register)
	mux.HandleFunc("POST /api/auth/login", userHandler.Login)

	// --- Protected User Routes ---
	mux.Handle("GET /api/users/profile", authMw(http.HandlerFunc(userHandler.GetProfile)))

	// --- Protected Tasks Routes ---
	mux.Handle("POST /api/tasks", authMw(http.HandlerFunc(taskHandler.Create)))
	mux.Handle("GET /api/tasks", authMw(http.HandlerFunc(taskHandler.List)))
	mux.Handle("GET /api/tasks/{id}", authMw(http.HandlerFunc(taskHandler.GetByID)))
	mux.Handle("PUT /api/tasks/{id}", authMw(http.HandlerFunc(taskHandler.Update)))
	mux.Handle("DELETE /api/tasks/{id}", authMw(http.HandlerFunc(taskHandler.Delete)))
}
