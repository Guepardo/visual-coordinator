package planapp

import (
	"context"
	"errors"
	"strings"
	"testing"

	domainplan "github.com/visual-coordinator/backend/internal/domain/plan"
	domaintask "github.com/visual-coordinator/backend/internal/domain/task"
)

type fakeRepository struct {
	calls        []string
	failWith     error
	methodErrors map[string]error

	plans        []Plan
	runningTasks []RunningTaskSummary
	aggregate    Aggregate
	taskDetail   TaskDetail
	createdPlan  Plan
	createdTask  Task
	dependency   Dependency

	planDocument     PlanDocument
	receipt          DocumentReceipt
	feedbackBatch    FeedbackBatch
	feedbackItems    []FeedbackView
	resolvedFeedback FeedbackView

	lastPlanID           string
	lastTaskID           string
	lastDependsOn        string
	lastTitle            string
	lastDesc             string
	lastSpec             string
	lastActor            string
	lastAgent            string
	lastResult           string
	lastLevel            string
	lastMessage          string
	lastPosition         int
	lastLimit            int
	lastPlanStatus       domainplan.Status
	lastTaskStatus       domaintask.Status
	lastMetadata         map[string]any
	lastExpectedRevision int
	lastSections         []domainplan.Section
	lastSection          NewSection
	lastSectionID        string
	lastPatch            SectionPatch
	lastDrafts           []FeedbackDraft
	lastFeedbackID       string
	lastNote             string
	lastOpenOnly         bool
}

func (f *fakeRepository) record(name string) error {
	f.calls = append(f.calls, name)
	if err, ok := f.methodErrors[name]; ok {
		return err
	}
	return f.failWith
}

func (f *fakeRepository) ListPlans(context.Context) ([]Plan, error) {
	if err := f.record("ListPlans"); err != nil {
		return nil, err
	}
	return f.plans, nil
}

func (f *fakeRepository) ListRunningTasks(_ context.Context, limit int) ([]RunningTaskSummary, error) {
	f.lastLimit = limit
	if err := f.record("ListRunningTasks"); err != nil {
		return nil, err
	}
	return f.runningTasks, nil
}

func (f *fakeRepository) GetPlan(_ context.Context, planID string) (Aggregate, error) {
	f.lastPlanID = planID
	if err := f.record("GetPlan"); err != nil {
		return Aggregate{}, err
	}
	return f.aggregate, nil
}

func (f *fakeRepository) GetTaskDetail(_ context.Context, planID, taskID string) (TaskDetail, error) {
	f.lastPlanID, f.lastTaskID = planID, taskID
	if err := f.record("GetTaskDetail"); err != nil {
		return TaskDetail{}, err
	}
	return f.taskDetail, nil
}

func (f *fakeRepository) GetTask(_ context.Context, taskID string) (TaskDetail, error) {
	f.lastTaskID = taskID
	if err := f.record("GetTask"); err != nil {
		return TaskDetail{}, err
	}
	return f.taskDetail, nil
}

func (f *fakeRepository) CreatePlan(_ context.Context, title, description, actor string) (Plan, error) {
	f.lastTitle, f.lastDesc, f.lastActor = title, description, actor
	if err := f.record("CreatePlan"); err != nil {
		return Plan{}, err
	}
	return f.createdPlan, nil
}

func (f *fakeRepository) CreateTask(_ context.Context, planID, title, spec string, position int, actor string) (Task, error) {
	f.lastPlanID, f.lastTitle, f.lastSpec, f.lastPosition, f.lastActor = planID, title, spec, position, actor
	if err := f.record("CreateTask"); err != nil {
		return Task{}, err
	}
	return f.createdTask, nil
}

func (f *fakeRepository) AddDependency(_ context.Context, taskID, dependsOnID, actor string) (Dependency, error) {
	f.lastTaskID, f.lastDependsOn, f.lastActor = taskID, dependsOnID, actor
	if err := f.record("AddDependency"); err != nil {
		return Dependency{}, err
	}
	return f.dependency, nil
}

func (f *fakeRepository) RemoveDependency(_ context.Context, taskID, dependsOnID, actor string) error {
	f.lastTaskID, f.lastDependsOn, f.lastActor = taskID, dependsOnID, actor
	return f.record("RemoveDependency")
}

func (f *fakeRepository) AssignTask(_ context.Context, taskID, agent, actor string) error {
	f.lastTaskID, f.lastAgent, f.lastActor = taskID, agent, actor
	return f.record("AssignTask")
}

func (f *fakeRepository) SetTaskResult(_ context.Context, taskID, result, agent, actor string) error {
	f.lastTaskID, f.lastResult, f.lastAgent, f.lastActor = taskID, result, agent, actor
	return f.record("SetTaskResult")
}

func (f *fakeRepository) AddTaskLog(_ context.Context, taskID, level, message, agent string, metadata map[string]any) error {
	f.lastTaskID, f.lastLevel, f.lastMessage, f.lastAgent, f.lastMetadata = taskID, level, message, agent, metadata
	return f.record("AddTaskLog")
}

func (f *fakeRepository) TransitionPlan(_ context.Context, planID string, status domainplan.Status, actor string) error {
	f.lastPlanID, f.lastPlanStatus, f.lastActor = planID, status, actor
	return f.record("TransitionPlan")
}

func (f *fakeRepository) TransitionTask(_ context.Context, taskID, agent string, status domaintask.Status, actor string) error {
	f.lastTaskID, f.lastAgent, f.lastTaskStatus, f.lastActor = taskID, agent, status, actor
	return f.record("TransitionTask")
}

func (f *fakeRepository) GetPlanDocument(_ context.Context, planID string) (PlanDocument, error) {
	f.lastPlanID = planID
	if err := f.record("GetPlanDocument"); err != nil {
		return PlanDocument{}, err
	}
	return f.planDocument, nil
}

func (f *fakeRepository) ReplacePlanDocument(_ context.Context, planID string, expectedRevision int, sections []domainplan.Section, actor string) (DocumentReceipt, error) {
	f.lastPlanID, f.lastExpectedRevision, f.lastSections, f.lastActor = planID, expectedRevision, sections, actor
	if err := f.record("ReplacePlanDocument"); err != nil {
		return DocumentReceipt{}, err
	}
	return f.receipt, nil
}

func (f *fakeRepository) AddPlanSection(_ context.Context, planID string, expectedRevision int, section NewSection, actor string) (DocumentReceipt, error) {
	f.lastPlanID, f.lastExpectedRevision, f.lastSection, f.lastActor = planID, expectedRevision, section, actor
	if err := f.record("AddPlanSection"); err != nil {
		return DocumentReceipt{}, err
	}
	return f.receipt, nil
}

func (f *fakeRepository) UpdatePlanSection(_ context.Context, planID, sectionID string, expectedRevision int, patch SectionPatch, actor string) (DocumentReceipt, error) {
	f.lastPlanID, f.lastSectionID, f.lastExpectedRevision, f.lastPatch, f.lastActor = planID, sectionID, expectedRevision, patch, actor
	if err := f.record("UpdatePlanSection"); err != nil {
		return DocumentReceipt{}, err
	}
	return f.receipt, nil
}

func (f *fakeRepository) RemovePlanSection(_ context.Context, planID, sectionID string, expectedRevision int, actor string) (DocumentReceipt, error) {
	f.lastPlanID, f.lastSectionID, f.lastExpectedRevision, f.lastActor = planID, sectionID, expectedRevision, actor
	if err := f.record("RemovePlanSection"); err != nil {
		return DocumentReceipt{}, err
	}
	return f.receipt, nil
}

func (f *fakeRepository) SubmitPlanDocument(_ context.Context, planID string, expectedRevision int, actor string) (DocumentReceipt, error) {
	f.lastPlanID, f.lastExpectedRevision, f.lastActor = planID, expectedRevision, actor
	if err := f.record("SubmitPlanDocument"); err != nil {
		return DocumentReceipt{}, err
	}
	return f.receipt, nil
}

func (f *fakeRepository) ApprovePlanDocument(_ context.Context, planID string, revision int, actor string) (DocumentReceipt, error) {
	f.lastPlanID, f.lastExpectedRevision, f.lastActor = planID, revision, actor
	if err := f.record("ApprovePlanDocument"); err != nil {
		return DocumentReceipt{}, err
	}
	return f.receipt, nil
}

func (f *fakeRepository) CreateFeedbackBatch(_ context.Context, planID string, drafts []FeedbackDraft, actor string) (FeedbackBatch, error) {
	f.lastPlanID, f.lastDrafts, f.lastActor = planID, drafts, actor
	if err := f.record("CreateFeedbackBatch"); err != nil {
		return FeedbackBatch{}, err
	}
	return f.feedbackBatch, nil
}

func (f *fakeRepository) ListPlanFeedback(_ context.Context, planID string, openOnly bool) ([]FeedbackView, error) {
	f.lastPlanID, f.lastOpenOnly = planID, openOnly
	if err := f.record("ListPlanFeedback"); err != nil {
		return nil, err
	}
	return f.feedbackItems, nil
}

func (f *fakeRepository) ResolvePlanFeedback(_ context.Context, feedbackID, note, actor string) (FeedbackView, error) {
	f.lastFeedbackID, f.lastNote, f.lastActor = feedbackID, note, actor
	if err := f.record("ResolvePlanFeedback"); err != nil {
		return FeedbackView{}, err
	}
	return f.resolvedFeedback, nil
}

func TestServiceQueriesDelegateToRepository(t *testing.T) {
	ctx := context.Background()
	repo := &fakeRepository{
		plans:        []Plan{{ID: "plan-1"}},
		runningTasks: []RunningTaskSummary{{ID: "task-1"}},
		aggregate:    Aggregate{Plan: Plan{ID: "plan-1"}},
		taskDetail:   TaskDetail{Task: Task{ID: "task-1"}},
	}
	service := NewService(repo)

	plans, err := service.ListPlans(ctx)
	if err != nil || len(plans) != 1 {
		t.Fatalf("unexpected plans: %+v, %v", plans, err)
	}
	running, err := service.ListRunningTasks(ctx, 5)
	if err != nil || len(running) != 1 || repo.lastLimit != 5 {
		t.Fatalf("unexpected running tasks: %+v, limit=%d, err=%v", running, repo.lastLimit, err)
	}
	aggregate, err := service.GetPlan(ctx, "plan-1")
	if err != nil || aggregate.Plan.ID != "plan-1" || repo.lastPlanID != "plan-1" {
		t.Fatalf("unexpected aggregate: %+v, err=%v", aggregate, err)
	}
	detail, err := service.GetTaskDetail(ctx, "plan-1", "task-1")
	if err != nil || detail.Task.ID != "task-1" || repo.lastPlanID != "plan-1" || repo.lastTaskID != "task-1" {
		t.Fatalf("unexpected detail: %+v, err=%v", detail, err)
	}
	detail, err = service.GetTask(ctx, "task-1")
	if err != nil || detail.Task.ID != "task-1" {
		t.Fatalf("unexpected task: %+v, err=%v", detail, err)
	}
	if strings.Join(repo.calls, ",") != "ListPlans,ListRunningTasks,GetPlan,GetTaskDetail,GetTask" {
		t.Fatalf("unexpected calls: %v", repo.calls)
	}
}

func TestServiceCommandsDelegateToRepository(t *testing.T) {
	ctx := context.Background()
	repo := &fakeRepository{
		createdPlan: Plan{ID: "plan-1"},
		createdTask: Task{ID: "task-1"},
		dependency:  Dependency{TaskID: "task-1", DependsOnTaskID: "task-0"},
	}
	service := NewService(repo, nil)

	plan, err := service.CreatePlan(ctx, "MVP", "desc", "actor-1")
	if err != nil || plan.ID != "plan-1" || repo.lastTitle != "MVP" || repo.lastDesc != "desc" || repo.lastActor != "actor-1" {
		t.Fatalf("unexpected plan creation: %+v, err=%v", plan, err)
	}
	if err := service.TransitionPlan(ctx, "plan-1", domainplan.Active, "actor-2"); err != nil {
		t.Fatal(err)
	}
	if repo.lastPlanID != "plan-1" || repo.lastPlanStatus != domainplan.Active || repo.lastActor != "actor-2" {
		t.Fatalf("unexpected plan transition args: %+v", repo)
	}
	task, err := service.CreateTask(ctx, "plan-1", "Task", "spec", 2, "actor-3")
	if err != nil || task.ID != "task-1" || repo.lastPosition != 2 || repo.lastSpec != "spec" {
		t.Fatalf("unexpected task creation: %+v, err=%v", task, err)
	}
	if err := service.AssignTask(ctx, "task-1", "agent-1", "actor-4"); err != nil {
		t.Fatal(err)
	}
	if err := service.SetTaskResult(ctx, "task-1", "done", "agent-1", "actor-4"); err != nil {
		t.Fatal(err)
	}
	if err := service.AddTaskLog(ctx, "task-1", "info", "running", "agent-1", map[string]any{"step": 1}); err != nil {
		t.Fatal(err)
	}
	if err := service.TransitionTask(ctx, "task-1", "agent-1", domaintask.Running, "actor-5"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.AddDependency(ctx, "task-1", "task-0", "actor-6"); err != nil {
		t.Fatal(err)
	}
	if repo.lastTaskID != "task-1" || repo.lastAgent != "agent-1" || repo.lastTaskStatus != domaintask.Running {
		t.Fatalf("unexpected task transition args: %+v", repo)
	}
	if err := service.RemoveDependency(ctx, "task-1", "task-0", "actor-6"); err != nil {
		t.Fatal(err)
	}
	if repo.lastDependsOn != "task-0" || repo.lastMessage != "running" || repo.lastMetadata["step"] != 1 {
		t.Fatalf("unexpected dependency/log args: %+v", repo)
	}
	if len(repo.calls) != 9 {
		t.Fatalf("expected nine repository calls, got %v", repo.calls)
	}
}

func TestServiceRejectsInvalidInputBeforeCallingRepository(t *testing.T) {
	ctx := context.Background()
	repo := &fakeRepository{}
	service := NewService(repo, nil)

	cases := []struct {
		name string
		call func() error
	}{
		{"get plan without id", func() error { _, err := service.GetPlan(ctx, ""); return err }},
		{"get task detail without plan", func() error { _, err := service.GetTaskDetail(ctx, "", "t1"); return err }},
		{"get task detail without task", func() error { _, err := service.GetTaskDetail(ctx, "p1", ""); return err }},
		{"get task without id", func() error { _, err := service.GetTask(ctx, ""); return err }},
		{"create plan without title", func() error { _, err := service.CreatePlan(ctx, "", "d", "a"); return err }},
		{"transition plan without id", func() error { return service.TransitionPlan(ctx, "", domainplan.Active, "a") }},
		{"transition plan invalid status", func() error { return service.TransitionPlan(ctx, "p1", "bogus", "a") }},
		{"create task without plan", func() error { _, err := service.CreateTask(ctx, "", "t", "", 0, "a"); return err }},
		{"create task without title", func() error { _, err := service.CreateTask(ctx, "p1", "", "", 0, "a"); return err }},
		{"transition task without id", func() error { return service.TransitionTask(ctx, "", "", domaintask.Running, "a") }},
		{"transition task invalid status", func() error {
			return service.TransitionTask(ctx, "t1", "", "bogus", "a")
		}},
		{"assign task without id", func() error { return service.AssignTask(ctx, "", "agent", "a") }},
		{"assign task without agent", func() error { return service.AssignTask(ctx, "t1", "", "a") }},
		{"set result without id", func() error { return service.SetTaskResult(ctx, "", "r", "agent", "a") }},
		{"add log without id", func() error { return service.AddTaskLog(ctx, "", "info", "m", "agent", nil) }},
		{"add log without message", func() error { return service.AddTaskLog(ctx, "t1", "info", "", "agent", nil) }},
		{"add dependency without task", func() error { _, err := service.AddDependency(ctx, "", "t0", "a"); return err }},
		{"add dependency without depends on", func() error { _, err := service.AddDependency(ctx, "t1", "", "a"); return err }},
		{"remove dependency without task", func() error { return service.RemoveDependency(ctx, "", "t0", "a") }},
		{"remove dependency without depends on", func() error { return service.RemoveDependency(ctx, "t1", "", "a") }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.call()
			if !errors.Is(err, ErrValidation) {
				t.Fatalf("expected validation error, got %v", err)
			}
		})
	}
	if len(repo.calls) != 0 {
		t.Fatalf("validation failures must not call repository, got %v", repo.calls)
	}
}

func TestServicePropagatesRepositoryErrors(t *testing.T) {
	ctx := context.Background()
	cause := errors.Join(ErrConflict, errors.New("cycle"))
	repo := &fakeRepository{failWith: cause}
	service := NewService(repo, nil)

	checks := []func() error{
		func() error { _, err := service.ListPlans(ctx); return err },
		func() error { _, err := service.ListRunningTasks(ctx, 3); return err },
		func() error { _, err := service.GetPlan(ctx, "p1"); return err },
		func() error { _, err := service.GetTaskDetail(ctx, "p1", "t1"); return err },
		func() error { _, err := service.GetTask(ctx, "t1"); return err },
		func() error { _, err := service.CreatePlan(ctx, "title", "", "a"); return err },
		func() error { _, err := service.CreateTask(ctx, "p1", "title", "", 0, "a"); return err },
		func() error { _, err := service.AddDependency(ctx, "t1", "t0", "a"); return err },
		func() error { return service.RemoveDependency(ctx, "t1", "t0", "a") },
		func() error { return service.AssignTask(ctx, "t1", "agent", "a") },
		func() error { return service.SetTaskResult(ctx, "t1", "r", "agent", "a") },
		func() error { return service.AddTaskLog(ctx, "t1", "info", "m", "agent", nil) },
		func() error { return service.TransitionPlan(ctx, "p1", domainplan.Active, "a") },
		func() error { return service.TransitionTask(ctx, "t1", "agent", domaintask.Running, "a") },
	}
	for i, check := range checks {
		if err := check(); !errors.Is(err, ErrConflict) {
			t.Fatalf("case %d: expected conflict error, got %v", i, err)
		}
	}
}
