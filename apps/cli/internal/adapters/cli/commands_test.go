package cli

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/visual-coordinator/cli/internal/adapters/httpapi"
	"github.com/visual-coordinator/cli/internal/adapters/output"
	"github.com/visual-coordinator/cli/internal/application/coordinator"
)

type recordedRequest struct {
	method, path, agent, body string
}

func runCommand(t *testing.T, args []string, status int, response string) (string, recordedRequest, error) {
	t.Helper()
	return runCommandWithInput(t, args, status, response, "")
}

func runCommandWithInput(t *testing.T, args []string, status int, response, stdinText string) (string, recordedRequest, error) {
	t.Helper()
	var mu sync.Mutex
	var captured recordedRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		captured = recordedRequest{
			method: r.Method,
			path:   r.URL.Path,
			agent:  r.Header.Get("X-Agent-Id"),
			body:   string(body),
		}
		mu.Unlock()
		w.WriteHeader(status)
		_, _ = w.Write([]byte(response))
	}))
	defer server.Close()

	var out strings.Builder
	app := New(func(serverURL string) *coordinator.Service {
		return coordinator.New(httpapi.New(serverURL, server.Client()))
	}, func(mode string) Printer {
		return output.New(mode, &out)
	}, strings.NewReader(stdinText))
	fullArgs := append([]string{"vc", "--output", "json"}, args...)
	err := app.Command(DefaultConfig(server.URL, "agent-1")).Run(context.Background(), fullArgs)
	mu.Lock()
	defer mu.Unlock()
	return out.String(), captured, err
}

func TestCommandCoverageMatrix(t *testing.T) {
	cases := []struct {
		name          string
		args          []string
		method, path  string
		agent         string
		bodyFragments []string
		status        int
		response      string
		wantOutput    string
	}{
		{
			name: "plan list", args: []string{"plan", "list"},
			method: http.MethodGet, path: "/api/plans", agent: "agent-1",
			status: http.StatusOK, response: `{"ok":true}`, wantOutput: "{\"ok\":true}\n",
		},
		{
			name: "plan show", args: []string{"plan", "show", "p1"},
			method: http.MethodGet, path: "/api/plans/p1", agent: "agent-1",
			status: http.StatusOK, response: `{"ok":true}`, wantOutput: "{\"ok\":true}\n",
		},
		{
			name: "plan transition", args: []string{"plan", "transition", "p1", "--to", "active"},
			method: http.MethodPost, path: "/api/cli/plans/p1/transition", agent: "agent-1",
			bodyFragments: []string{`"to":"active"`},
			status:        http.StatusOK, response: `{"ok":true}`, wantOutput: "{\"ok\":true}\n",
		},
		{
			name: "plan create", args: []string{"plan", "create", "--title", "T", "--description", "D"},
			method: http.MethodPost, path: "/api/cli/plans", agent: "agent-1",
			bodyFragments: []string{`"title":"T"`, `"description":"D"`},
			status:        http.StatusCreated, response: `{"ok":true}`, wantOutput: "{\"ok\":true}\n",
		},
		{
			name: "task create", args: []string{"task", "create", "p1", "--title", "T", "--spec", "S", "--position", "2"},
			method: http.MethodPost, path: "/api/cli/plans/p1/tasks", agent: "agent-1",
			bodyFragments: []string{`"title":"T"`, `"spec":"S"`, `"position":2`},
			status:        http.StatusCreated, response: `{"ok":true}`, wantOutput: "{\"ok\":true}\n",
		},
		{
			name: "task show", args: []string{"task", "show", "t1"},
			method: http.MethodGet, path: "/api/cli/tasks/t1", agent: "agent-1",
			status: http.StatusOK, response: `{"ok":true}`, wantOutput: "{\"ok\":true}\n",
		},
		{
			name: "task assign defaults to agent-id", args: []string{"task", "assign", "t1"},
			method: http.MethodPost, path: "/api/cli/tasks/t1/assign", agent: "agent-1",
			bodyFragments: []string{`"agent_id":"agent-1"`},
			status:        http.StatusOK, response: `{"ok":true}`, wantOutput: "{\"ok\":true}\n",
		},
		{
			name: "task assign explicit agent", args: []string{"task", "assign", "t1", "--agent", "worker-2"},
			method: http.MethodPost, path: "/api/cli/tasks/t1/assign", agent: "agent-1",
			bodyFragments: []string{`"agent_id":"worker-2"`},
			status:        http.StatusOK, response: `{"ok":true}`, wantOutput: "{\"ok\":true}\n",
		},
		{
			name: "task transition with agent override", args: []string{"task", "transition", "t1", "--to", "running", "--agent", "worker-2"},
			method: http.MethodPost, path: "/api/cli/tasks/t1/transition", agent: "worker-2",
			bodyFragments: []string{`"to":"running"`},
			status:        http.StatusOK, response: `{"ok":true}`, wantOutput: "{\"ok\":true}\n",
		},
		{
			name: "task result with agent override", args: []string{"task", "result", "t1", "--value", "done", "--agent", "worker-2"},
			method: http.MethodPut, path: "/api/cli/tasks/t1/result", agent: "worker-2",
			bodyFragments: []string{`"result":"done"`},
			status:        http.StatusOK, response: `{"ok":true}`, wantOutput: "{\"ok\":true}\n",
		},
		{
			name: "task log defaults", args: []string{"task", "log", "t1", "--message", "hello"},
			method: http.MethodPost, path: "/api/cli/tasks/t1/logs", agent: "agent-1",
			bodyFragments: []string{`"level":"info"`, `"message":"hello"`, `"metadata":{}`},
			status:        http.StatusCreated, response: `{"ok":true}`, wantOutput: "{\"ok\":true}\n",
		},
		{
			name: "task log with overrides", args: []string{"task", "log", "t1", "--message", "hello", "--level", "warn", "--agent", "worker-2"},
			method: http.MethodPost, path: "/api/cli/tasks/t1/logs", agent: "worker-2",
			bodyFragments: []string{`"level":"warn"`, `"message":"hello"`},
			status:        http.StatusCreated, response: `{"ok":true}`, wantOutput: "{\"ok\":true}\n",
		},
		{
			name: "dependency add", args: []string{"task", "dependency", "add", "t2", "--depends-on", "t1"},
			method: http.MethodPost, path: "/api/cli/tasks/t2/dependencies", agent: "agent-1",
			bodyFragments: []string{`"depends_on_task_id":"t1"`},
			status:        http.StatusCreated, response: `{"ok":true}`, wantOutput: "{\"ok\":true}\n",
		},
		{
			name: "dependency remove", args: []string{"task", "dependency", "remove", "t2", "--depends-on", "t1"},
			method: http.MethodDelete, path: "/api/cli/tasks/t2/dependencies/t1", agent: "agent-1",
			status: http.StatusNoContent, response: "", wantOutput: "",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			outputText, captured, err := runCommand(t, tc.args, tc.status, tc.response)
			if err != nil {
				t.Fatalf("run error: %v", err)
			}
			if captured.method != tc.method || captured.path != tc.path {
				t.Fatalf("request=%s %s, want %s %s", captured.method, captured.path, tc.method, tc.path)
			}
			if captured.agent != tc.agent {
				t.Fatalf("agent=%q, want %q", captured.agent, tc.agent)
			}
			for _, fragment := range tc.bodyFragments {
				if !strings.Contains(captured.body, fragment) {
					t.Fatalf("body %q missing %q", captured.body, fragment)
				}
			}
			if outputText != tc.wantOutput {
				t.Fatalf("output=%q, want %q", outputText, tc.wantOutput)
			}
		})
	}
}

func TestDefaultConfigAndCommandValidation(t *testing.T) {
	cfg := DefaultConfig("", "agent-1")
	if cfg.Server != "http://127.0.0.1:4317" || cfg.AgentID != "agent-1" || cfg.Output != "human" {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	custom := DefaultConfig("http://backend", "agent-2")
	if custom.Server != "http://backend" {
		t.Fatalf("unexpected custom config: %+v", custom)
	}

	app := New(func(string) *coordinator.Service { return nil }, func(string) Printer {
		return failingPrinter{}
	}, strings.NewReader(""))
	err := app.Command(DefaultConfig("http://backend", "agent-1")).Run(context.Background(), []string{"vc", "--output", "yaml", "plan", "list"})
	if err == nil || !strings.Contains(err.Error(), "invalid output") {
		t.Fatalf("expected invalid output error, got %v", err)
	}
	err = app.Command(DefaultConfig("http://backend", "agent-1")).Run(context.Background(), []string{"vc"})
	if err == nil || !strings.Contains(err.Error(), "usage: vc") {
		t.Fatalf("expected usage error, got %v", err)
	}
}

func TestCommandPropagatesServiceAndPrinterErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("boom"))
	}))
	defer server.Close()
	app := New(func(serverURL string) *coordinator.Service {
		return coordinator.New(httpapi.New(serverURL, server.Client()))
	}, func(mode string) Printer { return output.New(mode, io.Discard) }, strings.NewReader(""))
	err := app.Command(DefaultConfig(server.URL, "agent-1")).Run(context.Background(), []string{"vc", "plan", "list"})
	if err == nil || !strings.Contains(err.Error(), "500 Internal Server Error") {
		t.Fatalf("expected backend error, got %v", err)
	}

	okServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer okServer.Close()
	app = New(func(serverURL string) *coordinator.Service {
		return coordinator.New(httpapi.New(serverURL, okServer.Client()))
	}, func(string) Printer { return failingPrinter{} }, strings.NewReader(""))
	err = app.Command(DefaultConfig(okServer.URL, "agent-1")).Run(context.Background(), []string{"vc", "plan", "list"})
	if err == nil || err.Error() != "print failed" {
		t.Fatalf("expected printer error, got %v", err)
	}
}

type failingPrinter struct{}

func (failingPrinter) Print([]byte) error                 { return errors.New("print failed") }
func (failingPrinter) PrintDocument([]byte, string) error { return errors.New("print failed") }
func (failingPrinter) PrintOutline([]byte) error          { return errors.New("print failed") }
func (failingPrinter) PrintReceipt([]byte) error          { return errors.New("print failed") }
func (failingPrinter) PrintFeedbackList([]byte) error     { return errors.New("print failed") }
func (failingPrinter) PrintFeedbackItem([]byte) error     { return errors.New("print failed") }
