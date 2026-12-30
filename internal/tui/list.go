package tui

import (
	"fmt"
	"image/color"
	"regexp"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/rjamador/cenote/internal/insight"
	"github.com/rjamador/cenote/internal/store"
	"github.com/rjamador/cenote/internal/text"
)

// wide says if the list and the reader are shown side by side.
func (m *model) wide() bool { return m.width >= wideFrom && !m.empty() }

func (m *model) paneHeight() int { return m.height - 6 } // header, waves, search box, help

func (m *model) listWidth() int {
	if m.wide() {
		return m.width * 2 / 5
	}
	return m.width
}

func (m *model) readerWidth() int {
	if m.wide() {
		return m.width - m.listWidth()
	}
	return m.width
}

// rowHeight leaves air between memories when there is room for it.
func (m *model) rowHeight() int {
	if m.paneHeight() >= 20 {
		return 3
	}
	return 2
}

func (m *model) rows() int { return max((m.paneHeight()-2)/m.rowHeight(), 1) }

func (m *model) drawSearch() string {
	t := m.th
	border, icon := t.deep, t.dim
	if m.focus == onSearch {
		border, icon = t.surface, t.surface
	}
	line := fg(icon).Render(" ❯ ") + m.input.View()
	return pane("", "", []string{line}, m.width, 3, border, t.dim)
}

func (m *model) drawList() string {
	t := m.th
	width, height := m.listWidth(), m.paneHeight()
	title := m.msg.List
	if m.input.Value() != "" {
		title = m.msg.Results
	}
	border := t.mid
	if m.focus == onReader {
		border = t.deep
	}
	if len(m.items) == 0 {
		return pane(title, "", m.drawEmpty(width-2, height-2), width, height, border, t.water)
	}
	var lines []string
	depth := t.depth(m.rows())
	for slot := range m.rows() {
		i := m.top + slot
		if i >= len(m.items) {
			break
		}
		lines = append(lines, m.drawRow(&m.items[i], i == m.selected, depth[slot], width-2)...)
	}
	return pane(title, fmt.Sprintf("%d/%d", m.selected+1, len(m.items)), lines, width, height, border, t.water)
}

func (m *model) drawRow(r *store.Result, selected bool, depth color.Color, width int) []string {
	t := m.th
	base := lipgloss.NewStyle()
	bar, title := base.Foreground(depth).Render("│"), base.Foreground(t.text)
	if selected {
		base = base.Background(t.selected)
		bar = base.Foreground(t.surface).Render("▌")
		title = base.Foreground(t.surface).Bold(true)
	}
	if r.ReplacedBy != 0 {
		title = title.Foreground(t.dim).Strikethrough(true)
	}
	line := func(s string) string {
		s = ansi.Truncate(s, width-3, "…")
		return bar + base.Render(" ") + s + base.Render(strings.Repeat(" ", width-2-ansi.StringWidth(s)))
	}

	when := age(m.now().Sub(r.Updated))
	if when == "" {
		when = m.msg.Now
	}
	meta := base.Foreground(t.water).Render(fmt.Sprintf("#%d", r.ID)) + base.Foreground(t.dim).Render(" · "+when)
	if r.ReplacedBy != 0 {
		meta += base.Foreground(t.alert).Render(fmt.Sprintf(" → #%d", r.ReplacedBy))
	}
	if len(r.Tags) > 0 {
		meta += base.Foreground(t.dim).Render(" · ") + base.Foreground(t.code).Render(plain(strings.Join(r.Tags, " ")))
	}
	lines := []string{line(title.Render(plain(r.Title))), line(meta)}
	if m.rowHeight() == 3 {
		lines = append(lines, "")
	}
	return lines
}

// drawEmpty draws a cenote seen from the side.
func (m *model) drawEmpty(width, height int) []string {
	t := m.th
	if !m.empty() {
		return center([]string{fg(t.dim).Render(ansi.Truncate(m.msg.NotFound, width, "…"))}, width, height)
	}
	var lines []string
	hint := strings.Split(ansi.Wrap(m.msg.EmptyHint, max(width-4, 1), ""), "\n")
	if size := 7; height >= len(hint)+size+4 {
		for i, c := range t.depth(size) {
			lines = append(lines, fg(c).Render(strings.Repeat("█", max(min(width-4, 28)-i*4, 2))))
		}
		lines = append(lines, "")
	}
	lines = append(lines, fg(t.surface).Bold(true).Render(m.msg.EmptyTitle), "")
	for _, l := range hint {
		lines = append(lines, fg(t.dim).Render(l))
	}
	return center(lines, width, height)
}

// read prepares a memory for the reader.
func (m *model) read(r *store.Result, width int) []string {
	return m.th.memory(&r.Memory, m.msg, m.now(), highlighter(store.ParseQuery(m.input.Value()).Text), width)
}

// memory draws a whole memory: title, details and text.
func (t theme) memory(r *store.Memory, msg *text.Messages, now time.Time, marks *regexp.Regexp, width int) []string {
	var out []string
	for l := range strings.SplitSeq(ansi.Wrap(plain(r.Title), max(width, 1), ""), "\n") {
		out = append(out, t.paint(l, fg(t.surface).Bold(true), marks))
	}
	when := age(now.Sub(r.Updated))
	if when == "" {
		when = msg.Now
	} else {
		when = fmt.Sprintf(msg.Updated, when)
	}
	meta := when
	if r.Author != "" {
		meta = plain(r.Author) + " · " + when
	}
	meta += " · " + fmt.Sprintf(msg.AboutTokens, short(insight.Tokens(r.Content)))
	out = append(out, fg(t.dim).Render(ansi.Truncate(meta, max(width, 1), "…")))
	if r.ReplacedBy != 0 {
		out = append(out, fg(t.alert).Render("→ "+fmt.Sprintf(msg.ReplacedBy, r.ReplacedBy)))
	}
	if len(r.Tags) > 0 {
		chip := lipgloss.NewStyle().Foreground(t.surface).Background(t.selected)
		line := ""
		for _, tag := range r.Tags {
			next := chip.Render(" " + plain(tag) + " ")
			if line != "" && ansi.StringWidth(line+next)+1 > width {
				out, line = append(out, line), ""
			}
			if line != "" {
				line += " "
			}
			line += next
		}
		out = append(out, line)
	}
	out = append(out, t.gradient(strings.Repeat("─", max(width, 1)), lipgloss.NewStyle(), t.water, t.deep), "")
	return append(out, t.markdown(r.Content, width, marks)...)
}

func (m *model) drawReader() string {
	t := m.th
	width, height := m.readerWidth(), m.paneHeight()
	border := t.deep
	if m.focus == onReader {
		border = t.surface
	}
	r := m.item()
	if r == nil {
		return pane("", "", nil, width, height, border, t.water)
	}
	var lines []string
	end := min(m.scroll+height-2, len(m.body))
	for _, l := range m.body[m.scroll:end] {
		lines = append(lines, " "+l)
	}
	footer := ""
	if len(m.body) > height-2 {
		footer = fmt.Sprintf("%d%%", end*100/len(m.body))
	}
	return pane(fmt.Sprintf("#%d", r.ID), footer, lines, width, height, border, t.water)
}
