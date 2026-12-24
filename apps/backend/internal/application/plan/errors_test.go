package planapp

import "testing"

func TestErrorHelpersPreserveSentinels(t *testing.T) {
	err := Validationf("field %q required", "title")
	if err == nil || !contains(err.Error(), "invalid request") || !contains(err.Error(), `field "title" required`) {
		t.Fatalf("unexpected validation error: %v", err)
	}
	if err := Conflictf("cycle"); !contains(err.Error(), "conflict") {
		t.Fatalf("unexpected conflict error: %v", err)
	}
	if err := Forbiddenf("denied"); !contains(err.Error(), "forbidden") {
		t.Fatalf("unexpected forbidden error: %v", err)
	}
}

func TestWrapValidation(t *testing.T) {
	existing := validationf("already wrapped")
	if got := wrapValidation(existing); got != existing {
		t.Fatalf("existing validation error should be returned unchanged: %v", got)
	}
	cause := errorString("domain failure")
	wrapped := wrapValidation(cause)
	if wrapped == cause {
		t.Fatal("expected a new wrapped error")
	}
	if wrapped.Error() != "invalid request: domain failure" {
		t.Fatalf("unexpected wrapped message: %q", wrapped.Error())
	}
}

type errorString string

func (e errorString) Error() string { return string(e) }

func contains(value, target string) bool {
	for i := 0; i+len(target) <= len(value); i++ {
		if value[i:i+len(target)] == target {
			return true
		}
	}
	return false
}
