package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	httpadapter "github.com/visual-coordinator/backend/internal/adapters/http"
	"github.com/visual-coordinator/backend/internal/adapters/persistence/sqlite"
	planapp "github.com/visual-coordinator/backend/internal/application/plan"
	"github.com/visual-coordinator/backend/internal/infrastructure/config"
	"github.com/visual-coordinator/backend/internal/infrastructure/events"
)

type serveFunc func(*http.Server) error

func newHandler(api *httpadapter.Server) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", httpadapter.HealthHandler)
	mux.Handle("/api/", api.Handler())
	return mux
}

func newServer(port int, api *httpadapter.Server) *http.Server {
	return &http.Server{
		Addr:              net.JoinHostPort("127.0.0.1", strconv.Itoa(port)),
		Handler:           newHandler(api),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

func run(ctx context.Context, args []string, lookupEnv func(string) string, serve serveFunc) error {
	cfg, err := config.Load(args, lookupEnv)
	if err != nil {
		return err
	}
	database, err := sqlite.Open(ctx, cfg.DatabasePath)
	if err != nil {
		return err
	}
	defer database.Close()

	repository := sqlite.NewRepository(database)
	hub := events.NewHub()
	defer hub.Close()
	service := planapp.NewService(repository, hub)
	server := newServer(cfg.Port, httpadapter.NewServer(service, hub))

	shutdownContext, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	shutdownDone := make(chan struct{})
	go func() {
		defer close(shutdownDone)
		<-shutdownContext.Done()
		hub.Close()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			log.Printf("backend shutdown: %v", err)
		}
	}()

	log.Printf("backend listening on %s", server.Addr)
	serveErr := serve(server)
	stop()
	<-shutdownDone
	if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
		return serveErr
	}
	return nil
}

func main() {
	lookupEnv := func(key string) string {
		value, _ := os.LookupEnv(key)
		return value
	}
	serve := func(server *http.Server) error {
		return server.ListenAndServe()
	}
	if err := run(context.Background(), os.Args[1:], lookupEnv, serve); err != nil {
		log.Fatal(err)
	}
}
