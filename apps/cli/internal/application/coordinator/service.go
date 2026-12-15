package coordinator

import (
	"context"
	"errors"
)

type Service struct{ gateway Gateway }

func New(gateway Gateway) *Service { return &Service{gateway: gateway} }

func (s *Service) CreatePlan(ctx context.Context, agentID, title, description string) ([]byte, error) {
	if title == "" {
		return nil, errors.New("--title is required")
	}
	return s.gateway.CreatePlan(ctx, agentID, Plan{Title: title, Description: description})
}

func (s *Service) ListPlans(ctx context.Context, agentID string) ([]byte, error) {
	return s.gateway.ListPlans(ctx, agentID)
}

func (s *Service) GetPlan(ctx context.Context, agentID, planID string) ([]byte, error) {
	if planID == "" {
		return nil, errors.New("plan id is required")
	}
	return s.gateway.GetPlan(ctx, agentID, planID)
}

func (s *Service) TransitionPlan(ctx context.Context, agentID, planID, to string) ([]byte, error) {
	if planID == "" {
		return nil, errors.New("plan id is required")
	}
	if to == "" {
		return nil, errors.New("--to is required")
	}
	return s.gateway.TransitionPlan(ctx, agentID, planID, Transition{To: to})
}

func (s *Service) CreateTask(ctx context.Context, agentID, planID, title, spec string, position int) ([]byte, error) {
	if planID == "" {
		return nil, errors.New("plan id is required")
	}
	if title == "" {
		return nil, errors.New("--title is required")
	}
	return s.gateway.CreateTask(ctx, agentID, planID, Task{Title: title, Spec: spec, Position: position})
}

func (s *Service) GetTask(ctx context.Context, agentID, taskID string) ([]byte, error) {
	if taskID == "" {
		return nil, errors.New("task id is required")
	}
	return s.gateway.GetTask(ctx, agentID, taskID)
}

func (s *Service) AddDependency(ctx context.Context, agentID, taskID, dependsOn string) ([]byte, error) {
	if taskID == "" || dependsOn == "" {
		return nil, errors.New("task id and dependency id are required")
	}
	return s.gateway.AddDependency(ctx, agentID, taskID, Dependency{DependsOnTaskID: dependsOn})
}

func (s *Service) RemoveDependency(ctx context.Context, agentID, taskID, dependsOn string) error {
	if taskID == "" || dependsOn == "" {
		return errors.New("task id and dependency id are required")
	}
	return s.gateway.RemoveDependency(ctx, agentID, taskID, dependsOn)
}

func (s *Service) AssignTask(ctx context.Context, agentID, taskID, assignee string) ([]byte, error) {
	if taskID == "" {
		return nil, errors.New("task id is required")
	}
	if assignee == "" {
		return nil, errors.New("--agent or --agent-id is required")
	}
	return s.gateway.AssignTask(ctx, agentID, taskID, Assignment{AgentID: assignee})
}

func (s *Service) TransitionTask(ctx context.Context, agentID, taskID, to string) ([]byte, error) {
	if taskID == "" {
		return nil, errors.New("task id is required")
	}
	if to == "" {
		return nil, errors.New("--to is required")
	}
	return s.gateway.TransitionTask(ctx, agentID, taskID, Transition{To: to})
}

func (s *Service) SetTaskResult(ctx context.Context, agentID, taskID, result string) ([]byte, error) {
	if taskID == "" {
		return nil, errors.New("task id is required")
	}
	return s.gateway.SetTaskResult(ctx, agentID, taskID, Result{Value: result})
}

func (s *Service) AddTaskLog(ctx context.Context, agentID, taskID, level, message string, metadata map[string]any) ([]byte, error) {
	if taskID == "" {
		return nil, errors.New("task id is required")
	}
	if message == "" {
		return nil, errors.New("--message is required")
	}
	if level == "" {
		level = "info"
	}
	if metadata == nil {
		metadata = map[string]any{}
	}
	return s.gateway.AddTaskLog(ctx, agentID, taskID, Log{Level: level, Message: message, Metadata: metadata})
}
