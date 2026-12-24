package planapp

import "context"

type Service struct {
	repository  Repository
	broadcaster DocumentBroadcaster
}

// NewService composes the application service. The broadcaster is optional; a
// missing or nil broadcaster means no notifications are published.
func NewService(repository Repository, broadcasters ...DocumentBroadcaster) *Service {
	service := &Service{repository: repository}
	if len(broadcasters) > 0 {
		service.broadcaster = broadcasters[0]
	}
	return service
}

func (s *Service) ListPlans(ctx context.Context) ([]Plan, error) {
	return s.repository.ListPlans(ctx)
}

func (s *Service) ListRunningTasks(ctx context.Context, limit int) ([]RunningTaskSummary, error) {
	return s.repository.ListRunningTasks(ctx, limit)
}

func (s *Service) GetPlan(ctx context.Context, id string) (Aggregate, error) {
	if id == "" {
		return Aggregate{}, validationf("plan id is required")
	}
	return s.repository.GetPlan(ctx, id)
}

func (s *Service) GetTaskDetail(ctx context.Context, planID, taskID string) (TaskDetail, error) {
	if planID == "" || taskID == "" {
		return TaskDetail{}, validationf("plan id and task id are required")
	}
	return s.repository.GetTaskDetail(ctx, planID, taskID)
}

func (s *Service) GetTask(ctx context.Context, taskID string) (TaskDetail, error) {
	if taskID == "" {
		return TaskDetail{}, validationf("task id is required")
	}
	return s.repository.GetTask(ctx, taskID)
}
