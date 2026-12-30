package tui

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
)

// theme is the palette: water, from the lit surface to the dark bottom.
type theme struct {
	surface, water, mid, deep color.Color
	selected                  color.Color // background of the selected row
	text, dim, code, alert    color.Color
	projects                  []color.Color // as many as symbols
	flat                      bool          // the terminal has no colors, so pictures make no sense
}

func newTheme(dark bool) theme {
	pick := lipgloss.LightDark(dark)
	c := func(light, dark string) color.Color { return pick(lipgloss.Color(light), lipgloss.Color(dark)) }
	return theme{
		surface:  c("#0369A1", "#7DE3F4"),
		water:    c("#0284C7", "#38BDF8"),
		mid:      c("#2563EB", "#3B82F6"),
		deep:     c("#9DB8E8", "#3558B8"),
		selected: c("#DCEBFF", "#12305C"),
		text:     c("#14233D", "#DCE9FA"),
		dim:      c("#5B6F91", "#7C93B8"),
		code:     c("#0F5E9C", "#9CCBF5"),
		alert:    c("#C2334D", "#FF8FA3"),
		projects: []color.Color{
			c("#0284C7", "#7DE3F4"), c("#4F46E5", "#8B9DFF"), c("#0F766E", "#2DD4BF"), c("#7C3AED", "#B79CFF"),
			c("#1D4ED8", "#4C8DFF"), c("#047857", "#6EE7B7"), c("#A21CAF", "#E0A8FF"), c("#475569", "#A9BCD8"),
		},
	}
}

func fg(c color.Color) lipgloss.Style { return lipgloss.NewStyle().Foreground(c) }

// depth returns n colors that go from the surface to the bottom.
func (t theme) depth(n int) []color.Color {
	return lipgloss.Blend1D(max(n, 2), t.surface, t.mid, t.deep)
}

// gradient colors a text from left to right.
func (t theme) gradient(s string, style lipgloss.Style, stops ...color.Color) string {
	runes := []rune(s)
	colors := lipgloss.Blend1D(max(len(runes), 2), stops...)
	var b strings.Builder
	for i, r := range runes {
		b.WriteString(style.Foreground(colors[i]).Render(string(r)))
	}
	return b.String()
}

// waves draws the water surface. It drifts as phase grows.
func (t theme) waves(width, phase int) string {
	crest := []rune("▁▁▂▃▄▄▃▂")
	line := make([]rune, max(width, 0))
	for i := range line {
		line[i] = crest[(i+phase)%len(crest)]
	}
	return t.gradient(string(line), lipgloss.NewStyle(), t.deep, t.water, t.surface, t.water, t.deep)
}
