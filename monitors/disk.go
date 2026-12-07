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

func (m *DISKMonitor) Check(ctx context.Context) (string, bool) {
	diskPath := "D:"

	disk, err := disk.UsageWithContext(ctx, diskPath)
	if err != nil {
		return fmt.Sprintln("N/A - ", err.Error()), false
	}

	value := fmt.Sprintf("Disk Used: %.1f%%", disk.UsedPercent)
	return value, disk.UsedPercent > 60
}
