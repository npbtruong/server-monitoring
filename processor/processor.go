package processor

import (
	"context"
	"fmt"
	"monitoring/monitoring/models"
	"os"
	"sort"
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
			value, alert := monitor.Check(ctx)
			stat := models.SystemStat{
				Name:  monitor.Name(),
				Value: value,
			}
			statCh <- stat

			if alert {
				LogAlert(stat)
			}

		}
	}
}

func GetTopProcesses(ctx context.Context) string {

	vmData, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return "[GetTopProcesses] Could not retrieve mem data " + err.Error()
	}

	processes, err := process.ProcessesWithContext(ctx)
	if err != nil {
		return "[GetTopProcesses] Could not retrieve process list " + err.Error()
	}

	var output string
	var cpuList, memList []models.ProcStat

	processChannel := make(chan models.ProcStat, len(processes))

	var wg sync.WaitGroup

	// mỗi process là 1 go Routine làm tốn CPU nên cái này có thể tối ưu lại vì học nên áp dụng nhiều thứ ko cần thiết
	//cách tối ưu cắt process ra thành từng chunk process nhỏ chứa 10 process trong 1 go routine chia ra làm
	for _, process := range processes {
		wg.Go(func() {

			select {
			case <-ctx.Done():
				return
			default:
				name, err := process.NameWithContext(ctx)
				if err != nil {
					return //continue cũng được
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

				if cpuPercent <= 0.1 || ramPercent <= 0.1 {
					return
				}

				createTime, err := process.CreateTimeWithContext(ctx) //milisecond
				if err != nil {
					return
				}

				runningTime := time.Since(time.Unix(createTime/1000, 0))

				ProcStat := models.ProcStat{
					PID:         process.Pid,
					Name:        name,
					CPU:         cpuPercent,
					Memory:      memInfo.RSS,
					RamPercent:  ramPercent,
					RunningTime: runningTime,
				}

				processChannel <- ProcStat

			}

		})
	}

	go func() {
		wg.Wait()
		close(processChannel)
	}()

	for procStat := range processChannel {
		if procStat.CPU > 0.1 {
			cpuList = append(cpuList, procStat)
		}

		if procStat.RamPercent > 0.1 {
			memList = append(memList, procStat)
		}
	}

	sort.Slice(cpuList, func(i, j int) bool {
		return cpuList[i].CPU > cpuList[j].CPU
	})

	output += "== TOP 5 CPU Consuming Processes ==\n"
	// for i := 0; i < len(cpuList) && i < 5; i++ {
	// 	output += fmt.Sprintf("%d. [%d] %s - CPU: %.2f%% - RAM: %.2f MB (%.2f%%) - Running: %s \n",
	// 		i+1,
	// 		cpuList[i].PID,
	// 		cpuList[i].Name,
	// 		cpuList[i].CPU,
	// 		float64(cpuList[i].Memory)/1024.0/1024.0,
	// 		cpuList[i].RamPercent,
	// 		cpuList[i].RunningTime,
	// 	)
	// }
	// cách 2
	for key, value := range cpuList[:min(5, len(cpuList))] {
		output += fmt.Sprintf("%d. [%d] %s - CPU: %.2f%% - RAM: %.2f MB (%.2f%%) - Running: %s \n",
			key+1,
			value.PID,
			value.Name,
			value.CPU,
			float64(value.Memory)/1024.0/1024.0,
			value.RamPercent,
			value.RunningTime,
		)
	}

	sort.Slice(memList, func(i, j int) bool {
		return float64(memList[i].RamPercent) > float64(memList[j].RamPercent)
	})

	output += "== TOP 5 RAM Consuming Processes ==\n"
	for i := 0; i < len(memList) && i < 5; i++ {
		output += fmt.Sprintf("%d. [%d] %s - CPU: %.2f%% - RAM: %.2f MB (%.2f%%) - Running: %s \n",
			i+1,
			memList[i].PID,
			memList[i].Name,
			memList[i].CPU,
			float64(memList[i].Memory)/1024.0/1024.0,
			memList[i].RamPercent,
			memList[i].RunningTime,
		)
	}

	ExportToCSV(cpuList, memList)

	return output
}

func ExportToCSV(cpuList, memList []models.ProcStat) {
	//tạo file và cấp quyền
	file, err := os.OpenFile("process_stats.csv", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("[Export To CSV] Failed to write CSV", err)
		return
	}
	defer file.Close()

	if stat, err := file.Stat(); err == nil && stat.Size() == 0 {
		file.WriteString("Timestamp,PID,Name,CPU (%),Ram (MB),RAM (%), Running Time \n")
	}

	timestamp := time.Now().Format(time.RFC3339)
	seen := map[int32]bool{}
	for _, value := range cpuList[:min(5, len(cpuList))] {
		seen[value.PID] = true
		line := fmt.Sprintf("%s,%d,%s,%.2f,%.2f,%.2f,%s\n",
			timestamp,
			value.PID,
			value.Name,
			value.CPU,
			float64(value.Memory)/1024.0/1024.0,
			value.RamPercent,
			value.RunningTime,
		)
		file.WriteString(line)
	}

	for _, value := range memList[:min(5, len(memList))] {
		if seen[value.PID] {
			continue
		}
		line := fmt.Sprintf("%s,%d,%s,%.2f,%.2f,%.2f,%s\n",
			timestamp,
			value.PID,
			value.Name,
			value.CPU,
			float64(value.Memory)/1024.0/1024.0,
			value.RamPercent,
			value.RunningTime,
		)
		file.WriteString(line)
	}

}

func LogAlert(stat models.SystemStat) {
	models.Mutex.Lock()
	defer models.Mutex.Unlock()
	file, err := os.OpenFile("alert.log", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("[LOG ALERT] Failed to write Log", err)
		return
	}
	defer file.Close()
	timestamp := time.Now().Format(time.RFC3339)
	logLine := fmt.Sprintf("[%s] %s = %s \n", timestamp, stat.Name, stat.Value)
	file.WriteString(logLine)
}
