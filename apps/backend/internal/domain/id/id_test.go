package id

import (
	"regexp"
	"strings"
	"testing"
)

func TestNewGeneratesVersion4UUIDs(t *testing.T) {
	pattern := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	seen := make(map[string]struct{}, 100)
	for i := 0; i < 100; i++ {
		value, err := New()
		if err != nil {
			t.Fatal(err)
		}
		if !pattern.MatchString(value) {
			t.Fatalf("unexpected UUID format: %q", value)
		}
		if _, exists := seen[value]; exists {
			t.Fatalf("duplicate UUID generated: %q", value)
		}
		seen[value] = struct{}{}
	}
}

func TestNewFromReaderReturnsReadErrors(t *testing.T) {
	if _, err := newFromReader(strings.NewReader("short")); err == nil {
		t.Fatal("expected short reader error")
	}
}
