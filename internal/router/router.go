package router

import (
	"net/http"

	"github.com/gorilla/mux"
	"github.com/shenulal/gotasker/internal/middleware"
	"github.com/shenulal/gotasker/internal/task"
	"github.com/shenulal/gotasker/pkg/response"
)

// New creates a new HTTP router with all routes configured
func New(taskHandler *task.Handler) *mux.Router {
	r := mux.NewRouter()

	// Apply global middleware
	r.Use(middleware.Recovery)
	r.Use(middleware.Logger)

	// Health check endpoint
	r.HandleFunc("/health", healthCheck).Methods(http.MethodGet)

	// API routes
	api := r.PathPrefix("/api/v1").Subrouter()

	// Task routes
	api.HandleFunc("/tasks", taskHandler.CreateTask).Methods(http.MethodPost)
	api.HandleFunc("/tasks", taskHandler.GetAllTasks).Methods(http.MethodGet)
	api.HandleFunc("/tasks/{id}", taskHandler.GetTask).Methods(http.MethodGet)
	api.HandleFunc("/tasks/{id}", taskHandler.UpdateTask).Methods(http.MethodPut)
	api.HandleFunc("/tasks/{id}", taskHandler.DeleteTask).Methods(http.MethodDelete)

	return r
}

// healthCheck returns a simple health check response
func healthCheck(w http.ResponseWriter, r *http.Request) {
	response.JSON(w, http.StatusOK, map[string]string{
		"status": "healthy",
	})
}

