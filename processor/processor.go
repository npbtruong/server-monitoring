package processor

import (
	"context"
	"fmt"
	"monitoring/monitoring/monitors"
	"time"
)

func RunMonitor(ctx context.Context) {

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	monitor := monitors.CPUMonitor{}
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
