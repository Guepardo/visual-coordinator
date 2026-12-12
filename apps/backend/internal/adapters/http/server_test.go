package httpadapter

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/visual-coordinator/backend/internal/adapters/persistence/sqlite"
	planapp "github.com/visual-coordinator/backend/internal/application/plan"
)

func TestCLIAndFrontendPlanFlow(t *testing.T) {
	store, err := sqlite.Open(context.Background(), ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	handler := NewServer(planapp.NewService(sqlite.NewRepository(store))).Handler()
	request := httptest.NewRequest(http.MethodPost, "/api/cli/plans", bytes.NewBufferString(`{"title":"MVP","description":"graph"}`))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected plan creation, got %d", recorder.Code)
	}
	var plan map[string]any
	if err := json.NewDecoder(recorder.Body).Decode(&plan); err != nil {
		t.Fatal(err)
	}
	planID, ok := plan["id"].(string)
	if !ok {
		t.Fatal("missing plan id")
	}

	request = httptest.NewRequest(http.MethodPost, "/api/cli/plans/"+planID+"/tasks", bytes.NewBufferString(`{"title":"First","spec":"do it"}`))
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected task creation, got %d", recorder.Code)
	}
	request = httptest.NewRequest(http.MethodGet, "/api/plans/"+planID, nil)
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected aggregate, got %d", recorder.Code)
	}
	var aggregate struct {
		Tasks  []any `json:"tasks"`
		Events []any `json:"events"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&aggregate); err != nil {
		t.Fatal(err)
	}
	if len(aggregate.Tasks) != 1 || len(aggregate.Events) == 0 {
		t.Fatalf("expected task and events, got %+v", aggregate)
	}
}

func TestListPlansReturnsArraysWhenThereIsNoData(t *testing.T) {
	store, err := sqlite.Open(context.Background(), ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	handler := NewServer(planapp.NewService(sqlite.NewRepository(store))).Handler()

	request := httptest.NewRequest(http.MethodGet, "/api/plans", nil)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected plans response, got %d", recorder.Code)
	}

	var response struct {
		Plans        []json.RawMessage `json:"plans"`
		RunningTasks []json.RawMessage `json:"running_tasks"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}
	if response.Plans == nil || response.RunningTasks == nil {
		t.Fatalf("expected arrays in empty response, got %+v", response)
	}
}
