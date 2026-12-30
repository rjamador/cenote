package tui

import (
	"cmp"
	"fmt"
	"image/color"
	"slices"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/rjamador/cenote/internal/insight"
	"github.com/rjamador/cenote/internal/store"
)

// usageDays is the period of the numbers about agents.
const usageDays = 30

// analysis is what the views other than the list need to know.
type analysis struct {
	memories []store.Memory // all, also the replaced ones
	uses     []store.Use    // of the last usageDays
	findings []insight.Finding
	links    []store.Link
}

func (m *model) analyze() error {
	all, err := m.st.Search(store.Query{Replaced: true, Limit: 1 << 30})
	if err != nil {
		return err
	}
	var a analysis
	for _, r := range all {
		a.memories = append(a.memories, r.Memory)
	}
	if a.links, err = m.st.Links(); err != nil {
		return err
	}
	if a.uses, err = m.st.Uses(m.now().AddDate(0, 0, -usageDays+1).Truncate(time.Hour)); err != nil {
		return err
	}
	a.findings = insight.Review(a.memories, a.links)
	m.data = a
	return nil
}

func (a *analysis) title(id int64) string {
	for _, n := range a.memories {
		if n.ID == id {
			return n.Title
		}
	}
	return ""
}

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

func day(t time.Time) time.Time {
	y, mo, d := t.Date()
	return time.Date(y, mo, d, 0, 0, 0, 0, time.UTC)
}

// calendar draws one square for each day, darker the fewer memories it saw.
func (m *model) calendar(width int) []string {
	t := m.th
	count := map[time.Time]int{}
	most := 0
	for _, n := range m.data.memories {
		d := day(n.Created.In(m.now().Location()))
		count[d]++
		most = max(most, count[d])
	}
	today := day(m.now())
	weeks := max(min(width/2, 53), 1)
	monday := today.AddDate(0, 0, -(int(today.Weekday())+6)%7)
	start := monday.AddDate(0, 0, -7*(weeks-1))
	months := strings.Fields(m.msg.Months)

	header := []rune(strings.Repeat(" ", weeks*2))
	next := 0
	for w := range weeks {
		first := start.AddDate(0, 0, 7*w)
		if first.Day() <= 7 && w*2 >= next && w*2+3 <= len(header) {
			copy(header[w*2:], []rune(months[first.Month()-1]))
			next = w*2 + 4
		}
	}
	levels := lipgloss.Blend1D(4, t.deep, t.mid, t.surface)
	out := []string{fg(t.dim).Render(string(header))}
	for weekday := range 7 {
		var b strings.Builder
		for w := range weeks {
			d := start.AddDate(0, 0, 7*w+weekday)
			switch n := count[d]; {
			case d.After(today):
				b.WriteString("  ")
			case n == 0:
				b.WriteString(fg(t.deep).Render("·") + " ")
			default:
				level := 3
				if most > 1 {
					level = min((n-1)*4/(most-1), 3)
				}
				b.WriteString(fg(levels[level]).Render("■") + " ")
			}
		}
		out = append(out, b.String())
	}
	return out
}

// block is a box that is as tall as its content.
type block struct {
	title string
	lines []string
}

// row draws blocks side by side, all as tall as the tallest.
func (m *model) row(width int, blocks ...block) []string {
	tallest := 0
	for _, b := range blocks {
		tallest = max(tallest, len(b.lines))
	}
	var parts []string
	for i, b := range blocks {
		w := width / len(blocks)
		if i == len(blocks)-1 {
			w = width - w*(len(blocks)-1)
		}
		var lines []string
		for _, l := range b.lines {
			lines = append(lines, " "+l)
		}
		parts = append(parts, pane(b.title, "", lines, w, tallest+2, m.th.deep, m.th.water))
	}
	return strings.Split(lipgloss.JoinHorizontal(lipgloss.Top, parts...), "\n")
}

// page builds the whole overview. It may be taller than the window.
func (m *model) page(width int) []string {
	t, s := m.th, m.msg
	across := 1
	if width >= wideFrom {
		across = 2
	}
	inner := width/across - 4

	stored, perProject, tokensOf, perAuthor, perTag := 0, map[string]int{}, map[string]int{}, map[string]int{}, map[string]int{}
	var heavy []amount
	for _, n := range m.data.memories {
		if n.ReplacedBy != 0 {
			continue
		}
		size := insight.Tokens(n.Content)
		stored += size
		p := cmp.Or(insight.Project(n), s.NoProject)
		perProject[p]++
		tokensOf[p] += size
		perAuthor[cmp.Or(n.Author, "?")]++
		for _, tag := range n.Tags[min(len(n.Tags), 1):] {
			perTag[tag]++
		}
		heavy = append(heavy, amount{name: fmt.Sprintf("#%d %s", n.ID, n.Title), value: size, note: "≈" + short(size)})
	}
	sent, reads, daily, perClient, perMemory, missed := 0, 0, make([]int, usageDays), map[string]int{}, map[int64]int{}, map[string]int{}
	today := day(m.now())
	for _, u := range m.data.uses {
		sent += u.Tokens
		perClient[u.Client] += u.Tokens
		if ago := int(today.Sub(day(u.At.In(m.now().Location()))).Hours() / 24); ago >= 0 && ago < usageDays {
			daily[usageDays-1-ago] += u.Tokens
		}
		switch {
		case u.Tool == "read":
			reads++
			perMemory[u.Memory]++
		case u.Tool == "search" && u.Results == 0 && u.Query != "":
			missed[u.Query]++
		}
	}

	// The numbers on top.
	tiles := []struct {
		value, label string
		color        color.Color
	}{
		{fmt.Sprint(m.current), s.Memories, t.surface},
		{"≈" + short(stored), s.TokensStored, t.water},
		{"≈" + short(sent), s.TokensSent, t.water},
		{fmt.Sprint(reads), s.Reads, t.mid},
		{"≈" + short(m.sessionTokens), s.TokensSession, t.mid},
	}
	perRow := 5
	if width < wideFrom {
		perRow = 2
	}
	var out []string
	for i := 0; i < len(tiles); i += perRow {
		var blocks []block
		for _, tile := range tiles[i:min(i+perRow, len(tiles))] {
			blocks = append(blocks, block{"", []string{fg(tile.color).Bold(true).Render(tile.value), fg(t.dim).Render(tile.label)}})
		}
		out = append(out, m.row(width, blocks...)...)
	}
	out = append(out, m.row(width, block{s.Saved52, m.calendar(width - 4)})...)

	nothing := func(msg string) []string {
		return strings.Split(fg(t.dim).Render(ansi.Wrap(msg, max(inner, 1), "")), "\n")
	}
	projects := ranking(perProject, 8)
	for i, p := range projects {
		projects[i].note = fmt.Sprintf("%d · ≈%s", p.value, short(tokensOf[p.name]))
	}
	blocks := []block{{s.Projects, t.bars(projects, inner)}}

	perDay := nothing(s.NoUse)
	if len(m.data.uses) > 0 {
		perDay = append(t.columns(daily, inner, 5), "")
		clients := ranking(perClient, 3)
		for i, c := range clients {
			clients[i].note = "≈" + short(c.value)
		}
		perDay = append(perDay, t.bars(clients, inner)...)
	}
	blocks = append(blocks, block{s.TokensPerDay, perDay})

	slices.SortStableFunc(heavy, func(a, b amount) int { return cmp.Compare(b.value, a.value) })
	blocks = append(blocks, block{s.Heaviest, t.bars(heavy[:min(len(heavy), 6)], inner)})

	var read []amount
	for id, n := range perMemory {
		if title := m.data.title(id); title != "" {
			read = append(read, amount{fmt.Sprintf("#%d %s", id, title), n, fmt.Sprintf("%d×", n)})
		}
	}
	slices.SortFunc(read, func(a, b amount) int { return cmp.Or(cmp.Compare(b.value, a.value), cmp.Compare(a.name, b.name)) })
	mostRead := nothing(s.NoUse)
	if len(read) > 0 {
		mostRead = t.bars(read[:min(len(read), 6)], inner)
	}
	blocks = append(blocks, block{s.MostRead, mostRead})

	authors := ranking(perAuthor, 6)
	for i, a := range authors {
		authors[i].note = fmt.Sprint(a.value)
	}
	blocks = append(blocks, block{s.WrittenBy, t.bars(authors, inner)})

	failed := nothing(s.NoMissed)
	if len(missed) > 0 {
		failed = nil
		for _, q := range ranking(missed, 6) {
			failed = append(failed, spread(fg(t.text).Render(plain(q.name)), fg(t.dim).Render(fmt.Sprintf(" %d×", q.value)), inner))
		}
	}
	blocks = append(blocks, block{s.Missed, failed})

	for i := 0; i < len(blocks); i += across {
		out = append(out, m.row(width, blocks[i:min(i+across, len(blocks))]...)...)
	}

	var tags []string
	line := ""
	for _, tag := range ranking(perTag, 30) {
		next := fg(t.code).Render(plain(tag.name)) + fg(t.dim).Render(fmt.Sprintf(" %d", tag.value))
		if line != "" && ansi.StringWidth(line+next)+3 > width-4 {
			tags, line = append(tags, line), ""
		}
		if line != "" {
			line += "   "
		}
		line += next
	}
	return append(out, m.row(width, block{s.Topics, append(tags, line)})...)
}

func (m *model) drawStats() string {
	page := m.page(m.width)
	height := m.pageHeight()
	m.pageScroll = max(min(m.pageScroll, len(page)-height), 0)
	page = page[m.pageScroll:min(m.pageScroll+height, len(page))]
	for len(page) < height {
		page = append(page, strings.Repeat(" ", m.width))
	}
	return strings.Join(page, "\n")
}

func (m *model) statsKey(key string) {
	height := m.pageHeight()
	switch key {
	case "up", "k":
		m.pageScroll--
	case "down", "j":
		m.pageScroll++
	case "pgup", "b":
		m.pageScroll -= height
	case "pgdown", "space":
		m.pageScroll += height
	case "g", "home":
		m.pageScroll = 0
	case "G", "end":
		m.pageScroll = 1 << 20
	}
	m.pageScroll = max(min(m.pageScroll, len(m.page(m.width))-height), 0)
}

func (m *model) problem(f insight.Finding) (name, detail string, c color.Color) {
	t, s := m.th, m.msg
	other := fmt.Sprintf("#%d %s", f.Other, plain(m.data.title(f.Other)))
	switch f.Problem {
	case insight.Secret:
		return s.ProblemSecret, s.AdviceSecret, t.alert
	case insight.Conflict:
		return s.ProblemConflict, other, t.alert
	case insight.Duplicate:
		return s.ProblemDuplicate, other, t.water
	case insight.Heavy:
		return s.ProblemHeavy, fmt.Sprintf(s.AboutTokens, short(f.Tokens)), t.water
	}
	return s.ProblemUntagged, s.AdviceUntagged, t.dim
}

func (m *model) drawReview() string {
	t, height := m.th, m.pageHeight()
	found := m.data.findings
	if len(found) == 0 {
		lines := center([]string{
			fg(t.surface).Bold(true).Render(ansi.Truncate(m.msg.AllGood, m.width-2, "…")),
		}, m.width-2, height-2)
		return pane(m.msg.TabReview, "", lines, m.width, height, t.mid, t.water)
	}
	rows := max((height-2)/3, 1)
	m.reviewed = max(min(m.reviewed, len(found)-1), 0)
	top := max(min(m.reviewed-rows/2, len(found)-rows), 0)
	var lines []string
	for i := top; i < min(top+rows, len(found)); i++ {
		f := found[i]
		name, detail, c := m.problem(f)
		bar, style := "  ", fg(t.text)
		if i == m.reviewed {
			bar, style = fg(t.surface).Render("▌ "), fg(t.surface).Bold(true)
		}
		lines = append(lines,
			bar+fg(c).Bold(true).Render(name)+"  "+style.Render(fmt.Sprintf("#%d %s", f.ID, plain(m.data.title(f.ID)))),
			bar+fg(t.dim).Render(detail), "")
	}
	return pane(m.msg.TabReview, fmt.Sprintf("%d/%d", m.reviewed+1, len(found)), lines, m.width, height, t.mid, t.water)
}

func (m *model) reviewKey(key string) {
	last := max(len(m.data.findings)-1, 0)
	switch key {
	case "up", "k":
		m.reviewed = max(m.reviewed-1, 0)
	case "down", "j":
		m.reviewed = min(m.reviewed+1, last)
	case "g", "home":
		m.reviewed = 0
	case "G", "end":
		m.reviewed = last
	case "enter":
		if m.reviewed < len(m.data.findings) {
			m.open(m.data.findings[m.reviewed].ID)
		}
	}
}
