package widgets

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Kokoshka8/Go-tui/internal/services/system"
)

type Mem struct {
	panel
	total       uint64
	used        uint64
	usedPercent float64
	err         error
	loaded      bool
}

func NewMem() *Mem {
	return &Mem{panel: panel{title: "RAM"}}
}

func (w *Mem) Name() string { return "mem" }

func (w *Mem) Update(msg tea.Msg) {
	if m, ok := msg.(system.MemMsg); ok {
		w.err = m.Err
		if m.Err == nil {
			w.total, w.used, w.usedPercent, w.loaded = m.Total, m.Used, m.UsedPercent, true
		}
	}
}

func (w *Mem) View() string {
	innerW := w.innerWidth()
	var content string
	switch {
	case w.err != nil:
		content = errLine(w.err, innerW)
	case !w.loaded:
		content = loading()
	default:
		detail := fmt.Sprintf("%s of %s in use",
			humanBytes(float64(w.used)), humanBytes(float64(w.total)))
		free := dimStyle.Render(fmt.Sprintf("%s free",
			humanBytes(float64(w.total-w.used))))
		content = gauge("used", w.usedPercent, innerW) + "\n" +
			divider(innerW) + "\n" +
			loadStyle(w.usedPercent).Render(detail) + "\n" + free
	}
	return w.frame(content)
}
