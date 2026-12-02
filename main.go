package main

import (
	"context"
	"fmt"
	"time"

	"github.com/shirou/gopsutil/v4/cpu" //cài 'go mod tidy'
)

type CPUMonitor struct {
}

func (m *CPUMonitor) Check(ctx context.Context) string {
	percent, err := cpu.PercentWithContext(ctx, 1*time.Second, false)
	if err != nil {
		return "N/A"
	}

	value := fmt.Sprintf("%.2f%%", percent[0])
	return value
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	monitor := CPUMonitor{}

	cpuPerrcent := monitor.Check(ctx)
	fmt.Println(cpuPerrcent)
}
