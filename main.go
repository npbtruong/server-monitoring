package main

import (
	"context"
	"fmt"
	"monitoring/monitoring/models"
	"monitoring/monitoring/processor"
	"sync"
	"time"
	//cài 'go mod tidy'
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	statCh := make(chan models.SystemStat, 2)

	var wg sync.WaitGroup
	wg.Go(func() {
		processor.RunMonitor(ctx, statCh)
	})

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
