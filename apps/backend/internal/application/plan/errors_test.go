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

func contains(value, target string) bool {
	for i := 0; i+len(target) <= len(value); i++ {
		if value[i:i+len(target)] == target {
			return true
		}
	}
	return false
}
