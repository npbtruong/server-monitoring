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

func (m *NETMonitor) Check(ctx context.Context) (string, bool) {
	netSpeed, err := net.IOCountersWithContext(ctx, false)
	if err != nil && len(netSpeed) == 0 {
		return "N/A - " + err.Error(), false
	}

	value := fmt.Sprintf("Speed Sent: %d KB | Speed Received: %d KB", netSpeed[0].BytesSent/1024, netSpeed[0].BytesRecv/1024)
	return value, false
}
