package widgets

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/lucasb-eyer/go-colorful"
)

// Widget is the contract each panel implements. The root model composes
// widgets, forwards every Msg to each one, and lays out their views.
type Widget interface {
	Name() string
	Update(tea.Msg)
	SetSize(width, height int)
	SetFocused(focused bool)
	View() string
}

// Palette from github.com/Kokoshka8/etherlight (night-sky theme).
var (
	colText     = lipgloss.Color("#eef0ff")
	colMuted    = lipgloss.Color("#7c7e9b")
	colLavender = lipgloss.Color("#b8a8ff")
	colCyan     = lipgloss.Color("#7fd8ff")
	colBlush    = lipgloss.Color("#ff9ec6")
	colMint     = lipgloss.Color("#8fe8c0")
	colGlass    = lipgloss.Color("#161434")
	colBorder   = lipgloss.Color("#3b3868")
	colTrack    = lipgloss.Color("#2a2947")

	borderStyle      = lipgloss.NewStyle().Foreground(colBorder)
	borderFocusStyle = lipgloss.NewStyle().Foreground(colLavender)
	titleStyle       = lipgloss.NewStyle().Bold(true).Foreground(colText)
	titleFocusStyle  = lipgloss.NewStyle().Bold(true).Foreground(colLavender)

	errStyle   = lipgloss.NewStyle().Foreground(colBlush)
	dimStyle   = lipgloss.NewStyle().Foreground(colMuted)
	trackStyle = lipgloss.NewStyle().Foreground(colTrack)

	mintStyle     = lipgloss.NewStyle().Foreground(colMint)
	lavenderStyle = lipgloss.NewStyle().Foreground(colLavender)
	blushStyle    = lipgloss.NewStyle().Foreground(colBlush)
	cyanStyle     = lipgloss.NewStyle().Foreground(colCyan)
)

// gradient stops for gauge fills: cyan → lavender → blush, the same
// sweep etherlight uses for its aurora/progress accents.
var gradStops = []colorful.Color{
	mustHex("#7fd8ff"),
	mustHex("#b8a8ff"),
	mustHex("#ff9ec6"),
}

func mustHex(s string) colorful.Color {
	c, err := colorful.Hex(s)
	if err != nil {
		panic(err)
	}
	return c
}

func gradColor(t float64) lipgloss.Color {
	if t < 0 {
		t = 0
	}
	if t > 1 {
		t = 1
	}
	seg := t * float64(len(gradStops)-1)
	i := int(seg)
	if i >= len(gradStops)-1 {
		i = len(gradStops) - 2
	}
	return lipgloss.Color(gradStops[i].BlendLuv(gradStops[i+1], seg-float64(i)).Hex())
}

// panel holds the state shared by every widget: size, focus, and the
// bordered frame rendering.
type panel struct {
	title   string
	width   int
	height  int
	focused bool
}

func (p *panel) SetSize(width, height int) { p.width, p.height = width, height }
func (p *panel) SetFocused(focused bool)   { p.focused = focused }

func (p *panel) innerWidth() int { return p.width - 4 }

// frame draws a rounded border with the title embedded in the top edge:
//
//	╭─ Title ───────╮
//	│ content       │
//	╰───────────────╯
func (p *panel) frame(content string) string {
	if p.width < 8 || p.height < 3 {
		return ""
	}
	bs, ts := borderStyle, titleStyle
	title := p.title
	if p.focused {
		bs, ts = borderFocusStyle, titleFocusStyle
		title = "✦ " + title
	}
	innerW := p.innerWidth()

	title = truncate(title, innerW-2)
	dashes := p.width - lipgloss.Width(title) - 6
	if dashes < 0 {
		dashes = 0
	}
	var b strings.Builder
	b.WriteString(bs.Render("╭─") + ts.Render(" "+title+" ") +
		bs.Render(strings.Repeat("─", dashes)+"─╮"))

	lines := strings.Split(content, "\n")
	innerH := p.height - 2
	for i := 0; i < innerH; i++ {
		line := ""
		if i < len(lines) {
			line = truncate(lines[i], innerW)
		}
		pad := innerW - lipgloss.Width(line)
		b.WriteString("\n" + bs.Render("│") + " " + line +
			strings.Repeat(" ", pad) + " " + bs.Render("│"))
	}
	b.WriteString("\n" + bs.Render("╰"+strings.Repeat("─", p.width-2)+"╯"))
	return b.String()
}

func truncate(s string, w int) string {
	if w <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= w {
		return s
	}
	return lipgloss.NewStyle().MaxWidth(w).Render(s)
}

// loadStyle colors a value by pressure: mint when calm, lavender when
// busy, blush when hot.
func loadStyle(percent float64) lipgloss.Style {
	switch {
	case percent >= 80:
		return blushStyle
	case percent >= 50:
		return lavenderStyle
	default:
		return mintStyle
	}
}

// gauge renders a labeled percentage bar fitting in width w. The fill
// sweeps the cyan→lavender→blush gradient across the bar's length.
func gauge(label string, percent float64, w int) string {
	style := loadStyle(percent)
	pctText := style.Render(fmt.Sprintf("%5.1f%%", percent))
	barW := w - lipgloss.Width(label) - 8
	if barW < 3 {
		return fmt.Sprintf("%s %s", dimStyle.Render(label), pctText)
	}
	filled := int(percent/100*float64(barW) + 0.5)
	if filled > barW {
		filled = barW
	}
	if filled < 0 {
		filled = 0
	}
	var bar strings.Builder
	for j := 0; j < filled; j++ {
		t := 0.0
		if barW > 1 {
			t = float64(j) / float64(barW-1)
		}
		bar.WriteString(lipgloss.NewStyle().Foreground(gradColor(t)).Render("█"))
	}
	bar.WriteString(trackStyle.Render(strings.Repeat("░", barW-filled)))
	return fmt.Sprintf("%s %s %s", dimStyle.Render(label), bar.String(), pctText)
}

// divider renders a faint horizontal rule of width w.
func divider(w int) string {
	if w < 1 {
		return ""
	}
	return trackStyle.Render(strings.Repeat("╌", w))
}

func loading() string {
	return dimStyle.Render("✦ loading")
}

func errLine(err error, w int) string {
	return errStyle.Render(truncate("✗ "+err.Error(), w))
}

func humanBytes(b float64) string {
	const unit = 1024.0
	units := []string{"B", "KiB", "MiB", "GiB", "TiB"}
	i := 0
	for b >= unit && i < len(units)-1 {
		b /= unit
		i++
	}
	return fmt.Sprintf("%.1f %s", b, units[i])
}
