package planapp

import (
	"context"

	domainplan "github.com/visual-coordinator/backend/internal/domain/plan"
)

func (s *Service) CreatePlan(ctx context.Context, title, description, actor string) (Plan, error) {
	if title == "" {
		return Plan{}, validationf("plan title is required")
	}
	return s.repository.CreatePlan(ctx, title, description, actor)
}

// TransitionPlan delegates to persistence, which enforces the activation gate
// and rejects draft -> active unless the document approval gate is satisfied.
// Only ApproveDocument may actually approve and activate a plan.
func (s *Service) TransitionPlan(ctx context.Context, id string, status domainplan.Status, actor string) error {
	if id == "" {
		return validationf("plan id is required")
	}
	if !status.Valid() {
		return validationf("invalid plan status %q", status)
	}
	return s.repository.TransitionPlan(ctx, id, status, actor)
}
