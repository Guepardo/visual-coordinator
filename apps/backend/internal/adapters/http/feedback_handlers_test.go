package httpadapter

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	planapp "github.com/visual-coordinator/backend/internal/application/plan"
	domainplan "github.com/visual-coordinator/backend/internal/domain/plan"
)

type feedbackResponse struct {
	ID             string  `json:"id"`
	PlanID         string  `json:"plan_id"`
	BatchID        string  `json:"batch_id"`
	Revision       int     `json:"revision"`
	SectionID      *string `json:"section_id"`
	SectionHeading string  `json:"section_heading"`
	Excerpt        string  `json:"excerpt"`
	Comment        string  `json:"comment"`
	Status         string  `json:"status"`
	ResolutionNote string  `json:"resolution_note"`
	AddressedBy    string  `json:"addressed_by"`
	CreatedAt      string  `json:"created_at"`
	AddressedAt    *string `json:"addressed_at"`
}

func sampleFeedbackView(sectionID *string) planapp.FeedbackView {
	createdAt := time.Date(2026, 2, 3, 4, 5, 6, 0, time.UTC)
	item := planapp.FeedbackView{
		ID:             "fb_1",
		PlanID:         "p1",
		BatchID:        "batch_1",
		Revision:       2,
		SectionID:      sectionID,
		SectionHeading: "Title",
		Excerpt:        "old text",
		Comment:        "update this",
		Status:         domainplan.FeedbackOpen,
		CreatedAt:      createdAt,
	}
	if sectionID == nil {
		item.SectionHeading = ""
	}
	return item
}

func TestListFeedbackEndpoint(t *testing.T) {
	sectionID := "sec_1"
	fake := &fakeService{feedbackItems: []planapp.FeedbackView{sampleFeedbackView(&sectionID)}}
	handler := NewServer(fake).Handler()

	recorder := doRequest(handler, http.MethodGet, "/api/plans/p1/feedback", "", nil)
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if fake.lastPlanID != "p1" || fake.lastOpenOnly {
		t.Fatalf("unexpected list feedback args: plan=%q open=%v", fake.lastPlanID, fake.lastOpenOnly)
	}
	var body struct {
		Items []feedbackResponse `json:"items"`
	}
	raw := recorder.Body.Bytes()
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Items) != 1 {
		t.Fatalf("expected one feedback item, got %+v", body)
	}
	item := body.Items[0]
	if item.ID != "fb_1" || item.PlanID != "p1" || item.BatchID != "batch_1" || item.Revision != 2 ||
		item.SectionID == nil || *item.SectionID != "sec_1" || item.SectionHeading != "Title" ||
		item.Excerpt != "old text" || item.Comment != "update this" || item.Status != "open" ||
		item.ResolutionNote != "" || item.AddressedBy != "" || item.CreatedAt == "" ||
		item.AddressedAt != nil {
		t.Fatalf("unexpected feedback item: %+v", item)
	}
	if !strings.Contains(string(raw), `"section_id":"sec_1"`) {
		t.Fatal("expected snake_case section_id")
	}

	recorder = doRequest(handler, http.MethodGet, "/api/plans/p1/feedback?open=true", "", nil)
	if recorder.Code != http.StatusOK || !fake.lastOpenOnly {
		t.Fatalf("expected open filter true: %d open=%v", recorder.Code, fake.lastOpenOnly)
	}
	recorder = doRequest(handler, http.MethodGet, "/api/plans/p1/feedback?open=false", "", nil)
	if recorder.Code != http.StatusOK || fake.lastOpenOnly {
		t.Fatalf("expected open filter false: %d open=%v", recorder.Code, fake.lastOpenOnly)
	}

	empty := doRequest(NewServer(&fakeService{}).Handler(), http.MethodGet, "/api/plans/p1/feedback", "", nil)
	if empty.Code != http.StatusOK || !strings.Contains(empty.Body.String(), `"items":[]`) {
		t.Fatalf("expected empty items array, got %d: %s", empty.Code, empty.Body.String())
	}
}

func TestListFeedbackValidationAndErrors(t *testing.T) {
	fake := &fakeService{}
	recorder := doRequest(NewServer(fake).Handler(), http.MethodGet, "/api/plans/p1/feedback?open=maybe", "", nil)
	if recorder.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d: %s", recorder.Code, recorder.Body.String())
	}
	assertErrorBody(t, recorder, "invalid_request")
	if len(fake.calls) != 0 {
		t.Fatalf("invalid query must not call service: %v", fake.calls)
	}

	fake = &fakeService{errors: map[string]error{"ListFeedback": planapp.ErrNotFound}}
	recorder = doRequest(NewServer(fake).Handler(), http.MethodGet, "/api/plans/missing/feedback", "", nil)
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", recorder.Code, recorder.Body.String())
	}
	assertErrorBody(t, recorder, "not_found")
}

func TestCreateFeedbackEndpoint(t *testing.T) {
	sectionID := "sec_1"
	created := sampleFeedbackView(&sectionID)
	fake := &fakeService{feedbackBatch: planapp.FeedbackBatch{
		BatchID:  "batch_9",
		Revision: 2,
		Items:    []planapp.FeedbackView{created, sampleFeedbackView(nil)},
	}}
	recorder := doRequest(NewServer(fake).Handler(), http.MethodPost, "/api/plans/p1/feedback",
		`{"items":[{"section_id":"sec_1","excerpt":"old text","comment":"fix this"},{"section_id":null,"comment":"general"}]}`,
		map[string]string{"X-Agent-Id": "human"})
	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if fake.lastPlanID != "p1" || fake.lastActor != "human" || len(fake.lastFeedbackDrafts) != 2 {
		t.Fatalf("unexpected create feedback args: plan=%q actor=%q drafts=%+v", fake.lastPlanID, fake.lastActor, fake.lastFeedbackDrafts)
	}
	if fake.lastFeedbackDrafts[0].SectionID != "sec_1" || fake.lastFeedbackDrafts[0].Excerpt != "old text" ||
		fake.lastFeedbackDrafts[0].Comment != "fix this" || fake.lastFeedbackDrafts[1].SectionID != "" ||
		fake.lastFeedbackDrafts[1].Comment != "general" {
		t.Fatalf("unexpected feedback drafts: %+v", fake.lastFeedbackDrafts)
	}
	var body struct {
		BatchID  string             `json:"batch_id"`
		Revision int                `json:"revision"`
		Items    []feedbackResponse `json:"items"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.BatchID != "batch_9" || body.Revision != 2 || len(body.Items) != 2 ||
		body.Items[1].SectionID != nil || body.Items[1].SectionHeading != "" {
		t.Fatalf("unexpected batch response: %+v", body)
	}
}

func TestCreateFeedbackValidationAndErrors(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"missing items", `{}`},
		{"empty items", `{"items":[]}`},
		{"null items", `{"items":null}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeService{}
			recorder := doRequest(NewServer(fake).Handler(), http.MethodPost, "/api/plans/p1/feedback", tc.body, nil)
			if recorder.Code != http.StatusUnprocessableEntity {
				t.Fatalf("expected 422, got %d: %s", recorder.Code, recorder.Body.String())
			}
			assertErrorBody(t, recorder, "invalid_request")
			if len(fake.calls) != 0 {
				t.Fatalf("empty batch must not call service: %v", fake.calls)
			}
		})
	}

	t.Run("service validation error", func(t *testing.T) {
		fake := &fakeService{errors: map[string]error{"CreateFeedbackBatch": planapp.Validationf("comment is required")}}
		recorder := doRequest(NewServer(fake).Handler(), http.MethodPost, "/api/plans/p1/feedback",
			`{"items":[{"comment":""}]}`, nil)
		if recorder.Code != http.StatusUnprocessableEntity {
			t.Fatalf("expected 422, got %d: %s", recorder.Code, recorder.Body.String())
		}
		assertErrorBody(t, recorder, "invalid_request")
	})

	t.Run("conflict error", func(t *testing.T) {
		fake := &fakeService{errors: map[string]error{"CreateFeedbackBatch": planapp.ErrConflict}}
		recorder := doRequest(NewServer(fake).Handler(), http.MethodPost, "/api/plans/p1/feedback",
			`{"items":[{"comment":"x"}]}`, nil)
		if recorder.Code != http.StatusConflict {
			t.Fatalf("expected 409, got %d: %s", recorder.Code, recorder.Body.String())
		}
		assertErrorBody(t, recorder, "conflict")
	})
}

func TestResolveFeedbackEndpoint(t *testing.T) {
	now := time.Date(2026, 2, 4, 5, 6, 7, 0, time.UTC)
	fake := &fakeService{resolvedFeedback: planapp.FeedbackView{
		ID:             "fb_1",
		PlanID:         "p1",
		BatchID:        "batch_1",
		Revision:       2,
		Comment:        "fix",
		Status:         domainplan.FeedbackAddressed,
		ResolutionNote: "done",
		AddressedBy:    "agent-2",
		CreatedAt:      now,
		AddressedAt:    &now,
	}}
	recorder := doRequest(NewServer(fake).Handler(), http.MethodPost, "/api/cli/feedback/fb_1/resolve",
		`{"note":"done"}`, map[string]string{"X-Agent-Id": "agent-2"})
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if fake.lastFeedbackID != "fb_1" || fake.lastNote != "done" || fake.lastActor != "agent-2" {
		t.Fatalf("unexpected resolve args: id=%q note=%q actor=%q", fake.lastFeedbackID, fake.lastNote, fake.lastActor)
	}
	var item feedbackResponse
	if err := json.NewDecoder(recorder.Body).Decode(&item); err != nil {
		t.Fatal(err)
	}
	if item.ID != "fb_1" || item.Status != "addressed" || item.ResolutionNote != "done" ||
		item.AddressedBy != "agent-2" || item.AddressedAt == nil || item.CreatedAt == "" {
		t.Fatalf("unexpected resolved feedback: %+v", item)
	}

	emptyNote := doRequest(NewServer(&fakeService{}).Handler(), http.MethodPost, "/api/cli/feedback/fb_1/resolve", `{}`, nil)
	if emptyNote.Code != http.StatusOK {
		t.Fatalf("expected empty note to be accepted, got %d: %s", emptyNote.Code, emptyNote.Body.String())
	}

	missing := doRequest(NewServer(&fakeService{errors: map[string]error{"ResolveFeedback": planapp.ErrNotFound}}).Handler(),
		http.MethodPost, "/api/cli/feedback/missing/resolve", `{"note":"x"}`, nil)
	if missing.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", missing.Code, missing.Body.String())
	}
	assertErrorBody(t, missing, "not_found")
}
