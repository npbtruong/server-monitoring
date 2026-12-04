package processor

import (
	"context"
	"monitoring/monitoring/models"
	"monitoring/monitoring/monitors"
	"time"
)

func RunMonitor(ctx context.Context, statCh chan<- models.SystemStat) {

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()
	cpu := monitors.CPUMonitor{}
	mem := monitors.MEMMonitor{}
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:

			statCh <- models.SystemStat{
				Name:  cpu.Name(),
				Value: cpu.Check(ctx),
			}

			statCh <- models.SystemStat{
				Name:  mem.Name(),
				Value: mem.Check(ctx),
			}

		}
	}
}
