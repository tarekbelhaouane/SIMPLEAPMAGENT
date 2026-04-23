package collector

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/shirou/gopsutil/v3/process"
)

type ProcessScanner struct {
	matcher *regexp.Regexp
}

func NewProcessScanner(pattern string) (*ProcessScanner, error) {
	if strings.TrimSpace(pattern) == "" {
		pattern = "java"
	}
	r, err := regexp.Compile("(?i)" + pattern)
	if err != nil {
		return nil, fmt.Errorf("invalid TARGET_PROCESS_PATTERN: %w", err)
	}
	return &ProcessScanner{matcher: r}, nil
}

func (s *ProcessScanner) Detect() (*process.Process, error) {
	procs, err := process.Processes()
	if err != nil {
		return nil, err
	}

	var chosen *process.Process
	var chosenCreateMs int64 = 1<<63 - 1

	for _, p := range procs {
		name, _ := p.Name()
		cmdline, _ := p.Cmdline()
		candidate := strings.TrimSpace(name + " " + cmdline)
		if !s.matcher.MatchString(candidate) {
			continue
		}
		createMs, createErr := p.CreateTime()
		if createErr != nil {
			continue
		}
		if chosen == nil || createMs < chosenCreateMs {
			chosen = p
			chosenCreateMs = createMs
		}
	}

	return chosen, nil
}

