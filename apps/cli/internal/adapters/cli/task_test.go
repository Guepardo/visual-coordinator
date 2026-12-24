package cli

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/visual-coordinator/cli/internal/adapters/httpapi"
	"github.com/visual-coordinator/cli/internal/adapters/output"
	"github.com/visual-coordinator/cli/internal/application/coordinator"
)

func TestTaskShowCommandFetchesTask(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/cli/tasks/task-1" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("X-Agent-Id"); got != "worker-1" {
			t.Fatalf("agent header = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"task":{"id":"task-1","spec":"do it"}}`))
	}))
	defer server.Close()

	var out strings.Builder
	app := New(func(serverURL string) *coordinator.Service {
		return coordinator.New(httpapi.New(serverURL, server.Client()))
	}, func(mode string) Printer { return output.New(mode, &out) }, strings.NewReader(""))

	err := app.Command(DefaultConfig(server.URL, "worker-1")).Run(context.Background(), []string{"vc", "task", "show", "task-1", "--output", "json"})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(out.String(), `"spec":"do it"`) {
		t.Fatalf("output = %q", out.String())
	}
}
