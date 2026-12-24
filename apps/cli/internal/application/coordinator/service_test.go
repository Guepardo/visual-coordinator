package coordinator

import (
	"context"
	"errors"
	"testing"
)

type fakeGateway struct {
	calls    []string
	plan     Plan
	task     Task
	log      Log
	assn     Assignment
	res      Result
	tr       Transition
	dep      Dependency
	docInput DocumentInput
	secInput SectionInput
	patch    SectionPatch
	ifRev    int
	openOnly bool
	note     string
	err      error
	resp     []byte
}

func (f *fakeGateway) CreatePlan(_ context.Context, agentID string, in Plan) ([]byte, error) {
	f.calls = append(f.calls, "CreatePlan:"+agentID)
	f.plan = in
	return f.resp, f.err
}
func (f *fakeGateway) ListPlans(_ context.Context, agentID string) ([]byte, error) {
	f.calls = append(f.calls, "ListPlans:"+agentID)
	return f.resp, f.err
}
func (f *fakeGateway) GetPlan(_ context.Context, agentID, planID string) ([]byte, error) {
	f.calls = append(f.calls, "GetPlan:"+agentID+":"+planID)
	return f.resp, f.err
}
func (f *fakeGateway) GetTask(_ context.Context, agentID, taskID string) ([]byte, error) {
	f.calls = append(f.calls, "GetTask:"+agentID+":"+taskID)
	return f.resp, f.err
}
func (f *fakeGateway) TransitionPlan(_ context.Context, agentID, planID string, in Transition) ([]byte, error) {
	f.calls = append(f.calls, "TransitionPlan:"+agentID+":"+planID)
	f.tr = in
	return f.resp, f.err
}
func (f *fakeGateway) CreateTask(_ context.Context, agentID, planID string, in Task) ([]byte, error) {
	f.calls = append(f.calls, "CreateTask:"+agentID+":"+planID)
	f.task = in
	return f.resp, f.err
}
func (f *fakeGateway) AddDependency(_ context.Context, agentID, taskID string, in Dependency) ([]byte, error) {
	f.calls = append(f.calls, "AddDependency:"+agentID+":"+taskID)
	f.dep = in
	return f.resp, f.err
}
func (f *fakeGateway) RemoveDependency(_ context.Context, agentID, taskID, dependsOnTaskID string) error {
	f.calls = append(f.calls, "RemoveDependency:"+agentID+":"+taskID+":"+dependsOnTaskID)
	return f.err
}
func (f *fakeGateway) AssignTask(_ context.Context, agentID, taskID string, in Assignment) ([]byte, error) {
	f.calls = append(f.calls, "AssignTask:"+agentID+":"+taskID)
	f.assn = in
	return f.resp, f.err
}
func (f *fakeGateway) TransitionTask(_ context.Context, agentID, taskID string, in Transition) ([]byte, error) {
	f.calls = append(f.calls, "TransitionTask:"+agentID+":"+taskID)
	f.tr = in
	return f.resp, f.err
}
func (f *fakeGateway) SetTaskResult(_ context.Context, agentID, taskID string, in Result) ([]byte, error) {
	f.calls = append(f.calls, "SetTaskResult:"+agentID+":"+taskID)
	f.res = in
	return f.resp, f.err
}
func (f *fakeGateway) AddTaskLog(_ context.Context, agentID, taskID string, in Log) ([]byte, error) {
	f.calls = append(f.calls, "AddTaskLog:"+agentID+":"+taskID)
	f.log = in
	return f.resp, f.err
}
func (f *fakeGateway) GetDocument(_ context.Context, agentID, planID string) ([]byte, error) {
	f.calls = append(f.calls, "GetDocument:"+agentID+":"+planID)
	return f.resp, f.err
}
func (f *fakeGateway) ReplaceDocument(_ context.Context, agentID, planID string, in DocumentInput) ([]byte, error) {
	f.calls = append(f.calls, "ReplaceDocument:"+agentID+":"+planID)
	f.docInput = in
	return f.resp, f.err
}
func (f *fakeGateway) AddSection(_ context.Context, agentID, planID string, in SectionInput) ([]byte, error) {
	f.calls = append(f.calls, "AddSection:"+agentID+":"+planID)
	f.secInput = in
	return f.resp, f.err
}
func (f *fakeGateway) UpdateSection(_ context.Context, agentID, planID, sectionID string, in SectionPatch) ([]byte, error) {
	f.calls = append(f.calls, "UpdateSection:"+agentID+":"+planID+":"+sectionID)
	f.patch = in
	return f.resp, f.err
}
func (f *fakeGateway) RemoveSection(_ context.Context, agentID, planID, sectionID string, ifRevision int) ([]byte, error) {
	f.calls = append(f.calls, "RemoveSection:"+agentID+":"+planID+":"+sectionID)
	f.ifRev = ifRevision
	return f.resp, f.err
}
func (f *fakeGateway) SubmitPlan(_ context.Context, agentID, planID string, ifRevision int) ([]byte, error) {
	f.calls = append(f.calls, "SubmitPlan:"+agentID+":"+planID)
	f.ifRev = ifRevision
	return f.resp, f.err
}
func (f *fakeGateway) ListFeedback(_ context.Context, agentID, planID string, openOnly bool) ([]byte, error) {
	f.calls = append(f.calls, "ListFeedback:"+agentID+":"+planID)
	f.openOnly = openOnly
	return f.resp, f.err
}
func (f *fakeGateway) ResolveFeedback(_ context.Context, agentID, feedbackID, note string) ([]byte, error) {
	f.calls = append(f.calls, "ResolveFeedback:"+agentID+":"+feedbackID)
	f.note = note
	return f.resp, f.err
}

func TestCreatePlanRequiresTitle(t *testing.T) {
	svc := New(&fakeGateway{})
	_, err := svc.CreatePlan(context.Background(), "a1", "", "")
	if err == nil || err.Error() != "--title is required" {
		t.Fatalf("err = %v", err)
	}
}

func TestTransitionTaskDelegates(t *testing.T) {
	g := &fakeGateway{resp: []byte(`{"ok":true}`)}
	svc := New(g)
	out, err := svc.TransitionTask(context.Background(), "a1", "t1", "running")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if string(out) != `{"ok":true}` || g.tr.To != "running" {
		t.Fatalf("out=%s tr=%+v", out, g.tr)
	}
	if len(g.calls) != 1 || g.calls[0] != "TransitionTask:a1:t1" {
		t.Fatalf("calls=%v", g.calls)
	}
}

func TestAddTaskLogDefaults(t *testing.T) {
	g := &fakeGateway{}
	svc := New(g)
	_, err := svc.AddTaskLog(context.Background(), "agent-1", "task-1", "", "hello", nil)
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if g.log.Level != "info" || g.log.Message != "hello" {
		t.Fatalf("log=%+v", g.log)
	}
	if g.log.Metadata == nil {
		t.Fatalf("metadata should be initialized")
	}
}

func TestAssignTaskRequiresAgent(t *testing.T) {
	svc := New(&fakeGateway{})
	_, err := svc.AssignTask(context.Background(), "actor", "task-1", "")
	if err == nil || err.Error() != "--agent or --agent-id is required" {
		t.Fatalf("err=%v", err)
	}
}

func TestRemoveDependencyPassesIDs(t *testing.T) {
	g := &fakeGateway{}
	svc := New(g)
	if err := svc.RemoveDependency(context.Background(), "a1", "t2", "t1"); err != nil {
		t.Fatalf("err: %v", err)
	}
	if len(g.calls) != 1 || g.calls[0] != "RemoveDependency:a1:t2:t1" {
		t.Fatalf("calls=%v", g.calls)
	}
}

func TestGetTaskRequiresID(t *testing.T) {
	svc := New(&fakeGateway{})
	_, err := svc.GetTask(context.Background(), "a1", "")
	if err == nil || err.Error() != "task id is required" {
		t.Fatalf("err=%v", err)
	}
}

func TestGetTaskDelegates(t *testing.T) {
	g := &fakeGateway{resp: []byte(`{"task":{"id":"t1"}}`)}
	svc := New(g)
	out, err := svc.GetTask(context.Background(), "worker-1", "t1")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if string(out) != `{"task":{"id":"t1"}}` || len(g.calls) != 1 || g.calls[0] != "GetTask:worker-1:t1" {
		t.Fatalf("out=%s calls=%v", out, g.calls)
	}
}

func TestPropagatesGatewayError(t *testing.T) {
	g := &fakeGateway{err: errors.New("boom")}
	svc := New(g)
	_, err := svc.GetPlan(context.Background(), "a1", "p1")
	if err == nil || err.Error() != "boom" {
		t.Fatalf("err=%v", err)
	}
}
