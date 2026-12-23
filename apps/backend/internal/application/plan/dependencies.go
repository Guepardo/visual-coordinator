package planapp

import "context"

func (s *Service) AddDependency(ctx context.Context, taskID, dependsOnID, actor string) (Dependency, error) {
	if taskID == "" || dependsOnID == "" {
		return Dependency{}, validationf("task id and dependency task id are required")
	}
	return s.repository.AddDependency(ctx, taskID, dependsOnID, actor)
}

func (s *Service) RemoveDependency(ctx context.Context, taskID, dependsOnID, actor string) error {
	if taskID == "" || dependsOnID == "" {
		return validationf("task id and dependency task id are required")
	}
	return s.repository.RemoveDependency(ctx, taskID, dependsOnID, actor)
}
