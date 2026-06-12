package system

import (
	"context"
	"sync"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/shirou/gopsutil/v4/net"
)

type NetMsg struct {
	UpBytesPerSec   float64
	DownBytesPerSec float64
	Err             error
}

type NetService struct {
	interval time.Duration

	mu       sync.Mutex
	lastSent uint64
	lastRecv uint64
	lastAt   time.Time
}

func NewNetService(interval time.Duration) *NetService {
	return &NetService{interval: interval}
}

func (s *NetService) Name() string            { return "net" }
func (s *NetService) Interval() time.Duration { return s.interval }

func (s *NetService) Fetch(ctx context.Context) tea.Msg {
	counters, err := net.IOCountersWithContext(ctx, false)
	if err != nil {
		return NetMsg{Err: err}
	}
	if len(counters) == 0 {
		return NetMsg{}
	}
	sent, recv := counters[0].BytesSent, counters[0].BytesRecv
	now := time.Now()

	s.mu.Lock()
	defer s.mu.Unlock()
	var msg NetMsg
	if !s.lastAt.IsZero() {
		elapsed := now.Sub(s.lastAt).Seconds()
		if elapsed > 0 && sent >= s.lastSent && recv >= s.lastRecv {
			msg.UpBytesPerSec = float64(sent-s.lastSent) / elapsed
			msg.DownBytesPerSec = float64(recv-s.lastRecv) / elapsed
		}
	}
	s.lastSent, s.lastRecv, s.lastAt = sent, recv, now
	return msg
}
