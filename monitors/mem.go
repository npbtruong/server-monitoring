package monitors

import (
	"context"
	"fmt"

	"github.com/shirou/gopsutil/v4/mem"
)

type MEMMonitor struct {
}

func (m *MEMMonitor) Name() string {
	return "MEM"
}

func (m *MEMMonitor) Check(ctx context.Context) string {
	fullVmData, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return "N/A - " + err.Error()
	}

	memPercent := fmt.Sprintf("%.f%%", fullVmData.UsedPercent)
	return memPercent
}
