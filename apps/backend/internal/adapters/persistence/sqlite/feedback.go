package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	planapp "github.com/visual-coordinator/backend/internal/application/plan"
	"github.com/visual-coordinator/backend/internal/domain/id"
	domainplan "github.com/visual-coordinator/backend/internal/domain/plan"
)

const feedbackSelectColumns = `id, plan_id, batch_id, revision, section_id, section_heading,
	excerpt, comment, status, resolution_note, addressed_by, created_at, addressed_at`

func (r *Repository) CreateFeedbackBatch(ctx context.Context, planID string, drafts []planapp.FeedbackDraft, actor string) (planapp.FeedbackBatch, error) {
	if len(drafts) < 1 || len(drafts) > 50 {
		return planapp.FeedbackBatch{}, planapp.Validationf("feedback batch must contain between 1 and 50 items")
	}
	for _, draft := range drafts {
		feedback := domainplan.Feedback{Comment: draft.Comment, Status: domainplan.FeedbackOpen}
		if err := feedback.Validate(); err != nil {
			return planapp.FeedbackBatch{}, repositoryValidation(err)
		}
	}

	tx, err := r.store.db.BeginTx(ctx, nil)
	if err != nil {
		return planapp.FeedbackBatch{}, err
	}
	defer func() { _ = tx.Rollback() }()

	planStatus, record, err := loadPlanDocumentRecord(ctx, tx, planID)
	if err != nil {
		return planapp.FeedbackBatch{}, err
	}
	if planStatus != domainplan.Draft {
		return planapp.FeedbackBatch{}, planapp.Conflictf("feedback is not accepted for plan status %q", planStatus)
	}
	reviewState := domainplan.DeriveReviewState(planStatus, record.revision, record.submittedRevision, record.approvedRevision)
	if reviewState == domainplan.ReviewApproved {
		return planapp.FeedbackBatch{}, planapp.Conflictf("feedback is not accepted for approved document")
	}

	type sectionSnapshot struct {
		id      *string
		heading string
	}
	snapshots := make([]sectionSnapshot, 0, len(drafts))
	for _, draft := range drafts {
		if draft.SectionID == "" {
			snapshots = append(snapshots, sectionSnapshot{})
			continue
		}
		var heading string
		err := tx.QueryRowContext(ctx, "SELECT heading FROM plan_sections WHERE id = ? AND plan_id = ?", draft.SectionID, planID).Scan(&heading)
		if errors.Is(err, sql.ErrNoRows) {
			return planapp.FeedbackBatch{}, planapp.Validationf("section %q not found in plan document", draft.SectionID)
		}
		if err != nil {
			return planapp.FeedbackBatch{}, err
		}
		sectionID := draft.SectionID
		snapshots = append(snapshots, sectionSnapshot{id: &sectionID, heading: heading})
	}

	batchID, err := newBatchID()
	if err != nil {
		return planapp.FeedbackBatch{}, err
	}
	now := time.Now().UTC()
	items := make([]planapp.FeedbackView, 0, len(drafts))
	for index, draft := range drafts {
		feedbackID, err := newFeedbackID()
		if err != nil {
			return planapp.FeedbackBatch{}, err
		}
		snapshot := snapshots[index]
		var sectionValue any
		if snapshot.id != nil {
			sectionValue = *snapshot.id
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO plan_feedback (
				id, plan_id, batch_id, revision, section_id, section_heading,
				excerpt, comment, status, resolution_note, addressed_by, created_at, addressed_at
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, '', '', ?, NULL)`,
			feedbackID, planID, batchID, record.revision, sectionValue, snapshot.heading,
			draft.Excerpt, draft.Comment, domainplan.FeedbackOpen, now); err != nil {
			return planapp.FeedbackBatch{}, fmt.Errorf("create plan feedback: %w", err)
		}
		items = append(items, planapp.FeedbackView{
			ID:             feedbackID,
			PlanID:         planID,
			BatchID:        batchID,
			Revision:       record.revision,
			SectionID:      snapshot.id,
			SectionHeading: snapshot.heading,
			Excerpt:        draft.Excerpt,
			Comment:        draft.Comment,
			Status:         domainplan.FeedbackOpen,
			CreatedAt:      now,
		})
	}
	if record.exists && record.submittedRevision != nil {
		if _, err := tx.ExecContext(ctx, `
			UPDATE plan_documents
			SET submitted_revision = NULL, submitted_at = NULL, updated_by = ?, updated_at = ?
			WHERE plan_id = ?`, actor, now, planID); err != nil {
			return planapp.FeedbackBatch{}, fmt.Errorf("clear plan document submission: %w", err)
		}
	}
	if err := insertAggregateEvent(ctx, tx, planID, "", "plan.feedback_submitted", map[string]any{
		"batch_id": batchID,
		"count":    len(drafts),
		"revision": record.revision,
	}, now); err != nil {
		return planapp.FeedbackBatch{}, err
	}
	if err := tx.Commit(); err != nil {
		return planapp.FeedbackBatch{}, fmt.Errorf("commit feedback batch: %w", err)
	}
	return planapp.FeedbackBatch{BatchID: batchID, Revision: record.revision, Items: items}, nil
}

func (r *Repository) ListPlanFeedback(ctx context.Context, planID string, openOnly bool) ([]planapp.FeedbackView, error) {
	var exists int
	if err := r.store.db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM plans WHERE id = ?)", planID).Scan(&exists); err != nil {
		return nil, err
	}
	if exists == 0 {
		return nil, planapp.ErrNotFound
	}
	query := "SELECT " + feedbackSelectColumns + " FROM plan_feedback WHERE plan_id = ?"
	if openOnly {
		query += " AND status = 'open'"
	}
	query += " ORDER BY created_at, rowid"
	rows, err := r.store.db.QueryContext(ctx, query, planID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]planapp.FeedbackView, 0)
	for rows.Next() {
		item, err := scanFeedbackView(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *Repository) ResolvePlanFeedback(ctx context.Context, feedbackID, note, actor string) (planapp.FeedbackView, error) {
	tx, err := r.store.db.BeginTx(ctx, nil)
	if err != nil {
		return planapp.FeedbackView{}, err
	}
	defer func() { _ = tx.Rollback() }()

	row := tx.QueryRowContext(ctx, "SELECT "+feedbackSelectColumns+" FROM plan_feedback WHERE id = ?", feedbackID)
	item, err := scanFeedbackView(row)
	if errors.Is(err, sql.ErrNoRows) {
		return planapp.FeedbackView{}, planapp.ErrNotFound
	}
	if err != nil {
		return planapp.FeedbackView{}, err
	}
	feedback := domainplan.Feedback{ID: item.ID, Status: item.Status}
	if err := feedback.MarkAddressed(actor, note); err != nil {
		return planapp.FeedbackView{}, repositoryConflict(err)
	}
	now := time.Now().UTC()
	result, err := tx.ExecContext(ctx, `
		UPDATE plan_feedback
		SET status = ?, resolution_note = ?, addressed_by = ?, addressed_at = ?
		WHERE id = ? AND status = ?`,
		domainplan.FeedbackAddressed, note, actor, now, feedbackID, domainplan.FeedbackOpen)
	if err != nil {
		return planapp.FeedbackView{}, fmt.Errorf("resolve plan feedback: %w", err)
	}
	if count, _ := result.RowsAffected(); count != 1 {
		return planapp.FeedbackView{}, planapp.Conflictf("feedback %q is no longer open", feedbackID)
	}
	if err := insertAggregateEvent(ctx, tx, item.PlanID, "", "plan.feedback_addressed", map[string]any{
		"feedback_id": feedbackID,
	}, now); err != nil {
		return planapp.FeedbackView{}, err
	}
	if err := tx.Commit(); err != nil {
		return planapp.FeedbackView{}, fmt.Errorf("commit feedback resolution: %w", err)
	}
	item.Status = domainplan.FeedbackAddressed
	item.ResolutionNote = note
	item.AddressedBy = actor
	item.AddressedAt = &now
	return item, nil
}

func scanFeedbackView(scanner interface{ Scan(dest ...any) error }) (planapp.FeedbackView, error) {
	var item planapp.FeedbackView
	var sectionID sql.NullString
	var status string
	var addressedAt sql.NullString
	if err := scanner.Scan(
		&item.ID, &item.PlanID, &item.BatchID, &item.Revision, &sectionID,
		&item.SectionHeading, &item.Excerpt, &item.Comment, &status,
		&item.ResolutionNote, &item.AddressedBy, &item.CreatedAt, &addressedAt,
	); err != nil {
		return planapp.FeedbackView{}, err
	}
	if sectionID.Valid {
		value := sectionID.String
		item.SectionID = &value
	}
	item.Status = domainplan.FeedbackStatus(status)
	if addressedAt.Valid {
		parsed, err := parseStoredTime(addressedAt.String)
		if err != nil {
			return planapp.FeedbackView{}, fmt.Errorf("parse feedback addressed_at: %w", err)
		}
		item.AddressedAt = &parsed
	}
	return item, nil
}

func newFeedbackID() (string, error) {
	value, err := id.New()
	if err != nil {
		return "", err
	}
	return "fb_" + value, nil
}

func newBatchID() (string, error) {
	value, err := id.New()
	if err != nil {
		return "", err
	}
	return "batch_" + value, nil
}
