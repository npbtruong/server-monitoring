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
	cpu := monitors.CPUMonitor{}
	mem := monitors.MEMMonitor{}
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			cpuPercent := cpu.Check(ctx)
			fmt.Println(cpu.Name() + " : " + cpuPercent)

			memPercent := mem.Check(ctx)
			fmt.Println(mem.Name() + " : " + memPercent)
		}
	}
}
