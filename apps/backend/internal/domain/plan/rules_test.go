package plan

import (
	"errors"
	"testing"
)

func intPtr(value int) *int {
	return &value
}

func contentDocument(revision int, submittedRevision *int) Document {
	return Document{
		Revision:          revision,
		SubmittedRevision: submittedRevision,
		Sections:          []Section{{Level: 1, Heading: "Title", BodyMarkdown: "Body"}},
	}
}

func TestDeriveReviewState(t *testing.T) {
	tests := []struct {
		name      string
		status    Status
		revision  int
		submitted *int
		approved  *int
		want      ReviewState
	}{
		{name: "revision zero", status: Draft, revision: 0, want: ReviewPlanning},
		{name: "negative revision", status: Active, revision: -1, submitted: intPtr(-1), approved: intPtr(-1), want: ReviewPlanning},
		{name: "no revisions", status: Draft, revision: 1, want: ReviewPlanning},
		{name: "draft submitted current", status: Draft, revision: 1, submitted: intPtr(1), want: ReviewInReview},
		{name: "draft submitted stale", status: Draft, revision: 2, submitted: intPtr(1), want: ReviewPlanning},
		{name: "active approved current", status: Active, revision: 1, submitted: intPtr(1), approved: intPtr(1), want: ReviewApproved},
		{name: "completed approved current", status: Completed, revision: 2, approved: intPtr(2), want: ReviewApproved},
		{name: "active approved stale", status: Active, revision: 2, submitted: intPtr(2), approved: intPtr(1), want: ReviewInReview},
		{name: "active without approval", status: Active, revision: 1, submitted: intPtr(1), want: ReviewInReview},
		{name: "cancelled with approval", status: Cancelled, revision: 1, approved: intPtr(1), want: ReviewPlanning},
		{name: "cancelled with submission", status: Cancelled, revision: 1, submitted: intPtr(1), want: ReviewInReview},
		{name: "draft with approval revision", status: Draft, revision: 1, approved: intPtr(1), want: ReviewPlanning},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			got := DeriveReviewState(testCase.status, testCase.revision, testCase.submitted, testCase.approved)
			if got != testCase.want {
				t.Fatalf("got %q want %q", got, testCase.want)
			}
		})
	}
}

func TestEnsureDocumentEditable(t *testing.T) {
	if err := EnsureDocumentEditable(Draft, ReviewPlanning); err != nil {
		t.Fatalf("draft planning should be editable: %v", err)
	}
	cases := []struct {
		status Status
		state  ReviewState
	}{
		{status: Draft, state: ReviewInReview},
		{status: Draft, state: ReviewApproved},
		{status: Active, state: ReviewPlanning},
		{status: Active, state: ReviewApproved},
		{status: Completed, state: ReviewApproved},
		{status: Cancelled, state: ReviewPlanning},
		{status: Draft, state: ReviewState("unknown")},
	}
	for _, testCase := range cases {
		err := EnsureDocumentEditable(testCase.status, testCase.state)
		if !errors.Is(err, ErrDocumentNotEditable) {
			t.Fatalf("%s/%s: expected ErrDocumentNotEditable, got %v", testCase.status, testCase.state, err)
		}
	}
}

func TestEnsureCanSubmit(t *testing.T) {
	if err := EnsureCanSubmit(Draft, contentDocument(1, nil), 0); err != nil {
		t.Fatalf("valid submit rejected: %v", err)
	}
	if err := EnsureCanSubmit(Draft, contentDocument(2, intPtr(1)), 0); err != nil {
		t.Fatalf("stale submitted revision should be planning: %v", err)
	}

	approved := contentDocument(1, intPtr(1))
	approved.ApprovedRevision = intPtr(1)
	cases := []struct {
		name         string
		status       Status
		document     Document
		openFeedback int
		want         error
	}{
		{name: "active plan", status: Active, document: contentDocument(1, nil), want: ErrDocumentNotEditable},
		{name: "completed plan", status: Completed, document: contentDocument(1, nil), want: ErrDocumentNotEditable},
		{name: "cancelled plan", status: Cancelled, document: contentDocument(1, nil), want: ErrDocumentNotEditable},
		{name: "missing document", status: Draft, document: Document{}, want: ErrDocumentEmpty},
		{name: "revision zero", status: Draft, document: contentDocument(0, nil), want: ErrDocumentEmpty},
		{name: "empty sections", status: Draft, document: Document{Revision: 1}, want: ErrDocumentEmpty},
		{name: "whitespace sections", status: Draft, document: Document{Revision: 1, Sections: []Section{{Level: 1, BodyMarkdown: " "}}}, want: ErrDocumentEmpty},
		{name: "approved revision on draft", status: Draft, document: approved, want: ErrDocumentNotEditable},
		{name: "already in review", status: Draft, document: contentDocument(1, intPtr(1)), want: ErrAlreadyInReview},
		{name: "open feedback", status: Draft, document: contentDocument(1, nil), openFeedback: 1, want: ErrFeedbackOpen},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			err := EnsureCanSubmit(testCase.status, testCase.document, testCase.openFeedback)
			if !errors.Is(err, testCase.want) {
				t.Fatalf("expected %v, got %v", testCase.want, err)
			}
		})
	}
}

func TestEnsureCanApprove(t *testing.T) {
	if err := EnsureCanApprove(Draft, contentDocument(1, intPtr(1)), 0); err != nil {
		t.Fatalf("valid approval rejected: %v", err)
	}

	approved := contentDocument(1, intPtr(1))
	approved.ApprovedRevision = intPtr(1)
	cases := []struct {
		name         string
		status       Status
		document     Document
		openFeedback int
		want         error
	}{
		{name: "active plan", status: Active, document: contentDocument(1, intPtr(1)), want: ErrCannotApprove},
		{name: "completed plan", status: Completed, document: contentDocument(1, intPtr(1)), want: ErrCannotApprove},
		{name: "cancelled plan", status: Cancelled, document: contentDocument(1, intPtr(1)), want: ErrCannotApprove},
		{name: "missing document", status: Draft, document: Document{}, want: ErrDocumentEmpty},
		{name: "empty sections", status: Draft, document: Document{Revision: 1, SubmittedRevision: intPtr(1)}, want: ErrDocumentEmpty},
		{name: "already approved", status: Draft, document: approved, want: ErrCannotApprove},
		{name: "not submitted", status: Draft, document: contentDocument(1, nil), want: ErrCannotApprove},
		{name: "stale submission", status: Draft, document: contentDocument(2, intPtr(1)), want: ErrCannotApprove},
		{name: "open feedback", status: Draft, document: contentDocument(1, intPtr(1)), openFeedback: 1, want: ErrFeedbackOpen},
		{name: "open feedback and stale submission", status: Draft, document: contentDocument(2, intPtr(1)), openFeedback: 1, want: ErrCannotApprove},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			err := EnsureCanApprove(testCase.status, testCase.document, testCase.openFeedback)
			if !errors.Is(err, testCase.want) {
				t.Fatalf("expected %v, got %v", testCase.want, err)
			}
		})
	}
}

func TestEnsureCanCreateTasks(t *testing.T) {
	if err := EnsureCanCreateTasks(Active, 3, intPtr(3)); err != nil {
		t.Fatalf("approved active plan should allow tasks: %v", err)
	}
	cases := []struct {
		name     string
		status   Status
		revision int
		approved *int
	}{
		{name: "draft plan", status: Draft, revision: 1, approved: intPtr(1)},
		{name: "completed plan", status: Completed, revision: 1, approved: intPtr(1)},
		{name: "cancelled plan", status: Cancelled, revision: 1, approved: intPtr(1)},
		{name: "revision zero", status: Active, revision: 0, approved: intPtr(0)},
		{name: "missing approval", status: Active, revision: 1},
		{name: "stale approval", status: Active, revision: 2, approved: intPtr(1)},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			err := EnsureCanCreateTasks(testCase.status, testCase.revision, testCase.approved)
			if !errors.Is(err, ErrCannotCreateTasks) {
				t.Fatalf("expected ErrCannotCreateTasks, got %v", err)
			}
		})
	}
}

func TestTransitionFeedback(t *testing.T) {
	next, err := TransitionFeedback(FeedbackOpen)
	if err != nil || next != FeedbackAddressed {
		t.Fatalf("open -> addressed failed: next=%q err=%v", next, err)
	}
	next, err = TransitionFeedback(FeedbackAddressed)
	if next != FeedbackAddressed || !errors.Is(err, ErrFeedbackAlreadyAddressed) {
		t.Fatalf("addressed -> addressed: next=%q err=%v", next, err)
	}
	next, err = TransitionFeedback(FeedbackStatus("unknown"))
	if next != FeedbackStatus("unknown") || !errors.Is(err, ErrInvalidFeedbackStatus) {
		t.Fatalf("unknown transition: next=%q err=%v", next, err)
	}
}
