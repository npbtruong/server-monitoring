package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/cpu" //cài 'go mod tidy'
)

type CPUMonitor struct {
}

func (m *CPUMonitor) Check(ctx context.Context) string {
	percent, err := cpu.PercentWithContext(ctx, 1*time.Second, false)
	if err != nil {
		return "N/A" + err.Error()
	}

	value := fmt.Sprintf("%.2f%%", percent[0])
	return value
}

func RunMonitor(ctx context.Context) {

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	monitor := CPUMonitor{}
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			cpuPerrcent := monitor.Check(ctx)
			fmt.Println(cpuPerrcent)
		}
	}
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()

	var wg sync.WaitGroup
	wg.Go(func() {
		RunMonitor(ctx)
	})

	wg.Wait()
}
