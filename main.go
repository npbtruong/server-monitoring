package main

import (
	"context"
	"crypto/subtle"
	"fmt"
	"io"
	"monitoring/monitoring/models"
	"monitoring/monitoring/monitors"
	"monitoring/monitoring/processor"
	"net/http"
	"os"
	"sync"
	"time"
	//cài 'go mod tidy'
)

func runCheck(out io.Writer) {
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
	wg.Go(func() {
		defer printTicker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-printTicker.C:
			}

			fmt.Fprintln(out, "=== System Status ===")
			//mọi chỗ chạm vào biến chung đều phải nằm trong một cặp Lock/Unlock
			models.Mutex.Lock()
			for _, stat := range models.Stats {
				// không đặt mutex chỗ này vì stat.Name, stat.Value chỉ là giá trị copy
				fmt.Fprintf(out, "[%s] %s \n", stat.Name, stat.Value)
			}
			models.Mutex.Unlock()

			top := processor.GetTopProcesses(ctx)
			if ctx.Err() != nil {
				return
			}
			fmt.Fprintln(out, top)
			
		}
	})

	time.Sleep(15 * time.Second)
	cancel()

	wg.Wait()
	close(statCh)
}

type flushWriter struct {
	w http.ResponseWriter
}

func (f flushWriter) Write(p []byte) (int, error) {
	n, err := f.w.Write(p)
	if flusher, ok := f.w.(http.Flusher); ok {
		flusher.Flush()
	}
	return n, err
}

var checkMutex sync.Mutex

func allowed(w http.ResponseWriter, r *http.Request) bool {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-cache")

	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		fmt.Fprintln(w, "Use POST")
		return false
	}

	password := os.Getenv("CHECK_PASSWORD")
	given := r.Header.Get("X-Check-Password")
	if password == "" || subtle.ConstantTimeCompare([]byte(given), []byte(password)) != 1 {
		time.Sleep(1 * time.Second)
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprintln(w, "Wrong password")
		return false
	}

	return true
}

func showFile(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !allowed(w, r) {
			return
		}

		data, err := os.ReadFile(name)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprintln(w, "No", name, "yet")
			return
		}
		w.Write(data)
	}
}

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, "index.html")
	})

	http.HandleFunc("/alert", showFile("alert.log"))
	http.HandleFunc("/csv", showFile("process_stats.csv"))

	http.HandleFunc("/check", func(w http.ResponseWriter, r *http.Request) {
		if !allowed(w, r) {
			return
		}

		if !checkMutex.TryLock() {
			w.WriteHeader(http.StatusConflict)
			fmt.Fprintln(w, "Check is already running")
			return
		}
		defer checkMutex.Unlock()

		os.Remove("alert.log")
		os.Remove("process_stats.csv")

		runCheck(io.MultiWriter(os.Stdout, flushWriter{w}))
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	err := http.ListenAndServe(":"+port, nil)
	fmt.Println("[SERVER] Stopped:", err)
}
