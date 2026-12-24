package coordinator

import (
	"context"
	"errors"
)

func requirePlanID(planID string) error {
	if planID == "" {
		return errors.New("plan id is required")
	}
	return nil
}

func requireSectionID(sectionID string) error {
	if sectionID == "" {
		return errors.New("section id is required")
	}
	return nil
}

func requireIfRevision(ifRevision *int) (int, error) {
	if ifRevision == nil {
		return 0, errors.New("--if-revision is required")
	}
	return *ifRevision, nil
}

func requireMarkdown(markdown *string) (string, error) {
	if markdown == nil {
		return "", errors.New("--file is required")
	}
	return *markdown, nil
}

func (s *Service) GetDocument(ctx context.Context, agentID, planID string) ([]byte, error) {
	if err := requirePlanID(planID); err != nil {
		return nil, err
	}
	return s.gateway.GetDocument(ctx, agentID, planID)
}

func (s *Service) ReplaceDocument(ctx context.Context, agentID, planID string, ifRevision *int, markdown *string) ([]byte, error) {
	if err := requirePlanID(planID); err != nil {
		return nil, err
	}
	revision, err := requireIfRevision(ifRevision)
	if err != nil {
		return nil, err
	}
	content, err := requireMarkdown(markdown)
	if err != nil {
		return nil, err
	}
	return s.gateway.ReplaceDocument(ctx, agentID, planID, DocumentInput{
		IfRevision: revision,
		Markdown:   content,
	})
}

func (s *Service) AddSection(ctx context.Context, agentID, planID string, ifRevision *int, heading string, level int, markdown *string, afterSectionID string) ([]byte, error) {
	if err := requirePlanID(planID); err != nil {
		return nil, err
	}
	revision, err := requireIfRevision(ifRevision)
	if err != nil {
		return nil, err
	}
	if heading == "" {
		return nil, errors.New("--heading is required")
	}
	content, err := requireMarkdown(markdown)
	if err != nil {
		return nil, err
	}
	return s.gateway.AddSection(ctx, agentID, planID, SectionInput{
		IfRevision:     revision,
		Heading:        heading,
		Level:          level,
		BodyMarkdown:   content,
		AfterSectionID: afterSectionID,
	})
}

func (s *Service) SetSection(ctx context.Context, agentID, planID, sectionID string, ifRevision *int, heading *string, level *int, markdown *string) ([]byte, error) {
	if err := requirePlanID(planID); err != nil {
		return nil, err
	}
	if err := requireSectionID(sectionID); err != nil {
		return nil, err
	}
	revision, err := requireIfRevision(ifRevision)
	if err != nil {
		return nil, err
	}
	content, err := requireMarkdown(markdown)
	if err != nil {
		return nil, err
	}
	body := content
	return s.gateway.UpdateSection(ctx, agentID, planID, sectionID, SectionPatch{
		IfRevision:   revision,
		Heading:      heading,
		Level:        level,
		BodyMarkdown: &body,
	})
}

func (s *Service) AppendSection(ctx context.Context, agentID, planID, sectionID string, ifRevision *int, markdown *string) ([]byte, error) {
	if err := requirePlanID(planID); err != nil {
		return nil, err
	}
	if err := requireSectionID(sectionID); err != nil {
		return nil, err
	}
	revision, err := requireIfRevision(ifRevision)
	if err != nil {
		return nil, err
	}
	content, err := requireMarkdown(markdown)
	if err != nil {
		return nil, err
	}
	return s.gateway.UpdateSection(ctx, agentID, planID, sectionID, SectionPatch{
		IfRevision:     revision,
		AppendMarkdown: &content,
	})
}

func (s *Service) RemoveSection(ctx context.Context, agentID, planID, sectionID string, ifRevision *int) ([]byte, error) {
	if err := requirePlanID(planID); err != nil {
		return nil, err
	}
	if err := requireSectionID(sectionID); err != nil {
		return nil, err
	}
	revision, err := requireIfRevision(ifRevision)
	if err != nil {
		return nil, err
	}
	return s.gateway.RemoveSection(ctx, agentID, planID, sectionID, revision)
}

func (s *Service) SubmitPlan(ctx context.Context, agentID, planID string, ifRevision *int) ([]byte, error) {
	if err := requirePlanID(planID); err != nil {
		return nil, err
	}
	revision, err := requireIfRevision(ifRevision)
	if err != nil {
		return nil, err
	}
	return s.gateway.SubmitPlan(ctx, agentID, planID, revision)
}
