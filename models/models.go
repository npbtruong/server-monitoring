package models

import (
	"context"
	"sync"
	"time"
)

// Interface chỉ là danh sách các method mà một kiểu phải có. Nó không có field nào
type Monitor interface {
	Name() string
	Check(ctx context.Context) (string,bool)
}

type SystemStat struct {
	Name  string
	Value string
}

var Mutex sync.Mutex
var Stats = make(map[string]SystemStat)

type ProcStat struct {
	PID         int32
	Name        string
	CPU         float64
	Memory      uint64
	RamPercent  float64
	RunningTime time.Duration
}
