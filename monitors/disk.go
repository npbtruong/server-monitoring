package monitors

import (
	"context"
	"fmt"

	"github.com/shirou/gopsutil/v4/disk"
)

type DISKMonitor struct {
}

func (m *DISKMonitor) Name() string {
	return "DISK"
}

func (m *DISKMonitor) Check(ctx context.Context) string {
	diskPath := "D:"

	disk, err := disk.UsageWithContext(ctx, diskPath)
	if err != nil {
		return "N/A - " + err.Error()
	}

	value := fmt.Sprintf("Disk Used: %.1f%%", disk.UsedPercent)
	return value
}
