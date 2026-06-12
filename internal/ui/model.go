package ui

import (
	"context"
	"log/slog"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Kokoshka8/Go-tui/internal/config"
	"github.com/Kokoshka8/Go-tui/internal/services"
	"github.com/Kokoshka8/Go-tui/internal/services/system"
	"github.com/Kokoshka8/Go-tui/internal/widgets"
)

// tickMsg fires when a service's interval elapses; it carries the
// service name so only that service is re-fetched and re-armed.
type tickMsg struct {
	name string
}

type Model struct {
	ctx      context.Context
	cancel   context.CancelFunc
	services map[string]services.Service
	widgets  []widgets.Widget
	focus    int
	width    int
	height   int
}

func New(ctx context.Context, cancel context.CancelFunc, cfg config.Config) *Model {
	m := &Model{
		ctx:      ctx,
		cancel:   cancel,
		services: map[string]services.Service{},
	}

	type entry struct {
		service func(time.Duration) services.Service
		widget  func() widgets.Widget
	}
	available := []struct {
		name string
		entry
	}{
		{"cpu", entry{func(d time.Duration) services.Service { return system.NewCPUService(d) }, func() widgets.Widget { return widgets.NewCPU() }}},
		{"mem", entry{func(d time.Duration) services.Service { return system.NewMemService(d) }, func() widgets.Widget { return widgets.NewMem() }}},
		{"disk", entry{func(d time.Duration) services.Service { return system.NewDiskService(d) }, func() widgets.Widget { return widgets.NewDisk() }}},
		{"net", entry{func(d time.Duration) services.Service { return system.NewNetService(d) }, func() widgets.Widget { return widgets.NewNet() }}},
		{"procs", entry{func(d time.Duration) services.Service { return system.NewProcsService(d) }, func() widgets.Widget { return widgets.NewProcs() }}},
	}

	for _, a := range available {
		wc := cfg.Widget(a.name)
		if !wc.Enabled {
			slog.Info("widget disabled", "widget", a.name)
			continue
		}
		m.services[a.name] = a.service(wc.Interval)
		m.widgets = append(m.widgets, a.widget())
	}
	return m
}

func (m *Model) Init() tea.Cmd {
	var cmds []tea.Cmd
	for _, svc := range m.services {
		cmds = append(cmds, m.fetch(svc), m.tick(svc))
	}
	return tea.Batch(cmds...)
}

// fetch runs the service's Fetch off the Update loop (Bubble Tea runs
// each Cmd in its own goroutine) so Update never blocks.
func (m *Model) fetch(svc services.Service) tea.Cmd {
	ctx := m.ctx
	return func() tea.Msg {
		if ctx.Err() != nil {
			return nil
		}
		return svc.Fetch(ctx)
	}
}

func (m *Model) tick(svc services.Service) tea.Cmd {
	name := svc.Name()
	return tea.Tick(svc.Interval(), func(time.Time) tea.Msg {
		return tickMsg{name: name}
	})
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			slog.Info("quitting")
			m.cancel()
			return m, tea.Quit
		case "tab":
			if len(m.widgets) > 0 {
				m.focus = (m.focus + 1) % len(m.widgets)
			}
		}

	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.layout()

	case tickMsg:
		if svc, ok := m.services[msg.name]; ok {
			return m, tea.Batch(m.fetch(svc), m.tick(svc))
		}

	default:
		for _, w := range m.widgets {
			w.Update(msg)
		}
	}
	return m, nil
}

// layout assigns sizes: widgets flow into rows of up to three columns,
// or a single column on narrow terminals. The last line is the help bar.
func (m *Model) layout() {
	if m.width <= 0 || m.height <= 1 || len(m.widgets) == 0 {
		return
	}
	cols := 3
	if m.width < 90 {
		cols = 1
	}
	if cols > len(m.widgets) {
		cols = len(m.widgets)
	}
	rows := (len(m.widgets) + cols - 1) / cols
	availH := m.height - 1 // help bar
	rowH := availH / rows

	for i, w := range m.widgets {
		row := i / cols
		inRow := cols
		if row == rows-1 {
			inRow = len(m.widgets) - row*cols
		}
		gaps := inRow - 1
		colW := (m.width - gaps) / inRow
		// give leftover columns/rows the remainder
		h := rowH
		if row == rows-1 {
			h = availH - rowH*(rows-1)
		}
		cw := colW
		if i%cols == inRow-1 {
			cw = m.width - gaps - colW*(inRow-1)
		}
		w.SetSize(cw, h)
		w.SetFocused(i == m.focus)
	}
}

func (m *Model) View() string {
	if m.width == 0 {
		return "loading..."
	}
	m.layout()

	cols := 3
	if m.width < 90 {
		cols = 1
	}
	if cols > len(m.widgets) {
		cols = len(m.widgets)
	}

	var rowViews []string
	for i := 0; i < len(m.widgets); i += cols {
		end := i + cols
		if end > len(m.widgets) {
			end = len(m.widgets)
		}
		var panels []string
		for j, w := range m.widgets[i:end] {
			if j > 0 {
				panels = append(panels, " ")
			}
			panels = append(panels, w.View())
		}
		rowViews = append(rowViews, lipgloss.JoinHorizontal(lipgloss.Top, panels...))
	}
	rowViews = append(rowViews, helpBar(m.width))
	return lipgloss.JoinVertical(lipgloss.Left, rowViews...)
}
