package server

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	_ "github.com/joho/godotenv/autoload"

	"github.com/joaopaulomendes95/goworkout/internal/api"
	"github.com/joaopaulomendes95/goworkout/internal/database"
	"github.com/joaopaulomendes95/goworkout/internal/middleware"
	"github.com/joaopaulomendes95/goworkout/internal/store"
	"github.com/joaopaulomendes95/goworkout/internal/utils"
	"github.com/joaopaulomendes95/goworkout/migrations"
)

type Server struct {
	port       int
	Logger     *log.Logger
	TaskAPI    *api.TaskAPI
	ProjectAPI *api.ProjectAPI
	LabelAPI   *api.LabelAPI
	UserAPI    *api.UserAPI
	TokenAPI   *api.TokenAPI
	Middleware middleware.UserMiddleware
	db         database.Service
}

func NewServer() *http.Server {
	port, err := strconv.Atoi(os.Getenv("PORT"))
	if err != nil {
		port = 8080
	}

	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)
	dbService := database.New()
	pgDB := dbService.GetDB()

	err = database.MigrateFS(pgDB, migrations.FS, ".")
	if err != nil {
		panic(err)
	}

	taskStore := store.NewPostgresTaskStore(pgDB)
	projectStore := store.NewPostgresProjectStore(pgDB)
	labelStore := store.NewPostgresLabelStore(pgDB)
	userStore := store.NewPostgresUserStore(pgDB)
	tokenStore := store.NewPostgresTokenStore(pgDB)

	taskAPI := api.NewTaskAPI(taskStore, logger)
	projectAPI := api.NewProjectAPI(projectStore, logger)
	labelAPI := api.NewLabelAPI(labelStore, logger)
	userAPI := api.NewUserAPI(userStore, logger)
	tokenAPI := api.NewTokenAPI(tokenStore, userStore, logger)
	middlewareHandler := middleware.UserMiddleware{UserStore: userStore}

	server := &Server{
		port:       port,
		Logger:     logger,
		TaskAPI:    taskAPI,
		ProjectAPI: projectAPI,
		LabelAPI:   labelAPI,
		UserAPI:    userAPI,
		TokenAPI:   tokenAPI,
		Middleware: middlewareHandler,
		db:         dbService,
	}

	// Declare Server config
	httpServer := &http.Server{
		Addr:         fmt.Sprintf(":%d", server.port),
		Handler:      server.RegisterRoutes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	return httpServer
}

func (s *Server) healthHandler(w http.ResponseWriter, r *http.Request) {
	if err := s.db.Ping(); err != nil {
		utils.WriteJSON(w, http.StatusServiceUnavailable, utils.Envelope{"status": "down"})
		return
	}

	utils.WriteJSON(w, http.StatusOK, utils.Envelope{"status": "up"})
}
