package main

import (
	"context"
	"fmt"
	"monitoring/monitoring/models"
	"monitoring/monitoring/monitors"
	"monitoring/monitoring/processor"
	"sync"
	"time"
	//cài 'go mod tidy'
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	//[]models.Monitor là slice chứa bất kỳ giá trị nào có đủ method Name() và Check(ctx).
	//&monitors.CPUMonitor{} tạo ra một struct CPUMonitor (rỗng) và lấy con trỏ của nó. Struct này đã tự định nghĩa Name() và Check()
	//Go thấy *CPUMonitor có đủ 2 method nên cho phép bỏ nó vào slice kiểu Monitor
	/*
		monitors.CPUMonitor{} tạo ra giá trị struct.
		&monitors.CPUMonitor{} tạo struct rồi lấy địa chỉ,
		kết quả *monitors.CPUMonitor phù hợp receiver của method được khai báo
	*/
	monitorList := []models.Monitor{
		&monitors.CPUMonitor{},
		&monitors.MEMMonitor{},
		&monitors.NETMonitor{},
		&monitors.DISKMonitor{},
	}

	statCh := make(chan models.SystemStat, 2)

	var wg sync.WaitGroup

	for _, monitor := range monitorList {
		wg.Go(func() {
			processor.RunMonitor(ctx, statCh, monitor)
		})
	}

	go func() {
		for stat := range statCh {
			//mọi chỗ chạm vào biến chung đều phải nằm trong một cặp Lock/Unlock
			models.Mutex.Lock()
			models.Stats[stat.Name] = stat
			models.Mutex.Unlock()
			// fmt.Printf("[%s] %s\n", stat.Name, stat.Value) bài toán có thể kết thúc ngay tại đây
		}
	}()

	printTicker := time.NewTicker(2500 * time.Millisecond)
	go func() {
		for range printTicker.C {
			fmt.Println("=== System Status ===")
			//mọi chỗ chạm vào biến chung đều phải nằm trong một cặp Lock/Unlock
			models.Mutex.Lock()
			for _, stat := range models.Stats {
				// không đặt mutex chỗ này vì stat.Name, stat.Value chỉ là giá trị copy
				fmt.Printf("[%s] %s \n", stat.Name, stat.Value)
			}
			models.Mutex.Unlock()

			fmt.Println(processor.GetTopProcesses(ctx))
			
		}
	}()

	time.Sleep(15 * time.Second)
	cancel()

	wg.Wait()
	close(statCh)
}
