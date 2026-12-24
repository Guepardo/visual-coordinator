package httpadapter

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/visual-coordinator/backend/internal/adapters/persistence/sqlite"
	planapp "github.com/visual-coordinator/backend/internal/application/plan"
	domainplan "github.com/visual-coordinator/backend/internal/domain/plan"
	"github.com/visual-coordinator/backend/internal/infrastructure/events"
)

func approvePlanForTaskFixture(t *testing.T, repository *sqlite.Repository, planID string) {
	t.Helper()
	ctx := context.Background()
	sections, err := domainplan.ParseMarkdown("# Fixture\n\nBody\n")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repository.ReplacePlanDocument(ctx, planID, 0, sections, "fixture"); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.SubmitPlanDocument(ctx, planID, 1, "fixture"); err != nil {
		t.Fatal(err)
	}
	if _, err := repository.ApprovePlanDocument(ctx, planID, 1, "fixture"); err != nil {
		t.Fatal(err)
	}
}

func TestCLIAndFrontendPlanFlow(t *testing.T) {
	store, err := sqlite.Open(context.Background(), ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	repository := sqlite.NewRepository(store)
	handler := NewServer(planapp.NewService(repository)).Handler()
	request := httptest.NewRequest(http.MethodPost, "/api/cli/plans", bytes.NewBufferString(`{"title":"MVP","description":"graph"}`))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected plan creation, got %d", recorder.Code)
	}
	var plan map[string]any
	if err := json.NewDecoder(recorder.Body).Decode(&plan); err != nil {
		t.Fatal(err)
	}
	planID, ok := plan["id"].(string)
	if !ok {
		t.Fatal("missing plan id")
	}
	approvePlanForTaskFixture(t, repository, planID)

	request = httptest.NewRequest(http.MethodPost, "/api/cli/plans/"+planID+"/tasks", bytes.NewBufferString(`{"title":"First","spec":"do it"}`))
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected task creation, got %d", recorder.Code)
	}
	var task map[string]any
	if err := json.NewDecoder(recorder.Body).Decode(&task); err != nil {
		t.Fatal(err)
	}
	taskID, ok := task["id"].(string)
	if !ok {
		t.Fatal("missing task id")
	}
	request = httptest.NewRequest(http.MethodPost, "/api/cli/tasks/"+taskID+"/assign", bytes.NewBufferString(`{"agent_id":"agent-1"}`))
	request.Header.Set("X-Agent-Id", "agent-1")
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected task assignment, got %d", recorder.Code)
	}
	request = httptest.NewRequest(http.MethodPost, "/api/cli/tasks/"+taskID+"/logs", bytes.NewBufferString(`{"level":"info","message":"Executando"}`))
	request.Header.Set("X-Agent-Id", "agent-1")
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected task log creation, got %d", recorder.Code)
	}
	request = httptest.NewRequest(http.MethodGet, "/api/plans/"+planID+"/tasks/"+taskID, nil)
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected task detail, got %d", recorder.Code)
	}
	var detail struct {
		Logs []any `json:"logs"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&detail); err != nil {
		t.Fatal(err)
	}
	if len(detail.Logs) != 1 {
		t.Fatalf("expected one task log, got %+v", detail)
	}
	request = httptest.NewRequest(http.MethodGet, "/api/plans/"+planID, nil)
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected aggregate, got %d", recorder.Code)
	}
	var aggregate struct {
		Tasks  []any `json:"tasks"`
		Events []any `json:"events"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&aggregate); err != nil {
		t.Fatal(err)
	}
	if len(aggregate.Tasks) != 1 || len(aggregate.Events) == 0 {
		t.Fatalf("expected task and events, got %+v", aggregate)
	}
}

func TestListPlansReturnsArraysWhenThereIsNoData(t *testing.T) {
	store, err := sqlite.Open(context.Background(), ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	handler := NewServer(planapp.NewService(sqlite.NewRepository(store))).Handler()

	request := httptest.NewRequest(http.MethodGet, "/api/plans", nil)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected plans response, got %d", recorder.Code)
	}

	var response struct {
		Plans        []json.RawMessage `json:"plans"`
		RunningTasks []json.RawMessage `json:"running_tasks"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}
	if response.Plans == nil || response.RunningTasks == nil {
		t.Fatalf("expected arrays in empty response, got %+v", response)
	}
}

func TestGetTaskByIDForWorker(t *testing.T) {
	store, err := sqlite.Open(context.Background(), ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	repository := sqlite.NewRepository(store)
	handler := NewServer(planapp.NewService(repository)).Handler()

	req := httptest.NewRequest(http.MethodPost, "/api/cli/plans", bytes.NewBufferString(`{"title":"MVP","description":"graph"}`))
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	var plan map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&plan); err != nil {
		t.Fatal(err)
	}
	planID := plan["id"].(string)
	approvePlanForTaskFixture(t, repository, planID)

	req = httptest.NewRequest(http.MethodPost, "/api/cli/plans/"+planID+"/tasks", bytes.NewBufferString(`{"title":"First","spec":"do it"}`))
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	var task map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&task); err != nil {
		t.Fatal(err)
	}
	taskID := task["id"].(string)

	req = httptest.NewRequest(http.MethodGet, "/api/cli/tasks/"+taskID, nil)
	req.Header.Set("X-Agent-Id", "worker-1")
	rec = httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected task detail, got %d: %s", rec.Code, rec.Body.String())
	}
	var detail map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&detail); err != nil {
		t.Fatal(err)
	}
	taskDetail, ok := detail["task"].(map[string]any)
	if !ok || taskDetail["id"] != taskID || taskDetail["spec"] != "do it" {
		t.Fatalf("unexpected detail: %+v", detail)
	}
}

func expectHubRevision(t *testing.T, stream <-chan int, want int) {
	t.Helper()
	select {
	case got := <-stream:
		if got != want {
			t.Fatalf("expected hub revision %d, got %d", want, got)
		}
	case <-time.After(time.Second):
		t.Fatalf("timed out waiting for hub revision %d", want)
	}
}

func expectNoHubRevision(t *testing.T, stream <-chan int) {
	t.Helper()
	select {
	case got := <-stream:
		t.Fatalf("unexpected hub revision %d", got)
	default:
	}
}

func decodeBody(t *testing.T, recorder *httptest.ResponseRecorder, target any) {
	t.Helper()
	if err := json.Unmarshal(recorder.Body.Bytes(), target); err != nil {
		t.Fatalf("decode response %q: %v", recorder.Body.String(), err)
	}
}

func TestDocumentAndFeedbackHTTPFlow(t *testing.T) {
	store, err := sqlite.Open(context.Background(), ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	repository := sqlite.NewRepository(store)
	hub := events.NewHub()
	defer hub.Close()
	handler := NewServer(planapp.NewService(repository, hub), hub).Handler()
	agent := map[string]string{"X-Agent-Id": "agent-1"}

	recorder := doRequest(handler, http.MethodPost, "/api/cli/plans", `{"title":"MVP","description":"doc"}`, agent)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("create plan: %d %s", recorder.Code, recorder.Body.String())
	}
	var plan planapp.Plan
	decodeBody(t, recorder, &plan)
	stream := hub.Subscribe(plan.ID)
	defer hub.Unsubscribe(plan.ID, stream)

	recorder = doRequest(handler, http.MethodGet, "/api/plans/"+plan.ID+"/document", "", nil)
	if recorder.Code != http.StatusOK {
		t.Fatalf("get empty document: %d %s", recorder.Code, recorder.Body.String())
	}
	var document documentDTO
	decodeBody(t, recorder, &document)
	if document.PlanID != plan.ID || document.Revision != 0 || document.ReviewState != "planning" ||
		document.Markdown != "" || len(document.Sections) != 0 {
		t.Fatalf("unexpected empty document: %+v", document)
	}

	recorder = doRequest(handler, http.MethodPut, "/api/cli/plans/"+plan.ID+"/document",
		`{"if_revision":0,"markdown":"# Title\n\nBody"}`, agent)
	if recorder.Code != http.StatusOK {
		t.Fatalf("replace document: %d %s", recorder.Code, recorder.Body.String())
	}
	var receipt documentReceiptDTO
	decodeBody(t, recorder, &receipt)
	if receipt.Revision != 1 || receipt.SectionID != "" {
		t.Fatalf("unexpected replace receipt: %+v", receipt)
	}
	expectHubRevision(t, stream, 1)

	recorder = doRequest(handler, http.MethodPut, "/api/cli/plans/"+plan.ID+"/document",
		`{"if_revision":0,"markdown":"# Stale"}`, agent)
	if recorder.Code != http.StatusConflict {
		t.Fatalf("expected stale replace conflict, got %d: %s", recorder.Code, recorder.Body.String())
	}
	conflict := decodeConflictBody(t, recorder.Body.Bytes())
	if conflict.Error.CurrentRevision == nil || *conflict.Error.CurrentRevision != 1 {
		t.Fatalf("expected current_revision 1, got %+v", conflict)
	}
	expectNoHubRevision(t, stream)

	recorder = doRequest(handler, http.MethodGet, "/api/plans/"+plan.ID+"/document", "", nil)
	if recorder.Code != http.StatusOK {
		t.Fatalf("get document: %d %s", recorder.Code, recorder.Body.String())
	}
	document = documentDTO{}
	decodeBody(t, recorder, &document)
	if document.Revision != 1 || len(document.Sections) != 1 || !strings.HasPrefix(document.Sections[0].ID, "sec_") ||
		document.Sections[0].Heading != "Title" || strings.TrimSpace(document.Markdown) != "# Title\n\nBody" {
		t.Fatalf("unexpected document after replace: %+v", document)
	}
	preambleID := document.Sections[0].ID

	recorder = doRequest(handler, http.MethodPost, "/api/cli/plans/"+plan.ID+"/document/sections",
		`{"if_revision":1,"heading":"Extra","level":2,"body_markdown":"More"}`, agent)
	if recorder.Code != http.StatusOK {
		t.Fatalf("add section: %d %s", recorder.Code, recorder.Body.String())
	}
	receipt = documentReceiptDTO{}
	decodeBody(t, recorder, &receipt)
	if receipt.Revision != 2 || !strings.HasPrefix(receipt.SectionID, "sec_") {
		t.Fatalf("unexpected add receipt: %+v", receipt)
	}
	extraSectionID := receipt.SectionID
	expectHubRevision(t, stream, 2)

	recorder = doRequest(handler, http.MethodPatch, "/api/cli/plans/"+plan.ID+"/document/sections/"+extraSectionID,
		`{"if_revision":2,"append_markdown":"Appended"}`, agent)
	if recorder.Code != http.StatusOK {
		t.Fatalf("patch section: %d %s", recorder.Code, recorder.Body.String())
	}
	receipt = documentReceiptDTO{}
	decodeBody(t, recorder, &receipt)
	if receipt.Revision != 3 || receipt.SectionID != extraSectionID {
		t.Fatalf("unexpected patch receipt: %+v", receipt)
	}
	expectHubRevision(t, stream, 3)

	recorder = doRequest(handler, http.MethodDelete, "/api/cli/plans/"+plan.ID+"/document/sections/"+extraSectionID+"?if_revision=3", "", agent)
	if recorder.Code != http.StatusOK {
		t.Fatalf("remove section: %d %s", recorder.Code, recorder.Body.String())
	}
	receipt = documentReceiptDTO{}
	decodeBody(t, recorder, &receipt)
	if receipt.Revision != 4 || receipt.SectionID != extraSectionID {
		t.Fatalf("unexpected remove receipt: %+v", receipt)
	}
	expectHubRevision(t, stream, 4)

	recorder = doRequest(handler, http.MethodPost, "/api/cli/plans/"+plan.ID+"/submit", `{"if_revision":4}`, agent)
	if recorder.Code != http.StatusOK {
		t.Fatalf("submit: %d %s", recorder.Code, recorder.Body.String())
	}
	receipt = documentReceiptDTO{}
	decodeBody(t, recorder, &receipt)
	if receipt.Revision != 4 {
		t.Fatalf("unexpected submit receipt: %+v", receipt)
	}
	expectHubRevision(t, stream, 4)

	recorder = doRequest(handler, http.MethodGet, "/api/plans/"+plan.ID+"/document", "", nil)
	document = documentDTO{}
	decodeBody(t, recorder, &document)
	if document.ReviewState != "in_review" || document.SubmittedRevision == nil || *document.SubmittedRevision != 4 || len(document.Sections) != 1 {
		t.Fatalf("unexpected submitted document: %+v", document)
	}

	recorder = doRequest(handler, http.MethodPost, "/api/plans/"+plan.ID+"/feedback",
		`{"items":[{"section_id":"`+preambleID+`","excerpt":"Body","comment":"Clarify"}]}`, agent)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("create feedback: %d %s", recorder.Code, recorder.Body.String())
	}
	var batch feedbackBatchDTO
	decodeBody(t, recorder, &batch)
	if batch.BatchID == "" || batch.Revision != 4 || len(batch.Items) != 1 || batch.Items[0].Status != "open" ||
		batch.Items[0].SectionID == nil || *batch.Items[0].SectionID != preambleID || batch.Items[0].SectionHeading != "Title" {
		t.Fatalf("unexpected feedback batch: %+v", batch)
	}
	feedbackID := batch.Items[0].ID
	expectNoHubRevision(t, stream)

	recorder = doRequest(handler, http.MethodGet, "/api/plans/"+plan.ID+"/feedback?open=true", "", nil)
	if recorder.Code != http.StatusOK {
		t.Fatalf("list feedback: %d %s", recorder.Code, recorder.Body.String())
	}
	var list struct {
		Items []feedbackResponse `json:"items"`
	}
	decodeBody(t, recorder, &list)
	if len(list.Items) != 1 || list.Items[0].ID != feedbackID || list.Items[0].Status != "open" {
		t.Fatalf("unexpected open feedback list: %+v", list)
	}

	recorder = doRequest(handler, http.MethodPost, "/api/cli/plans/"+plan.ID+"/submit", `{"if_revision":4}`, agent)
	if recorder.Code != http.StatusConflict {
		t.Fatalf("expected submit with open feedback conflict, got %d: %s", recorder.Code, recorder.Body.String())
	}
	expectNoHubRevision(t, stream)

	recorder = doRequest(handler, http.MethodPost, "/api/cli/feedback/"+feedbackID+"/resolve", `{"note":"updated"}`, agent)
	if recorder.Code != http.StatusOK {
		t.Fatalf("resolve feedback: %d %s", recorder.Code, recorder.Body.String())
	}
	var resolved feedbackResponse
	decodeBody(t, recorder, &resolved)
	if resolved.Status != "addressed" || resolved.ResolutionNote != "updated" || resolved.AddressedBy != "agent-1" || resolved.AddressedAt == nil {
		t.Fatalf("unexpected resolved feedback: %+v", resolved)
	}

	recorder = doRequest(handler, http.MethodPost, "/api/cli/feedback/"+feedbackID+"/resolve", `{"note":"again"}`, agent)
	if recorder.Code != http.StatusConflict {
		t.Fatalf("expected second resolve conflict, got %d: %s", recorder.Code, recorder.Body.String())
	}

	recorder = doRequest(handler, http.MethodPost, "/api/cli/plans/"+plan.ID+"/submit", `{"if_revision":4}`, agent)
	if recorder.Code != http.StatusOK {
		t.Fatalf("resubmit: %d %s", recorder.Code, recorder.Body.String())
	}
	expectHubRevision(t, stream, 4)

	recorder = doRequest(handler, http.MethodPost, "/api/plans/"+plan.ID+"/document/approve", `{"revision":3}`, map[string]string{"X-Agent-Id": "human"})
	if recorder.Code != http.StatusConflict {
		t.Fatalf("expected approve stale conflict, got %d: %s", recorder.Code, recorder.Body.String())
	}
	conflict = decodeConflictBody(t, recorder.Body.Bytes())
	if conflict.Error.CurrentRevision == nil || *conflict.Error.CurrentRevision != 4 {
		t.Fatalf("expected approve current_revision 4, got %+v", conflict)
	}
	expectNoHubRevision(t, stream)

	recorder = doRequest(handler, http.MethodPost, "/api/plans/"+plan.ID+"/document/approve", `{"revision":4}`, map[string]string{"X-Agent-Id": "human"})
	if recorder.Code != http.StatusOK {
		t.Fatalf("approve: %d %s", recorder.Code, recorder.Body.String())
	}
	receipt = documentReceiptDTO{}
	decodeBody(t, recorder, &receipt)
	if receipt.Revision != 4 {
		t.Fatalf("unexpected approve receipt: %+v", receipt)
	}
	expectHubRevision(t, stream, 4)

	recorder = doRequest(handler, http.MethodGet, "/api/plans/"+plan.ID+"/document", "", nil)
	document = documentDTO{}
	decodeBody(t, recorder, &document)
	if document.ReviewState != "approved" || document.ApprovedRevision == nil || *document.ApprovedRevision != 4 {
		t.Fatalf("unexpected approved document: %+v", document)
	}

	recorder = doRequest(handler, http.MethodPut, "/api/cli/plans/"+plan.ID+"/document",
		`{"if_revision":4,"markdown":"# Frozen"}`, agent)
	if recorder.Code != http.StatusConflict {
		t.Fatalf("expected frozen document conflict, got %d: %s", recorder.Code, recorder.Body.String())
	}
	expectNoHubRevision(t, stream)

	recorder = doRequest(handler, http.MethodPost, "/api/plans/"+plan.ID+"/feedback",
		`{"items":[{"comment":"late"}]}`, agent)
	if recorder.Code != http.StatusConflict {
		t.Fatalf("expected feedback on approved plan conflict, got %d: %s", recorder.Code, recorder.Body.String())
	}
}
