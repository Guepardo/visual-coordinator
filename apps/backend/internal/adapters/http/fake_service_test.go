package httpadapter

import (
	"context"

	planapp "github.com/visual-coordinator/backend/internal/application/plan"
	domainplan "github.com/visual-coordinator/backend/internal/domain/plan"
	domaintask "github.com/visual-coordinator/backend/internal/domain/task"
)

type fakeService struct {
	calls  []string
	errors map[string]error

	plans        []planapp.Plan
	runningTasks []planapp.RunningTaskSummary
	aggregate    planapp.Aggregate
	detail       planapp.TaskDetail
	createdPlan  planapp.Plan
	createdTask  planapp.Task
	dependency   planapp.Dependency

	lastLimit      int
	lastPlanID     string
	lastTaskID     string
	lastDependsOn  string
	lastTitle      string
	lastDesc       string
	lastSpec       string
	lastActor      string
	lastAgent      string
	lastResult     string
	lastLevel      string
	lastMessage    string
	lastPosition   int
	lastPlanStatus domainplan.Status
	lastTaskStatus domaintask.Status
	lastMetadata   map[string]any
}

func (f *fakeService) record(name string) error {
	f.calls = append(f.calls, name)
	if f.errors == nil {
		return nil
	}
	return f.errors[name]
}

func (f *fakeService) ListPlans(context.Context) ([]planapp.Plan, error) {
	if err := f.record("ListPlans"); err != nil {
		return nil, err
	}
	return f.plans, nil
}

func (f *fakeService) ListRunningTasks(_ context.Context, limit int) ([]planapp.RunningTaskSummary, error) {
	f.lastLimit = limit
	if err := f.record("ListRunningTasks"); err != nil {
		return nil, err
	}
	return f.runningTasks, nil
}

func (f *fakeService) GetPlan(_ context.Context, planID string) (planapp.Aggregate, error) {
	f.lastPlanID = planID
	if err := f.record("GetPlan"); err != nil {
		return planapp.Aggregate{}, err
	}
	return f.aggregate, nil
}

func (f *fakeService) GetTaskDetail(_ context.Context, planID, taskID string) (planapp.TaskDetail, error) {
	f.lastPlanID, f.lastTaskID = planID, taskID
	if err := f.record("GetTaskDetail"); err != nil {
		return planapp.TaskDetail{}, err
	}
	return f.detail, nil
}

func (f *fakeService) GetTask(_ context.Context, taskID string) (planapp.TaskDetail, error) {
	f.lastTaskID = taskID
	if err := f.record("GetTask"); err != nil {
		return planapp.TaskDetail{}, err
	}
	return f.detail, nil
}

func (f *fakeService) CreatePlan(_ context.Context, title, description, actor string) (planapp.Plan, error) {
	f.lastTitle, f.lastDesc, f.lastActor = title, description, actor
	if err := f.record("CreatePlan"); err != nil {
		return planapp.Plan{}, err
	}
	return f.createdPlan, nil
}

func (f *fakeService) CreateTask(_ context.Context, planID, title, spec string, position int, actor string) (planapp.Task, error) {
	f.lastPlanID, f.lastTitle, f.lastSpec, f.lastPosition, f.lastActor = planID, title, spec, position, actor
	if err := f.record("CreateTask"); err != nil {
		return planapp.Task{}, err
	}
	return f.createdTask, nil
}

func (f *fakeService) AddDependency(_ context.Context, taskID, dependsOnID, actor string) (planapp.Dependency, error) {
	f.lastTaskID, f.lastDependsOn, f.lastActor = taskID, dependsOnID, actor
	if err := f.record("AddDependency"); err != nil {
		return planapp.Dependency{}, err
	}
	return f.dependency, nil
}

func (f *fakeService) RemoveDependency(_ context.Context, taskID, dependsOnID, actor string) error {
	f.lastTaskID, f.lastDependsOn, f.lastActor = taskID, dependsOnID, actor
	return f.record("RemoveDependency")
}

func (f *fakeService) AssignTask(_ context.Context, taskID, agent, actor string) error {
	f.lastTaskID, f.lastAgent, f.lastActor = taskID, agent, actor
	return f.record("AssignTask")
}

func (f *fakeService) SetTaskResult(_ context.Context, taskID, result, agent, actor string) error {
	f.lastTaskID, f.lastResult, f.lastAgent, f.lastActor = taskID, result, agent, actor
	return f.record("SetTaskResult")
}

func (f *fakeService) AddTaskLog(_ context.Context, taskID, level, message, agent string, metadata map[string]any) error {
	f.lastTaskID, f.lastLevel, f.lastMessage, f.lastAgent, f.lastMetadata = taskID, level, message, agent, metadata
	return f.record("AddTaskLog")
}

func (f *fakeService) TransitionPlan(_ context.Context, planID string, status domainplan.Status, actor string) error {
	f.lastPlanID, f.lastPlanStatus, f.lastActor = planID, status, actor
	return f.record("TransitionPlan")
}

func (f *fakeService) TransitionTask(_ context.Context, taskID, agent string, status domaintask.Status, actor string) error {
	f.lastTaskID, f.lastAgent, f.lastTaskStatus, f.lastActor = taskID, agent, status, actor
	return f.record("TransitionTask")
}
