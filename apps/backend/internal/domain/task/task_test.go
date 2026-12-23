package task

import (
	"errors"
	"testing"
)

func TestTransition(t *testing.T) {
	valid := [][2]Status{
		{Pending, Ready},
		{Ready, Running},
		{Running, NeedsAttention},
		{Running, Pending},
		{Running, Completed},
		{NeedsAttention, Running},
		{NeedsAttention, Pending},
	}
	for _, transition := range valid {
		if err := Transition(transition[0], transition[1]); err != nil {
			t.Fatalf("%s -> %s: %v", transition[0], transition[1], err)
		}
	}

	invalid := [][2]Status{
		{Pending, Running},
		{Pending, Completed},
		{Ready, Completed},
		{Ready, Pending},
		{Completed, Pending},
		{Completed, Running},
		{NeedsAttention, Completed},
		{Status("unknown"), Ready},
		{Pending, Status("unknown")},
	}
	for _, transition := range invalid {
		if err := Transition(transition[0], transition[1]); err == nil {
			t.Fatalf("expected %s -> %s to be rejected", transition[0], transition[1])
		}
	}
}

func TestStatusValid(t *testing.T) {
	valid := []Status{Pending, Ready, Running, NeedsAttention, Completed}
	for _, status := range valid {
		if !status.Valid() {
			t.Fatalf("expected %q to be valid", status)
		}
	}
	for _, status := range []Status{"", "draft", "unknown"} {
		if status.Valid() {
			t.Fatalf("expected %q to be invalid", status)
		}
	}
}

func TestAuthorizeWorker(t *testing.T) {
	if err := AuthorizeWorker("worker-a", "worker-a"); err != nil {
		t.Fatal(err)
	}
	if err := AuthorizeWorker("worker-a", ""); err != nil {
		t.Fatalf("system actions should be allowed: %v", err)
	}
	if err := AuthorizeWorker("", ""); err != nil {
		t.Fatalf("unassigned system action should be allowed: %v", err)
	}
	if err := AuthorizeWorker("worker-a", "worker-b"); !errors.Is(err, ErrWorkerNotAssigned) {
		t.Fatalf("expected worker mismatch error, got %v", err)
	}
	if err := AuthorizeWorker("", "worker-a"); !errors.Is(err, ErrWorkerNotAssigned) {
		t.Fatalf("expected unassigned task to reject worker update, got %v", err)
	}
}

func TestValidateReady(t *testing.T) {
	if err := ValidateReady(0); err != nil {
		t.Fatal(err)
	}
	if err := ValidateReady(2); !errors.Is(err, ErrDependenciesIncomplete) {
		t.Fatalf("expected incomplete dependencies error, got %v", err)
	}
}

func TestEventType(t *testing.T) {
	cases := []struct {
		from, to Status
		want     string
	}{
		{Pending, Ready, "task.status_changed"},
		{Ready, Running, "task.started"},
		{Running, Completed, "task.completed"},
		{Running, NeedsAttention, "task.needs_attention"},
		{NeedsAttention, Pending, "task.retried"},
		{NeedsAttention, Running, "task.started"},
	}
	for _, tc := range cases {
		if got := EventType(tc.from, tc.to); got != tc.want {
			t.Fatalf("%s -> %s: expected %q, got %q", tc.from, tc.to, tc.want, got)
		}
	}
}
