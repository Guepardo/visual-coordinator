package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	httpadapter "github.com/visual-coordinator/backend/internal/adapters/http"
	"github.com/visual-coordinator/backend/internal/adapters/persistence/sqlite"
	planapp "github.com/visual-coordinator/backend/internal/application/plan"
)

func testHandler(t *testing.T) http.Handler {
	t.Helper()
	store, err := sqlite.Open(context.Background(), ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	return newHandler(httpadapter.NewServer(planapp.NewService(sqlite.NewRepository(store))))
}

func TestHealthHandler(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	recorder := httptest.NewRecorder()
	testHandler(t).ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}
	if body := recorder.Body.String(); body != "{\"status\":\"ok\"}\n" {
		t.Fatalf("unexpected body: %q", body)
	}
}

func TestHealthHandlerRejectsOtherMethods(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/health", nil)
	recorder := httptest.NewRecorder()
	testHandler(t).ServeHTTP(recorder, request)
	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected method not allowed, got %d", recorder.Code)
	}
	if got := recorder.Header().Get("Allow"); got != http.MethodGet {
		t.Fatalf("unexpected Allow header: %q", got)
	}
}

func TestNewHandlerRoutesAPIToAdapter(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/plans", nil)
	recorder := httptest.NewRecorder()
	testHandler(t).ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected API response, got %d: %s", recorder.Code, recorder.Body.String())
	}
}

func TestRunRejectsInvalidConfig(t *testing.T) {
	err := run(context.Background(), nil, func(string) string { return "not-a-port" }, func(*http.Server) error { return nil })
	if err == nil {
		t.Fatal("expected config error")
	}
}

func TestRunRejectsInvalidDatabasePath(t *testing.T) {
	err := run(context.Background(), nil, func(key string) string {
		if key == "DATABASE_PATH" {
			return t.TempDir()
		}
		return ""
	}, func(*http.Server) error { return nil })
	if err == nil {
		t.Fatal("expected database open error")
	}
}

func TestRunServesAndShutsDown(t *testing.T) {
	databasePath := filepath.Join(t.TempDir(), "backend.db")
	called := false
	err := run(context.Background(), nil, func(key string) string {
		if key == "DATABASE_PATH" {
			return databasePath
		}
		return ""
	}, func(server *http.Server) error {
		called = true
		if server.Addr != "127.0.0.1:4317" || server.Handler == nil {
			t.Fatalf("unexpected server: %+v", server)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("expected serve function to be called")
	}
}

func TestRunPropagatesServeErrors(t *testing.T) {
	databasePath := filepath.Join(t.TempDir(), "backend.db")
	lookup := func(key string) string {
		if key == "DATABASE_PATH" {
			return databasePath
		}
		return ""
	}
	boom := errors.New("listen failed")
	if err := run(context.Background(), nil, lookup, func(*http.Server) error { return boom }); !errors.Is(err, boom) {
		t.Fatalf("expected serve error, got %v", err)
	}
	if err := run(context.Background(), nil, lookup, func(*http.Server) error { return http.ErrServerClosed }); err != nil {
		t.Fatalf("expected ErrServerClosed to be treated as clean shutdown, got %v", err)
	}
}
