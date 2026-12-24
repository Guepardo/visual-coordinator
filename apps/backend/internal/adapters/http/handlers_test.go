package httpadapter

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	planapp "github.com/visual-coordinator/backend/internal/application/plan"
)

func doRequest(handler http.Handler, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	var reader *bytes.Buffer
	if body != "" {
		reader = bytes.NewBufferString(body)
	} else {
		reader = bytes.NewBuffer(nil)
	}
	request := httptest.NewRequest(method, path, reader)
	for key, value := range headers {
		request.Header.Set(key, value)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}

func assertErrorBody(t *testing.T, recorder *httptest.ResponseRecorder, code string) {
	t.Helper()
	var body struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatalf("decode error body: %v", err)
	}
	if body.Error.Code != code || body.Error.Message == "" {
		t.Fatalf("unexpected error body: %+v", body)
	}
}

func TestHealthHandler(t *testing.T) {
	recorder := httptest.NewRecorder()
	HealthHandler(recorder, httptest.NewRequest(http.MethodGet, "/health", nil))
	if recorder.Code != http.StatusOK || recorder.Body.String() != "{\"status\":\"ok\"}\n" {
		t.Fatalf("unexpected health response: %d %q", recorder.Code, recorder.Body.String())
	}
	if recorder.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatal("expected CORS header on health response")
	}

	recorder = httptest.NewRecorder()
	HealthHandler(recorder, httptest.NewRequest(http.MethodPost, "/health", nil))
	if recorder.Code != http.StatusMethodNotAllowed || recorder.Header().Get("Allow") != http.MethodGet {
		t.Fatalf("unexpected method response: %d allow=%q", recorder.Code, recorder.Header().Get("Allow"))
	}
	assertErrorBody(t, recorder, "method_not_allowed")
}

func TestCORSPreflight(t *testing.T) {
	fake := &fakeService{}
	recorder := doRequest(NewServer(fake).Handler(), http.MethodOptions, "/api/plans", "", nil)
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", recorder.Code)
	}
	if recorder.Header().Get("Access-Control-Allow-Origin") != "*" ||
		recorder.Header().Get("Access-Control-Allow-Headers") != "Content-Type, X-Agent-Id" ||
		recorder.Header().Get("Access-Control-Allow-Methods") != "GET, POST, PUT, PATCH, DELETE, OPTIONS" {
		t.Fatalf("unexpected CORS headers: %v", recorder.Header())
	}
	if len(fake.calls) != 0 {
		t.Fatalf("preflight must not call service: %v", fake.calls)
	}
	patchPreflight := doRequest(NewServer(fake).Handler(), http.MethodOptions, "/api/cli/plans/p1/document/sections/sec_1", "", nil)
	if patchPreflight.Code != http.StatusNoContent || !strings.Contains(patchPreflight.Header().Get("Access-Control-Allow-Methods"), "PATCH") {
		t.Fatalf("unexpected PATCH preflight: %d %v", patchPreflight.Code, patchPreflight.Header())
	}
}

func TestMethodNotAllowedAndUnknownRoutes(t *testing.T) {
	cases := []struct {
		name, method, path string
		status             int
		allow              string
	}{
		{"list plans method", http.MethodPost, "/api/plans", http.StatusMethodNotAllowed, "GET"},
		{"plan route method", http.MethodPost, "/api/plans/p1", http.StatusMethodNotAllowed, "GET"},
		{"cli plans method", http.MethodGet, "/api/cli/plans", http.StatusMethodNotAllowed, "POST"},
		{"cli plan tasks method", http.MethodGet, "/api/cli/plans/p1/tasks", http.StatusMethodNotAllowed, "POST"},
		{"cli plan transition method", http.MethodGet, "/api/cli/plans/p1/transition", http.StatusMethodNotAllowed, "POST"},
		{"cli task get method", http.MethodPost, "/api/cli/tasks/t1", http.StatusMethodNotAllowed, "GET"},
		{"assign method", http.MethodGet, "/api/cli/tasks/t1/assign", http.StatusMethodNotAllowed, "POST"},
		{"result method", http.MethodPatch, "/api/cli/tasks/t1/result", http.StatusMethodNotAllowed, "PUT, POST"},
		{"task transition method", http.MethodGet, "/api/cli/tasks/t1/transition", http.StatusMethodNotAllowed, "POST"},
		{"logs method", http.MethodGet, "/api/cli/tasks/t1/logs", http.StatusMethodNotAllowed, "POST"},
		{"dependencies method", http.MethodGet, "/api/cli/tasks/t1/dependencies", http.StatusMethodNotAllowed, "POST"},
		{"delete dependency method", http.MethodPost, "/api/cli/tasks/t1/dependencies/t2", http.StatusMethodNotAllowed, "DELETE"},
		{"plan route missing id", http.MethodGet, "/api/plans/", http.StatusNotFound, ""},
		{"plan task extra segment", http.MethodGet, "/api/plans/p1/tasks", http.StatusNotFound, ""},
		{"cli plans missing command", http.MethodPost, "/api/cli/plans/", http.StatusNotFound, ""},
		{"cli plan unknown command", http.MethodPost, "/api/cli/plans/p1/nope", http.StatusNotFound, ""},
		{"cli plan extra segment", http.MethodPost, "/api/cli/plans/p1/tasks/extra", http.StatusNotFound, ""},
		{"cli task missing id", http.MethodGet, "/api/cli/tasks/", http.StatusNotFound, ""},
		{"cli task unknown command", http.MethodPost, "/api/cli/tasks/t1/nope", http.StatusNotFound, ""},
		{"cli task command extra segment", http.MethodPost, "/api/cli/tasks/t1/assign/extra", http.StatusNotFound, ""},
		{"cli result extra segment", http.MethodPost, "/api/cli/tasks/t1/result/extra", http.StatusNotFound, ""},
		{"cli transition extra segment", http.MethodPost, "/api/cli/tasks/t1/transition/extra", http.StatusNotFound, ""},
		{"cli logs extra segment", http.MethodPost, "/api/cli/tasks/t1/logs/extra", http.StatusNotFound, ""},
		{"dependency extra segment", http.MethodPost, "/api/cli/tasks/t1/dependencies/t2/extra", http.StatusNotFound, ""},
		{"document method", http.MethodPost, "/api/plans/p1/document", http.StatusMethodNotAllowed, "GET"},
		{"approve method", http.MethodGet, "/api/plans/p1/document/approve", http.StatusMethodNotAllowed, "POST"},
		{"events method", http.MethodPost, "/api/plans/p1/document/events", http.StatusMethodNotAllowed, "GET"},
		{"feedback method", http.MethodPut, "/api/plans/p1/feedback", http.StatusMethodNotAllowed, "GET, POST"},
		{"cli replace method", http.MethodGet, "/api/cli/plans/p1/document", http.StatusMethodNotAllowed, "PUT"},
		{"cli add section method", http.MethodGet, "/api/cli/plans/p1/document/sections", http.StatusMethodNotAllowed, "POST"},
		{"cli section method", http.MethodGet, "/api/cli/plans/p1/document/sections/sec_1", http.StatusMethodNotAllowed, "PATCH, DELETE"},
		{"cli submit method", http.MethodGet, "/api/cli/plans/p1/submit", http.StatusMethodNotAllowed, "POST"},
		{"cli feedback resolve method", http.MethodGet, "/api/cli/feedback/fb_1/resolve", http.StatusMethodNotAllowed, "POST"},
		{"plan document extra segment", http.MethodGet, "/api/plans/p1/document/approve/extra", http.StatusNotFound, ""},
		{"plan document unknown command", http.MethodGet, "/api/plans/p1/document/nope", http.StatusNotFound, ""},
		{"plan feedback extra segment", http.MethodGet, "/api/plans/p1/feedback/extra", http.StatusNotFound, ""},
		{"cli plan document extra segment", http.MethodPost, "/api/cli/plans/p1/document/extra", http.StatusNotFound, ""},
		{"cli feedback missing id", http.MethodGet, "/api/cli/feedback/", http.StatusNotFound, ""},
		{"cli feedback unknown command", http.MethodPost, "/api/cli/feedback/fb_1/nope", http.StatusNotFound, ""},
		{"cli feedback extra segment", http.MethodPost, "/api/cli/feedback/fb_1/resolve/extra", http.StatusNotFound, ""},
		{"unknown route", http.MethodGet, "/unknown", http.StatusNotFound, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeService{}
			recorder := doRequest(NewServer(fake).Handler(), tc.method, tc.path, "", nil)
			if recorder.Code != tc.status {
				t.Fatalf("expected %d, got %d: %s", tc.status, recorder.Code, recorder.Body.String())
			}
			if tc.allow != "" && recorder.Header().Get("Allow") != tc.allow {
				t.Fatalf("expected Allow %q, got %q", tc.allow, recorder.Header().Get("Allow"))
			}
			if len(fake.calls) != 0 {
				t.Fatalf("rejected request must not call service: %v", fake.calls)
			}
		})
	}
}

func TestPlansEndpointsWithFakeService(t *testing.T) {
	fake := &fakeService{
		plans:        []planapp.Plan{{ID: "p1"}},
		runningTasks: []planapp.RunningTaskSummary{{ID: "t1"}},
		aggregate:    planapp.Aggregate{Plan: planapp.Plan{ID: "p1"}},
		detail:       planapp.TaskDetail{Task: planapp.Task{ID: "t1"}},
	}
	handler := NewServer(fake).Handler()

	recorder := doRequest(handler, http.MethodGet, "/api/plans", "", nil)
	if recorder.Code != http.StatusOK || fake.lastLimit != 3 {
		t.Fatalf("unexpected list response: %d limit=%d body=%s", recorder.Code, fake.lastLimit, recorder.Body.String())
	}
	var list struct {
		Plans        []map[string]any `json:"plans"`
		RunningTasks []map[string]any `json:"running_tasks"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&list); err != nil {
		t.Fatal(err)
	}
	if len(list.Plans) != 1 || len(list.RunningTasks) != 1 {
		t.Fatalf("unexpected list body: %+v", list)
	}

	recorder = doRequest(handler, http.MethodGet, "/api/plans/p1", "", nil)
	if recorder.Code != http.StatusOK || fake.lastPlanID != "p1" {
		t.Fatalf("unexpected plan response: %d %s", recorder.Code, recorder.Body.String())
	}
	recorder = doRequest(handler, http.MethodGet, "/api/plans/p1/tasks/t1", "", nil)
	if recorder.Code != http.StatusOK || fake.lastPlanID != "p1" || fake.lastTaskID != "t1" {
		t.Fatalf("unexpected task detail response: %d %s", recorder.Code, recorder.Body.String())
	}
}

func TestCreatePlanAndTaskEndpoints(t *testing.T) {
	fake := &fakeService{
		createdPlan: planapp.Plan{ID: "p1"},
		createdTask: planapp.Task{ID: "t1"},
	}
	handler := NewServer(fake).Handler()

	recorder := doRequest(handler, http.MethodPost, "/api/cli/plans", `{"title":"MVP","description":"desc"}`, map[string]string{"X-Agent-Id": "actor"})
	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if fake.lastTitle != "MVP" || fake.lastDesc != "desc" || fake.lastActor != "actor" {
		t.Fatalf("unexpected create plan args: %+v", fake)
	}

	recorder = doRequest(handler, http.MethodPost, "/api/cli/plans/p1/tasks", `{"title":"Task","spec":"spec","position":2}`, map[string]string{"X-Agent-Id": "actor"})
	if recorder.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if fake.lastPlanID != "p1" || fake.lastTitle != "Task" || fake.lastSpec != "spec" || fake.lastPosition != 2 || fake.lastActor != "actor" {
		t.Fatalf("unexpected create task args: %+v", fake)
	}
}

func TestCLIPlanTransition(t *testing.T) {
	fake := &fakeService{}
	handler := NewServer(fake).Handler()
	recorder := doRequest(handler, http.MethodPost, "/api/cli/plans/p1/transition", `{"to":"active"}`, map[string]string{"X-Agent-Id": "actor"})
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	if fake.lastPlanID != "p1" || fake.lastPlanStatus != "active" || fake.lastActor != "actor" {
		t.Fatalf("unexpected plan transition args: %+v", fake)
	}
	var response map[string]string
	if err := json.NewDecoder(recorder.Body).Decode(&response); err != nil {
		t.Fatal(err)
	}
	if response["status"] != "active" {
		t.Fatalf("unexpected response: %v", response)
	}
}

func TestCLITaskCommandEndpoints(t *testing.T) {
	fake := &fakeService{dependency: planapp.Dependency{TaskID: "t1", DependsOnTaskID: "t0"}, detail: planapp.TaskDetail{Task: planapp.Task{ID: "t1"}}}
	handler := NewServer(fake).Handler()
	agent := map[string]string{"X-Agent-Id": "worker"}

	recorder := doRequest(handler, http.MethodGet, "/api/cli/tasks/t1", "", agent)
	if recorder.Code != http.StatusOK || fake.lastTaskID != "t1" {
		t.Fatalf("unexpected task get: %d %s", recorder.Code, recorder.Body.String())
	}
	recorder = doRequest(handler, http.MethodPost, "/api/cli/tasks/t1/assign", `{"agent_id":"worker"}`, agent)
	if recorder.Code != http.StatusOK || fake.lastAgent != "worker" || fake.lastActor != "worker" {
		t.Fatalf("unexpected assign: %d %s args=%+v", recorder.Code, recorder.Body.String(), fake)
	}
	recorder = doRequest(handler, http.MethodPut, "/api/cli/tasks/t1/result", `{"result":"done"}`, agent)
	if recorder.Code != http.StatusOK || fake.lastResult != "done" || fake.lastActor != "worker" {
		t.Fatalf("unexpected put result: %d %s args=%+v", recorder.Code, recorder.Body.String(), fake)
	}
	recorder = doRequest(handler, http.MethodPost, "/api/cli/tasks/t1/result", `{"result":"done-again"}`, agent)
	if recorder.Code != http.StatusOK || fake.lastResult != "done-again" {
		t.Fatalf("unexpected post result: %d %s", recorder.Code, recorder.Body.String())
	}
	recorder = doRequest(handler, http.MethodPost, "/api/cli/tasks/t1/transition", `{"to":"running"}`, agent)
	if recorder.Code != http.StatusOK || fake.lastTaskStatus != "running" || fake.lastActor != "worker" {
		t.Fatalf("unexpected task transition: %d %s args=%+v", recorder.Code, recorder.Body.String(), fake)
	}
	recorder = doRequest(handler, http.MethodPost, "/api/cli/tasks/t1/logs", `{"level":"info","message":"working","metadata":{"step":1}}`, agent)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("unexpected logs: %d %s", recorder.Code, recorder.Body.String())
	}
	if fake.lastLevel != "info" || fake.lastMessage != "working" || fake.lastMetadata["step"] != float64(1) {
		t.Fatalf("unexpected log args: %+v", fake)
	}
	recorder = doRequest(handler, http.MethodPost, "/api/cli/tasks/t1/dependencies", `{"depends_on_task_id":"t0"}`, agent)
	if recorder.Code != http.StatusCreated || fake.lastDependsOn != "t0" || fake.lastActor != "worker" {
		t.Fatalf("unexpected add dependency: %d %s args=%+v", recorder.Code, recorder.Body.String(), fake)
	}
	recorder = doRequest(handler, http.MethodDelete, "/api/cli/tasks/t1/dependencies/t0", "", agent)
	if recorder.Code != http.StatusNoContent || recorder.Body.Len() != 0 || fake.lastDependsOn != "t0" {
		t.Fatalf("unexpected remove dependency: %d body=%q args=%+v", recorder.Code, recorder.Body.String(), fake)
	}
}

func TestDecodeJSONRejectsInvalidBodies(t *testing.T) {
	cases := []struct {
		name   string
		body   string
		status int
		code   string
	}{
		{"malformed", `{"title":`, http.StatusBadRequest, "invalid_json"},
		{"empty", "", http.StatusBadRequest, "invalid_json"},
		{"unknown field", `{"title":"MVP","extra":1}`, http.StatusBadRequest, "invalid_json"},
		{"trailing value", `{"title":"MVP"}{"title":"two"}`, http.StatusBadRequest, "invalid_json"},
		{"too large", `{"title":"` + strings.Repeat("a", maxJSONBodyBytes) + `"}`, http.StatusRequestEntityTooLarge, "payload_too_large"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := &fakeService{}
			recorder := doRequest(NewServer(fake).Handler(), http.MethodPost, "/api/cli/plans", tc.body, nil)
			if recorder.Code != tc.status {
				t.Fatalf("expected %d, got %d: %s", tc.status, recorder.Code, recorder.Body.String())
			}
			assertErrorBody(t, recorder, tc.code)
			if len(fake.calls) != 0 {
				t.Fatalf("invalid body must not call service: %v", fake.calls)
			}
		})
	}
}

func TestJSONEndpointsRejectInvalidBodies(t *testing.T) {
	routes := []struct {
		method, path string
	}{
		{http.MethodPost, "/api/cli/plans/p1/tasks"},
		{http.MethodPost, "/api/cli/plans/p1/transition"},
		{http.MethodPost, "/api/cli/tasks/t1/assign"},
		{http.MethodPut, "/api/cli/tasks/t1/result"},
		{http.MethodPost, "/api/cli/tasks/t1/transition"},
		{http.MethodPost, "/api/cli/tasks/t1/logs"},
		{http.MethodPost, "/api/cli/tasks/t1/dependencies"},
		{http.MethodPost, "/api/plans/p1/document/approve"},
		{http.MethodPut, "/api/cli/plans/p1/document"},
		{http.MethodPost, "/api/cli/plans/p1/document/sections"},
		{http.MethodPatch, "/api/cli/plans/p1/document/sections/sec_1"},
		{http.MethodPost, "/api/cli/plans/p1/submit"},
		{http.MethodPost, "/api/plans/p1/feedback"},
		{http.MethodPost, "/api/cli/feedback/fb_1/resolve"},
	}
	for _, route := range routes {
		t.Run(route.method+" "+route.path, func(t *testing.T) {
			fake := &fakeService{}
			recorder := doRequest(NewServer(fake).Handler(), route.method, route.path, `{`, nil)
			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("expected 400, got %d: %s", recorder.Code, recorder.Body.String())
			}
			assertErrorBody(t, recorder, "invalid_json")
			if len(fake.calls) != 0 {
				t.Fatalf("invalid JSON must not call service: %v", fake.calls)
			}
		})
	}
}

func TestPathSegmentsRejectsBlankSegments(t *testing.T) {
	if parts := pathSegments("/api/plans/a//b", "/api/plans/"); parts != nil {
		t.Fatalf("expected nil parts, got %v", parts)
	}
	if parts := pathSegments("/api/plans/p1/tasks/t1", "/api/plans/"); len(parts) != 3 {
		t.Fatalf("unexpected parts: %v", parts)
	}
}

func TestWriteErrorMapsApplicationErrors(t *testing.T) {
	cases := []struct {
		err    error
		status int
		code   string
	}{
		{planapp.ErrNotFound, http.StatusNotFound, "not_found"},
		{planapp.ErrForbidden, http.StatusForbidden, "forbidden"},
		{planapp.ErrConflict, http.StatusConflict, "conflict"},
		{planapp.ErrValidation, http.StatusUnprocessableEntity, "invalid_request"},
		{errTestBoom{}, http.StatusInternalServerError, "internal_error"},
	}
	for _, tc := range cases {
		recorder := httptest.NewRecorder()
		writeError(recorder, tc.err)
		if recorder.Code != tc.status {
			t.Fatalf("error %v: expected %d, got %d", tc.err, tc.status, recorder.Code)
		}
		assertErrorBody(t, recorder, tc.code)
		if tc.code == "internal_error" && strings.Contains(recorder.Body.String(), "boom") {
			t.Fatalf("internal error details must not leak: %s", recorder.Body.String())
		}
	}
}

type errTestBoom struct{}

func (errTestBoom) Error() string { return "boom" }

func TestHandlersPropagateServiceErrors(t *testing.T) {
	requests := []struct {
		method, path, body string
	}{
		{http.MethodGet, "/api/plans", ""},
		{http.MethodGet, "/api/plans/p1", ""},
		{http.MethodGet, "/api/plans/p1/tasks/t1", ""},
		{http.MethodPost, "/api/cli/plans", `{"title":"MVP"}`},
		{http.MethodPost, "/api/cli/plans/p1/tasks", `{"title":"Task"}`},
		{http.MethodPost, "/api/cli/plans/p1/transition", `{"to":"active"}`},
		{http.MethodGet, "/api/cli/tasks/t1", ""},
		{http.MethodPost, "/api/cli/tasks/t1/assign", `{"agent_id":"worker"}`},
		{http.MethodPut, "/api/cli/tasks/t1/result", `{"result":"done"}`},
		{http.MethodPost, "/api/cli/tasks/t1/transition", `{"to":"running"}`},
		{http.MethodPost, "/api/cli/tasks/t1/logs", `{"message":"msg"}`},
		{http.MethodPost, "/api/cli/tasks/t1/dependencies", `{"depends_on_task_id":"t0"}`},
		{http.MethodDelete, "/api/cli/tasks/t1/dependencies/t0", ""},
		{http.MethodGet, "/api/plans/p1/document", ""},
		{http.MethodPost, "/api/plans/p1/document/approve", `{"revision":1}`},
		{http.MethodPut, "/api/cli/plans/p1/document", `{"if_revision":0,"markdown":"# Hi"}`},
		{http.MethodPost, "/api/cli/plans/p1/document/sections", `{"if_revision":0,"heading":"Hi","level":1,"body_markdown":"Body"}`},
		{http.MethodPatch, "/api/cli/plans/p1/document/sections/sec_1", `{"if_revision":1,"heading":"Hi"}`},
		{http.MethodDelete, "/api/cli/plans/p1/document/sections/sec_1?if_revision=1", ""},
		{http.MethodPost, "/api/cli/plans/p1/submit", `{"if_revision":1}`},
		{http.MethodGet, "/api/plans/p1/feedback", ""},
		{http.MethodPost, "/api/plans/p1/feedback", `{"items":[{"comment":"fix"}]}`},
		{http.MethodPost, "/api/cli/feedback/fb_1/resolve", `{"note":"done"}`},
	}
	for _, request := range requests {
		fake := &fakeService{errors: map[string]error{}}
		for _, method := range []string{
			"ListPlans", "ListRunningTasks", "GetPlan", "GetTaskDetail", "GetTask",
			"CreatePlan", "CreateTask", "AddDependency", "RemoveDependency", "AssignTask",
			"SetTaskResult", "AddTaskLog", "TransitionPlan", "TransitionTask",
			"GetDocument", "ReplaceDocument", "AddSection", "UpdateSection", "RemoveSection",
			"SubmitPlan", "ApproveDocument", "CreateFeedbackBatch", "ListFeedback", "ResolveFeedback",
		} {
			fake.errors[method] = planapp.ErrNotFound
		}
		recorder := doRequest(NewServer(fake).Handler(), request.method, request.path, request.body, nil)
		if recorder.Code != http.StatusNotFound {
			t.Fatalf("%s %s: expected mapped error, got %d: %s", request.method, request.path, recorder.Code, recorder.Body.String())
		}
		assertErrorBody(t, recorder, "not_found")
	}
}

func TestListPlansReturnsSecondCallError(t *testing.T) {
	fake := &fakeService{errors: map[string]error{"ListRunningTasks": planapp.ErrConflict}}
	recorder := doRequest(NewServer(fake).Handler(), http.MethodGet, "/api/plans", "", nil)
	if recorder.Code != http.StatusConflict {
		t.Fatalf("expected conflict from running tasks, got %d: %s", recorder.Code, recorder.Body.String())
	}
}
