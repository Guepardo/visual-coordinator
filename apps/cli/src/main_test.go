package main

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRunPlanCreateAndJSONOutput(t *testing.T) {
	var gotMethod, gotPath, gotAgent, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		gotAgent = r.Header.Get("X-Agent-Id")
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":"p1","title":"Release v1"}`))
	}))
	defer srv.Close()

	var out bytes.Buffer
	err := run(context.Background(), []string{"--server", srv.URL, "--agent-id", "agent-1", "--output", "json", "plan", "create", "--title", "Release v1", "--description", "Ship"}, func(string) string { return "" }, &out, srv.Client())
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if gotMethod != http.MethodPost || gotPath != "/api/cli/plans" {
		t.Fatalf("request = %s %s", gotMethod, gotPath)
	}
	if gotAgent != "agent-1" {
		t.Fatalf("agent header = %q", gotAgent)
	}
	if !strings.Contains(gotBody, `"title":"Release v1"`) || !strings.Contains(gotBody, `"description":"Ship"`) {
		t.Fatalf("body = %s", gotBody)
	}
	if strings.TrimSpace(out.String()) != `{"id":"p1","title":"Release v1"}` {
		t.Fatalf("output = %q", out.String())
	}
}

func TestRunTaskLogUsesAgentAndHumanOutput(t *testing.T) {
	var gotPath, gotAgent, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		gotAgent = r.Header.Get("X-Agent-Id")
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	var out bytes.Buffer
	err := run(context.Background(), []string{"--server", srv.URL, "--agent-id", "worker-1", "task", "log", "task-1", "--message", "started", "--level", "info", "--agent", "worker-override"}, func(string) string { return "" }, &out, srv.Client())
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if gotPath != "/api/cli/tasks/task-1/logs" {
		t.Fatalf("path = %s", gotPath)
	}
	if gotAgent != "worker-override" {
		t.Fatalf("agent = %q", gotAgent)
	}
	if !strings.Contains(gotBody, `"message":"started"`) || !strings.Contains(gotBody, `"level":"info"`) {
		t.Fatalf("body = %s", gotBody)
	}
	if !strings.Contains(out.String(), "\"ok\": true") {
		t.Fatalf("pretty output = %q", out.String())
	}
}

func TestRunDependencyRemoveNoBody(t *testing.T) {
	var gotMethod, gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	var out bytes.Buffer
	err := run(context.Background(), []string{"--server", srv.URL, "task", "dependency", "remove", "t2", "--depends-on", "t1"}, func(string) string { return "" }, &out, srv.Client())
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if gotMethod != http.MethodDelete || gotPath != "/api/cli/tasks/t2/dependencies/t1" {
		t.Fatalf("request = %s %s", gotMethod, gotPath)
	}
	if out.String() != "" {
		t.Fatalf("output = %q", out.String())
	}
}

func TestRunReturnsBackendError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusConflict)
		_, _ = w.Write([]byte(`{"error":"conflict"}`))
	}))
	defer srv.Close()

	err := run(context.Background(), []string{"--server", srv.URL, "plan", "show", "p1"}, func(string) string { return "" }, &bytes.Buffer{}, srv.Client())
	if err == nil || !strings.Contains(err.Error(), "409 Conflict") {
		t.Fatalf("err = %v", err)
	}
}

func TestRunUsageError(t *testing.T) {
	err := run(context.Background(), []string{}, func(string) string { return "" }, &bytes.Buffer{}, http.DefaultClient)
	if err == nil || !strings.Contains(err.Error(), "usage: vc") {
		t.Fatalf("err = %v", err)
	}
}
