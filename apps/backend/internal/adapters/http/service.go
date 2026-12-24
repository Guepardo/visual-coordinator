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

	GetDocument(context.Context, string) (planapp.PlanDocument, error)
	ReplaceDocument(context.Context, string, int, string, string) (planapp.DocumentReceipt, error)
	AddSection(context.Context, string, int, planapp.NewSection, string) (planapp.DocumentReceipt, error)
	UpdateSection(context.Context, string, string, int, planapp.SectionPatch, string) (planapp.DocumentReceipt, error)
	RemoveSection(context.Context, string, string, int, string) (planapp.DocumentReceipt, error)
	SubmitPlan(context.Context, string, int, string) (planapp.DocumentReceipt, error)
	ApproveDocument(context.Context, string, int, string) (planapp.DocumentReceipt, error)
	CreateFeedbackBatch(context.Context, string, []planapp.FeedbackDraft, string) (planapp.FeedbackBatch, error)
	ListFeedback(context.Context, string, bool) ([]planapp.FeedbackView, error)
	ResolveFeedback(context.Context, string, string, string) (planapp.FeedbackView, error)
}
