package planapp

import (
	"context"
	"errors"
	"fmt"
	"time"

	domainplan "github.com/visual-coordinator/backend/internal/domain/plan"
	domaintask "github.com/visual-coordinator/backend/internal/domain/task"
)

var ErrNotFound = errors.New("resource not found")

type Plan struct {
	ID          string            `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      domainplan.Status `json:"status"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

type RunningTaskSummary struct {
	ID         string            `json:"id"`
	PlanID     string            `json:"plan_id"`
	PlanTitle  string            `json:"plan_title"`
	Title      string            `json:"title"`
	Status     domaintask.Status `json:"status"`
	AssignedTo string            `json:"assigned_to"`
	StartedAt  *time.Time        `json:"started_at"`
	UpdatedAt  time.Time         `json:"updated_at"`
}

type Task struct {
	ID          string            `json:"id"`
	PlanID      string            `json:"plan_id"`
	Title       string            `json:"title"`
	Spec        string            `json:"spec"`
	Result      string            `json:"result"`
	AssignedTo  string            `json:"assigned_to"`
	Status      domaintask.Status `json:"status"`
	Position    int               `json:"position"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	CompletedAt *time.Time        `json:"completed_at"`
}

type Dependency struct {
	TaskID          string    `json:"task_id"`
	DependsOnTaskID string    `json:"depends_on_task_id"`
	CreatedAt       time.Time `json:"created_at"`
}

type Event struct {
	ID        string         `json:"id"`
	PlanID    string         `json:"plan_id"`
	TaskID    string         `json:"task_id"`
	Type      string         `json:"type"`
	Payload   map[string]any `json:"payload"`
	CreatedAt time.Time      `json:"created_at"`
}

type TaskLog struct {
	ID        string         `json:"id"`
	TaskID    string         `json:"task_id"`
	Level     string         `json:"level"`
	Message   string         `json:"message"`
	AgentID   string         `json:"agent_id"`
	Metadata  map[string]any `json:"metadata"`
	CreatedAt time.Time      `json:"created_at"`
}

type TaskEvent struct {
	ID        string         `json:"id"`
	TaskID    string         `json:"task_id"`
	Type      string         `json:"type"`
	Payload   map[string]any `json:"payload"`
	CreatedAt time.Time      `json:"created_at"`
}

type TaskSummary struct {
	ID         string            `json:"id"`
	Title      string            `json:"title"`
	Status     domaintask.Status `json:"status"`
	AssignedTo string            `json:"assigned_to"`
}

type Aggregate struct {
	Plan         Plan         `json:"plan"`
	Tasks        []Task       `json:"tasks"`
	Dependencies []Dependency `json:"dependencies"`
	Events       []Event      `json:"events"`
}

type TaskDetail struct {
	Task         Task          `json:"task"`
	Plan         PlanSummary   `json:"plan"`
	Dependencies []TaskSummary `json:"dependencies"`
	Dependents   []TaskSummary `json:"dependents"`
	Logs         []TaskLog     `json:"logs"`
	Events       []TaskEvent   `json:"events"`
}

type PlanSummary struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type Repository interface {
	ListPlans(context.Context) ([]Plan, error)
	ListRunningTasks(context.Context, int) ([]RunningTaskSummary, error)
	GetPlan(context.Context, string) (Aggregate, error)
	GetTaskDetail(context.Context, string, string) (TaskDetail, error)
	GetTask(context.Context, string) (TaskDetail, error)
	CreatePlan(context.Context, string, string, string) (Plan, error)
	CreateTask(context.Context, string, string, string, int, string) (Task, error)
	AddDependency(context.Context, string, string, string) (Dependency, error)
	RemoveDependency(context.Context, string, string, string) error
	AssignTask(context.Context, string, string, string) error
	SetTaskResult(context.Context, string, string, string, string) error
	AddTaskLog(context.Context, string, string, string, string, map[string]any) error
	TransitionPlan(context.Context, string, domainplan.Status, string) error
	TransitionTask(context.Context, string, string, domaintask.Status, string) error
}

type Service struct{ repository Repository }

func NewService(repository Repository) *Service { return &Service{repository: repository} }

func (s *Service) ListPlans(ctx context.Context) ([]Plan, error) {
	return s.repository.ListPlans(ctx)
}

func (s *Service) ListRunningTasks(ctx context.Context, limit int) ([]RunningTaskSummary, error) {
	return s.repository.ListRunningTasks(ctx, limit)
}

func (s *Service) GetPlan(ctx context.Context, id string) (Aggregate, error) {
	return s.repository.GetPlan(ctx, id)
}

func (s *Service) GetTaskDetail(ctx context.Context, planID, taskID string) (TaskDetail, error) {
	return s.repository.GetTaskDetail(ctx, planID, taskID)
}

func (s *Service) GetTask(ctx context.Context, taskID string) (TaskDetail, error) {
	if taskID == "" {
		return TaskDetail{}, errors.New("task id is required")
	}
	return s.repository.GetTask(ctx, taskID)
}

func (s *Service) CreatePlan(ctx context.Context, title, description, actor string) (Plan, error) {
	if title == "" {
		return Plan{}, errors.New("plan title is required")
	}
	return s.repository.CreatePlan(ctx, title, description, actor)
}

func (s *Service) CreateTask(ctx context.Context, planID, title, spec string, position int, actor string) (Task, error) {
	if planID == "" || title == "" {
		return Task{}, errors.New("plan id and task title are required")
	}
	return s.repository.CreateTask(ctx, planID, title, spec, position, actor)
}

func (s *Service) AddDependency(ctx context.Context, taskID, dependsOnID, actor string) (Dependency, error) {
	if taskID == "" || dependsOnID == "" {
		return Dependency{}, errors.New("task id and dependency task id are required")
	}
	return s.repository.AddDependency(ctx, taskID, dependsOnID, actor)
}

func (s *Service) RemoveDependency(ctx context.Context, taskID, dependsOnID, actor string) error {
	return s.repository.RemoveDependency(ctx, taskID, dependsOnID, actor)
}

func (s *Service) TransitionPlan(ctx context.Context, id string, status domainplan.Status, actor string) error {
	if !status.Valid() {
		return fmt.Errorf("invalid plan status %q", status)
	}
	return s.repository.TransitionPlan(ctx, id, status, actor)
}

func (s *Service) TransitionTask(ctx context.Context, id, agent string, status domaintask.Status, actor string) error {
	if !status.Valid() {
		return fmt.Errorf("invalid task status %q", status)
	}
	return s.repository.TransitionTask(ctx, id, agent, status, actor)
}

func (s *Service) AssignTask(ctx context.Context, id, agent, actor string) error {
	if agent == "" {
		return errors.New("agent id is required")
	}
	return s.repository.AssignTask(ctx, id, agent, actor)
}

func (s *Service) SetTaskResult(ctx context.Context, id, result, agent, actor string) error {
	return s.repository.SetTaskResult(ctx, id, result, agent, actor)
}

func (s *Service) AddTaskLog(ctx context.Context, id, level, message, agent string, metadata map[string]any) error {
	if message == "" {
		return errors.New("log message is required")
	}
	return s.repository.AddTaskLog(ctx, id, level, message, agent, metadata)
}
