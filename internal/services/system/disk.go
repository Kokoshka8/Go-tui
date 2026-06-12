package system

import (
	"context"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/shirou/gopsutil/v4/disk"
)

type DiskUsage struct {
	Mountpoint  string
	Total       uint64
	Used        uint64
	UsedPercent float64
}

type DiskMsg struct {
	Usages []DiskUsage
	Err    error
}

type DiskService struct {
	interval time.Duration
}

func NewDiskService(interval time.Duration) *DiskService {
	return &DiskService{interval: interval}
}

func (s *DiskService) Name() string            { return "disk" }
func (s *DiskService) Interval() time.Duration { return s.interval }

func (s *DiskService) Fetch(ctx context.Context) tea.Msg {
	parts, err := disk.PartitionsWithContext(ctx, false)
	if err != nil {
		return DiskMsg{Err: err}
	}
	var usages []DiskUsage
	for _, p := range parts {
		u, err := disk.UsageWithContext(ctx, p.Mountpoint)
		if err != nil || u.Total == 0 {
			continue
		}
		usages = append(usages, DiskUsage{
			Mountpoint:  p.Mountpoint,
			Total:       u.Total,
			Used:        u.Used,
			UsedPercent: u.UsedPercent,
		})
	}
	return DiskMsg{Usages: usages}
}
