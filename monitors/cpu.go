package monitors

import (
	"context"
	"fmt"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
)

type CPUMonitor struct {
}

func (m *CPUMonitor) Name() string {
	return "CPU"
}

func (m *CPUMonitor) Check(ctx context.Context) string {
	cpuPercent, err := cpu.PercentWithContext(ctx, 1*time.Second, false)
	if err != nil && len(cpuPercent) == 0 {
		return "N/A - " + err.Error()
	}

	value := fmt.Sprintf("%.2f%%", cpuPercent[0])
	return value
}
