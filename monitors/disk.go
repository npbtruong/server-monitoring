package monitors

import (
	"context"
	"fmt"
	"os"
	"runtime"

	"github.com/shirou/gopsutil/v4/disk"
)

type DISKMonitor struct {
}

func (m *DISKMonitor) Name() string {
	return "DISK"
}

func (m *DISKMonitor) Check(ctx context.Context) (string, bool) {
	diskPath := os.Getenv("DISK_PATH")
	if diskPath == "" {
		if runtime.GOOS == "windows" {
			diskPath = "C:"
		} else if runtime.GOOS == "linux" {
			diskPath = "/"
		} else if runtime.GOOS == "darwin" {
			diskPath = "/System/Volumes/Data"
		} else {
			diskPath = "/"
		}
	}

	disk, err := disk.UsageWithContext(ctx, diskPath)
	if err != nil {
		return fmt.Sprintln("N/A - ", err.Error()), false
	}

	value := fmt.Sprintf("Disk Used: %.1f%%", disk.UsedPercent)
	return value, disk.UsedPercent > 60
}
