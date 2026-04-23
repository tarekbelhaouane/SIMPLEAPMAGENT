package collector

import (
	"runtime"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/load"
	"github.com/shirou/gopsutil/v3/mem"
)

type SystemMetricsCollector struct{}

func NewSystemMetricsCollector() *SystemMetricsCollector {
	return &SystemMetricsCollector{}
}

func (c *SystemMetricsCollector) Collect() (map[string]any, error) {
	cpuPercents, err := cpu.Percent(0, false)
	if err != nil {
		return nil, err
	}

	vm, err := mem.VirtualMemory()
	if err != nil {
		return nil, err
	}

	diskUsage, err := disk.Usage("/")
	if err != nil {
		if runtime.GOOS == "windows" {
			diskUsage, err = disk.Usage("C:\\")
		}
		if err != nil {
			return nil, err
		}
	}

	result := map[string]any{
		"cpuPercent":      cpuPercents[0],
		"memoryTotalBytes": vm.Total,
		"memoryFreeBytes":  vm.Available,
		"diskTotalBytes":   diskUsage.Total,
		"diskFreeBytes":    diskUsage.Free,
		"diskUsedPercent":  diskUsage.UsedPercent,
	}

	if avg, avgErr := load.Avg(); avgErr == nil {
		result["load1"] = avg.Load1
		result["load5"] = avg.Load5
		result["load15"] = avg.Load15
	} else {
		result["load1"] = nil
		result["load5"] = nil
		result["load15"] = nil
	}

	return result, nil
}

