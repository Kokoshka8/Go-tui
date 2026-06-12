package system

import (
	"context"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/shirou/gopsutil/v4/cpu"
)

type CPUMsg struct {
	Total   float64
	PerCore []float64
	Err     error
}

type CPUService struct {
	interval time.Duration
}

func NewCPUService(interval time.Duration) *CPUService {
	return &CPUService{interval: interval}
}

func (s *CPUService) Name() string            { return "cpu" }
func (s *CPUService) Interval() time.Duration { return s.interval }

func (s *CPUService) Fetch(ctx context.Context) tea.Msg {
	total, err := cpu.PercentWithContext(ctx, 0, false)
	if err != nil {
		return CPUMsg{Err: err}
	}
	perCore, err := cpu.PercentWithContext(ctx, 0, true)
	if err != nil {
		return CPUMsg{Err: err}
	}
	msg := CPUMsg{PerCore: perCore}
	if len(total) > 0 {
		msg.Total = total[0]
	}
	return msg
}
