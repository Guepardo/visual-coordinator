package coordinator

import (
	"context"
	"testing"
)

func TestCoordinatorCreatePlanDelegates(t *testing.T) {
	g := &fakeGateway{resp: []byte(`{"id":"p1"}`)}
	svc := New(g)
	out, err := svc.CreatePlan(context.Background(), "a1", "Title", "Desc")
	if err != nil {
		t.Fatal(err)
	}
	if g.plan.Title != "Title" || g.plan.Description != "Desc" || len(g.calls) != 1 || g.calls[0] != "CreatePlan:a1" {
		t.Fatalf("plan=%+v calls=%v", g.plan, g.calls)
	}
	if string(out) != `{"id":"p1"}` {
		t.Fatalf("out=%s", out)
	}
}

func TestCoordinatorListPlansDelegates(t *testing.T) {
	g := &fakeGateway{resp: []byte(`{"plans":[]}`)}
	svc := New(g)
	out, err := svc.ListPlans(context.Background(), "a1")
	if err != nil || string(out) != `{"plans":[]}` || g.calls[0] != "ListPlans:a1" {
		t.Fatalf("out=%s err=%v calls=%v", out, err, g.calls)
	}
}

func TestCoordinatorGetPlanValidationAndDelegation(t *testing.T) {
	g := &fakeGateway{resp: []byte(`{"id":"p1"}`)}
	svc := New(g)
	if _, err := svc.GetPlan(context.Background(), "a1", ""); err == nil || err.Error() != "plan id is required" {
		t.Fatalf("err=%v", err)
	}
	if _, err := svc.GetPlan(context.Background(), "a1", "p1"); err != nil {
		t.Fatal(err)
	}
	if g.calls[0] != "GetPlan:a1:p1" {
		t.Fatalf("calls=%v", g.calls)
	}
}

func TestCoordinatorTransitionPlanValidationAndDelegation(t *testing.T) {
	g := &fakeGateway{}
	svc := New(g)
	if _, err := svc.TransitionPlan(context.Background(), "a1", "", "active"); err == nil || err.Error() != "plan id is required" {
		t.Fatalf("err=%v", err)
	}
	if _, err := svc.TransitionPlan(context.Background(), "a1", "p1", ""); err == nil || err.Error() != "--to is required" {
		t.Fatalf("err=%v", err)
	}
	if _, err := svc.TransitionPlan(context.Background(), "a1", "p1", "active"); err != nil {
		t.Fatal(err)
	}
	if g.tr.To != "active" || g.calls[0] != "TransitionPlan:a1:p1" {
		t.Fatalf("tr=%+v calls=%v", g.tr, g.calls)
	}
}

func TestCoordinatorCreateTaskValidationAndDelegation(t *testing.T) {
	g := &fakeGateway{}
	svc := New(g)
	if _, err := svc.CreateTask(context.Background(), "a1", "", "Title", "", 0); err == nil || err.Error() != "plan id is required" {
		t.Fatalf("err=%v", err)
	}
	if _, err := svc.CreateTask(context.Background(), "a1", "p1", "", "", 0); err == nil || err.Error() != "--title is required" {
		t.Fatalf("err=%v", err)
	}
	if _, err := svc.CreateTask(context.Background(), "a1", "p1", "Title", "Spec", 2); err != nil {
		t.Fatal(err)
	}
	if g.task.Title != "Title" || g.task.Spec != "Spec" || g.task.Position != 2 || g.calls[0] != "CreateTask:a1:p1" {
		t.Fatalf("task=%+v calls=%v", g.task, g.calls)
	}
}

func TestCoordinatorAddDependencyValidationAndDelegation(t *testing.T) {
	g := &fakeGateway{}
	svc := New(g)
	if _, err := svc.AddDependency(context.Background(), "a1", "", "t0"); err == nil || err.Error() != "task id and dependency id are required" {
		t.Fatalf("err=%v", err)
	}
	if _, err := svc.AddDependency(context.Background(), "a1", "t1", ""); err == nil {
		t.Fatal("expected dependency validation error")
	}
	if _, err := svc.AddDependency(context.Background(), "a1", "t1", "t0"); err != nil {
		t.Fatal(err)
	}
	if g.dep.DependsOnTaskID != "t0" || g.calls[0] != "AddDependency:a1:t1" {
		t.Fatalf("dep=%+v calls=%v", g.dep, g.calls)
	}
}

func TestCoordinatorRemoveDependencyValidation(t *testing.T) {
	svc := New(&fakeGateway{})
	if err := svc.RemoveDependency(context.Background(), "a1", "", "t0"); err == nil || err.Error() != "task id and dependency id are required" {
		t.Fatalf("err=%v", err)
	}
	if err := svc.RemoveDependency(context.Background(), "a1", "t1", ""); err == nil {
		t.Fatal("expected dependency validation error")
	}
}

func TestCoordinatorAssignTaskDelegates(t *testing.T) {
	g := &fakeGateway{resp: []byte(`{"assigned_to":"worker"}`)}
	svc := New(g)
	if _, err := svc.AssignTask(context.Background(), "a1", "t1", "worker"); err != nil {
		t.Fatal(err)
	}
	if g.assn.AgentID != "worker" || g.calls[0] != "AssignTask:a1:t1" {
		t.Fatalf("assn=%+v calls=%v", g.assn, g.calls)
	}
}

func TestCoordinatorTransitionTaskValidation(t *testing.T) {
	svc := New(&fakeGateway{})
	if _, err := svc.TransitionTask(context.Background(), "a1", "", "running"); err == nil || err.Error() != "task id is required" {
		t.Fatalf("err=%v", err)
	}
	if _, err := svc.TransitionTask(context.Background(), "a1", "t1", ""); err == nil || err.Error() != "--to is required" {
		t.Fatalf("err=%v", err)
	}
}

func TestCoordinatorSetTaskResultValidationAndDelegation(t *testing.T) {
	g := &fakeGateway{resp: []byte(`{"result":"done"}`)}
	svc := New(g)
	if _, err := svc.SetTaskResult(context.Background(), "a1", "", "done"); err == nil || err.Error() != "task id is required" {
		t.Fatalf("err=%v", err)
	}
	if _, err := svc.SetTaskResult(context.Background(), "a1", "t1", "done"); err != nil {
		t.Fatal(err)
	}
	if g.res.Value != "done" || g.calls[0] != "SetTaskResult:a1:t1" {
		t.Fatalf("res=%+v calls=%v", g.res, g.calls)
	}
}

func TestCoordinatorAddTaskLogValidationAndExplicitValues(t *testing.T) {
	g := &fakeGateway{}
	svc := New(g)
	if _, err := svc.AddTaskLog(context.Background(), "a1", "", "info", "msg", nil); err == nil || err.Error() != "task id is required" {
		t.Fatalf("err=%v", err)
	}
	if _, err := svc.AddTaskLog(context.Background(), "a1", "t1", "info", "", nil); err == nil || err.Error() != "--message is required" {
		t.Fatalf("err=%v", err)
	}
	metadata := map[string]any{"step": 1}
	if _, err := svc.AddTaskLog(context.Background(), "a1", "t1", "warn", "msg", metadata); err != nil {
		t.Fatal(err)
	}
	if g.log.Level != "warn" || g.log.Message != "msg" || g.log.Metadata["step"] != 1 || g.calls[0] != "AddTaskLog:a1:t1" {
		t.Fatalf("log=%+v calls=%v", g.log, g.calls)
	}
}
