package widgets

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Kokoshka8/Go-tui/internal/services/system"
)

type Disk struct {
	panel
	usages []system.DiskUsage
	err    error
	loaded bool
}

func NewDisk() *Disk {
	return &Disk{panel: panel{title: "Disk"}}
}

func (w *Disk) Name() string { return "disk" }

func (w *Disk) Update(msg tea.Msg) {
	if m, ok := msg.(system.DiskMsg); ok {
		w.err = m.Err
		if m.Err == nil {
			w.usages, w.loaded = m.Usages, true
		}
	}
}

func (w *Disk) View() string {
	innerW := w.innerWidth()
	var b strings.Builder
	switch {
	case w.err != nil:
		b.WriteString(errLine(w.err, innerW))
	case !w.loaded:
		b.WriteString(loading())
	default:
		for i, u := range w.usages {
			if i > 0 {
				b.WriteString("\n")
			}
			label := u.Mountpoint
			if len(label) > 14 {
				label = "…" + label[len(label)-13:]
			}
			b.WriteString(gauge(fmt.Sprintf("%-14s", label), u.UsedPercent, innerW))
			b.WriteString("\n" + dimStyle.Render(fmt.Sprintf("  %s of %s",
				humanBytes(float64(u.Used)), humanBytes(float64(u.Total)))))
		}
	}
	return w.frame(b.String())
}
