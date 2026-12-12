package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	httpadapter "github.com/visual-coordinator/backend/internal/adapters/http"
	"github.com/visual-coordinator/backend/internal/adapters/persistence/sqlite"
	planapp "github.com/visual-coordinator/backend/internal/application/plan"
)

type healthResponse struct {
	Status string `json:"status"`
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(healthResponse{Status: "ok"})
}

func portFromArgs() int {
	defaultPort := 4317
	if value, ok := os.LookupEnv("PORT"); ok {
		if port, err := strconv.Atoi(value); err == nil {
			defaultPort = port
		}
	}

	port := flag.Int("port", defaultPort, "HTTP port")
	flag.Parse()
	return *port
}

func main() {
	port := portFromArgs()
	databasePath := os.Getenv("DATABASE_PATH")
	if databasePath == "" {
		databasePath = "visual-coordinator.db"
	}
	database, err := sqlite.Open(context.Background(), databasePath)
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	mux := http.NewServeMux()
	mux.HandleFunc("/health", healthHandler)
	repository := sqlite.NewRepository(database)
	api := httpadapter.NewServer(planapp.NewService(repository))
	mux.Handle("/api/", api.Handler())

	server := &http.Server{
		Addr:              "127.0.0.1:" + strconv.Itoa(port),
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	shutdownContext, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-shutdownContext.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdown); err != nil {
			log.Printf("backend shutdown: %v", err)
		}
	}()

	log.Printf("backend listening on %s", server.Addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
