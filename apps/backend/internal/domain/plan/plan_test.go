package plan

import "testing"

func TestTransition(t *testing.T) {
	if err := Transition(Draft, Active); err != nil {
		t.Fatal(err)
	}
	if err := Transition(Active, Draft); err == nil {
		t.Fatal("expected terminal transition to be rejected")
	}
	if err := Transition(Completed, Active); err == nil {
		t.Fatal("expected completed plan to remain terminal")
	}
}
