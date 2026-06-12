package system

import (
	"context"
	"sort"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/shirou/gopsutil/v4/process"
)

type ProcInfo struct {
	PID        int32
	Name       string
	CPUPercent float64
}

type ProcsMsg struct {
	Top []ProcInfo
	Err error
}

type ProcsService struct {
	interval time.Duration
	topN     int
}

func NewProcsService(interval time.Duration) *ProcsService {
	return &ProcsService{interval: interval, topN: 5}
}

func (s *ProcsService) Name() string            { return "procs" }
func (s *ProcsService) Interval() time.Duration { return s.interval }

func (s *ProcsService) Fetch(ctx context.Context) tea.Msg {
	procs, err := process.ProcessesWithContext(ctx)
	if err != nil {
		return ProcsMsg{Err: err}
	}
	infos := make([]ProcInfo, 0, len(procs))
	for _, p := range procs {
		if ctx.Err() != nil {
			return ProcsMsg{Err: ctx.Err()}
		}
		pct, err := p.CPUPercentWithContext(ctx)
		if err != nil {
			continue
		}
		name, err := p.NameWithContext(ctx)
		if err != nil || name == "" {
			continue
		}
		infos = append(infos, ProcInfo{PID: p.Pid, Name: name, CPUPercent: pct})
	}
	sort.Slice(infos, func(i, j int) bool {
		return infos[i].CPUPercent > infos[j].CPUPercent
	})
	if len(infos) > s.topN {
		infos = infos[:s.topN]
	}
	return ProcsMsg{Top: infos}
}
