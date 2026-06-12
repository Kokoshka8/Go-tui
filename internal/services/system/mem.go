package system

import (
	"context"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/shirou/gopsutil/v4/mem"
)

type MemMsg struct {
	Total       uint64
	Used        uint64
	UsedPercent float64
	Err         error
}

type MemService struct {
	interval time.Duration
}

func NewMemService(interval time.Duration) *MemService {
	return &MemService{interval: interval}
}

func (s *MemService) Name() string            { return "mem" }
func (s *MemService) Interval() time.Duration { return s.interval }

func (s *MemService) Fetch(ctx context.Context) tea.Msg {
	vm, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return MemMsg{Err: err}
	}
	return MemMsg{Total: vm.Total, Used: vm.Used, UsedPercent: vm.UsedPercent}
}
