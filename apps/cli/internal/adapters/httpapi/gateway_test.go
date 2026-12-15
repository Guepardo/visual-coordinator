package httpapi

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/visual-coordinator/cli/internal/application/coordinator"
)

func TestGatewayCreatePlan(t *testing.T) {
	var method, path, agent, contentType, body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method = r.Method
		path = r.URL.Path
		agent = r.Header.Get("X-Agent-Id")
		contentType = r.Header.Get("Content-Type")
		b, _ := io.ReadAll(r.Body)
		body = string(b)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"p1"}`))
	}))
	defer srv.Close()

	g := New(srv.URL+"/", srv.Client())
	out, err := g.CreatePlan(context.Background(), "agent-1", coordinator.Plan{Title: "T", Description: "D"})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if method != http.MethodPost || path != "/api/cli/plans" {
		t.Fatalf("req=%s %s", method, path)
	}
	if agent != "agent-1" || contentType != "application/json" {
		t.Fatalf("headers agent=%q ct=%q", agent, contentType)
	}
	if !strings.Contains(body, `"title":"T"`) || !strings.Contains(body, `"description":"D"`) {
		t.Fatalf("body=%s", body)
	}
	if string(out) != `{"id":"p1"}` {
		t.Fatalf("out=%s", string(out))
	}
}

func TestGatewayRemoveDependency(t *testing.T) {
	var method, path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, path = r.Method, r.URL.Path
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	g := New(srv.URL, srv.Client())
	if err := g.RemoveDependency(context.Background(), "a1", "t2", "t1"); err != nil {
		t.Fatalf("err: %v", err)
	}
	if method != http.MethodDelete || path != "/api/cli/tasks/t2/dependencies/t1" {
		t.Fatalf("req=%s %s", method, path)
	}
}

func TestGatewayReturnsHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("bad"))
	}))
	defer srv.Close()

	g := New(srv.URL, srv.Client())
	_, err := g.ListPlans(context.Background(), "")
	if err == nil || !strings.Contains(err.Error(), "400 Bad Request") || !strings.Contains(err.Error(), "bad") {
		t.Fatalf("err=%v", err)
	}
}

func TestGatewayEscapesPathIDs(t *testing.T) {
	var requestURI string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestURI = r.RequestURI
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"p1"}`))
	}))
	defer srv.Close()

	g := New(srv.URL, srv.Client())
	if _, err := g.GetPlan(context.Background(), "agent-1", "plan/with-slash"); err != nil {
		t.Fatalf("err: %v", err)
	}
	if !strings.Contains(requestURI, "/api/plans/plan%2Fwith-slash") {
		t.Fatalf("request URI = %q", requestURI)
	}
}

func TestGatewayGetTask(t *testing.T) {
	var method, path, agent string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, path, agent = r.Method, r.URL.Path, r.Header.Get("X-Agent-Id")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"task":{"id":"t1","spec":"do it"}}`))
	}))
	defer srv.Close()

	g := New(srv.URL, srv.Client())
	out, err := g.GetTask(context.Background(), "worker-1", "task/1")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if method != http.MethodGet || path != "/api/cli/tasks/task/1" {
		t.Fatalf("req=%s %s", method, path)
	}
	if agent != "worker-1" {
		t.Fatalf("agent=%q", agent)
	}
	if !strings.Contains(string(out), `"spec":"do it"`) {
		t.Fatalf("out=%s", string(out))
	}
}
