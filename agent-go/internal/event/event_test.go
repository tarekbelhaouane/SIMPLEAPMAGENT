package event

import "testing"

func TestNewSystemEvent(t *testing.T) {
	e := NewSystemEvent("host-a", map[string]any{"cpuPercent": 12.5})
	if e.Type != "system.metrics" {
		t.Fatalf("unexpected type: %s", e.Type)
	}
	if e.Host != "host-a" {
		t.Fatalf("unexpected host: %s", e.Host)
	}
	if e.ProcessID != nil {
		t.Fatalf("process id must be nil for system event")
	}
}

func TestNewProcessEvent(t *testing.T) {
	e := NewProcessEvent("host-a", 42, map[string]any{"threads": 10})
	if e.Type != "process.metrics" {
		t.Fatalf("unexpected type: %s", e.Type)
	}
	if e.ProcessID == nil || *e.ProcessID != 42 {
		t.Fatalf("unexpected process id")
	}
}

