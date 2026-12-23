package planapp

import (
	"context"
	"time"

	domainplan "github.com/visual-coordinator/backend/internal/domain/plan"
	domaintask "github.com/visual-coordinator/backend/internal/domain/task"
)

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
