package database

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/url"
	"os"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	_ "github.com/joho/godotenv/autoload"
	"github.com/pressly/goose/v3"
)

// Service represents a service that interacts with a database.
type Service interface {
	// Ping reports whether the database answers, for health probes.
	Ping() error

	// Close terminates the database connection.
	// It returns an error if the connection cannot be closed.
	Close() error

	// Gets a pointer to the database
	GetDB() *sql.DB
}

type service struct {
	db *sql.DB
}

var (
	database   = os.Getenv("GOWORKOUT_DB_DATABASE")
	password   = os.Getenv("GOWORKOUT_DB_PASSWORD")
	username   = os.Getenv("GOWORKOUT_DB_USERNAME")
	port       = os.Getenv("GOWORKOUT_DB_PORT")
	host       = os.Getenv("GOWORKOUT_DB_HOST")
	schema     = os.Getenv("GOWORKOUT_DB_SCHEMA")
	sslmode    = envOr("GOWORKOUT_DB_SSLMODE", "disable")
	dbInstance *service
)

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func New() Service {
	// Reuse Connection
	if dbInstance != nil {
		return dbInstance
	}

	query := url.Values{}
	query.Set("sslmode", sslmode)
	if schema != "" {
		query.Set("search_path", schema)
	}
	connURL := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(username, password),
		Host:     net.JoinHostPort(host, port),
		Path:     "/" + database,
		RawQuery: query.Encode(),
	}
	db, err := sql.Open("pgx", connURL.String())
	if err != nil {
		log.Fatal(err)
	}

	// Bounded pool: Postgres runs out of connection slots under a burst, and an
	// unbounded pool turns that into errors for everyone instead of a short wait.
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(time.Hour)

	dbInstance = &service{
		db: db,
	}
	return dbInstance
}

func (s *service) GetDB() *sql.DB {
	return s.db
}

func MigrateFS(db *sql.DB, migrationsFS fs.FS, dir string) error {
	goose.SetBaseFS(migrationsFS)
	defer func() {
		goose.SetBaseFS(nil)
	}()

	return Migrate(db, dir)
}

func Migrate(db *sql.DB, dir string) error {
	err := goose.SetDialect("postgres")
	if err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	err = goose.Up(db, dir)
	if err != nil {
		return fmt.Errorf("goose up: %w", err)
	}

	return nil
}

// Ping checks the database answers within a second.
func (s *service) Ping() error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	return s.db.PingContext(ctx)
}

// Close closes the database connection.
// It logs a message indicating the disconnection from the specific database.
// If the connection is successfully closed, it returns nil.
// If an error occurs while closing the connection, it returns the error.
func (s *service) Close() error {
	log.Printf("Disconnected from database: %s", database)
	return s.db.Close()
}
