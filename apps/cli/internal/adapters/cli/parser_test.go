package cli

import (
	"context"
	"testing"

	"github.com/visual-coordinator/cli/internal/application/coordinator"
)

type fakeGateway struct {
	lastCall string
	plan     coordinator.Plan
	task     coordinator.Task
	dep      coordinator.Dependency
	trans    coordinator.Transition
	assign   coordinator.Assignment
	result   coordinator.Result
	log      coordinator.Log
	planID   string
	taskID   string
	depID    string
	agent    string
	resp     []byte
}

func (f *fakeGateway) CreatePlan(_ context.Context, agentID string, in coordinator.Plan) ([]byte, error) {
	f.lastCall, f.agent, f.plan = "CreatePlan", agentID, in
	return f.resp, nil
}
func (f *fakeGateway) ListPlans(_ context.Context, agentID string) ([]byte, error) {
	f.lastCall, f.agent = "ListPlans", agentID
	return f.resp, nil
}
func (f *fakeGateway) GetPlan(_ context.Context, agentID, planID string) ([]byte, error) {
	f.lastCall, f.agent, f.planID = "GetPlan", agentID, planID
	return f.resp, nil
}
func (f *fakeGateway) TransitionPlan(_ context.Context, agentID, planID string, in coordinator.Transition) ([]byte, error) {
	f.lastCall, f.agent, f.planID, f.trans = "TransitionPlan", agentID, planID, in
	return f.resp, nil
}
func (f *fakeGateway) CreateTask(_ context.Context, agentID, planID string, in coordinator.Task) ([]byte, error) {
	f.lastCall, f.agent, f.planID, f.task = "CreateTask", agentID, planID, in
	return f.resp, nil
}
func (f *fakeGateway) AddDependency(_ context.Context, agentID, taskID string, in coordinator.Dependency) ([]byte, error) {
	f.lastCall, f.agent, f.taskID, f.dep = "AddDependency", agentID, taskID, in
	return f.resp, nil
}
func (f *fakeGateway) RemoveDependency(_ context.Context, agentID, taskID, dependsOnTaskID string) error {
	f.lastCall, f.agent, f.taskID, f.depID = "RemoveDependency", agentID, taskID, dependsOnTaskID
	return nil
}
func (f *fakeGateway) AssignTask(_ context.Context, agentID, taskID string, in coordinator.Assignment) ([]byte, error) {
	f.lastCall, f.agent, f.taskID, f.assign = "AssignTask", agentID, taskID, in
	return f.resp, nil
}
func (f *fakeGateway) TransitionTask(_ context.Context, agentID, taskID string, in coordinator.Transition) ([]byte, error) {
	f.lastCall, f.agent, f.taskID, f.trans = "TransitionTask", agentID, taskID, in
	return f.resp, nil
}
func (f *fakeGateway) SetTaskResult(_ context.Context, agentID, taskID string, in coordinator.Result) ([]byte, error) {
	f.lastCall, f.agent, f.taskID, f.result = "SetTaskResult", agentID, taskID, in
	return f.resp, nil
}
func (f *fakeGateway) AddTaskLog(_ context.Context, agentID, taskID string, in coordinator.Log) ([]byte, error) {
	f.lastCall, f.agent, f.taskID, f.log = "AddTaskLog", agentID, taskID, in
	return f.resp, nil
}

func TestParseGlobalDefaultsAndArgs(t *testing.T) {
	cfg, rest, err := ParseGlobal([]string{"--output", "json", "plan", "list"}, DefaultConfig("http://localhost:4317/", "agent-1"))
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if cfg.Server != "http://localhost:4317" || cfg.AgentID != "agent-1" || cfg.Output != "json" {
		t.Fatalf("cfg=%+v", cfg)
	}
	if len(rest) != 2 || rest[0] != "plan" || rest[1] != "list" {
		t.Fatalf("rest=%v", rest)
	}
}

func TestParseGlobalRejectsInvalidOutput(t *testing.T) {
	_, _, err := ParseGlobal([]string{"--output", "xml", "plan", "list"}, DefaultConfig("", ""))
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestRunnerDispatchesPlanCreate(t *testing.T) {
	g := &fakeGateway{resp: []byte(`{}`)}
	r := New(coordinator.New(g))
	_, err := r.Run(context.Background(), "a1", []string{"plan", "create", "--title", "T", "--description", "D"})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if g.lastCall != "CreatePlan" || g.plan.Title != "T" || g.plan.Description != "D" {
		t.Fatalf("gateway=%+v", g)
	}
}

func TestRunnerDispatchesTaskDependencyRemove(t *testing.T) {
	g := &fakeGateway{}
	r := New(coordinator.New(g))
	out, err := r.Run(context.Background(), "a1", []string{"task", "dependency", "remove", "t2", "--depends-on", "t1"})
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if out != nil {
		t.Fatalf("expected nil output, got %q", string(out))
	}
	if g.lastCall != "RemoveDependency" || g.taskID != "t2" || g.depID != "t1" {
		t.Fatalf("gateway=%+v", g)
	}
}

func TestRunnerUsageErrors(t *testing.T) {
	g := &fakeGateway{}
	r := New(coordinator.New(g))
	_, err := r.Run(context.Background(), "", []string{"plan"})
	if err == nil {
		t.Fatal("expected error")
	}
	_, err = r.Run(context.Background(), "", []string{"unknown", "x"})
	if err == nil {
		t.Fatal("expected error")
	}
}
