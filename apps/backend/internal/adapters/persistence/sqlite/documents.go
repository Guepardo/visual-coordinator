package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	planapp "github.com/visual-coordinator/backend/internal/application/plan"
	"github.com/visual-coordinator/backend/internal/domain/id"
	domainplan "github.com/visual-coordinator/backend/internal/domain/plan"
)

// RevisionConflictError reports an optimistic revision mismatch while exposing
// the current persisted revision for callers that build conflict responses.
type RevisionConflictError struct {
	ExpectedRevision int
	CurrentRevision  int
}

func (e *RevisionConflictError) Error() string {
	return fmt.Sprintf("%s: revision conflict: current revision is %d", planapp.ErrConflict, e.CurrentRevision)
}

func (e *RevisionConflictError) Unwrap() error { return planapp.ErrConflict }

type documentRecord struct {
	exists            bool
	revision          int
	submittedRevision *int
	approvedRevision  *int
	updatedBy         string
	updatedAt         time.Time
}

func (r *Repository) GetPlanDocument(ctx context.Context, planID string) (planapp.PlanDocument, error) {
	result := planapp.PlanDocument{
		PlanID:      planID,
		ReviewState: domainplan.ReviewPlanning,
		Sections:    make([]planapp.DocumentSection, 0),
	}
	var statusText string
	err := r.store.db.QueryRowContext(ctx, "SELECT status FROM plans WHERE id = ?", planID).Scan(&statusText)
	if errors.Is(err, sql.ErrNoRows) {
		return result, planapp.ErrNotFound
	}
	if err != nil {
		return result, err
	}
	planStatus := domainplan.Status(statusText)

	var revision int
	var submitted, approved sql.NullInt64
	var updatedBy string
	var updatedAt time.Time
	err = r.store.db.QueryRowContext(ctx, `
		SELECT revision, submitted_revision, approved_revision, updated_by, updated_at
		FROM plan_documents WHERE plan_id = ?`, planID).
		Scan(&revision, &submitted, &approved, &updatedBy, &updatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return result, nil
	}
	if err != nil {
		return result, err
	}

	sections, err := r.loadDocumentSections(ctx, planID)
	if err != nil {
		return result, err
	}
	domainSections := toDomainSections(sections)
	markdown, err := domainplan.RenderMarkdown(domainSections)
	if err != nil {
		return result, fmt.Errorf("render plan document: %w", err)
	}

	result.Revision = revision
	result.SubmittedRevision = nullIntPtr(submitted)
	result.ApprovedRevision = nullIntPtr(approved)
	result.ReviewState = domainplan.DeriveReviewState(planStatus, revision, result.SubmittedRevision, result.ApprovedRevision)
	result.UpdatedBy = updatedBy
	result.UpdatedAt = updatedAt
	result.Sections = sections
	result.Markdown = markdown
	return result, nil
}

func (r *Repository) ReplacePlanDocument(ctx context.Context, planID string, expectedRevision int, sections []domainplan.Section, actor string) (planapp.DocumentReceipt, error) {
	if err := domainplan.ValidateSections(sections); err != nil {
		return planapp.DocumentReceipt{}, repositoryValidation(err)
	}
	tx, err := r.store.db.BeginTx(ctx, nil)
	if err != nil {
		return planapp.DocumentReceipt{}, err
	}
	defer func() { _ = tx.Rollback() }()

	_, record, err := requireEditableDocument(ctx, tx, planID, expectedRevision)
	if err != nil {
		return planapp.DocumentReceipt{}, err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM plan_sections WHERE plan_id = ?", planID); err != nil {
		return planapp.DocumentReceipt{}, fmt.Errorf("clear plan sections: %w", err)
	}
	now := time.Now().UTC()
	for position, section := range sections {
		sectionID, err := newSectionID()
		if err != nil {
			return planapp.DocumentReceipt{}, err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO plan_sections (id, plan_id, position, level, heading, body_markdown, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			sectionID, planID, position, section.Level, section.Heading, section.BodyMarkdown, now, now); err != nil {
			return planapp.DocumentReceipt{}, fmt.Errorf("create plan section: %w", err)
		}
	}
	revision, err := bumpDocumentRevision(ctx, tx, planID, record.revision, actor, now)
	if err != nil {
		return planapp.DocumentReceipt{}, err
	}
	if err := insertDocumentEvent(ctx, tx, planID, "replace", "", revision, now); err != nil {
		return planapp.DocumentReceipt{}, err
	}
	if err := tx.Commit(); err != nil {
		return planapp.DocumentReceipt{}, fmt.Errorf("commit plan document: %w", err)
	}
	return planapp.DocumentReceipt{Revision: revision}, nil
}

func (r *Repository) AddPlanSection(ctx context.Context, planID string, expectedRevision int, input planapp.NewSection, actor string) (planapp.DocumentReceipt, error) {
	newSection := domainplan.Section{Level: input.Level, Heading: input.Heading, BodyMarkdown: input.BodyMarkdown}
	if err := domainplan.ValidateSection(newSection); err != nil {
		return planapp.DocumentReceipt{}, repositoryValidation(err)
	}
	tx, err := r.store.db.BeginTx(ctx, nil)
	if err != nil {
		return planapp.DocumentReceipt{}, err
	}
	defer func() { _ = tx.Rollback() }()

	_, record, err := requireEditableDocument(ctx, tx, planID, expectedRevision)
	if err != nil {
		return planapp.DocumentReceipt{}, err
	}
	existing, err := loadSectionsTx(ctx, tx, planID)
	if err != nil {
		return planapp.DocumentReceipt{}, err
	}
	insertAt := len(existing)
	if input.AfterSectionID != "" {
		index, ok := findSectionIndex(existing, input.AfterSectionID)
		if !ok {
			return planapp.DocumentReceipt{}, fmt.Errorf("%w: section %q not found in plan document", planapp.ErrNotFound, input.AfterSectionID)
		}
		insertAt = index + 1
	}
	sectionID, err := newSectionID()
	if err != nil {
		return planapp.DocumentReceipt{}, err
	}
	newSection.ID = sectionID
	newSection.Position = insertAt
	combined := make([]domainplan.Section, 0, len(existing)+1)
	combined = append(combined, existing[:insertAt]...)
	combined = append(combined, newSection)
	combined = append(combined, existing[insertAt:]...)
	if err := domainplan.ValidateSections(combined); err != nil {
		return planapp.DocumentReceipt{}, repositoryValidation(err)
	}

	now := time.Now().UTC()
	if err := shiftSectionPositions(ctx, tx, planID); err != nil {
		return planapp.DocumentReceipt{}, err
	}
	var minPosition sql.NullInt64
	if err := tx.QueryRowContext(ctx, "SELECT MIN(position) FROM plan_sections WHERE plan_id = ?", planID).Scan(&minPosition); err != nil {
		return planapp.DocumentReceipt{}, err
	}
	tempPosition := int64(-1)
	if minPosition.Valid {
		tempPosition = minPosition.Int64 - 1
	}
	if _, err := tx.ExecContext(ctx, `
		INSERT INTO plan_sections (id, plan_id, position, level, heading, body_markdown, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		sectionID, planID, tempPosition, newSection.Level, newSection.Heading, newSection.BodyMarkdown, now, now); err != nil {
		return planapp.DocumentReceipt{}, fmt.Errorf("create plan section: %w", err)
	}
	orderedIDs := make([]string, 0, len(combined))
	for _, section := range combined {
		orderedIDs = append(orderedIDs, section.ID)
	}
	if err := assignSectionPositions(ctx, tx, planID, orderedIDs); err != nil {
		return planapp.DocumentReceipt{}, err
	}
	revision, err := bumpDocumentRevision(ctx, tx, planID, record.revision, actor, now)
	if err != nil {
		return planapp.DocumentReceipt{}, err
	}
	if err := insertDocumentEvent(ctx, tx, planID, "add", sectionID, revision, now); err != nil {
		return planapp.DocumentReceipt{}, err
	}
	if err := tx.Commit(); err != nil {
		return planapp.DocumentReceipt{}, fmt.Errorf("commit plan section: %w", err)
	}
	return planapp.DocumentReceipt{Revision: revision, SectionID: sectionID}, nil
}

func (r *Repository) UpdatePlanSection(ctx context.Context, planID, sectionID string, expectedRevision int, patch planapp.SectionPatch, actor string) (planapp.DocumentReceipt, error) {
	if patch.BodyMarkdown != nil && patch.AppendMarkdown != nil {
		return planapp.DocumentReceipt{}, planapp.Validationf("body_markdown and append_markdown are mutually exclusive")
	}
	if patch.Heading == nil && patch.Level == nil && patch.BodyMarkdown == nil && patch.AppendMarkdown == nil {
		return planapp.DocumentReceipt{}, planapp.Validationf("section patch must include at least one field")
	}
	tx, err := r.store.db.BeginTx(ctx, nil)
	if err != nil {
		return planapp.DocumentReceipt{}, err
	}
	defer func() { _ = tx.Rollback() }()

	_, record, err := requireEditableDocument(ctx, tx, planID, expectedRevision)
	if err != nil {
		return planapp.DocumentReceipt{}, err
	}
	sections, err := loadSectionsTx(ctx, tx, planID)
	if err != nil {
		return planapp.DocumentReceipt{}, err
	}
	index, ok := findSectionIndex(sections, sectionID)
	if !ok {
		return planapp.DocumentReceipt{}, fmt.Errorf("%w: section %q not found in plan document", planapp.ErrNotFound, sectionID)
	}
	updated, err := applySectionPatch(sections[index], patch)
	if err != nil {
		return planapp.DocumentReceipt{}, err
	}
	sections[index] = updated
	if err := domainplan.ValidateSections(sections); err != nil {
		return planapp.DocumentReceipt{}, repositoryValidation(err)
	}

	now := time.Now().UTC()
	if _, err := tx.ExecContext(ctx, `
		UPDATE plan_sections SET level = ?, heading = ?, body_markdown = ?, updated_at = ?
		WHERE id = ? AND plan_id = ?`,
		updated.Level, updated.Heading, updated.BodyMarkdown, now, sectionID, planID); err != nil {
		return planapp.DocumentReceipt{}, fmt.Errorf("update plan section: %w", err)
	}
	op := "set"
	if patch.AppendMarkdown != nil {
		op = "append"
	}
	revision, err := bumpDocumentRevision(ctx, tx, planID, record.revision, actor, now)
	if err != nil {
		return planapp.DocumentReceipt{}, err
	}
	if err := insertDocumentEvent(ctx, tx, planID, op, sectionID, revision, now); err != nil {
		return planapp.DocumentReceipt{}, err
	}
	if err := tx.Commit(); err != nil {
		return planapp.DocumentReceipt{}, fmt.Errorf("commit plan section: %w", err)
	}
	return planapp.DocumentReceipt{Revision: revision, SectionID: sectionID}, nil
}

func (r *Repository) RemovePlanSection(ctx context.Context, planID, sectionID string, expectedRevision int, actor string) (planapp.DocumentReceipt, error) {
	tx, err := r.store.db.BeginTx(ctx, nil)
	if err != nil {
		return planapp.DocumentReceipt{}, err
	}
	defer func() { _ = tx.Rollback() }()

	_, record, err := requireEditableDocument(ctx, tx, planID, expectedRevision)
	if err != nil {
		return planapp.DocumentReceipt{}, err
	}
	sections, err := loadSectionsTx(ctx, tx, planID)
	if err != nil {
		return planapp.DocumentReceipt{}, err
	}
	index, ok := findSectionIndex(sections, sectionID)
	if !ok {
		return planapp.DocumentReceipt{}, fmt.Errorf("%w: section %q not found in plan document", planapp.ErrNotFound, sectionID)
	}
	now := time.Now().UTC()
	if _, err := tx.ExecContext(ctx, "DELETE FROM plan_sections WHERE id = ? AND plan_id = ?", sectionID, planID); err != nil {
		return planapp.DocumentReceipt{}, fmt.Errorf("remove plan section: %w", err)
	}
	remaining := make([]domainplan.Section, 0, len(sections)-1)
	remaining = append(remaining, sections[:index]...)
	remaining = append(remaining, sections[index+1:]...)
	orderedIDs := make([]string, 0, len(remaining))
	for _, section := range remaining {
		orderedIDs = append(orderedIDs, section.ID)
	}
	if err := shiftSectionPositions(ctx, tx, planID); err != nil {
		return planapp.DocumentReceipt{}, err
	}
	if err := assignSectionPositions(ctx, tx, planID, orderedIDs); err != nil {
		return planapp.DocumentReceipt{}, err
	}
	revision, err := bumpDocumentRevision(ctx, tx, planID, record.revision, actor, now)
	if err != nil {
		return planapp.DocumentReceipt{}, err
	}
	if err := insertDocumentEvent(ctx, tx, planID, "remove", sectionID, revision, now); err != nil {
		return planapp.DocumentReceipt{}, err
	}
	if err := tx.Commit(); err != nil {
		return planapp.DocumentReceipt{}, fmt.Errorf("commit plan section removal: %w", err)
	}
	return planapp.DocumentReceipt{Revision: revision, SectionID: sectionID}, nil
}

func (r *Repository) SubmitPlanDocument(ctx context.Context, planID string, expectedRevision int, actor string) (planapp.DocumentReceipt, error) {
	tx, err := r.store.db.BeginTx(ctx, nil)
	if err != nil {
		return planapp.DocumentReceipt{}, err
	}
	defer func() { _ = tx.Rollback() }()

	planStatus, record, err := loadPlanDocumentRecord(ctx, tx, planID)
	if err != nil {
		return planapp.DocumentReceipt{}, err
	}
	if expectedRevision != record.revision {
		return planapp.DocumentReceipt{}, &RevisionConflictError{ExpectedRevision: expectedRevision, CurrentRevision: record.revision}
	}
	sections, err := loadSectionsTx(ctx, tx, planID)
	if err != nil {
		return planapp.DocumentReceipt{}, err
	}
	document := documentFromRecord(record, sections)
	openFeedback, err := countOpenFeedback(ctx, tx, planID)
	if err != nil {
		return planapp.DocumentReceipt{}, err
	}
	if err := domainplan.EnsureCanSubmit(planStatus, document, openFeedback); err != nil {
		return planapp.DocumentReceipt{}, repositoryConflict(err)
	}

	now := time.Now().UTC()
	if _, err := tx.ExecContext(ctx, `
		UPDATE plan_documents
		SET submitted_revision = ?, submitted_at = ?, updated_by = ?, updated_at = ?
		WHERE plan_id = ?`,
		record.revision, now, actor, now, planID); err != nil {
		return planapp.DocumentReceipt{}, fmt.Errorf("submit plan document: %w", err)
	}
	if err := insertAggregateEvent(ctx, tx, planID, "", "plan.submitted", map[string]any{}, now); err != nil {
		return planapp.DocumentReceipt{}, err
	}
	if err := tx.Commit(); err != nil {
		return planapp.DocumentReceipt{}, fmt.Errorf("commit plan submission: %w", err)
	}
	return planapp.DocumentReceipt{Revision: record.revision}, nil
}

func (r *Repository) ApprovePlanDocument(ctx context.Context, planID string, revision int, actor string) (planapp.DocumentReceipt, error) {
	tx, err := r.store.db.BeginTx(ctx, nil)
	if err != nil {
		return planapp.DocumentReceipt{}, err
	}
	defer func() { _ = tx.Rollback() }()

	planStatus, record, err := loadPlanDocumentRecord(ctx, tx, planID)
	if err != nil {
		return planapp.DocumentReceipt{}, err
	}
	if revision != record.revision {
		return planapp.DocumentReceipt{}, &RevisionConflictError{ExpectedRevision: revision, CurrentRevision: record.revision}
	}
	sections, err := loadSectionsTx(ctx, tx, planID)
	if err != nil {
		return planapp.DocumentReceipt{}, err
	}
	document := documentFromRecord(record, sections)
	openFeedback, err := countOpenFeedback(ctx, tx, planID)
	if err != nil {
		return planapp.DocumentReceipt{}, err
	}
	if err := domainplan.EnsureCanApprove(planStatus, document, openFeedback); err != nil {
		return planapp.DocumentReceipt{}, repositoryConflict(err)
	}

	now := time.Now().UTC()
	if _, err := tx.ExecContext(ctx, `
		UPDATE plan_documents
		SET approved_revision = ?, approved_at = ?, updated_by = ?, updated_at = ?
		WHERE plan_id = ?`,
		revision, now, actor, now, planID); err != nil {
		return planapp.DocumentReceipt{}, fmt.Errorf("approve plan document: %w", err)
	}
	result, err := tx.ExecContext(ctx, "UPDATE plans SET status = ?, updated_at = ? WHERE id = ? AND status = ?",
		domainplan.Active, now, planID, domainplan.Draft)
	if err != nil {
		return planapp.DocumentReceipt{}, fmt.Errorf("activate plan on approval: %w", err)
	}
	if count, _ := result.RowsAffected(); count != 1 {
		return planapp.DocumentReceipt{}, planapp.Conflictf("plan is no longer draft")
	}
	if err := insertAggregateEvent(ctx, tx, planID, "", "plan.approved", map[string]any{"revision": revision}, now); err != nil {
		return planapp.DocumentReceipt{}, err
	}
	if err := tx.Commit(); err != nil {
		return planapp.DocumentReceipt{}, fmt.Errorf("commit plan approval: %w", err)
	}
	return planapp.DocumentReceipt{Revision: revision}, nil
}

func loadPlanDocumentRecord(ctx context.Context, tx *sql.Tx, planID string) (domainplan.Status, documentRecord, error) {
	var statusText string
	err := tx.QueryRowContext(ctx, "SELECT status FROM plans WHERE id = ?", planID).Scan(&statusText)
	if errors.Is(err, sql.ErrNoRows) {
		return "", documentRecord{}, planapp.ErrNotFound
	}
	if err != nil {
		return "", documentRecord{}, err
	}
	planStatus := domainplan.Status(statusText)
	record := documentRecord{}
	var submitted, approved sql.NullInt64
	err = tx.QueryRowContext(ctx, `
		SELECT revision, submitted_revision, approved_revision, updated_by, updated_at
		FROM plan_documents WHERE plan_id = ?`, planID).
		Scan(&record.revision, &submitted, &approved, &record.updatedBy, &record.updatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return planStatus, record, nil
	}
	if err != nil {
		return "", documentRecord{}, err
	}
	record.exists = true
	record.submittedRevision = nullIntPtr(submitted)
	record.approvedRevision = nullIntPtr(approved)
	return planStatus, record, nil
}

func requireEditableDocument(ctx context.Context, tx *sql.Tx, planID string, expectedRevision int) (domainplan.Status, documentRecord, error) {
	planStatus, record, err := loadPlanDocumentRecord(ctx, tx, planID)
	if err != nil {
		return "", documentRecord{}, err
	}
	if expectedRevision != record.revision {
		return "", documentRecord{}, &RevisionConflictError{ExpectedRevision: expectedRevision, CurrentRevision: record.revision}
	}
	state := domainplan.DeriveReviewState(planStatus, record.revision, record.submittedRevision, record.approvedRevision)
	if err := domainplan.EnsureDocumentEditable(planStatus, state); err != nil {
		return "", documentRecord{}, repositoryConflict(err)
	}
	return planStatus, record, nil
}

func (r *Repository) loadDocumentSections(ctx context.Context, planID string) ([]planapp.DocumentSection, error) {
	rows, err := r.store.db.QueryContext(ctx, `
		SELECT id, position, level, heading, body_markdown
		FROM plan_sections WHERE plan_id = ? ORDER BY position, id`, planID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]planapp.DocumentSection, 0)
	for rows.Next() {
		var item planapp.DocumentSection
		if err := rows.Scan(&item.ID, &item.Position, &item.Level, &item.Heading, &item.BodyMarkdown); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func loadSectionsTx(ctx context.Context, tx *sql.Tx, planID string) ([]domainplan.Section, error) {
	rows, err := tx.QueryContext(ctx, `
		SELECT id, position, level, heading, body_markdown
		FROM plan_sections WHERE plan_id = ? ORDER BY position, id`, planID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]domainplan.Section, 0)
	for rows.Next() {
		var item domainplan.Section
		if err := rows.Scan(&item.ID, &item.Position, &item.Level, &item.Heading, &item.BodyMarkdown); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func toDomainSections(sections []planapp.DocumentSection) []domainplan.Section {
	result := make([]domainplan.Section, 0, len(sections))
	for _, section := range sections {
		result = append(result, domainplan.Section{
			ID:           section.ID,
			Position:     section.Position,
			Level:        section.Level,
			Heading:      section.Heading,
			BodyMarkdown: section.BodyMarkdown,
		})
	}
	return result
}

func documentFromRecord(record documentRecord, sections []domainplan.Section) domainplan.Document {
	return domainplan.Document{
		Revision:          record.revision,
		SubmittedRevision: record.submittedRevision,
		ApprovedRevision:  record.approvedRevision,
		Sections:          sections,
	}
}

func countOpenFeedback(ctx context.Context, tx *sql.Tx, planID string) (int, error) {
	var count int
	err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM plan_feedback WHERE plan_id = ? AND status = ?", planID, domainplan.FeedbackOpen).Scan(&count)
	return count, err
}

func bumpDocumentRevision(ctx context.Context, tx *sql.Tx, planID string, currentRevision int, actor string, now time.Time) (int, error) {
	if currentRevision == 0 {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO plan_documents (plan_id, revision, updated_by, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?)`, planID, 1, actor, now, now); err != nil {
			return 0, fmt.Errorf("create plan document: %w", err)
		}
		return 1, nil
	}
	result, err := tx.ExecContext(ctx, `
		UPDATE plan_documents SET revision = revision + 1, updated_by = ?, updated_at = ?
		WHERE plan_id = ? AND revision = ?`, actor, now, planID, currentRevision)
	if err != nil {
		return 0, fmt.Errorf("increment plan document revision: %w", err)
	}
	if count, _ := result.RowsAffected(); count != 1 {
		return 0, planapp.Conflictf("plan document changed concurrently")
	}
	return currentRevision + 1, nil
}

func insertDocumentEvent(ctx context.Context, tx *sql.Tx, planID, op, sectionID string, revision int, now time.Time) error {
	payload := map[string]any{"revision": revision, "op": op}
	if sectionID != "" {
		payload["section_id"] = sectionID
	}
	return insertAggregateEvent(ctx, tx, planID, "", "plan.document_updated", payload, now)
}

func shiftSectionPositions(ctx context.Context, tx *sql.Tx, planID string) error {
	if _, err := tx.ExecContext(ctx, "UPDATE plan_sections SET position = -(position + 1) WHERE plan_id = ?", planID); err != nil {
		return fmt.Errorf("temporary section position shift: %w", err)
	}
	return nil
}

func assignSectionPositions(ctx context.Context, tx *sql.Tx, planID string, orderedIDs []string) error {
	for position, sectionID := range orderedIDs {
		if _, err := tx.ExecContext(ctx, "UPDATE plan_sections SET position = ? WHERE plan_id = ? AND id = ?", position, planID, sectionID); err != nil {
			return fmt.Errorf("reindex plan section: %w", err)
		}
	}
	return nil
}

func findSectionIndex(sections []domainplan.Section, sectionID string) (int, bool) {
	for index, section := range sections {
		if section.ID == sectionID {
			return index, true
		}
	}
	return 0, false
}

func applySectionPatch(existing domainplan.Section, patch planapp.SectionPatch) (domainplan.Section, error) {
	updated := existing
	if patch.Level != nil {
		updated.Level = *patch.Level
	}
	if patch.Heading != nil {
		updated.Heading = *patch.Heading
	}
	if patch.BodyMarkdown != nil {
		updated.BodyMarkdown = *patch.BodyMarkdown
	} else if patch.AppendMarkdown != nil {
		updated.BodyMarkdown = appendSectionBody(updated.BodyMarkdown, *patch.AppendMarkdown)
	}
	if err := domainplan.ValidateSection(updated); err != nil {
		return domainplan.Section{}, repositoryValidation(err)
	}
	return updated, nil
}

func appendSectionBody(body, addition string) string {
	if addition == "" {
		return body
	}
	if body == "" {
		return addition
	}
	if strings.HasSuffix(body, "\n") {
		return body + addition
	}
	return body + "\n" + addition
}

func newSectionID() (string, error) {
	value, err := id.New()
	if err != nil {
		return "", err
	}
	return "sec_" + value, nil
}

func repositoryValidation(err error) error {
	if errors.Is(err, planapp.ErrValidation) {
		return err
	}
	return fmt.Errorf("%w: %w", planapp.ErrValidation, err)
}

func repositoryConflict(err error) error {
	if errors.Is(err, planapp.ErrConflict) {
		return err
	}
	return fmt.Errorf("%w: %w", planapp.ErrConflict, err)
}

func nullIntPtr(value sql.NullInt64) *int {
	if !value.Valid {
		return nil
	}
	parsed := int(value.Int64)
	return &parsed
}
