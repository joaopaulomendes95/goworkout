package server

import (
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"
)

const clientIPHeader = "X-Tasknest-Client-IP"

// The frontend server sends the browser's address in clientIPHeader. Trust that header only
// when the request comes from a proxy range (default: loopback and private networks, which
// covers the Compose network and a local dev server). Set TRUSTED_PROXY_CIDRS to override.
func trustedProxyCIDRs() []*net.IPNet {
	raw := strings.TrimSpace(os.Getenv("TRUSTED_PROXY_CIDRS"))
	if raw == "" {
		raw = "127.0.0.0/8,::1/128,10.0.0.0/8,172.16.0.0/12,192.168.0.0/16,fc00::/7"
	}
	var cidrs []*net.IPNet
	for _, entry := range strings.Split(raw, ",") {
		_, network, err := net.ParseCIDR(strings.TrimSpace(entry))
		if err == nil {
			cidrs = append(cidrs, network)
		}
	}
	return cidrs
}

func isTrustedProxy(ip net.IP, trusted []*net.IPNet) bool {
	for _, network := range trusted {
		if network.Contains(ip) {
			return true
		}
	}
	return false
}

func clientIPKey(trusted []*net.IPNet) httprate.KeyFunc {
	return func(r *http.Request) (string, error) {
		remote := r.RemoteAddr
		if host, _, err := net.SplitHostPort(remote); err == nil {
			remote = host
		}
		client := remote
		if ip := net.ParseIP(remote); ip != nil && isTrustedProxy(ip, trusted) {
			if forwarded := strings.TrimSpace(r.Header.Get(clientIPHeader)); forwarded != "" {
				if parsed := net.ParseIP(forwarded); parsed != nil {
					client = parsed.String()
				}
			}
		}
		return httprate.CanonicalizeIP(client), nil
	}
}

func (s *Server) RegisterRoutes() http.Handler {
	r := chi.NewRouter()
	clientKey := clientIPKey(trustedProxyCIDRs())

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
	// Per-account limits live in the handlers. These caps key on the browser's address, sent
	// by the frontend proxy, so one busy or hostile client cannot exhaust a shared bucket for
	// everyone else while still bounding bcrypt work per IP.
	r.With(httprate.LimitBy(20, time.Minute, clientKey)).Post("/users", s.UserAPI.HandleRegisterUser)
	r.With(httprate.LimitBy(60, time.Minute, clientKey)).Post("/tokens/authentication", s.TokenAPI.HandleCreateToken)

	return r
}
