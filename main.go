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
			fmt.Println(stat)
		}
	}()

	time.Sleep(5 * time.Second)
	cancel()

	wg.Wait()
	close(statCh)
}
