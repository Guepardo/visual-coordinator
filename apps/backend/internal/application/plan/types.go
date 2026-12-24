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

// DocumentSection is a read-only view of a normalized document section.
type DocumentSection struct {
	ID           string `json:"id"`
	Position     int    `json:"position"`
	Level        int    `json:"level"`
	Heading      string `json:"heading"`
	BodyMarkdown string `json:"body_markdown"`
}

// PlanDocument is the document snapshot exposed to clients and used by document
// use cases. A plan without a document is represented by revision 0 and
// ReviewState ReviewPlanning with empty sections and markdown.
type PlanDocument struct {
	PlanID            string                 `json:"plan_id"`
	Revision          int                    `json:"revision"`
	ReviewState       domainplan.ReviewState `json:"review_state"`
	SubmittedRevision *int                   `json:"submitted_revision"`
	ApprovedRevision  *int                   `json:"approved_revision"`
	UpdatedAt         time.Time              `json:"updated_at"`
	UpdatedBy         string                 `json:"updated_by"`
	Markdown          string                 `json:"markdown"`
	Sections          []DocumentSection      `json:"sections"`
}

// DocumentReceipt is the minimal acknowledgement returned by document mutations.
type DocumentReceipt struct {
	Revision  int    `json:"revision"`
	SectionID string `json:"section_id,omitempty"`
}

// NewSection is the input for adding a section to a document. AfterSectionID
// is optional; when empty the section is appended at the end.
type NewSection struct {
	Heading        string `json:"heading"`
	Level          int    `json:"level"`
	BodyMarkdown   string `json:"body_markdown"`
	AfterSectionID string `json:"after_section_id,omitempty"`
}

// SectionPatch is the input for updating a section. Nil fields are left
// unchanged. BodyMarkdown and AppendMarkdown are mutually exclusive.
// AppendMarkdown is joined to the existing body with a newline when the body
// is non-empty and does not already end with one.
type SectionPatch struct {
	Heading        *string `json:"heading,omitempty"`
	Level          *int    `json:"level,omitempty"`
	BodyMarkdown   *string `json:"body_markdown,omitempty"`
	AppendMarkdown *string `json:"append_markdown,omitempty"`
}

// FeedbackDraft is one item in a feedback batch. SectionID empty means general
// plan feedback not anchored to a section.
type FeedbackDraft struct {
	SectionID string `json:"section_id,omitempty"`
	Excerpt   string `json:"excerpt,omitempty"`
	Comment   string `json:"comment"`
}

// FeedbackView is the read model of a feedback item.
type FeedbackView struct {
	ID             string                    `json:"id"`
	PlanID         string                    `json:"plan_id"`
	BatchID        string                    `json:"batch_id"`
	Revision       int                       `json:"revision"`
	SectionID      *string                   `json:"section_id"`
	SectionHeading string                    `json:"section_heading"`
	Excerpt        string                    `json:"excerpt"`
	Comment        string                    `json:"comment"`
	Status         domainplan.FeedbackStatus `json:"status"`
	ResolutionNote string                    `json:"resolution_note"`
	AddressedBy    string                    `json:"addressed_by"`
	CreatedAt      time.Time                 `json:"created_at"`
	AddressedAt    *time.Time                `json:"addressed_at"`
}

// FeedbackBatch is the result of atomically recording a feedback batch.
type FeedbackBatch struct {
	BatchID  string         `json:"batch_id"`
	Revision int            `json:"revision"`
	Items    []FeedbackView `json:"items"`
}

// DocumentBroadcaster publishes a document revision after a mutation commits.
// Implementations must not be called before persistence succeeds.
type DocumentBroadcaster interface {
	Publish(planID string, revision int)
}

// Repository is the application persistence port. Document and feedback
// methods carry the optimistic expected revision where applicable and are
// expected to enforce the planning gates transactionally:
//   - ReplacePlanDocument / AddPlanSection / UpdatePlanSection / RemovePlanSection
//     require draft plan + planning review state, compare expectedRevision,
//     increment revision exactly once and return the new receipt.
//   - SubmitPlanDocument requires expectedRevision/current revision match,
//     content and no open feedback, and sets submitted_revision to revision.
//   - ApprovePlanDocument is the only operation that approves a document: it
//     requires the explicit revision, draft plan, in_review state and no open
//     feedback, sets approved_revision and transitions the plan to active.
//   - CreateFeedbackBatch records the batch atomically at the current document
//     revision, accepting draft or in_review plans (clearing submission when
//     in_review) and rejecting active/terminal plans.
//   - ListPlanFeedback filters by open status when openOnly is true.
//   - ResolvePlanFeedback performs the single open -> addressed transition.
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

	GetPlanDocument(context.Context, string) (PlanDocument, error)
	ReplacePlanDocument(context.Context, string, int, []domainplan.Section, string) (DocumentReceipt, error)
	AddPlanSection(context.Context, string, int, NewSection, string) (DocumentReceipt, error)
	UpdatePlanSection(context.Context, string, string, int, SectionPatch, string) (DocumentReceipt, error)
	RemovePlanSection(context.Context, string, string, int, string) (DocumentReceipt, error)
	SubmitPlanDocument(context.Context, string, int, string) (DocumentReceipt, error)
	ApprovePlanDocument(context.Context, string, int, string) (DocumentReceipt, error)
	CreateFeedbackBatch(context.Context, string, []FeedbackDraft, string) (FeedbackBatch, error)
	ListPlanFeedback(context.Context, string, bool) ([]FeedbackView, error)
	ResolvePlanFeedback(context.Context, string, string, string) (FeedbackView, error)
}
