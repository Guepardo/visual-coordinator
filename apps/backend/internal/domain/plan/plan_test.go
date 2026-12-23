package plan

import "testing"

func TestStatusValid(t *testing.T) {
	for _, status := range []Status{Draft, Active, Completed, Cancelled} {
		if !status.Valid() {
			t.Fatalf("expected %q to be valid", status)
		}
	}
	for _, status := range []Status{"", "pending", "unknown"} {
		if status.Valid() {
			t.Fatalf("expected %q to be invalid", status)
		}
	}
}

func TestTransition(t *testing.T) {
	valid := [][2]Status{
		{Draft, Active},
		{Draft, Cancelled},
		{Active, Completed},
		{Active, Cancelled},
	}
	for _, transition := range valid {
		if err := Transition(transition[0], transition[1]); err != nil {
			t.Fatalf("%s -> %s: %v", transition[0], transition[1], err)
		}
	}

	invalid := [][2]Status{
		{Draft, Completed},
		{Active, Draft},
		{Completed, Active},
		{Completed, Cancelled},
		{Cancelled, Active},
		{Cancelled, Draft},
		{Status("unknown"), Active},
		{Draft, Status("unknown")},
	}
	for _, transition := range invalid {
		if err := Transition(transition[0], transition[1]); err == nil {
			t.Fatalf("expected %s -> %s to be rejected", transition[0], transition[1])
		}
	}
}
