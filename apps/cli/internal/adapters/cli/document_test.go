package cli

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/urfave/cli/v3"
	"github.com/visual-coordinator/cli/internal/adapters/httpapi"
	"github.com/visual-coordinator/cli/internal/adapters/output"
	"github.com/visual-coordinator/cli/internal/application/coordinator"
)

type capturedCLIRequest struct {
	calls                              int
	method, path, rawQuery, requestURI string
	agent, contentType, body           string
}

func runCLIWithReader(t *testing.T, args []string, outputMode string, status int, response string, stdin io.Reader) (string, capturedCLIRequest, error) {
	t.Helper()
	var mu sync.Mutex
	var capture capturedCLIRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		mu.Lock()
		capture.calls++
		capture.method = r.Method
		capture.path = r.URL.Path
		capture.rawQuery = r.URL.RawQuery
		capture.requestURI = r.RequestURI
		capture.agent = r.Header.Get("X-Agent-Id")
		capture.contentType = r.Header.Get("Content-Type")
		capture.body = string(body)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(response))
	}))
	defer server.Close()

	var out strings.Builder
	app := New(func(serverURL string) *coordinator.Service {
		return coordinator.New(httpapi.New(serverURL, server.Client()))
	}, func(mode string) Printer {
		return output.New(mode, &out)
	}, stdin)
	fullArgs := append([]string{"vc", "--output", outputMode}, args...)
	err := app.Command(DefaultConfig(server.URL, "agent-1")).Run(context.Background(), fullArgs)
	mu.Lock()
	defer mu.Unlock()
	return out.String(), capture, err
}

func runCLI(t *testing.T, args []string, outputMode string, status int, response, stdinText string) (string, capturedCLIRequest, error) {
	t.Helper()
	return runCLIWithReader(t, args, outputMode, status, response, strings.NewReader(stdinText))
}

const cliDocumentResponse = `{"plan_id":"p1","revision":2,"review_state":"planning","submitted_revision":null,"approved_revision":null,"updated_at":"2026-12-23T22:00:00Z","updated_by":"agent-1","markdown":"# Title\n\nBody\n","sections":[{"id":"sec_1","position":0,"level":1,"heading":"Title","body_markdown":"Body"},{"id":"sec_2","position":1,"level":0,"heading":"","body_markdown":"Preamble"}]}`

func TestDocumentCommandMatrixJSON(t *testing.T) {
	fileDir := t.TempDir()
	filePath := filepath.Join(fileDir, "doc.md")
	if err := os.WriteFile(filePath, []byte("# File Doc\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	receipt := `{"revision":5,"section_id":"sec_1"}`

	cases := []struct {
		name       string
		args       []string
		stdin      string
		status     int
		response   string
		wantMethod string
		wantPath   string
		wantQuery  string
		wantBody   []string
		notBody    []string
		wantOutput string
		wantCT     string
	}{
		{
			name: "doc outline", args: []string{"plan", "doc", "outline", "p1"},
			status: http.StatusOK, response: cliDocumentResponse,
			wantMethod: http.MethodGet, wantPath: "/api/plans/p1/document",
			wantOutput: cliDocumentResponse + "\n",
		},
		{
			name: "doc show", args: []string{"plan", "doc", "show", "p1"},
			status: http.StatusOK, response: cliDocumentResponse,
			wantMethod: http.MethodGet, wantPath: "/api/plans/p1/document",
			wantOutput: cliDocumentResponse + "\n",
		},
		{
			name: "doc show section filters json", args: []string{"plan", "doc", "show", "p1", "--section", "sec_1"},
			status: http.StatusOK, response: cliDocumentResponse,
			wantMethod: http.MethodGet, wantPath: "/api/plans/p1/document",
		},
		{
			name:   "doc replace stdin revision zero",
			args:   []string{"plan", "doc", "replace", "p1", "--if-revision", "0", "--file", "-"},
			stdin:  "# Doc\n",
			status: http.StatusOK, response: `{"revision":1}`,
			wantMethod: http.MethodPut, wantPath: "/api/cli/plans/p1/document",
			wantBody:   []string{`"if_revision":0`, `"markdown":"# Doc\n"`},
			wantOutput: "{\"revision\":1}\n", wantCT: "application/json",
		},
		{
			name:   "doc replace file path",
			args:   []string{"plan", "doc", "replace", "p1", "--if-revision", "1", "--file", filePath},
			status: http.StatusOK, response: `{"revision":2}`,
			wantMethod: http.MethodPut, wantPath: "/api/cli/plans/p1/document",
			wantBody:   []string{`"if_revision":1`, `"markdown":"# File Doc\n"`},
			wantOutput: "{\"revision\":2}\n", wantCT: "application/json",
		},
		{
			name:   "doc set heading level and body",
			args:   []string{"plan", "doc", "set", "p1", "sec_1", "--if-revision", "2", "--heading", "Heading", "--level", "2", "--file", "-"},
			stdin:  "Body\n",
			status: http.StatusOK, response: receipt,
			wantMethod: http.MethodPatch, wantPath: "/api/cli/plans/p1/document/sections/sec_1",
			wantBody:   []string{`"if_revision":2`, `"heading":"Heading"`, `"level":2`, `"body_markdown":"Body\n"`},
			notBody:    []string{"append_markdown"},
			wantOutput: receipt + "\n", wantCT: "application/json",
		},
		{
			name:   "doc set body only",
			args:   []string{"plan", "doc", "set", "p1", "sec_1", "--if-revision", "2", "--file", "-"},
			stdin:  "Only body",
			status: http.StatusOK, response: `{"revision":3,"section_id":"sec_1"}`,
			wantMethod: http.MethodPatch, wantPath: "/api/cli/plans/p1/document/sections/sec_1",
			wantBody:   []string{`"if_revision":2`, `"body_markdown":"Only body"`},
			notBody:    []string{"heading", "level", "append_markdown"},
			wantOutput: "{\"revision\":3,\"section_id\":\"sec_1\"}\n", wantCT: "application/json",
		},
		{
			name:   "doc append",
			args:   []string{"plan", "doc", "append", "p1", "sec_1", "--if-revision", "3", "--file", "-"},
			stdin:  "+ more\n",
			status: http.StatusOK, response: receipt,
			wantMethod: http.MethodPatch, wantPath: "/api/cli/plans/p1/document/sections/sec_1",
			wantBody:   []string{`"if_revision":3`, `"append_markdown":"+ more\n"`},
			notBody:    []string{"body_markdown", "heading", "level"},
			wantOutput: receipt + "\n", wantCT: "application/json",
		},
		{
			name:   "doc add with after",
			args:   []string{"plan", "doc", "add", "p1", "--if-revision", "1", "--heading", "New", "--level", "3", "--after", "sec_a", "--file", "-"},
			stdin:  "Body",
			status: http.StatusOK, response: `{"revision":2,"section_id":"sec_new"}`,
			wantMethod: http.MethodPost, wantPath: "/api/cli/plans/p1/document/sections",
			wantBody:   []string{`"if_revision":1`, `"heading":"New"`, `"level":3`, `"body_markdown":"Body"`, `"after_section_id":"sec_a"`},
			wantOutput: "{\"revision\":2,\"section_id\":\"sec_new\"}\n", wantCT: "application/json",
		},
		{
			name:   "doc add defaults level one",
			args:   []string{"plan", "doc", "add", "p1", "--if-revision", "1", "--heading", "New", "--file", "-"},
			stdin:  "Body",
			status: http.StatusOK, response: `{"revision":2,"section_id":"sec_new"}`,
			wantMethod: http.MethodPost, wantPath: "/api/cli/plans/p1/document/sections",
			wantBody:   []string{`"if_revision":1`, `"heading":"New"`, `"level":1`, `"body_markdown":"Body"`},
			notBody:    []string{"after_section_id"},
			wantOutput: "{\"revision\":2,\"section_id\":\"sec_new\"}\n", wantCT: "application/json",
		},
		{
			name:   "doc remove",
			args:   []string{"plan", "doc", "remove", "p1", "sec_1", "--if-revision", "4"},
			status: http.StatusOK, response: receipt,
			wantMethod: http.MethodDelete, wantPath: "/api/cli/plans/p1/document/sections/sec_1",
			wantQuery:  "if_revision=4",
			wantOutput: receipt + "\n", wantCT: "",
		},
		{
			name:   "plan submit",
			args:   []string{"plan", "submit", "p1", "--if-revision", "0"},
			status: http.StatusOK, response: `{"revision":0}`,
			wantMethod: http.MethodPost, wantPath: "/api/cli/plans/p1/submit",
			wantBody:   []string{`"if_revision":0`},
			wantOutput: "{\"revision\":0}\n", wantCT: "application/json",
		},
		{
			name: "feedback list", args: []string{"plan", "feedback", "list", "p1"},
			status: http.StatusOK, response: `{"items":[]}`,
			wantMethod: http.MethodGet, wantPath: "/api/plans/p1/feedback",
			wantOutput: "{\"items\":[]}\n",
		},
		{
			name: "feedback list open", args: []string{"plan", "feedback", "list", "p1", "--open"},
			status: http.StatusOK, response: `{"items":[]}`,
			wantMethod: http.MethodGet, wantPath: "/api/plans/p1/feedback",
			wantQuery:  "open=true",
			wantOutput: "{\"items\":[]}\n",
		},
		{
			name: "feedback resolve with note", args: []string{"plan", "feedback", "resolve", "fb_1", "--note", "fixed"},
			status: http.StatusOK, response: `{"id":"fb_1","status":"addressed"}`,
			wantMethod: http.MethodPost, wantPath: "/api/cli/feedback/fb_1/resolve",
			wantBody:   []string{`"note":"fixed"`},
			wantOutput: "{\"id\":\"fb_1\",\"status\":\"addressed\"}\n", wantCT: "application/json",
		},
		{
			name: "feedback resolve without note", args: []string{"plan", "feedback", "resolve", "fb_1"},
			status: http.StatusOK, response: `{"id":"fb_1","status":"addressed"}`,
			wantMethod: http.MethodPost, wantPath: "/api/cli/feedback/fb_1/resolve",
			wantBody:   []string{`"note":""`},
			wantOutput: "{\"id\":\"fb_1\",\"status\":\"addressed\"}\n", wantCT: "application/json",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, capture, err := runCLI(t, tc.args, "json", tc.status, tc.response, tc.stdin)
			if err != nil {
				t.Fatalf("run error: %v", err)
			}
			if capture.calls != 1 {
				t.Fatalf("calls=%d", capture.calls)
			}
			if capture.method != tc.wantMethod || capture.path != tc.wantPath {
				t.Fatalf("request=%s %s, want %s %s", capture.method, capture.path, tc.wantMethod, tc.wantPath)
			}
			if capture.rawQuery != tc.wantQuery {
				t.Fatalf("query=%q, want %q", capture.rawQuery, tc.wantQuery)
			}
			if capture.agent != "agent-1" {
				t.Fatalf("agent=%q", capture.agent)
			}
			if capture.contentType != tc.wantCT {
				t.Fatalf("content-type=%q, want %q", capture.contentType, tc.wantCT)
			}
			for _, fragment := range tc.wantBody {
				if !strings.Contains(capture.body, fragment) {
					t.Fatalf("body %s missing %s", capture.body, fragment)
				}
			}
			for _, fragment := range tc.notBody {
				if strings.Contains(capture.body, fragment) {
					t.Fatalf("body %s unexpectedly contains %s", capture.body, fragment)
				}
			}
			if tc.name == "doc show section filters json" {
				var decoded map[string]any
				if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &decoded); err != nil {
					t.Fatalf("invalid json output %q: %v", out, err)
				}
				if decoded["markdown"] != "# Title\n\nBody" {
					t.Fatalf("filtered markdown=%v", decoded["markdown"])
				}
				sections, _ := decoded["sections"].([]any)
				if len(sections) != 1 {
					t.Fatalf("filtered sections=%+v", sections)
				}
				return
			}
			if out != tc.wantOutput {
				t.Fatalf("output=%q, want %q", out, tc.wantOutput)
			}
		})
	}
}

func TestDocumentHumanOutputs(t *testing.T) {
	t.Run("show prints pure markdown", func(t *testing.T) {
		out, _, err := runCLI(t, []string{"plan", "doc", "show", "p1"}, "human", http.StatusOK, cliDocumentResponse, "")
		if err != nil {
			t.Fatal(err)
		}
		if out != "# Title\n\nBody\n" || strings.Contains(out, `"plan_id"`) {
			t.Fatalf("out=%q", out)
		}
	})

	t.Run("show section prints section markdown", func(t *testing.T) {
		out, _, err := runCLI(t, []string{"plan", "doc", "show", "p1", "--section", "sec_1"}, "human", http.StatusOK, cliDocumentResponse, "")
		if err != nil {
			t.Fatal(err)
		}
		if out != "# Title\n\nBody\n" {
			t.Fatalf("out=%q", out)
		}
	})

	t.Run("show missing section errors", func(t *testing.T) {
		out, _, err := runCLI(t, []string{"plan", "doc", "show", "p1", "--section", "missing"}, "human", http.StatusOK, cliDocumentResponse, "")
		if err == nil || !strings.Contains(err.Error(), `section "missing" not found`) {
			t.Fatalf("err=%v out=%q", err, out)
		}
	})

	t.Run("outline compact", func(t *testing.T) {
		out, _, err := runCLI(t, []string{"plan", "doc", "outline", "p1"}, "human", http.StatusOK, cliDocumentResponse, "")
		if err != nil {
			t.Fatal(err)
		}
		want := "revision: 2 review_state: planning sections: 2\n- sec_1 level=1 bytes=4 heading=\"Title\"\n- sec_2 level=0 bytes=8 heading=\"\"\n"
		if out != want {
			t.Fatalf("out=%q want=%q", out, want)
		}
	})

	t.Run("mutation receipts", func(t *testing.T) {
		out, _, err := runCLI(t, []string{"plan", "doc", "replace", "p1", "--if-revision", "0", "--file", "-"}, "human", http.StatusOK, `{"revision":1}`, "# Doc\n")
		if err != nil || out != "revision: 1\n" {
			t.Fatalf("out=%q err=%v", out, err)
		}
		out, _, err = runCLI(t, []string{"plan", "doc", "add", "p1", "--if-revision", "1", "--heading", "H", "--file", "-"}, "human", http.StatusOK, `{"revision":2,"section_id":"sec_9"}`, "Body")
		if err != nil || out != "revision: 2\nsection: sec_9\n" {
			t.Fatalf("out=%q err=%v", out, err)
		}
		out, _, err = runCLI(t, []string{"plan", "submit", "p1", "--if-revision", "2"}, "human", http.StatusOK, `{"revision":2}`, "")
		if err != nil || out != "revision: 2\n" {
			t.Fatalf("out=%q err=%v", out, err)
		}
	})

	t.Run("feedback list compact", func(t *testing.T) {
		payload := `{"items":[{"id":"fb_1","plan_id":"p1","batch_id":"b1","revision":2,"section_id":"sec_1","section_heading":"Title","excerpt":"Body","comment":"Clarify","status":"open","resolution_note":"","addressed_by":"","created_at":"2026-12-23T22:00:00Z","addressed_at":null}]}`
		out, _, err := runCLI(t, []string{"plan", "feedback", "list", "p1", "--open"}, "human", http.StatusOK, payload, "")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out, "feedback: 1\n- fb_1 status=open section=sec_1 revision=2") || !strings.Contains(out, `excerpt="Body" comment="Clarify" note=""`) {
			t.Fatalf("out=%q", out)
		}
	})

	t.Run("feedback resolve compact", func(t *testing.T) {
		payload := `{"id":"fb_1","plan_id":"p1","batch_id":"b1","revision":2,"section_id":"sec_1","section_heading":"Title","excerpt":"Body","comment":"Clarify","status":"addressed","resolution_note":"done","addressed_by":"agent-1","created_at":"2026-12-23T22:00:00Z","addressed_at":"2026-12-23T22:01:00Z"}`
		out, _, err := runCLI(t, []string{"plan", "feedback", "resolve", "fb_1", "--note", "done"}, "human", http.StatusOK, payload, "")
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out, "fb_1 status=addressed section=sec_1 revision=2") || !strings.Contains(out, `note="done" addressed_by="agent-1"`) {
			t.Fatalf("out=%q", out)
		}
	})
}

func TestDocumentLocalValidationDoesNotCallHTTP(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		stdin   string
		wantErr string
	}{
		{
			name: "replace missing revision", args: []string{"plan", "doc", "replace", "p1", "--file", "-"}, stdin: "# Doc",
			wantErr: "--if-revision is required",
		},
		{
			name: "replace missing file", args: []string{"plan", "doc", "replace", "p1", "--if-revision", "0"},
			wantErr: "--file is required",
		},
		{
			name: "replace empty file flag", args: []string{"plan", "doc", "replace", "p1", "--if-revision", "0", "--file", ""},
			wantErr: "--file is required",
		},
		{
			name: "set missing revision", args: []string{"plan", "doc", "set", "p1", "sec_1", "--file", "-"}, stdin: "Body",
			wantErr: "--if-revision is required",
		},
		{
			name: "set missing file", args: []string{"plan", "doc", "set", "p1", "sec_1", "--if-revision", "1", "--heading", "H"},
			wantErr: "--file is required",
		},
		{
			name: "append missing revision", args: []string{"plan", "doc", "append", "p1", "sec_1", "--file", "-"}, stdin: "More",
			wantErr: "--if-revision is required",
		},
		{
			name: "append missing file", args: []string{"plan", "doc", "append", "p1", "sec_1", "--if-revision", "1"},
			wantErr: "--file is required",
		},
		{
			name: "add missing revision", args: []string{"plan", "doc", "add", "p1", "--heading", "H", "--file", "-"}, stdin: "Body",
			wantErr: "--if-revision is required",
		},
		{
			name: "add missing heading", args: []string{"plan", "doc", "add", "p1", "--if-revision", "1", "--file", "-"}, stdin: "Body",
			wantErr: "--heading is required",
		},
		{
			name: "add missing file", args: []string{"plan", "doc", "add", "p1", "--if-revision", "1", "--heading", "H"},
			wantErr: "--file is required",
		},
		{
			name: "remove missing revision", args: []string{"plan", "doc", "remove", "p1", "sec_1"},
			wantErr: "--if-revision is required",
		},
		{
			name: "submit missing revision", args: []string{"plan", "submit", "p1"},
			wantErr: "--if-revision is required",
		},
		{
			name: "replace missing file path", args: []string{"plan", "doc", "replace", "p1", "--if-revision", "0", "--file", "/no/such/file.md"},
			wantErr: "read markdown file",
		},
		{
			name: "replace missing required plan id", args: []string{"plan", "doc", "outline"},
			wantErr: "Required argument",
		},
		{
			name: "submit missing required plan id", args: []string{"plan", "submit"},
			wantErr: "Required argument",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, capture, err := runCLI(t, tc.args, "json", http.StatusOK, `{"ok":true}`, tc.stdin)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("err=%v, want %q", err, tc.wantErr)
			}
			if capture.calls != 0 {
				t.Fatalf("expected no HTTP call, got %d", capture.calls)
			}
		})
	}
}

func TestDocumentStdinReadError(t *testing.T) {
	_, capture, err := runCLIWithReader(t, []string{"plan", "doc", "replace", "p1", "--if-revision", "0", "--file", "-"}, "json", http.StatusOK, `{}`, errReader{})
	if err == nil || !strings.Contains(err.Error(), "read markdown from stdin") {
		t.Fatalf("err=%v", err)
	}
	if capture.calls != 0 {
		t.Fatalf("expected no HTTP call, got %d", capture.calls)
	}
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, errors.New("stdin failed") }

func TestDocumentHTTPErrorsPropagateBackendMessage(t *testing.T) {
	cases := []struct {
		name     string
		args     []string
		status   int
		response string
		want     []string
	}{
		{
			name:     "conflict with current revision",
			args:     []string{"plan", "doc", "replace", "p1", "--if-revision", "1", "--file", "-"},
			status:   http.StatusConflict,
			response: `{"error":{"code":"conflict","message":"revision conflict: current revision is 2","current_revision":2}}`,
			want:     []string{"409 Conflict", "revision conflict: current revision is 2", "current_revision"},
		},
		{
			name:     "bad request",
			args:     []string{"plan", "doc", "outline", "p1"},
			status:   http.StatusBadRequest,
			response: `{"error":{"code":"invalid_request","message":"bad request detail"}}`,
			want:     []string{"400 Bad Request", "bad request detail"},
		},
		{
			name:     "not found plan",
			args:     []string{"plan", "doc", "show", "missing"},
			status:   http.StatusNotFound,
			response: `{"error":{"code":"not_found","message":"plan not found"}}`,
			want:     []string{"404 Not Found", "plan not found"},
		},
		{
			name:     "resolve conflict",
			args:     []string{"plan", "feedback", "resolve", "fb_1", "--note", "again"},
			status:   http.StatusConflict,
			response: `{"error":{"code":"conflict","message":"feedback already addressed"}}`,
			want:     []string{"409 Conflict", "feedback already addressed"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := runCLI(t, tc.args, "human", tc.status, tc.response, "Body")
			if err == nil {
				t.Fatal("expected error")
			}
			for _, fragment := range tc.want {
				if !strings.Contains(err.Error(), fragment) {
					t.Fatalf("err=%q missing %q", err.Error(), fragment)
				}
			}
		})
	}
}

func TestNoApprovalCommandsInCLI(t *testing.T) {
	app := New(func(string) *coordinator.Service {
		return coordinator.New(httpapi.New("http://example.invalid", http.DefaultClient))
	}, func(mode string) Printer { return output.New(mode, io.Discard) }, strings.NewReader(""))
	command := app.Command(DefaultConfig("http://example.invalid", "agent-1"))
	var walk func(*cli.Command, string)
	walk = func(cmd *cli.Command, prefix string) {
		for _, child := range cmd.Commands {
			name := strings.ToLower(child.Name)
			if strings.Contains(name, "approv") {
				t.Fatalf("CLI must not expose approval command %q", prefix+" "+child.Name)
			}
			walk(child, prefix+" "+child.Name)
		}
	}
	walk(command, "")
}
