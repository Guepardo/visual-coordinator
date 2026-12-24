package planapp

import (
	"context"

	domaintask "github.com/visual-coordinator/backend/internal/domain/task"
)

// CreateTask delegates to persistence/domain, where the approval gate enforces
// an active plan whose document revision is approved before tasks can exist.
func (s *Service) CreateTask(ctx context.Context, planID, title, spec string, position int, actor string) (Task, error) {
	if planID == "" || title == "" {
		return Task{}, validationf("plan id and task title are required")
	}
	return s.repository.CreateTask(ctx, planID, title, spec, position, actor)
}

func (s *Service) TransitionTask(ctx context.Context, id, agent string, status domaintask.Status, actor string) error {
	if id == "" {
		return validationf("task id is required")
	}
	if !status.Valid() {
		return validationf("invalid task status %q", status)
	}
	return s.repository.TransitionTask(ctx, id, agent, status, actor)
}

func (s *Service) AssignTask(ctx context.Context, id, agent, actor string) error {
	if id == "" {
		return validationf("task id is required")
	}
	if agent == "" {
		return validationf("agent id is required")
	}
	return s.repository.AssignTask(ctx, id, agent, actor)
}

func (s *Service) SetTaskResult(ctx context.Context, id, result, agent, actor string) error {
	if id == "" {
		return validationf("task id is required")
	}
	return s.repository.SetTaskResult(ctx, id, result, agent, actor)
}

func (s *Service) AddTaskLog(ctx context.Context, id, level, message, agent string, metadata map[string]any) error {
	if id == "" {
		return validationf("task id is required")
	}
	if message == "" {
		return validationf("log message is required")
	}
	return s.repository.AddTaskLog(ctx, id, level, message, agent, metadata)
}
