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

func TestTaskDependencyAddCommand(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/cli/tasks/task-2/dependencies" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"task_id":"task-2","depends_on_task_id":"task-1"}`))
	}))
	defer server.Close()

	var out strings.Builder
	app := New(func(serverURL string) *coordinator.Service {
		return coordinator.New(httpapi.New(serverURL, server.Client()))
	}, func(mode string) Printer { return output.New(mode, &out) }, strings.NewReader(""))

	err := app.Command(DefaultConfig(server.URL, "agent-1")).Run(context.Background(), []string{"vc", "task", "dependency", "add", "task-2", "--depends-on", "task-1", "--output", "json"})
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if !strings.Contains(out.String(), `"depends_on_task_id":"task-1"`) {
		t.Fatalf("output = %q", out.String())
	}
}
