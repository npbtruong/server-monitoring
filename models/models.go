package models

import "context"

//Interface chỉ là danh sách các method mà một kiểu phải có. Nó không có field nào
type Monitor interface {
	Name() string
	Check(ctx context.Context) string
}

type SystemStat struct {
	Name  string
	Value string
}
