package tui

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// short writes a number the way people say it: 950, 1.2k, 34k.
func short(n int) string {
	switch {
	case n < 1000:
		return fmt.Sprint(n)
	case n < 10_000:
		return strings.Replace(fmt.Sprintf("%.1fk", float64(n)/1000), ".0k", "k", 1)
	case n < 1_000_000:
		return fmt.Sprintf("%dk", n/1000)
	}
	return fmt.Sprintf("%.1fM", float64(n)/1e6)
}

// amount is a name with a number.
type amount struct {
	name  string
	value int
	note  string
}

func ranking(values map[string]int, limit int) []amount {
	var out []amount
	for name, v := range values {
		out = append(out, amount{name: name, value: v})
	}
	slices.SortFunc(out, func(a, b amount) int {
		return cmp.Or(cmp.Compare(b.value, a.value), cmp.Compare(a.name, b.name))
	})
	return out[:min(len(out), limit)]
}

// bars draws a horizontal chart. Its lines are as wide as asked.
func (t theme) bars(rows []amount, width int) []string {
	most, names, notes := 1, 0, 0
	for _, r := range rows {
		most = max(most, r.value)
		names = max(names, ansi.StringWidth(plain(r.name)))
		notes = max(notes, ansi.StringWidth(r.note))
	}
	names = min(names, max(width/3, 8))
	room := max(width-names-notes-2, 1)
	colors := lipgloss.Blend1D(max(room, 2), t.mid, t.surface)
	var out []string
	for _, r := range rows {
		length := max(r.value*room/most, 1)
		var bar strings.Builder
		for i := range length {
			bar.WriteString(fg(colors[i]).Render("━"))
		}
		out = append(out, fg(t.text).Render(fit(plain(r.name), names))+" "+fit(bar.String(), room)+" "+
			fg(t.dim).Render(strings.Repeat(" ", notes-ansi.StringWidth(r.note))+r.note))
	}
	return out
}

// columns draws a vertical chart of the given height.
func (t theme) columns(values []int, width, height int) []string {
	most := max(slices.Max(values), 1)
	each := max(width/len(values), 1)
	colors := lipgloss.Blend1D(max(height, 2), t.surface, t.mid)
	blocks := []rune(" ▁▂▃▄▅▆▇█")
	var out []string
	for row := range height {
		var b strings.Builder
		for _, v := range values {
			eighths := (v*height*8 + most - 1) / most // a small value is still seen
			level := max(min(eighths-(height-1-row)*8, 8), 0)
			b.WriteString(strings.Repeat(string(blocks[level]), max(each-1, 1)))
			if each > 1 {
				b.WriteByte(' ')
			}
		}
		out = append(out, fg(colors[row]).Render(b.String()))
	}
	return out
}
