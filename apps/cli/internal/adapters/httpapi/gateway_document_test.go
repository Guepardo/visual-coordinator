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

type rawCapture struct {
	method, requestURI, path, agent, contentType, body string
}

func captureRaw(t *testing.T) (*httptest.Server, *rawCapture) {
	t.Helper()
	capture := &rawCapture{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		capture.method = r.Method
		capture.requestURI = r.RequestURI
		capture.path = r.URL.Path
		capture.agent = r.Header.Get("X-Agent-Id")
		capture.contentType = r.Header.Get("Content-Type")
		capture.body = string(body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	t.Cleanup(server.Close)
	return server, capture
}

func TestGatewayGetDocument(t *testing.T) {
	server, capture := captureRaw(t)
	g := New(server.URL, server.Client())
	out, err := g.GetDocument(context.Background(), "agent-1", "plan/with space")
	if err != nil || string(out) != `{"ok":true}` {
		t.Fatalf("out=%s err=%v", out, err)
	}
	if capture.method != http.MethodGet || capture.requestURI != "/api/plans/plan%2Fwith%20space/document" {
		t.Fatalf("request=%s %s", capture.method, capture.requestURI)
	}
	if capture.agent != "agent-1" || capture.contentType != "" || capture.body != "" {
		t.Fatalf("capture=%+v", capture)
	}
}

func TestGatewayReplaceDocument(t *testing.T) {
	server, capture := captureRaw(t)
	g := New(server.URL, server.Client())
	_, err := g.ReplaceDocument(context.Background(), "agent-1", "p/1", coordinator.DocumentInput{IfRevision: 0, Markdown: "# Title\n\nBody\n"})
	if err != nil {
		t.Fatal(err)
	}
	if capture.method != http.MethodPut || capture.path != "/api/cli/plans/p/1/document" {
		t.Fatalf("request=%s %s", capture.method, capture.path)
	}
	if capture.contentType != "application/json" || !strings.Contains(capture.body, `"if_revision":0`) ||
		!strings.Contains(capture.body, `"markdown":"# Title\n\nBody\n"`) {
		t.Fatalf("body=%s ct=%s", capture.body, capture.contentType)
	}
}

func TestGatewayAddSection(t *testing.T) {
	server, capture := captureRaw(t)
	g := New(server.URL, server.Client())
	_, err := g.AddSection(context.Background(), "agent-1", "p1", coordinator.SectionInput{
		IfRevision: 2, Heading: "Details", Level: 3, BodyMarkdown: "Body", AfterSectionID: "sec_a",
	})
	if err != nil {
		t.Fatal(err)
	}
	if capture.method != http.MethodPost || capture.path != "/api/cli/plans/p1/document/sections" {
		t.Fatalf("request=%s %s", capture.method, capture.path)
	}
	for _, fragment := range []string{`"if_revision":2`, `"heading":"Details"`, `"level":3`, `"body_markdown":"Body"`, `"after_section_id":"sec_a"`} {
		if !strings.Contains(capture.body, fragment) {
			t.Fatalf("body %s missing %s", capture.body, fragment)
		}
	}

	server2, capture2 := captureRaw(t)
	g2 := New(server2.URL, server2.Client())
	if _, err := g2.AddSection(context.Background(), "agent-1", "p1", coordinator.SectionInput{IfRevision: 1, Heading: "H", Level: 1}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(capture2.body, "after_section_id") {
		t.Fatalf("unexpected after_section_id in %s", capture2.body)
	}
}

func TestGatewayUpdateSectionEncodesPatchFields(t *testing.T) {
	heading := "New"
	level := 2
	body := "Body"
	server, capture := captureRaw(t)
	g := New(server.URL, server.Client())
	_, err := g.UpdateSection(context.Background(), "agent-1", "p1", "sec/1", coordinator.SectionPatch{
		IfRevision: 4, Heading: &heading, Level: &level, BodyMarkdown: &body,
	})
	if err != nil {
		t.Fatal(err)
	}
	if capture.method != http.MethodPatch || capture.requestURI != "/api/cli/plans/p1/document/sections/sec%2F1" {
		t.Fatalf("request=%s %s", capture.method, capture.requestURI)
	}
	for _, fragment := range []string{`"if_revision":4`, `"heading":"New"`, `"level":2`, `"body_markdown":"Body"`} {
		if !strings.Contains(capture.body, fragment) {
			t.Fatalf("body %s missing %s", capture.body, fragment)
		}
	}
	if strings.Contains(capture.body, "append_markdown") {
		t.Fatalf("unexpected append_markdown in %s", capture.body)
	}

	appendValue := ""
	server2, capture2 := captureRaw(t)
	g2 := New(server2.URL, server2.Client())
	if _, err := g2.UpdateSection(context.Background(), "agent-1", "p1", "sec_1", coordinator.SectionPatch{
		IfRevision: 0, AppendMarkdown: &appendValue,
	}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(capture2.body, `"append_markdown":""`) || strings.Contains(capture2.body, "body_markdown") ||
		strings.Contains(capture2.body, "heading") || strings.Contains(capture2.body, "level") {
		t.Fatalf("body=%s", capture2.body)
	}
}

func TestGatewayRemoveSectionAndQuery(t *testing.T) {
	server, capture := captureRaw(t)
	g := New(server.URL, server.Client())
	_, err := g.RemoveSection(context.Background(), "agent-1", "p1", "sec 1", 0)
	if err != nil {
		t.Fatal(err)
	}
	if capture.method != http.MethodDelete || capture.requestURI != "/api/cli/plans/p1/document/sections/sec%201?if_revision=0" {
		t.Fatalf("request=%s %s", capture.method, capture.requestURI)
	}
	if capture.body != "" || capture.contentType != "" {
		t.Fatalf("capture=%+v", capture)
	}
}

func TestGatewaySubmitPlan(t *testing.T) {
	server, capture := captureRaw(t)
	g := New(server.URL, server.Client())
	_, err := g.SubmitPlan(context.Background(), "agent-1", "p1", 5)
	if err != nil {
		t.Fatal(err)
	}
	if capture.method != http.MethodPost || capture.path != "/api/cli/plans/p1/submit" {
		t.Fatalf("request=%s %s", capture.method, capture.path)
	}
	if !strings.Contains(capture.body, `"if_revision":5`) {
		t.Fatalf("body=%s", capture.body)
	}
}

func TestGatewayListFeedbackOpenFilter(t *testing.T) {
	server, capture := captureRaw(t)
	g := New(server.URL, server.Client())
	if _, err := g.ListFeedback(context.Background(), "agent-1", "p/1", false); err != nil {
		t.Fatal(err)
	}
	if capture.method != http.MethodGet || capture.requestURI != "/api/plans/p%2F1/feedback" {
		t.Fatalf("request=%s %s", capture.method, capture.requestURI)
	}
	if _, err := g.ListFeedback(context.Background(), "agent-1", "p1", true); err != nil {
		t.Fatal(err)
	}
	if capture.requestURI != "/api/plans/p1/feedback?open=true" {
		t.Fatalf("request=%s", capture.requestURI)
	}
}

func TestGatewayResolveFeedback(t *testing.T) {
	server, capture := captureRaw(t)
	g := New(server.URL, server.Client())
	_, err := g.ResolveFeedback(context.Background(), "agent-1", "fb/1", "")
	if err != nil {
		t.Fatal(err)
	}
	if capture.method != http.MethodPost || capture.requestURI != "/api/cli/feedback/fb%2F1/resolve" {
		t.Fatalf("request=%s %s", capture.method, capture.requestURI)
	}
	if !strings.Contains(capture.body, `"note":""`) {
		t.Fatalf("body=%s", capture.body)
	}
	if _, err := g.ResolveFeedback(context.Background(), "agent-1", "fb_1", "updated"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(capture.body, `"note":"updated"`) {
		t.Fatalf("body=%s", capture.body)
	}
}
