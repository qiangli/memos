// Package embed provides a public API for embedding the Memos server
// in external Go applications. It wraps the internal packages that are
// not accessible outside the module boundary.
package embed

import (
	"context"
	"fmt"

	"github.com/usememos/memos/internal/profile"
	"github.com/usememos/memos/server"
	"github.com/usememos/memos/store"
	"github.com/usememos/memos/store/db"
)

// Config holds the configuration for an embedded Memos server.
type Config struct {
	// Addr is the binding address (e.g. "127.0.0.1").
	Addr string
	// Port is the binding port.
	Port int
	// DataDir is the directory for database and attachments.
	DataDir string
	// Driver is the database driver ("sqlite", "mysql", "postgres").
	Driver string
	// DSN is the database connection string (optional for sqlite).
	DSN string
}

// Server wraps the Memos server for external embedding.
type Server struct {
	inner *server.Server
	store *store.Store
}

// NewServer creates and initializes a Memos server with the given config.
// It creates the database, runs migrations, and prepares the server.
// Call Start() to begin serving.
func NewServer(ctx context.Context, cfg Config) (*Server, error) {
	if cfg.Driver == "" {
		cfg.Driver = "sqlite"
	}

	p := &profile.Profile{
		Addr:   cfg.Addr,
		Port:   cfg.Port,
		Data:   cfg.DataDir,
		Driver: cfg.Driver,
		DSN:    cfg.DSN,
	}
	if err := p.Validate(); err != nil {
		return nil, fmt.Errorf("validate profile: %w", err)
	}

	dbDriver, err := db.NewDBDriver(p)
	if err != nil {
		return nil, fmt.Errorf("create db driver: %w", err)
	}

	storeInstance := store.New(dbDriver, p)
	if err := storeInstance.Migrate(ctx); err != nil {
		return nil, fmt.Errorf("migrate: %w", err)
	}

	s, err := server.NewServer(ctx, p, storeInstance)
	if err != nil {
		return nil, fmt.Errorf("create server: %w", err)
	}

	return &Server{inner: s, store: storeInstance}, nil
}

// Start begins serving HTTP requests. Non-blocking — returns immediately.
func (s *Server) Start(ctx context.Context) error {
	return s.inner.Start(ctx)
}

// Shutdown gracefully stops the server.
func (s *Server) Shutdown(ctx context.Context) {
	s.inner.Shutdown(ctx)
}
