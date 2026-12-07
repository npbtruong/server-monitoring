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

func (m *MEMMonitor) Check(ctx context.Context) (string, bool) {
	fullVmData, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return fmt.Sprintln("N/A - ", err.Error()), false
	}

	memPercent := fmt.Sprintf("%.f%%", fullVmData.UsedPercent)
	return memPercent, fullVmData.UsedPercent > 60
}
