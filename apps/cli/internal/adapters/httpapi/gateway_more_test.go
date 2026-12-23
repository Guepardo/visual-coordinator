package httpapi

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/visual-coordinator/cli/internal/application/coordinator"
)

func captureServer(t *testing.T, status int, response string) (*httptest.Server, *capturedRequest) {
	t.Helper()
	capture := &capturedRequest{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		capture.method = r.Method
		capture.path = r.URL.Path
		capture.agent = r.Header.Get("X-Agent-Id")
		capture.contentType = r.Header.Get("Content-Type")
		capture.body = string(body)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(response))
	}))
	t.Cleanup(server.Close)
	return server, capture
}

type capturedRequest struct {
	method, path, agent, contentType, body string
}

func TestGatewayRemainingMethods(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		name          string
		call          func(*Gateway) ([]byte, error)
		method, path  string
		bodyFragments []string
	}{
		{
			name:   "list plans",
			call:   func(g *Gateway) ([]byte, error) { return g.ListPlans(ctx, "agent-1") },
			method: http.MethodGet, path: "/api/plans",
		},
		{
			name: "transition plan",
			call: func(g *Gateway) ([]byte, error) {
				return g.TransitionPlan(ctx, "agent-1", "p1", coordinator.Transition{To: "active"})
			},
			method: http.MethodPost, path: "/api/cli/plans/p1/transition",
			bodyFragments: []string{`"to":"active"`},
		},
		{
			name: "create task",
			call: func(g *Gateway) ([]byte, error) {
				return g.CreateTask(ctx, "agent-1", "p1", coordinator.Task{Title: "T", Spec: "S", Position: 2})
			},
			method: http.MethodPost, path: "/api/cli/plans/p1/tasks",
			bodyFragments: []string{`"title":"T"`, `"spec":"S"`, `"position":2`},
		},
		{
			name: "add dependency",
			call: func(g *Gateway) ([]byte, error) {
				return g.AddDependency(ctx, "agent-1", "t2", coordinator.Dependency{DependsOnTaskID: "t1"})
			},
			method: http.MethodPost, path: "/api/cli/tasks/t2/dependencies",
			bodyFragments: []string{`"depends_on_task_id":"t1"`},
		},
		{
			name: "assign task",
			call: func(g *Gateway) ([]byte, error) {
				return g.AssignTask(ctx, "agent-1", "t1", coordinator.Assignment{AgentID: "worker"})
			},
			method: http.MethodPost, path: "/api/cli/tasks/t1/assign",
			bodyFragments: []string{`"agent_id":"worker"`},
		},
		{
			name: "transition task",
			call: func(g *Gateway) ([]byte, error) {
				return g.TransitionTask(ctx, "agent-1", "t1", coordinator.Transition{To: "running"})
			},
			method: http.MethodPost, path: "/api/cli/tasks/t1/transition",
			bodyFragments: []string{`"to":"running"`},
		},
		{
			name: "set result",
			call: func(g *Gateway) ([]byte, error) {
				return g.SetTaskResult(ctx, "agent-1", "t1", coordinator.Result{Value: "done"})
			},
			method: http.MethodPut, path: "/api/cli/tasks/t1/result",
			bodyFragments: []string{`"result":"done"`},
		},
		{
			name: "add log",
			call: func(g *Gateway) ([]byte, error) {
				return g.AddTaskLog(ctx, "agent-1", "t1", coordinator.Log{Level: "info", Message: "msg", Metadata: map[string]any{"step": 1}})
			},
			method: http.MethodPost, path: "/api/cli/tasks/t1/logs",
			bodyFragments: []string{`"level":"info"`, `"message":"msg"`, `"step":1`},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			server, capture := captureServer(t, http.StatusOK, `{"ok":true}`)
			g := New(server.URL, server.Client())
			out, err := tc.call(g)
			if err != nil {
				t.Fatalf("err: %v", err)
			}
			if string(out) != `{"ok":true}` {
				t.Fatalf("out=%s", out)
			}
			if capture.method != tc.method || capture.path != tc.path {
				t.Fatalf("request=%s %s, want %s %s", capture.method, capture.path, tc.method, tc.path)
			}
			wantContentType := ""
			if len(tc.bodyFragments) > 0 {
				wantContentType = "application/json"
			}
			if capture.agent != "agent-1" || capture.contentType != wantContentType {
				t.Fatalf("headers agent=%q ct=%q want ct=%q", capture.agent, capture.contentType, wantContentType)
			}
			for _, fragment := range tc.bodyFragments {
				if !strings.Contains(capture.body, fragment) {
					t.Fatalf("body %q missing %q", capture.body, fragment)
				}
			}
		})
	}
}

func TestGatewayNilClientUsesDefaultClient(t *testing.T) {
	server, capture := captureServer(t, http.StatusOK, `[]`)
	g := New(server.URL+"/", nil)
	if _, err := g.ListPlans(context.Background(), ""); err != nil {
		t.Fatal(err)
	}
	if capture.method != http.MethodGet || capture.path != "/api/plans" || capture.agent != "" || capture.contentType != "" {
		t.Fatalf("unexpected capture: %+v", capture)
	}
}

func TestGatewayTransportAndEncodingErrors(t *testing.T) {
	ctx := context.Background()

	if _, err := New("://bad-url", http.DefaultClient).ListPlans(ctx, ""); err == nil {
		t.Fatal("expected invalid URL error")
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := New("http://127.0.0.1:1", http.DefaultClient).ListPlans(canceled, ""); err == nil {
		t.Fatal("expected request error")
	}
	if _, err := New("http://example.test", http.DefaultClient).AddTaskLog(ctx, "a1", "t1", coordinator.Log{
		Level: "info", Message: "msg", Metadata: map[string]any{"bad": make(chan int)},
	}); err == nil {
		t.Fatal("expected JSON encoding error")
	}

	client := &http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Status: "200 OK", Body: failingReadCloser{}}, nil
	})}
	if _, err := New("http://example.test", client).ListPlans(ctx, ""); err == nil {
		t.Fatal("expected response read error")
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

type failingReadCloser struct{}

func (failingReadCloser) Read([]byte) (int, error) { return 0, errors.New("read failed") }
func (failingReadCloser) Close() error             { return nil }
