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
	titles   map[int64]string
	uses     []store.Use // of the last usageDays
	links    []store.Link
	edges    []insight.Edge
	findings []insight.Finding

	loaded, reviewed bool // findings take longer, so they wait until they are needed
}

// analyze prepares the data of the current view, unless it is ready already.
func (m *model) analyze() error {
	if !m.data.loaded {
		if err := m.load(); err != nil {
			return err
		}
	}
	if m.view == viewReview && !m.data.reviewed {
		m.data.findings, m.data.reviewed = insight.Review(m.data.memories, m.data.links), true
	}
	return nil
}

func (m *model) load() error {
	all, err := m.st.Search(store.Query{Replaced: true, Limit: 1 << 30})
	if err != nil {
		return err
	}
	a := analysis{loaded: true, titles: map[int64]string{}}
	for _, r := range all {
		a.memories = append(a.memories, r.Memory)
		a.titles[r.ID] = r.Title
	}
	if a.links, err = m.st.Links(); err != nil {
		return err
	}
	if a.uses, err = m.st.Uses(m.now().AddDate(0, 0, -usageDays+1).Truncate(time.Hour)); err != nil {
		return err
	}
	a.edges = insight.Edges(a.memories, a.links)
	m.data = a
	return nil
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
		if title := m.data.titles[id]; title != "" {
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
	other := fmt.Sprintf("#%d %s", f.Other, plain(m.data.titles[f.Other]))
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
		says := []string{fg(t.surface).Bold(true).Render(ansi.Truncate(m.msg.AllGood, m.width-2, "…"))}
		lines := t.calm(says, m.phase, m.current, m.width-2, height-2)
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
			bar+fg(c).Bold(true).Render(name)+"  "+style.Render(fmt.Sprintf("#%d %s", f.ID, plain(m.data.titles[f.ID]))),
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
