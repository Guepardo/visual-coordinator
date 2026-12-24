package coordinator

import "context"

type Plan struct {
	Title       string
	Description string
}

type Task struct {
	Title    string
	Spec     string
	Position int
}

type Transition struct {
	To string
}

type Assignment struct {
	AgentID string
}

type Result struct {
	Value string
}

type Log struct {
	Level    string
	Message  string
	Metadata map[string]any
}

type Dependency struct {
	DependsOnTaskID string
}

type DocumentInput struct {
	IfRevision int
	Markdown   string
}

type SectionInput struct {
	IfRevision     int
	Heading        string
	Level          int
	BodyMarkdown   string
	AfterSectionID string
}

type SectionPatch struct {
	IfRevision     int
	Heading        *string
	Level          *int
	BodyMarkdown   *string
	AppendMarkdown *string
}

type Gateway interface {
	CreatePlan(ctx context.Context, agentID string, in Plan) ([]byte, error)
	ListPlans(ctx context.Context, agentID string) ([]byte, error)
	GetPlan(ctx context.Context, agentID, planID string) ([]byte, error)
	TransitionPlan(ctx context.Context, agentID, planID string, in Transition) ([]byte, error)
	CreateTask(ctx context.Context, agentID, planID string, in Task) ([]byte, error)
	GetTask(ctx context.Context, agentID, taskID string) ([]byte, error)
	AddDependency(ctx context.Context, agentID, taskID string, in Dependency) ([]byte, error)
	RemoveDependency(ctx context.Context, agentID, taskID, dependsOnTaskID string) error
	AssignTask(ctx context.Context, agentID, taskID string, in Assignment) ([]byte, error)
	TransitionTask(ctx context.Context, agentID, taskID string, in Transition) ([]byte, error)
	SetTaskResult(ctx context.Context, agentID, taskID string, in Result) ([]byte, error)
	AddTaskLog(ctx context.Context, agentID, taskID string, in Log) ([]byte, error)
	GetDocument(ctx context.Context, agentID, planID string) ([]byte, error)
	ReplaceDocument(ctx context.Context, agentID, planID string, in DocumentInput) ([]byte, error)
	AddSection(ctx context.Context, agentID, planID string, in SectionInput) ([]byte, error)
	UpdateSection(ctx context.Context, agentID, planID, sectionID string, in SectionPatch) ([]byte, error)
	RemoveSection(ctx context.Context, agentID, planID, sectionID string, ifRevision int) ([]byte, error)
	SubmitPlan(ctx context.Context, agentID, planID string, ifRevision int) ([]byte, error)
	ListFeedback(ctx context.Context, agentID, planID string, openOnly bool) ([]byte, error)
	ResolveFeedback(ctx context.Context, agentID, feedbackID, note string) ([]byte, error)
}
