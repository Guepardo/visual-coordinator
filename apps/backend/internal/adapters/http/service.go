package httpadapter

import (
	"context"

	planapp "github.com/visual-coordinator/backend/internal/application/plan"
	domainplan "github.com/visual-coordinator/backend/internal/domain/plan"
	domaintask "github.com/visual-coordinator/backend/internal/domain/task"
)

// Service is the consumer-side interface implemented by the application
// service. Keeping it in the adapter makes HTTP tests independent of SQLite.
type Service interface {
	ListPlans(context.Context) ([]planapp.Plan, error)
	ListRunningTasks(context.Context, int) ([]planapp.RunningTaskSummary, error)
	GetPlan(context.Context, string) (planapp.Aggregate, error)
	GetTaskDetail(context.Context, string, string) (planapp.TaskDetail, error)
	GetTask(context.Context, string) (planapp.TaskDetail, error)
	CreatePlan(context.Context, string, string, string) (planapp.Plan, error)
	CreateTask(context.Context, string, string, string, int, string) (planapp.Task, error)
	AddDependency(context.Context, string, string, string) (planapp.Dependency, error)
	RemoveDependency(context.Context, string, string, string) error
	AssignTask(context.Context, string, string, string) error
	SetTaskResult(context.Context, string, string, string, string) error
	AddTaskLog(context.Context, string, string, string, string, map[string]any) error
	TransitionPlan(context.Context, string, domainplan.Status, string) error
	TransitionTask(context.Context, string, string, domaintask.Status, string) error
}

type Server struct{ service Service }

func NewServer(service Service) *Server { return &Server{service: service} }
