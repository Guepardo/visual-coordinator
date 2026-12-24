package coordinator

import (
	"context"
	"errors"
)

func (s *Service) ListFeedback(ctx context.Context, agentID, planID string, openOnly bool) ([]byte, error) {
	if err := requirePlanID(planID); err != nil {
		return nil, err
	}
	return s.gateway.ListFeedback(ctx, agentID, planID, openOnly)
}

func (s *Service) ResolveFeedback(ctx context.Context, agentID, feedbackID, note string) ([]byte, error) {
	if feedbackID == "" {
		return nil, errors.New("feedback id is required")
	}
	return s.gateway.ResolveFeedback(ctx, agentID, feedbackID, note)
}
