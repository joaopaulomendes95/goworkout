package server

import (
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"
)

func (s *Server) RegisterRoutes() http.Handler {
	r := chi.NewRouter()

	allowedOrigin := os.Getenv("ALLOWED_ORIGIN")
	if allowedOrigin == "" {
		allowedOrigin = "http://localhost:5173"
	}

	// Common middleware stack
	r.Use(chimiddleware.Logger)
	r.Use(chimiddleware.Recoverer)
	// No handler needs more than a megabyte, and an unbounded body is a free way to
	// exhaust memory.
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
			next.ServeHTTP(w, r)
		})
	})
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{allowedOrigin},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Group(func(r chi.Router) {
		r.Use(s.Middleware.Authenticate)

		r.Get("/users/me", s.Middleware.RequireUser(s.UserAPI.HandleGetCurrentUser))
		r.Put("/users/me", s.Middleware.RequireUser(s.UserAPI.HandleUpdateCurrentUser))
		r.Delete("/tokens/authentication", s.Middleware.RequireUser(s.TokenAPI.HandleDeleteTokens))

		r.Get("/projects", s.Middleware.RequireUser(s.ProjectAPI.HandleGetProjects))
		r.Post("/projects", s.Middleware.RequireUser(s.ProjectAPI.HandleCreateProject))
		r.Put("/projects/{id}", s.Middleware.RequireUser(s.ProjectAPI.HandleUpdateProject))
		r.Delete("/projects/{id}", s.Middleware.RequireUser(s.ProjectAPI.HandleDeleteProject))

		r.Get("/labels", s.Middleware.RequireUser(s.LabelAPI.HandleGetLabels))
		r.Post("/labels", s.Middleware.RequireUser(s.LabelAPI.HandleCreateLabel))
		r.Put("/labels/{id}", s.Middleware.RequireUser(s.LabelAPI.HandleUpdateLabel))
		r.Delete("/labels/{id}", s.Middleware.RequireUser(s.LabelAPI.HandleDeleteLabel))

		r.Get("/tasks", s.Middleware.RequireUser(s.TaskAPI.HandleGetTasks))
		r.Get("/tasks/{id}", s.Middleware.RequireUser(s.TaskAPI.HandleGetTaskByID))
		r.Post("/tasks", s.Middleware.RequireUser(s.TaskAPI.HandleCreateTask))
		r.Put("/tasks/{id}", s.Middleware.RequireUser(s.TaskAPI.HandleUpdateTask))
		r.Patch("/tasks/{id}/status", s.Middleware.RequireUser(s.TaskAPI.HandleSetTaskStatus))
		r.Delete("/tasks/{id}", s.Middleware.RequireUser(s.TaskAPI.HandleDeleteTask))
	})

	r.Get("/health", s.healthHandler)
	// Per-account limits live in the handlers (the frontend proxies requests from one server
	// IP). These constant-key caps stop username-spraying from turning every request into
	// bcrypt work; they are deliberately higher than the per-account limits.
	r.With(httprate.LimitBy(20, time.Minute, httprate.Key("*"))).Post("/users", s.UserAPI.HandleRegisterUser)
	r.With(httprate.LimitBy(60, time.Minute, httprate.Key("*"))).Post("/tokens/authentication", s.TokenAPI.HandleCreateToken)

	return r
}
