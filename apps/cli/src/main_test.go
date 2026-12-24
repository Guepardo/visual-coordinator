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
	err := run(context.Background(), []string{"--server", srv.URL, "--agent-id", "agent-1", "--output", "json", "plan", "create", "--title", "Release v1", "--description", "Ship"}, func(string) string { return "" }, strings.NewReader(""), &out, srv.Client())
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
	err := run(context.Background(), []string{"--server", srv.URL, "--agent-id", "worker-1", "task", "log", "task-1", "--message", "started", "--level", "info", "--agent", "worker-override"}, func(string) string { return "" }, strings.NewReader(""), &out, srv.Client())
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
	err := run(context.Background(), []string{"--server", srv.URL, "task", "dependency", "remove", "t2", "--depends-on", "t1"}, func(string) string { return "" }, strings.NewReader(""), &out, srv.Client())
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

	err := run(context.Background(), []string{"--server", srv.URL, "plan", "show", "p1"}, func(string) string { return "" }, strings.NewReader(""), &bytes.Buffer{}, srv.Client())
	if err == nil || !strings.Contains(err.Error(), "409 Conflict") {
		t.Fatalf("err = %v", err)
	}
}

func TestRunUsageError(t *testing.T) {
	err := run(context.Background(), []string{}, func(string) string { return "" }, strings.NewReader(""), &bytes.Buffer{}, http.DefaultClient)
	if err == nil || !strings.Contains(err.Error(), "usage: vc") {
		t.Fatalf("err = %v", err)
	}
}

func TestRunReplaceDocumentReadsInjectedStdin(t *testing.T) {
	var gotMethod, gotPath, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotPath = r.URL.Path
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"revision":1}`))
	}))
	defer srv.Close()

	var out bytes.Buffer
	err := run(context.Background(), []string{"--server", srv.URL, "--agent-id", "worker-1", "--output", "json", "plan", "doc", "replace", "plan-1", "--if-revision", "0", "--file", "-"}, func(string) string { return "" }, strings.NewReader("# From stdin\n"), &out, srv.Client())
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if gotMethod != http.MethodPut || gotPath != "/api/cli/plans/plan-1/document" {
		t.Fatalf("request = %s %s", gotMethod, gotPath)
	}
	if !strings.Contains(gotBody, `"if_revision":0`) || !strings.Contains(gotBody, `"markdown":"# From stdin\n"`) {
		t.Fatalf("body = %s", gotBody)
	}
	if out.String() != "{\"revision\":1}\n" {
		t.Fatalf("output = %q", out.String())
	}
}

func TestRunShowDocumentHumanPrintsMarkdown(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/plans/plan-1/document" {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"plan_id":"plan-1","revision":1,"review_state":"planning","markdown":"# Title\n\nBody\n","sections":[{"id":"sec_1","position":0,"level":1,"heading":"Title","body_markdown":"Body"}]}`))
	}))
	defer srv.Close()

	var out bytes.Buffer
	err := run(context.Background(), []string{"--server", srv.URL, "plan", "doc", "show", "plan-1"}, func(string) string { return "" }, strings.NewReader(""), &out, srv.Client())
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if out.String() != "# Title\n\nBody\n" {
		t.Fatalf("output = %q", out.String())
	}
}
