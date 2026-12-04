package processor

import (
	"context"
	"monitoring/monitoring/models"
	"time"
)

//RunMonitor không tự tạo struct cpu/mem nữa. Nó nhận một models.Monitor qua tham số
func RunMonitor(ctx context.Context, statCh chan<- models.SystemStat, monitor models.Monitor) {

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:

			statCh <- models.SystemStat{
				Name:  monitor.Name(),
				Value: monitor.Check(ctx),
			}

		}
	}
}
