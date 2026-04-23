package collector

import (
	"time"

	"github.com/shirou/gopsutil/v3/process"
)

type ProcessMetricsCollector struct{}

func NewProcessMetricsCollector() *ProcessMetricsCollector {
	return &ProcessMetricsCollector{}
}

func (c *ProcessMetricsCollector) Collect(p *process.Process) (map[string]any, error) {
	cpuPercent, err := p.CPUPercent()
	if err != nil {
		return nil, err
	}

	memInfo, err := p.MemoryInfo()
	if err != nil {
		return nil, err
	}

	threads, err := p.NumThreads()
	if err != nil {
		return nil, err
	}

	createMs, err := p.CreateTime()
	if err != nil {
		return nil, err
	}

	uptime := time.Since(time.UnixMilli(createMs)).Seconds()

	return map[string]any{
		"cpuPercent": cpuPercent,
		"memoryRss":  memInfo.RSS,
		"threads":    threads,
		"uptimeSec":  uptime,
	}, nil
}

