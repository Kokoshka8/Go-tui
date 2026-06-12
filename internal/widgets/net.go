package widgets

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Kokoshka8/Go-tui/internal/services/system"
)

type Net struct {
	panel
	up     float64
	down   float64
	err    error
	loaded bool
}

func NewNet() *Net {
	return &Net{panel: panel{title: "Network"}}
}

func (w *Net) Name() string { return "net" }

func (w *Net) Update(msg tea.Msg) {
	if m, ok := msg.(system.NetMsg); ok {
		w.err = m.Err
		if m.Err == nil {
			w.up, w.down, w.loaded = m.UpBytesPerSec, m.DownBytesPerSec, true
		}
	}
}

func (w *Net) View() string {
	innerW := w.innerWidth()
	var content string
	switch {
	case w.err != nil:
		content = errLine(w.err, innerW)
	case !w.loaded:
		content = loading()
	default:
		content = mintStyle.Render("▲ up  ") +
			fmt.Sprintf("%12s/s", humanBytes(w.up)) + "\n" +
			cyanStyle.Render("▼ down") +
			fmt.Sprintf("%12s/s", humanBytes(w.down))
	}
	return w.frame(content)
}
