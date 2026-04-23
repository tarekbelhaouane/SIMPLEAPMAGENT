package event

import "time"

type Event struct {
	Timestamp time.Time      `json:"timestamp"`
	Host      string         `json:"host"`
	Source    string         `json:"source"`
	ProcessID *int32         `json:"processId,omitempty"`
	Type      string         `json:"type"`
	Metrics   map[string]any `json:"metrics"`
}

func NewSystemEvent(host string, metrics map[string]any) Event {
	return Event{
		Timestamp: time.Now().UTC(),
		Host:      host,
		Source:    "external-agent",
		Type:      "system.metrics",
		Metrics:   metrics,
	}
}

func NewProcessEvent(host string, pid int32, metrics map[string]any) Event {
	return Event{
		Timestamp: time.Now().UTC(),
		Host:      host,
		Source:    "external-agent",
		ProcessID: &pid,
		Type:      "process.metrics",
		Metrics:   metrics,
	}
}

