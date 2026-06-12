package widgets

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Kokoshka8/Go-tui/internal/services/system"
)

type CPU struct {
	panel
	total   float64
	perCore []float64
	err     error
	loaded  bool
}

func NewCPU() *CPU {
	return &CPU{panel: panel{title: "CPU"}}
}

func (w *CPU) Name() string { return "cpu" }

func (w *CPU) Update(msg tea.Msg) {
	if m, ok := msg.(system.CPUMsg); ok {
		w.err = m.Err
		if m.Err == nil {
			w.total, w.perCore, w.loaded = m.Total, m.PerCore, true
		}
	}
}

func (w *CPU) View() string {
	innerW := w.innerWidth()
	var b strings.Builder
	switch {
	case w.err != nil:
		b.WriteString(errLine(w.err, innerW))
		if w.loaded {
			b.WriteString("\n" + dimStyle.Render("showing stale data"))
			b.WriteString("\n" + gauge("total", w.total, innerW))
		}
	case !w.loaded:
		b.WriteString(loading())
	default:
		b.WriteString(gauge("total  ", w.total, innerW))
		b.WriteString("\n" + divider(innerW))
		for i, pct := range w.perCore {
			b.WriteString("\n" + gauge(fmt.Sprintf("core %-2d", i), pct, innerW))
		}
	}
	return w.frame(b.String())
}
