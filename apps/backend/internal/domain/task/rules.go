package task

import "errors"

var (
	ErrWorkerNotAssigned      = errors.New("only the assigned worker can update this task")
	ErrDependenciesIncomplete = errors.New("task dependencies are not completed")
)

// AuthorizeWorker enforces that a non-empty worker may only update a task
// assigned to that same worker. Empty workers represent system/orchestrator
// actions and are allowed.
func AuthorizeWorker(assignedTo, worker string) error {
	if worker == "" {
		return nil
	}
	if assignedTo == "" || assignedTo != worker {
		return ErrWorkerNotAssigned
	}
	return nil
}

// ValidateReady blocks transitioning a task to ready while it still has
// incomplete dependencies.
func ValidateReady(incompleteDependencies int) error {
	if incompleteDependencies > 0 {
		return ErrDependenciesIncomplete
	}
	return nil
}

// EventType maps a task status transition to its lifecycle event type.
func EventType(from, to Status) string {
	switch {
	case from == NeedsAttention && to == Pending:
		return "task.retried"
	case to == Running:
		return "task.started"
	case to == Completed:
		return "task.completed"
	case to == NeedsAttention:
		return "task.needs_attention"
	default:
		return "task.status_changed"
	}
}
