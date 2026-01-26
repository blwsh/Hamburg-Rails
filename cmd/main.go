package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"hh-rail/domain"
	"hh-rail/internal/api"
	"hh-rail/internal/logging"
	"hh-rail/internal/metrics"
	"hh-rail/lib/logger"
	"hh-rail/usecase"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

const (
	shutdownTimeout = 5 * time.Second
	requestTimeout  = 60 * time.Second
)

// Flags holds the command-line Flags.
type Flags struct {
	graphPath string // Path to the initial graph file
	port      string // Port to run the server on
}

func NewFlags() (*Flags, error) {
	f := &Flags{}

	flag.StringVar(&f.graphPath, "graph", "", "Path to initial graph file")
	flag.StringVar(&f.port, "port", "8080", "Port to run the server on")
	flag.Parse()

	return f, nil
}

func main() {
	// Initialize logging
	l := logger.New(true) // todo: make live mode configurable

	// Parse command-line flags
	flags, err := NewFlags()
	if err != nil {
		l.With("error", err).Fatal("Failed to parse flags")
	}

	// Initialize metrics registry and graph service
	m := metrics.NewRegistry()
	graphService := usecase.NewGraphService[domain.Town](domain.TownParser{}, l)

	// Load the initial graph if provided
	if flags.graphPath != "" {
		if err := loadGraphFromFile(flags.graphPath, graphService, m); err != nil {
			l.With("path", flags.graphPath, "error", err).Fatal("Failed to load initial graph")
		}

		l.With("path", flags.graphPath).Info("Loaded initial graph")
	} else {
		l.Info("No initial graph file provided; starting with an empty graph")
	}

	// Set up HTTP server and routes
	h := api.NewHandlers(graphService, m, l)
	r := chi.NewRouter()

	// Register middleware
	registerMiddleware(r, m, l)

	// Register API routes
	api.HandlerFromMux(h, r)

	// Start HTTP server
	srv := &http.Server{
		Addr:    ":" + flags.port,
		Handler: r,
	}
	go func() {
		l.With("port", flags.port).Info("Starting server")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			l.With("error", err).Fatal("listen failed")
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)                      // listen for OS signals
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM) // SIGINT (Ctrl+C) and SIGTERM
	<-quit                                               // wait for the shutdown signal

	l.Info("Shutting down server...")

	// The context is used to inform the server it has 5 seconds to finish the ongoing requests before shutting down.
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	// Shutdown the server
	if err := srv.Shutdown(ctx); err != nil {
		l.With("error", err).Fatal("Server forced to shutdown") // Error from closing listeners, or context timeout.
	}

	l.Info("Server exiting")
}

// loadGraphFromFile loads the graph from the specified file path into the graph service.
func loadGraphFromFile(path string, gs *usecase.GraphService[domain.Town], m *metrics.Registry) error {
	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("failed to open graph file: %w", err)
	}
	defer func(f *os.File) { _ = f.Close() }(f)

	content, err := io.ReadAll(f)
	if err != nil {
		return fmt.Errorf("failed to read graph file: %w", err)
	}

	if err := gs.UpdateGraph(string(content)); err != nil {
		return fmt.Errorf("failed to load graph: %w", err)
	}

	m.IncGraphUpdates()

	return nil
}

// registerMiddleware sets up the middleware for the router.
func registerMiddleware(r *chi.Mux, m *metrics.Registry, l logger.Logger) {
	r.Use(middleware.Timeout(requestTimeout)) // Set a timeout for requests
	r.Use(middleware.RequestID)               // Assign a unique request ID to each request
	r.Use(middleware.RealIP)                  // Get the real IP from X-Forwarded-For header
	r.Use(middleware.Logger)                  // Log requests
	r.Use(middleware.Recoverer)               // Recover from panics
	r.Use(logging.Middleware(l))              // Custom logging middleware
	r.Use(metrics.IncRequestsMiddleware(m))   // Increment request metrics
}
