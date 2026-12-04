package monitors

import (
	"context"
	"fmt"

	"github.com/shirou/gopsutil/v4/net"
)

type NETMonitor struct {
}

func (m *NETMonitor) Name() string {
	return "NET"
}

func (m *NETMonitor) Check(ctx context.Context) string {
	netSpeed, err := net.IOCountersWithContext(ctx, false)
	if err != nil && len(netSpeed) == 0 {
		return "N/A - " + err.Error()
	}

	value := fmt.Sprintf("Speed Byte Sent: %d | Speed Byte Received: %d", netSpeed[0].BytesSent, netSpeed[0].BytesRecv)
	return value
}
