package widgets

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Kokoshka8/Go-tui/internal/services/system"
)

type Procs struct {
	panel
	top    []system.ProcInfo
	err    error
	loaded bool
}

func NewProcs() *Procs {
	return &Procs{panel: panel{title: "Top Processes"}}
}

func (w *Procs) Name() string { return "procs" }

func (w *Procs) Update(msg tea.Msg) {
	if m, ok := msg.(system.ProcsMsg); ok {
		w.err = m.Err
		if m.Err == nil {
			w.top, w.loaded = m.Top, true
		}
	}
}

func (w *Procs) View() string {
	innerW := w.innerWidth()
	var b strings.Builder
	switch {
	case w.err != nil:
		b.WriteString(errLine(w.err, innerW))
	case !w.loaded:
		b.WriteString(loading())
	default:
		b.WriteString(dimStyle.Render(fmt.Sprintf("%6s  %-7s %s", "CPU%", "PID", "NAME")))
		b.WriteString("\n" + divider(innerW))
		for _, p := range w.top {
			pct := loadStyle(p.CPUPercent).Render(fmt.Sprintf("%5.1f%%", p.CPUPercent))
			b.WriteString(fmt.Sprintf("\n %s  %s %s",
				pct, dimStyle.Render(fmt.Sprintf("%-7d", p.PID)), p.Name))
		}
	}
	return w.frame(b.String())
}
