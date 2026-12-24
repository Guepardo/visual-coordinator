package httpadapter

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/visual-coordinator/backend/internal/adapters/persistence/sqlite"
	planapp "github.com/visual-coordinator/backend/internal/application/plan"
	domainplan "github.com/visual-coordinator/backend/internal/domain/plan"
)

func testIntPtr(value int) *int { return &value }

func testStringPtr(value string) *string { return &value }

type conflictBody struct {
	Error struct {
		Code            string `json:"code"`
		Message         string `json:"message"`
		CurrentRevision *int   `json:"current_revision"`
	} `json:"error"`
}

func decodeConflictBody(t *testing.T, body []byte) conflictBody {
	t.Helper()
	var decoded conflictBody
	if err := json.Unmarshal(body, &decoded); err != nil {
		t.Fatalf("decode conflict body: %v: %s", err, string(body))
	}
	return decoded
}

func TestGetDocumentEndpoint(t *testing.T) {
	updatedAt := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	fake := &fakeService{document: planapp.PlanDocument{
		PlanID:            "p1",
		Revision:          2,
		ReviewState:       domainplan.ReviewInReview,
		SubmittedRevision: testIntPtr(2),
		ApprovedRevision:  nil,
		UpdatedAt:         updatedAt,
		UpdatedBy:         "agent-1",
		Markdown:          "# Title\n\nBody",
		Sections: []planapp.DocumentSection{{
			ID:           "sec_1",
			Position:     0,
			Level:        1,
			Heading:      "Title",
			BodyMarkdown: "Body",
		}},
	}}
	recorder := doRequest(NewServer(fake).Handler(), http.MethodGet, "/api/plans/p1/document", "", nil)
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	var body struct {
		PlanID            string `json:"plan_id"`
		Revision          int    `json:"revision"`
		ReviewState       string `json:"review_state"`
		SubmittedRevision *int   `json:"submitted_revision"`
		ApprovedRevision  *int   `json:"approved_revision"`
		UpdatedAt         string `json:"updated_at"`
		UpdatedBy         string `json:"updated_by"`
		Markdown          string `json:"markdown"`
		Sections          []struct {
			ID           string `json:"id"`
			Position     int    `json:"position"`
			Level        int    `json:"level"`
			Heading      string `json:"heading"`
			BodyMarkdown string `json:"body_markdown"`
		} `json:"sections"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body.PlanID != "p1" || body.Revision != 2 || body.ReviewState != "in_review" ||
		body.SubmittedRevision == nil || *body.SubmittedRevision != 2 || body.ApprovedRevision != nil ||
		body.UpdatedAt != updatedAt.Format(time.RFC3339Nano) || body.UpdatedBy != "agent-1" ||
		body.Markdown != "# Title\n\nBody" || len(body.Sections) != 1 ||
		body.Sections[0].ID != "sec_1" || body.Sections[0].BodyMarkdown != "Body" {
		t.Fatalf("unexpected document response: %+v", body)
	}
	if len(fake.calls) != 1 || fake.calls[0] != "GetDocument" || fake.lastPlanID != "p1" {
		t.Fatalf("unexpected service calls: %v plan=%q", fake.calls, fake.lastPlanID)
	}

	emptyRecorder := doRequest(NewServer(&fakeService{}).Handler(), http.MethodGet, "/api/plans/p1/document", "", nil)
	if emptyRecorder.Code != http.StatusOK || !strings.Contains(emptyRecorder.Body.String(), `"sections":[]`) {
		t.Fatalf("expected empty sections array, got %d: %s", emptyRecorder.Code, emptyRecorder.Body.String())
	}
}

func TestGetDocumentNotFoundAndMethod(t *testing.T) {
	fake := &fakeService{errors: map[string]error{"GetDocument": planapp.ErrNotFound}}
	recorder := doRequest(NewServer(fake).Handler(), http.MethodGet, "/api/plans/missing/document", "", nil)
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", recorder.Code, recorder.Body.String())
	}
	assertErrorBody(t, recorder, "not_found")
}

func TestApproveDocumentEndpoint(t *testing.T) {
	fake := &fakeService{documentReceipt: planapp.DocumentReceipt{Revision: 3}}
	recorder := doRequest(NewServer(fake).Handler(), http.MethodPost, "/api/plans/p1/document/approve", `{"revision":3}`, map[string]string{"X-Agent-Id": "human"})
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if fake.lastPlanID != "p1" || fake.lastExpectedRevision != 3 || fake.lastActor != "human" {
		t.Fatalf("unexpected approve args: plan=%q revision=%d actor=%q", fake.lastPlanID, fake.lastExpectedRevision, fake.lastActor)
	}
	var body map[string]any
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if body["revision"] != float64(3) {
		t.Fatalf("unexpected approve body: %v", body)
	}
	if _, present := body["section_id"]; present {
		t.Fatalf("approve receipt should not include section_id: %v", body)
	}
}

func TestApproveDocumentValidation(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"missing revision", `{}`},
		{"zero revision", `{"revision":0}`},
		{"negative revision", `{"revision":-2}`},
		{"null revision", `{"revision":null}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeService{}
			recorder := doRequest(NewServer(fake).Handler(), http.MethodPost, "/api/plans/p1/document/approve", tc.body, nil)
			if recorder.Code != http.StatusUnprocessableEntity {
				t.Fatalf("expected 422, got %d: %s", recorder.Code, recorder.Body.String())
			}
			assertErrorBody(t, recorder, "invalid_request")
			if len(fake.calls) != 0 {
				t.Fatalf("validation failure must not call service: %v", fake.calls)
			}
		})
	}
}

func TestDocumentMutationsValidation(t *testing.T) {
	cases := []struct {
		name, method, path, body string
	}{
		{"replace missing if_revision", http.MethodPut, "/api/cli/plans/p1/document", `{"markdown":"# H"}`},
		{"replace negative if_revision", http.MethodPut, "/api/cli/plans/p1/document", `{"if_revision":-1,"markdown":"# H"}`},
		{"replace null if_revision", http.MethodPut, "/api/cli/plans/p1/document", `{"if_revision":null,"markdown":"# H"}`},
		{"add section missing if_revision", http.MethodPost, "/api/cli/plans/p1/document/sections", `{"heading":"H","level":1}`},
		{"add section negative if_revision", http.MethodPost, "/api/cli/plans/p1/document/sections", `{"if_revision":-1,"heading":"H","level":1}`},
		{"update section missing if_revision", http.MethodPatch, "/api/cli/plans/p1/document/sections/sec_1", `{"heading":"H"}`},
		{"update section both body and append", http.MethodPatch, "/api/cli/plans/p1/document/sections/sec_1", `{"if_revision":1,"body_markdown":"a","append_markdown":"b"}`},
		{"update section no fields", http.MethodPatch, "/api/cli/plans/p1/document/sections/sec_1", `{"if_revision":1}`},
		{"update section null fields", http.MethodPatch, "/api/cli/plans/p1/document/sections/sec_1", `{"if_revision":1,"heading":null}`},
		{"remove section missing if_revision", http.MethodDelete, "/api/cli/plans/p1/document/sections/sec_1", ""},
		{"remove section non integer if_revision", http.MethodDelete, "/api/cli/plans/p1/document/sections/sec_1?if_revision=abc", ""},
		{"remove section negative if_revision", http.MethodDelete, "/api/cli/plans/p1/document/sections/sec_1?if_revision=-1", ""},
		{"submit missing if_revision", http.MethodPost, "/api/cli/plans/p1/submit", `{}`},
		{"submit negative if_revision", http.MethodPost, "/api/cli/plans/p1/submit", `{"if_revision":-1}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeService{}
			recorder := doRequest(NewServer(fake).Handler(), tc.method, tc.path, tc.body, nil)
			if recorder.Code != http.StatusUnprocessableEntity {
				t.Fatalf("expected 422, got %d: %s", recorder.Code, recorder.Body.String())
			}
			assertErrorBody(t, recorder, "invalid_request")
			if len(fake.calls) != 0 {
				t.Fatalf("validation failure must not call service: %v", fake.calls)
			}
		})
	}
}

func TestReplaceDocumentEndpoint(t *testing.T) {
	fake := &fakeService{documentReceipt: planapp.DocumentReceipt{Revision: 1}}
	recorder := doRequest(NewServer(fake).Handler(), http.MethodPut, "/api/cli/plans/p1/document",
		`{"if_revision":0,"markdown":"# Title\n\nBody"}`, map[string]string{"X-Agent-Id": "agent-1"})
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if fake.lastPlanID != "p1" || fake.lastExpectedRevision != 0 || fake.lastMarkdown != "# Title\n\nBody" || fake.lastActor != "agent-1" {
		t.Fatalf("unexpected replace args: plan=%q rev=%d md=%q actor=%q", fake.lastPlanID, fake.lastExpectedRevision, fake.lastMarkdown, fake.lastActor)
	}
	var receipt documentReceiptDTO
	if err := json.NewDecoder(recorder.Body).Decode(&receipt); err != nil {
		t.Fatal(err)
	}
	if receipt.Revision != 1 || receipt.SectionID != "" {
		t.Fatalf("unexpected receipt: %+v", receipt)
	}
}

func TestAddSectionEndpoint(t *testing.T) {
	fake := &fakeService{documentReceipt: planapp.DocumentReceipt{Revision: 2, SectionID: "sec_new"}}
	recorder := doRequest(NewServer(fake).Handler(), http.MethodPost, "/api/cli/plans/p1/document/sections",
		`{"if_revision":1,"heading":"New","level":2,"body_markdown":"Body","after_section_id":"sec_1"}`,
		map[string]string{"X-Agent-Id": "agent-1"})
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if fake.lastPlanID != "p1" || fake.lastExpectedRevision != 1 || fake.lastActor != "agent-1" ||
		fake.lastSectionInput.Heading != "New" || fake.lastSectionInput.Level != 2 ||
		fake.lastSectionInput.BodyMarkdown != "Body" || fake.lastSectionInput.AfterSectionID != "sec_1" {
		t.Fatalf("unexpected add section args: %+v input=%+v", fake, fake.lastSectionInput)
	}
	var receipt documentReceiptDTO
	if err := json.NewDecoder(recorder.Body).Decode(&receipt); err != nil {
		t.Fatal(err)
	}
	if receipt.Revision != 2 || receipt.SectionID != "sec_new" {
		t.Fatalf("unexpected receipt: %+v", receipt)
	}
}

func TestUpdateSectionEndpoint(t *testing.T) {
	t.Run("set fields", func(t *testing.T) {
		fake := &fakeService{documentReceipt: planapp.DocumentReceipt{Revision: 3, SectionID: "sec_1"}}
		recorder := doRequest(NewServer(fake).Handler(), http.MethodPatch, "/api/cli/plans/p1/document/sections/sec_1",
			`{"if_revision":2,"heading":"Updated","level":3,"body_markdown":"Body"}`,
			map[string]string{"X-Agent-Id": "agent-1"})
		if recorder.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
		}
		if fake.lastPlanID != "p1" || fake.lastSectionID != "sec_1" || fake.lastExpectedRevision != 2 || fake.lastActor != "agent-1" {
			t.Fatalf("unexpected update args: %+v", fake)
		}
		patch := fake.lastSectionPatch
		if patch.Heading == nil || *patch.Heading != "Updated" || patch.Level == nil || *patch.Level != 3 ||
			patch.BodyMarkdown == nil || *patch.BodyMarkdown != "Body" || patch.AppendMarkdown != nil {
			t.Fatalf("unexpected section patch: %+v", patch)
		}
		var receipt documentReceiptDTO
		if err := json.NewDecoder(recorder.Body).Decode(&receipt); err != nil {
			t.Fatal(err)
		}
		if receipt.Revision != 3 || receipt.SectionID != "sec_1" {
			t.Fatalf("unexpected receipt: %+v", receipt)
		}
	})

	t.Run("append markdown", func(t *testing.T) {
		fake := &fakeService{documentReceipt: planapp.DocumentReceipt{Revision: 4, SectionID: "sec_1"}}
		recorder := doRequest(NewServer(fake).Handler(), http.MethodPatch, "/api/cli/plans/p1/document/sections/sec_1",
			`{"if_revision":3,"append_markdown":"More"}`, nil)
		if recorder.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
		}
		patch := fake.lastSectionPatch
		if patch.BodyMarkdown != nil || patch.AppendMarkdown == nil || *patch.AppendMarkdown != "More" {
			t.Fatalf("unexpected append patch: %+v", patch)
		}
	})
}

func TestRemoveSectionEndpoint(t *testing.T) {
	fake := &fakeService{documentReceipt: planapp.DocumentReceipt{Revision: 4, SectionID: "sec_1"}}
	recorder := doRequest(NewServer(fake).Handler(), http.MethodDelete, "/api/cli/plans/p1/document/sections/sec_1?if_revision=3",
		"", map[string]string{"X-Agent-Id": "agent-1"})
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if fake.lastPlanID != "p1" || fake.lastSectionID != "sec_1" || fake.lastExpectedRevision != 3 || fake.lastActor != "agent-1" {
		t.Fatalf("unexpected remove args: %+v", fake)
	}
	var receipt documentReceiptDTO
	if err := json.NewDecoder(recorder.Body).Decode(&receipt); err != nil {
		t.Fatal(err)
	}
	if receipt.Revision != 4 || receipt.SectionID != "sec_1" {
		t.Fatalf("unexpected receipt: %+v", receipt)
	}
}

func TestSubmitPlanEndpoint(t *testing.T) {
	fake := &fakeService{documentReceipt: planapp.DocumentReceipt{Revision: 2}}
	recorder := doRequest(NewServer(fake).Handler(), http.MethodPost, "/api/cli/plans/p1/submit",
		`{"if_revision":2}`, map[string]string{"X-Agent-Id": "agent-1"})
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if fake.lastPlanID != "p1" || fake.lastExpectedRevision != 2 || fake.lastActor != "agent-1" {
		t.Fatalf("unexpected submit args: %+v", fake)
	}
	var receipt documentReceiptDTO
	if err := json.NewDecoder(recorder.Body).Decode(&receipt); err != nil {
		t.Fatal(err)
	}
	if receipt.Revision != 2 || receipt.SectionID != "" {
		t.Fatalf("unexpected receipt: %+v", receipt)
	}
}

func TestDocumentMutationConflictsExposeCurrentRevision(t *testing.T) {
	cases := []struct {
		name, method, path, body, serviceMethod string
	}{
		{"replace", http.MethodPut, "/api/cli/plans/p1/document", `{"if_revision":1,"markdown":"# H"}`, "ReplaceDocument"},
		{"approve", http.MethodPost, "/api/plans/p1/document/approve", `{"revision":1}`, "ApproveDocument"},
		{"submit", http.MethodPost, "/api/cli/plans/p1/submit", `{"if_revision":1}`, "SubmitPlan"},
	}
	for _, tc := range cases {
		t.Run(tc.name+" application conflict", func(t *testing.T) {
			fake := &fakeService{errors: map[string]error{
				tc.serviceMethod: planapp.Conflictf("revision conflict: current revision is 4"),
			}}
			recorder := doRequest(NewServer(fake).Handler(), tc.method, tc.path, tc.body, nil)
			if recorder.Code != http.StatusConflict {
				t.Fatalf("expected 409, got %d: %s", recorder.Code, recorder.Body.String())
			}
			decoded := decodeConflictBody(t, recorder.Body.Bytes())
			if decoded.Error.Code != "conflict" || decoded.Error.CurrentRevision == nil || *decoded.Error.CurrentRevision != 4 {
				t.Fatalf("unexpected conflict body: %+v", decoded)
			}
			if !strings.Contains(decoded.Error.Message, "current revision is 4") {
				t.Fatalf("unexpected conflict message: %q", decoded.Error.Message)
			}
		})
	}

	t.Run("typed persistence conflict", func(t *testing.T) {
		fake := &fakeService{errors: map[string]error{
			"ApproveDocument": &sqlite.RevisionConflictError{ExpectedRevision: 1, CurrentRevision: 0},
		}}
		recorder := doRequest(NewServer(fake).Handler(), http.MethodPost, "/api/plans/p1/document/approve", `{"revision":1}`, nil)
		if recorder.Code != http.StatusConflict {
			t.Fatalf("expected 409, got %d: %s", recorder.Code, recorder.Body.String())
		}
		decoded := decodeConflictBody(t, recorder.Body.Bytes())
		if decoded.Error.Code != "conflict" || decoded.Error.CurrentRevision == nil || *decoded.Error.CurrentRevision != 0 {
			t.Fatalf("unexpected conflict body: %+v", decoded)
		}
	})

	t.Run("conflict without revision keeps envelope", func(t *testing.T) {
		fake := &fakeService{errors: map[string]error{
			"ReplaceDocument": planapp.Conflictf("document is not editable"),
		}}
		recorder := doRequest(NewServer(fake).Handler(), http.MethodPut, "/api/cli/plans/p1/document",
			`{"if_revision":1,"markdown":"# H"}`, nil)
		if recorder.Code != http.StatusConflict {
			t.Fatalf("expected 409, got %d: %s", recorder.Code, recorder.Body.String())
		}
		decoded := decodeConflictBody(t, recorder.Body.Bytes())
		if decoded.Error.Code != "conflict" || decoded.Error.CurrentRevision != nil {
			t.Fatalf("unexpected conflict body: %+v", decoded)
		}
	})
}
