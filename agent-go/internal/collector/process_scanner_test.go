package collector

import "testing"

func TestNewProcessScanner_InvalidPattern(t *testing.T) {
	_, err := NewProcessScanner("[")
	if err == nil {
		t.Fatalf("expected regex error")
	}
}

func TestNewProcessScanner_DefaultPattern(t *testing.T) {
	s, err := NewProcessScanner("")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if s.matcher == nil {
		t.Fatalf("matcher should not be nil")
	}
}

