package processor

import (
	"context"
	"fmt"
	"monitoring/monitoring/models"
	"sync"
	"time"

	"github.com/shirou/gopsutil/v4/mem"
	"github.com/shirou/gopsutil/v4/process"
)

// RunMonitor không tự tạo struct cpu/mem nữa. Nó nhận một models.Monitor qua tham số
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

// go routine mà có tác động đến biến nên tạo mutex cho an toàn
// ko sài mutex bên models dành cho main bên đây sài riêng
var mu sync.Mutex

func GetTopProcesses(ctx context.Context) string {
	vmData, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return "[GetTopProcesses] Could not retrieve mem data " + err.Error()
	}

	processes, err := process.ProcessesWithContext(ctx)
	if err != nil {
		return "[GetTopProcesses] Could not retrieve process list " + err.Error()
	}

	var wg sync.WaitGroup

	for _, process := range processes {
		wg.Go(func() {

			select {
			case <-ctx.Done():
				return
			default:
				name, err := process.NameWithContext(ctx)
				if err != nil {
					return
				}

				cpuPercent, err := process.CPUPercentWithContext(ctx)
				if err != nil {
					return
				}

				//rss: Resident set size => ram thật tiến trình dùng
				//vms: virtual Memory Size => Tổng bộ nhớ ảo hdh cấp phát tiến trình
				memInfo, err := process.MemoryInfoWithContext(ctx)
				if err != nil {
					return
				}
				ramPercent := (float64(memInfo.RSS) / float64(vmData.Total)) * 100

				createTime, err := process.CreateTimeWithContext(ctx) //milisecond
				if err != nil {
					return
				}

				runningTime := time.Since(time.Unix(createTime/1000, 0))

				if cpuPercent > 5 || ramPercent > 5 {
					mu.Lock()
					ProcStat := models.ProcStat{
						PID:         process.Pid,
						Name:        name,
						CPU:         cpuPercent,
						Memory:      memInfo.RSS,
						RamPercent:  ramPercent,
						RunningTime: runningTime,
					}

					//ghi và hiện trong 1 go routine là không nên vì khó phát triển thêm tính năng khác, nên truyền nội dung qua channel
					fmt.Printf("%+v\n", ProcStat)
					mu.Unlock()
				}

			}

		})
	}

	wg.Wait()
	return ""
}
