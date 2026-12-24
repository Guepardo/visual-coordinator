package output

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

const documentPayload = `{"plan_id":"p1","revision":2,"review_state":"planning","markdown":"# Title\n\nBody\n","sections":[{"id":"sec_1","position":0,"level":1,"heading":"Title","body_markdown":"Body"},{"id":"sec_2","position":1,"level":0,"heading":"","body_markdown":"Preamble"}]}`

func TestWriterOutlineHumanAndJSON(t *testing.T) {
	var human bytes.Buffer
	if err := New("human", &human).PrintOutline([]byte(documentPayload)); err != nil {
		t.Fatal(err)
	}
	want := "revision: 2 review_state: planning sections: 2\n- sec_1 level=1 bytes=4 heading=\"Title\"\n- sec_2 level=0 bytes=8 heading=\"\"\n"
	if human.String() != want {
		t.Fatalf("out=%q want=%q", human.String(), want)
	}

	var jsonOut bytes.Buffer
	if err := New("json", &jsonOut).PrintOutline([]byte(documentPayload)); err != nil {
		t.Fatal(err)
	}
	if jsonOut.String() != documentPayload+"\n" {
		t.Fatalf("json=%q", jsonOut.String())
	}

	var fallback bytes.Buffer
	if err := New("human", &fallback).PrintOutline([]byte("not-json")); err != nil {
		t.Fatal(err)
	}
	if fallback.String() != "not-json\n" {
		t.Fatalf("fallback=%q", fallback.String())
	}

	var empty bytes.Buffer
	if err := New("human", &empty).PrintOutline(nil); err != nil {
		t.Fatal(err)
	}
	if empty.String() != "" {
		t.Fatalf("empty=%q", empty.String())
	}
}

func TestWriterDocumentHuman(t *testing.T) {
	var full bytes.Buffer
	if err := New("human", &full).PrintDocument([]byte(documentPayload), ""); err != nil {
		t.Fatal(err)
	}
	if full.String() != "# Title\n\nBody\n" {
		t.Fatalf("full=%q", full.String())
	}

	var section bytes.Buffer
	if err := New("human", &section).PrintDocument([]byte(documentPayload), "sec_1"); err != nil {
		t.Fatal(err)
	}
	if section.String() != "# Title\n\nBody\n" {
		t.Fatalf("section=%q", section.String())
	}

	var preamble bytes.Buffer
	if err := New("human", &preamble).PrintDocument([]byte(documentPayload), "sec_2"); err != nil {
		t.Fatal(err)
	}
	if preamble.String() != "Preamble\n" {
		t.Fatalf("preamble=%q", preamble.String())
	}

	var missing bytes.Buffer
	err := New("human", &missing).PrintDocument([]byte(documentPayload), "sec_missing")
	if err == nil || !strings.Contains(err.Error(), `section "sec_missing" not found`) {
		t.Fatalf("err=%v", err)
	}

	noNewline := `{"markdown":"# No newline","sections":[]}`
	var added bytes.Buffer
	if err := New("human", &added).PrintDocument([]byte(noNewline), ""); err != nil {
		t.Fatal(err)
	}
	if added.String() != "# No newline\n" {
		t.Fatalf("added=%q", added.String())
	}

	var emptyDoc bytes.Buffer
	if err := New("human", &emptyDoc).PrintDocument([]byte(`{"markdown":"","sections":[]}`), ""); err != nil {
		t.Fatal(err)
	}
	if emptyDoc.String() != "" {
		t.Fatalf("empty=%q", emptyDoc.String())
	}

	var fallback bytes.Buffer
	if err := New("human", &fallback).PrintDocument([]byte("raw"), ""); err != nil {
		t.Fatal(err)
	}
	if fallback.String() != "raw\n" {
		t.Fatalf("fallback=%q", fallback.String())
	}

	var empty bytes.Buffer
	if err := New("human", &empty).PrintDocument(nil, ""); err != nil {
		t.Fatal(err)
	}
	if empty.String() != "" {
		t.Fatalf("empty=%q", empty.String())
	}
}

func TestWriterDocumentJSONAndSectionFilter(t *testing.T) {
	var raw bytes.Buffer
	if err := New("json", &raw).PrintDocument([]byte(documentPayload), ""); err != nil {
		t.Fatal(err)
	}
	if raw.String() != documentPayload+"\n" {
		t.Fatalf("raw=%q", raw.String())
	}

	var filtered bytes.Buffer
	if err := New("json", &filtered).PrintDocument([]byte(documentPayload), "sec_1"); err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(filtered.String())), &decoded); err != nil {
		t.Fatalf("invalid json %q: %v", filtered.String(), err)
	}
	if decoded["plan_id"] != "p1" || decoded["revision"] != float64(2) || decoded["markdown"] != "# Title\n\nBody" {
		t.Fatalf("decoded=%+v", decoded)
	}
	sections, _ := decoded["sections"].([]any)
	if len(sections) != 1 {
		t.Fatalf("sections=%+v", sections)
	}
	if section, _ := sections[0].(map[string]any); section["id"] != "sec_1" {
		t.Fatalf("section=%+v", section)
	}

	var preamble bytes.Buffer
	if err := New("json", &preamble).PrintDocument([]byte(documentPayload), "sec_2"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(preamble.String(), `"markdown":"Preamble"`) {
		t.Fatalf("preamble=%q", preamble.String())
	}

	var missing bytes.Buffer
	if err := New("json", &missing).PrintDocument([]byte(documentPayload), "nope"); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("err=%v", err)
	}

	var fallback bytes.Buffer
	if err := New("json", &fallback).PrintDocument([]byte("raw-json"), ""); err != nil {
		t.Fatal(err)
	}
	if fallback.String() != "raw-json\n" {
		t.Fatalf("fallback=%q", fallback.String())
	}
	var fallbackSection bytes.Buffer
	if err := New("json", &fallbackSection).PrintDocument([]byte("raw-json"), "sec_1"); err != nil {
		t.Fatal(err)
	}
	if fallbackSection.String() != "raw-json\n" {
		t.Fatalf("fallbackSection=%q", fallbackSection.String())
	}

	var malformedSection bytes.Buffer
	payload := `{"sections":[{"id":"sec_1","body_markdown":"Only body"}]}`
	if err := New("json", &malformedSection).PrintDocument([]byte(payload), "sec_1"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(malformedSection.String(), `"markdown":"Only body"`) {
		t.Fatalf("malformed=%q", malformedSection.String())
	}

	var invalidSections bytes.Buffer
	if err := New("json", &invalidSections).PrintDocument([]byte(`{"sections":[1,{"id":"sec_1","level":1,"heading":"H"}]}`), "sec_1"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(invalidSections.String(), `"markdown":"# H"`) {
		t.Fatalf("invalidSections=%q", invalidSections.String())
	}
}

func TestWriterReceiptHumanAndJSON(t *testing.T) {
	var withSection bytes.Buffer
	if err := New("human", &withSection).PrintReceipt([]byte(`{"revision":3,"section_id":"sec_1"}`)); err != nil {
		t.Fatal(err)
	}
	if withSection.String() != "revision: 3\nsection: sec_1\n" {
		t.Fatalf("withSection=%q", withSection.String())
	}

	var revisionOnly bytes.Buffer
	if err := New("human", &revisionOnly).PrintReceipt([]byte(`{"revision":4}`)); err != nil {
		t.Fatal(err)
	}
	if revisionOnly.String() != "revision: 4\n" {
		t.Fatalf("revisionOnly=%q", revisionOnly.String())
	}

	var jsonOut bytes.Buffer
	if err := New("json", &jsonOut).PrintReceipt([]byte(`{"revision":4,"section_id":"sec_1"}`)); err != nil {
		t.Fatal(err)
	}
	if jsonOut.String() != "{\"revision\":4,\"section_id\":\"sec_1\"}\n" {
		t.Fatalf("json=%q", jsonOut.String())
	}

	var fallback bytes.Buffer
	if err := New("human", &fallback).PrintReceipt([]byte("raw")); err != nil {
		t.Fatal(err)
	}
	if fallback.String() != "raw\n" {
		t.Fatalf("fallback=%q", fallback.String())
	}

	var empty bytes.Buffer
	if err := New("human", &empty).PrintReceipt(nil); err != nil || empty.String() != "" {
		t.Fatalf("empty=%q err=%v", empty.String(), err)
	}
}

func TestWriterFeedbackHumanAndJSON(t *testing.T) {
	listPayload := `{"items":[{"id":"fb_1","revision":4,"section_id":"sec_1","excerpt":"This excerpt is intentionally long so that the writer truncates it for compact output","comment":"Clarify","status":"open","resolution_note":""},{"id":"fb_2","revision":4,"section_id":null,"excerpt":"Short","comment":"General","status":"addressed","resolution_note":"done","addressed_by":"agent-1"}]}`
	var human bytes.Buffer
	if err := New("human", &human).PrintFeedbackList([]byte(listPayload)); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(human.String(), "\n"), "\n")
	if len(lines) != 3 || lines[0] != "feedback: 2" {
		t.Fatalf("human=%q", human.String())
	}
	if !strings.Contains(lines[1], "fb_1 status=open section=sec_1 revision=4") || !strings.Contains(lines[1], `excerpt="This excerpt is intentionally long so th..."`) || !strings.Contains(lines[1], `comment="Clarify" note=""`) {
		t.Fatalf("line1=%q", lines[1])
	}
	if !strings.Contains(lines[2], "fb_2 status=addressed section=- revision=4") || !strings.Contains(lines[2], `note="done" addressed_by="agent-1"`) {
		t.Fatalf("line2=%q", lines[2])
	}

	var emptyList bytes.Buffer
	if err := New("human", &emptyList).PrintFeedbackList([]byte(`{"items":[]}`)); err != nil {
		t.Fatal(err)
	}
	if emptyList.String() != "feedback: 0\n" {
		t.Fatalf("emptyList=%q", emptyList.String())
	}

	var jsonList bytes.Buffer
	if err := New("json", &jsonList).PrintFeedbackList([]byte(listPayload)); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(jsonList.String(), `{"items":`) {
		t.Fatalf("jsonList=%q", jsonList.String())
	}

	var fallbackList bytes.Buffer
	if err := New("human", &fallbackList).PrintFeedbackList([]byte("raw")); err != nil {
		t.Fatal(err)
	}
	if fallbackList.String() != "raw\n" {
		t.Fatalf("fallbackList=%q", fallbackList.String())
	}
	var emptyPayloadList bytes.Buffer
	if err := New("human", &emptyPayloadList).PrintFeedbackList(nil); err != nil || emptyPayloadList.String() != "" {
		t.Fatalf("emptyPayloadList=%q err=%v", emptyPayloadList.String(), err)
	}

	itemPayload := `{"id":"fb_1","revision":4,"section_id":"sec_1","excerpt":"Body","comment":"Clarify","status":"addressed","resolution_note":"updated","addressed_by":"agent-1"}`
	var itemHuman bytes.Buffer
	if err := New("human", &itemHuman).PrintFeedbackItem([]byte(itemPayload)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(itemHuman.String(), "fb_1 status=addressed section=sec_1 revision=4") || !strings.Contains(itemHuman.String(), `note="updated" addressed_by="agent-1"`) {
		t.Fatalf("itemHuman=%q", itemHuman.String())
	}

	var itemJSON bytes.Buffer
	if err := New("json", &itemJSON).PrintFeedbackItem([]byte(itemPayload)); err != nil {
		t.Fatal(err)
	}
	if itemJSON.String() != itemPayload+"\n" {
		t.Fatalf("itemJSON=%q", itemJSON.String())
	}

	var itemFallback bytes.Buffer
	if err := New("human", &itemFallback).PrintFeedbackItem([]byte("raw")); err != nil {
		t.Fatal(err)
	}
	if itemFallback.String() != "raw\n" {
		t.Fatalf("itemFallback=%q", itemFallback.String())
	}
	var itemEmpty bytes.Buffer
	if err := New("human", &itemEmpty).PrintFeedbackItem(nil); err != nil || itemEmpty.String() != "" {
		t.Fatalf("itemEmpty=%q err=%v", itemEmpty.String(), err)
	}
}

func TestWriterRenderHelpers(t *testing.T) {
	if got := renderSectionParts(2, "", "Body"); got != "##\n\nBody" {
		t.Fatalf("got=%q", got)
	}
	if got := renderSectionParts(1, "Heading", ""); got != "# Heading" {
		t.Fatalf("got=%q", got)
	}
	if got := renderSectionParts(0, "ignored", "Body"); got != "Body" {
		t.Fatalf("got=%q", got)
	}
	if got := shorten("short", 10); got != "short" {
		t.Fatalf("got=%q", got)
	}
	if got := shorten("abcdefghij", 5); got != "abcde..." {
		t.Fatalf("got=%q", got)
	}
}

func TestWriterPropagatesWriteErrors(t *testing.T) {
	failErr := errors.New("write failed")
	writeFailedErr = failErr
	w := New("human", failingWriter{})
	if err := w.PrintOutline([]byte(documentPayload)); !errors.Is(err, failErr) {
		t.Fatalf("outline err=%v", err)
	}
	if err := w.PrintDocument([]byte(documentPayload), ""); !errors.Is(err, failErr) {
		t.Fatalf("document err=%v", err)
	}
	if err := w.PrintReceipt([]byte(`{"revision":1,"section_id":"sec_1"}`)); !errors.Is(err, failErr) {
		t.Fatalf("receipt err=%v", err)
	}
	if err := w.PrintFeedbackList([]byte(`{"items":[{"id":"fb_1"}]}`)); !errors.Is(err, failErr) {
		t.Fatalf("list err=%v", err)
	}
	if err := w.PrintFeedbackItem([]byte(`{"id":"fb_1","status":"open"}`)); !errors.Is(err, failErr) {
		t.Fatalf("item err=%v", err)
	}
	if err := New("json", failingWriter{}).Print([]byte(`{"a":1}`)); !errors.Is(err, failErr) {
		t.Fatalf("json err=%v", err)
	}
	if err := New("human", failingWriter{}).Print([]byte(`{"a":1}`)); !errors.Is(err, failErr) {
		t.Fatalf("human err=%v", err)
	}

	// Partial writes: fail after the first successful write to hit error lines
	// after header/prefix output in each renderer.
	w2 := New("human", &failAfterWriter{failAfter: 1, err: failErr})
	if err := w2.PrintOutline([]byte(documentPayload)); !errors.Is(err, failErr) {
		t.Fatalf("outline second err=%v", err)
	}
	if err := w2.PrintFeedbackList([]byte(`{"items":[{"id":"fb_1"}]}`)); !errors.Is(err, failErr) {
		t.Fatalf("list second err=%v", err)
	}
	w3 := New("human", &failAfterWriter{failAfter: 1, err: failErr})
	if err := w3.PrintReceipt([]byte(`{"revision":1,"section_id":"sec_1"}`)); !errors.Is(err, failErr) {
		t.Fatalf("receipt section err=%v", err)
	}
}

type failingWriter struct{}

var writeFailedErr error

func (failingWriter) Write([]byte) (int, error) { return 0, writeFailedErr }

type failAfterWriter struct {
	writes    int
	failAfter int
	err       error
}

func (w *failAfterWriter) Write(p []byte) (int, error) {
	w.writes++
	if w.writes > w.failAfter {
		return 0, w.err
	}
	return len(p), nil
}

func TestWriterJSONPassthrough(t *testing.T) {
	var out bytes.Buffer
	w := New("json", &out)
	if err := w.Print([]byte(`{"a":1}`)); err != nil {
		t.Fatalf("err: %v", err)
	}
	if out.String() != "{\"a\":1}\n" {
		t.Fatalf("out=%q", out.String())
	}
}

func TestWriterHumanPretty(t *testing.T) {
	var out bytes.Buffer
	w := New("human", &out)
	if err := w.Print([]byte(`{"a":1}`)); err != nil {
		t.Fatalf("err: %v", err)
	}
	want := "{\n  \"a\": 1\n}\n"
	if out.String() != want {
		t.Fatalf("out=%q want=%q", out.String(), want)
	}
}

func TestWriterHumanFallbackNonJSON(t *testing.T) {
	var out bytes.Buffer
	w := New("human", &out)
	if err := w.Print([]byte("ok")); err != nil {
		t.Fatalf("err: %v", err)
	}
	if out.String() != "ok\n" {
		t.Fatalf("out=%q", out.String())
	}
}

func TestWriterEmpty(t *testing.T) {
	var out bytes.Buffer
	w := New("human", &out)
	if err := w.Print(nil); err != nil {
		t.Fatalf("err: %v", err)
	}
	if out.String() != "" {
		t.Fatalf("out=%q", out.String())
	}
}
