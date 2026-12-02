package main

import (
	"context"
	"monitoring/monitoring/processor"
	"sync"
	"time"
	//cài 'go mod tidy'
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var wg sync.WaitGroup
	wg.Go(func() {
		processor.RunMonitor(ctx)
	})

	time.Sleep(5 * time.Second)
	cancel()
	wg.Wait()
}
