// Package tui is the interface for people: a list of memories and a reader.
package tui

import (
	"fmt"
	"image/color"
	"os"
	"regexp"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/rjamador/cenote/internal/insight"
	"github.com/rjamador/cenote/internal/store"
	"github.com/rjamador/cenote/internal/text"
)

type view int

const (
	viewList view = iota
	viewGraph
	viewStats
	viewReview
)

type focus int

const (
	onList focus = iota
	onSearch
	onReader
)

const (
	listLimit = 500
	wideFrom  = 84 // columns needed to show the list and the reader together
	minWidth  = 36
	minHeight = 14
)

type tickMsg struct{}

type model struct {
	st  *store.Store
	msg *text.Messages
	now func() time.Time
	th  theme

	width, height int
	focus         focus
	input         textinput.Model
	replaced      bool // show replaced memories too

	items             []store.Result
	selected, top     int
	body              []string // the selected memory, ready to draw
	scroll            int
	current, outdated int
	changes           int64 // last store.ChangeCount
	phase             int   // of the waves

	view          view
	data          analysis // for the views other than the list
	graph         graph
	pageScroll    int // of the overview
	reviewed      int // selected finding
	sessionTokens int // what Cenote costs an agent in every session

	confirm int64 // memory waiting for a yes before it is deleted
	status  string
	failed  bool // status is an error
}

// Run shows the interface until the user quits. sessionTokens is what the MCP
// server costs an agent in every session.
func Run(st *store.Store, messages *text.Messages, sessionTokens int) error {
	m := newModel(st, messages)
	m.sessionTokens = sessionTokens
	_, err := tea.NewProgram(m).Run()
	return err
}

func newModel(st *store.Store, messages *text.Messages) *model {
	m := &model{st: st, msg: messages, now: time.Now, input: textinput.New()}
	m.input.Prompt = ""
	m.input.Placeholder = messages.SearchHint
	m.setTheme(true)
	m.reload()
	return m
}

func (m *model) setTheme(dark bool) {
	m.th = newTheme(dark)
	state := textinput.StyleState{Text: fg(m.th.text), Placeholder: fg(m.th.dim)}
	styles := textinput.DefaultStyles(dark)
	styles.Focused, styles.Blurred = state, state
	styles.Cursor.Color = m.th.surface
	m.input.SetStyles(styles)
}

func tick() tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return tickMsg{} })
}

func (m *model) Init() tea.Cmd { return tea.Batch(tea.RequestBackgroundColor, tick()) }

func (m *model) fail(err error) { m.status, m.failed = err.Error(), true }

func (m *model) say(format string, args ...any) {
	m.status, m.failed = fmt.Sprintf(format, args...), false
}

// reload reads the list again and keeps the same memory selected if it can.
func (m *model) reload() {
	var id int64
	if r := m.item(); r != nil {
		id = r.ID
	}
	var err error
	if m.changes, err = m.st.ChangeCount(); err != nil {
		m.fail(err)
		return
	}
	q := store.ParseQuery(m.input.Value())
	q.Replaced, q.Limit = m.replaced, listLimit
	items, err := m.st.Search(q)
	if err != nil {
		m.fail(err)
		return
	}
	m.items = items
	if m.current, m.outdated, err = m.st.Count(); err != nil {
		m.fail(err)
	}
	m.pick(id)
	m.refresh()
}

// refresh prepares the data of the current view.
func (m *model) refresh() {
	if m.view == viewList {
		return
	}
	if err := m.analyze(); err != nil {
		m.fail(err)
		return
	}
	if m.view != viewGraph {
		return
	}
	if m.selected >= mapLimit {
		m.move(0)
	}
	around := m.graph.focus
	m.graph = newGraph(m.items, m.data)
	if m.graph.index(around) >= 0 {
		m.graph.focus = around
	}
}

func (m *model) show(v view) {
	if m.empty() {
		return
	}
	m.view, m.focus = v, onList
	m.phase++
	m.refresh()
	m.arrange()
}

// open shows a memory in the reader, wherever it is.
func (m *model) open(id int64) {
	m.view, m.focus = viewList, onReader
	m.input.Reset()
	if r, err := m.st.Get(id); err != nil {
		m.fail(err)
		return
	} else if r.ReplacedBy != 0 {
		m.replaced = true
	}
	m.reload()
	m.pick(id)
	if r := m.item(); r == nil || r.ID != id { // older than the end of the list
		if r, err := m.st.Get(id); err == nil {
			m.items = append([]store.Result{{Memory: r}}, m.items...)
			m.pick(id)
		}
	}
}

// pick selects a memory by ID, or the nearest row if it is not in the list.
func (m *model) pick(id int64) {
	for i, r := range m.items {
		if r.ID == id {
			m.selected = i
			m.arrange()
			return
		}
	}
	m.scroll = 0
	m.arrange()
}

func (m *model) item() *store.Result {
	if m.selected < 0 || m.selected >= len(m.items) {
		return nil
	}
	return &m.items[m.selected]
}

func (m *model) move(to int) {
	to = max(min(to, len(m.items)-1), 0)
	if to != m.selected {
		m.phase++
		m.selected, m.scroll = to, 0
	}
	m.arrange()
}

func (m *model) empty() bool { return m.current+m.outdated == 0 }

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

// arrange brings everything that depends on the size and the selection up to
// date.
func (m *model) arrange() {
	m.selected = max(min(m.selected, len(m.items)-1), 0)
	m.top = max(min(m.top, m.selected, len(m.items)-m.rows()), 0)
	m.top = max(m.top, m.selected-m.rows()+1)
	m.input.SetWidth(max(m.width-8, 1))
	m.body = nil
	if r := m.item(); r != nil {
		m.body = m.read(r, m.readerWidth()-4)
	}
	m.scrollBy(0)
}

func (m *model) scrollBy(n int) {
	m.scroll = max(min(m.scroll+n, len(m.body)-(m.paneHeight()-2)), 0)
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.arrange()
		return m, nil
	case tea.BackgroundColorMsg:
		m.setTheme(msg.IsDark())
		m.arrange()
		return m, nil
	case tickMsg:
		// Agents may save memories while this is open.
		if n, err := m.st.ChangeCount(); err == nil && n != m.changes {
			m.phase++
			m.reload()
		}
		return m, tick()
	case editedMsg:
		m.edited(msg)
		return m, nil
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		m.status = ""
		if m.confirm != 0 {
			m.answer(msg.String())
			return m, nil
		}
		if m.focus == onSearch {
			return m, m.searchKey(msg)
		}
		return m, m.key(msg.String())
	}
	return m, m.typing(msg)
}

// typing passes a message to the search box and searches again if it changed.
func (m *model) typing(msg tea.Msg) tea.Cmd {
	before := m.input.Value()
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	if m.input.Value() != before {
		m.phase++
		m.items, m.selected, m.scroll = nil, 0, 0 // start at the best match
		m.reload()
	}
	return cmd
}

func (m *model) clearSearch() {
	if m.input.Value() == "" {
		return
	}
	m.input.Reset()
	m.reload()
}

func (m *model) searchKey(msg tea.KeyPressMsg) tea.Cmd {
	switch msg.String() {
	case "esc":
		m.clearSearch()
		m.leaveSearch()
	case "enter", "tab":
		m.leaveSearch()
	case "up":
		m.move(m.selected - 1)
	case "down":
		m.move(m.selected + 1)
	default:
		return m.typing(msg)
	}
	return nil
}

func (m *model) leaveSearch() {
	m.input.Blur()
	m.focus = onList
}

func (m *model) key(key string) tea.Cmd {
	switch key {
	case "q":
		return tea.Quit
	case "1":
		m.show(viewList)
		return nil
	case "2", "c":
		m.show(viewGraph)
		return nil
	case "3":
		m.show(viewStats)
		return nil
	case "4":
		m.show(viewReview)
		return nil
	case "/":
		m.view, m.focus = viewList, onSearch
		m.arrange()
		return m.input.Focus()
	case "n":
		return edit(0, m.msg.Template, true)
	case "r":
		m.replaced = !m.replaced
		m.reload()
		return nil
	case "esc":
		switch {
		case m.view == viewGraph && m.graph.focus != 0:
			m.graph.focus = 0
		case m.view != viewList:
			m.show(viewList)
		case m.focus == onReader:
			m.focus = onList
		default:
			m.clearSearch()
		}
		return nil
	}
	switch m.view {
	case viewGraph:
		m.graphKey(key)
		return nil
	case viewStats:
		m.statsKey(key)
		return nil
	case viewReview:
		m.reviewKey(key)
		return nil
	}

	r := m.item()
	if r == nil {
		return nil
	}
	switch key {
	case "e":
		return edit(r.ID, format(r.Memory), !strings.HasSuffix(r.Content, "\n"))
	case "d":
		m.confirm = r.ID
		return nil
	case "y":
		m.say("%s", m.msg.Copied)
		return tea.SetClipboard(r.Content)
	}

	page := max(m.paneHeight()-4, 1)
	if m.focus == onReader {
		switch key {
		case "up", "k":
			m.scrollBy(-1)
		case "down", "j":
			m.scrollBy(1)
		case "pgup", "b":
			m.scrollBy(-page)
		case "pgdown", "space":
			m.scrollBy(page)
		case "g", "home":
			m.scroll = 0
		case "G", "end":
			m.scrollBy(len(m.body))
		case "left", "h", "tab":
			m.focus = onList
		}
		return nil
	}
	switch key {
	case "up", "k":
		m.move(m.selected - 1)
	case "down", "j":
		m.move(m.selected + 1)
	case "pgup":
		m.move(m.selected - m.rows())
	case "pgdown", "space":
		m.move(m.selected + m.rows())
	case "g", "home":
		m.move(0)
	case "G", "end":
		m.move(len(m.items))
	case "enter", "right", "l", "tab":
		m.focus = onReader
	}
	return nil
}

func (m *model) answer(key string) {
	id := m.confirm
	m.confirm = 0
	if key != "y" && key != "s" { // yes, sí
		return
	}
	if err := m.st.Delete(id); err != nil {
		m.fail(err)
		return
	}
	m.focus = onList
	m.say(m.msg.Deleted, id)
	m.reload()
}

// edited saves what came back from the editor. If that fails, the file stays so
// that no text is lost.
func (m *model) edited(msg editedMsg) {
	keep := func(reason any) {
		m.status, m.failed = fmt.Sprintf(m.msg.EditorFailed, reason, msg.path), true
	}
	if msg.err != nil {
		keep(msg.err)
		return
	}
	data, err := os.ReadFile(msg.path)
	if err != nil {
		keep(err)
		return
	}
	edited := string(data)
	if msg.verbatim {
		edited = strings.TrimSuffix(edited, "\n") // editors add one
	}
	if edited == msg.original || msg.id == 0 && strings.TrimSpace(edited) == strings.TrimSpace(msg.original) {
		os.Remove(msg.path)
		m.say("%s", m.msg.Unchanged)
		return
	}
	m.view = viewList
	d, id := parse(edited), msg.id
	if strings.TrimSpace(d.Title) == "" || strings.TrimSpace(d.Content) == "" {
		keep(m.msg.NoContent)
		return
	}
	if id == 0 {
		id, _, err = m.st.Save(d, 0)
	} else {
		err = m.st.Update(id, d)
	}
	if err != nil {
		keep(err)
		return
	}
	os.Remove(msg.path)
	if msg.id == 0 {
		m.input.Reset() // the new memory may not match the search
	}
	m.reload()
	m.pick(id)
	m.say(m.msg.Saved, id)
}

func (m *model) View() tea.View {
	v := tea.NewView(m.draw())
	v.AltScreen = true
	v.WindowTitle = "cenote"
	return v
}

func (m *model) draw() string {
	if m.width == 0 {
		return ""
	}
	if m.width < minWidth || m.height < minHeight {
		return ansi.Truncate(m.msg.TooSmall, m.width, "")
	}
	var panes string
	switch m.view {
	case viewGraph:
		panes = m.drawGraph()
	case viewStats:
		panes = m.drawStats()
	case viewReview:
		panes = m.drawReview()
	}
	if panes != "" {
		return strings.Join([]string{m.drawHeader(), m.th.waves(m.width, m.phase), panes, m.drawHelp()}, "\n")
	}
	switch {
	case m.wide():
		panes = lipgloss.JoinHorizontal(lipgloss.Top, m.drawList(), m.drawReader())
	case m.focus == onReader:
		panes = m.drawReader()
	default:
		panes = m.drawList()
	}
	return strings.Join([]string{m.drawHeader(), m.th.waves(m.width, m.phase), m.drawSearch(), panes, m.drawHelp()}, "\n")
}

func (m *model) drawHeader() string {
	t := m.th
	noun := m.msg.Memories
	if m.current == 1 {
		noun = m.msg.Memory
	}
	right := fg(t.surface).Bold(true).Render(fmt.Sprint(m.current)) + fg(t.dim).Render(" "+noun)
	if m.outdated > 0 {
		right += fg(t.dim).Render(fmt.Sprintf(" · %d %s", m.outdated, m.msg.Replaced))
	}
	left := " " + t.gradient("◉ cenote", lipgloss.NewStyle().Bold(true), t.surface, t.mid)
	if m.empty() {
		return spread(left, right+" ", m.width)
	}
	tabs := func(names bool) string {
		out := "  "
		for i, name := range []string{m.msg.TabList, m.msg.TabGraph, m.msg.TabStats, m.msg.TabReview} {
			switch {
			case view(i) == m.view:
				out += fg(t.surface).Background(t.selected).Bold(true).Render(fmt.Sprintf(" %d %s ", i+1, name))
			case names:
				out += fg(t.water).Render(fmt.Sprintf(" %d", i+1)) + fg(t.dim).Render(" "+name+" ")
			default:
				out += fg(t.water).Render(fmt.Sprintf(" %d ", i+1))
			}
		}
		return out
	}
	// Leave out what matters least until it fits.
	if full := left + tabs(true); ansi.StringWidth(full+right)+3 <= m.width {
		return spread(full, right+" ", m.width)
	}
	if ansi.StringWidth(left+tabs(true)) <= m.width {
		return fit(left+tabs(true), m.width)
	}
	return fit(left+tabs(false), m.width)
}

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
	for _, l := range strings.Split(ansi.Wrap(plain(r.Title), max(width, 1), ""), "\n") {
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

func (m *model) drawHelp() string {
	t, s := m.th, m.msg
	if m.confirm != 0 {
		yes := "y"
		if s.Yes == "borrar" {
			yes = "s"
		}
		return fit(" "+fg(t.alert).Bold(true).Render(fmt.Sprintf(s.ConfirmDelete, m.confirm))+"  "+m.keys(yes, s.Yes, "esc", s.No), m.width)
	}
	if m.status != "" {
		c, icon := t.surface, "● "
		if m.failed {
			c, icon = t.alert, "▲ "
		}
		return fit(" "+fg(c).Render(icon+strings.ReplaceAll(plain(m.status), "\n", " ")), m.width)
	}
	replaced := s.ShowReplaced
	if m.replaced {
		replaced = s.HideReplaced
	}
	var help string
	switch {
	case m.view == viewGraph && m.graph.focus != 0:
		help = m.keys("↑↓←→", s.Move, "space", s.Center, "enter", s.Read, "esc", s.WholeMap, "q", s.Quit)
	case m.view == viewGraph:
		help = m.keys("↑↓←→", s.Move, "space", s.Center, "enter", s.Read, "/", s.Search, "r", replaced, "q", s.Quit)
	case m.view == viewStats:
		help = m.keys("↑↓", s.Scroll, "1-4", s.Views, "q", s.Quit)
	case m.view == viewReview:
		help = m.keys("↑↓", s.Move, "enter", s.Read, "1-4", s.Views, "q", s.Quit)
	case m.focus == onSearch:
		help = m.keys("↑↓", s.Move, "enter", s.Done, "esc", s.Clear)
	case m.focus == onReader:
		help = m.keys("↑↓", s.Scroll, "esc", s.Back, "e", s.Edit, "y", s.Copy, "d", s.Delete, "q", s.Quit)
	case len(m.items) == 0:
		help = m.keys("n", s.New, "/", s.Search, "r", replaced, "q", s.Quit)
	default:
		help = m.keys("↑↓", s.Move, "enter", s.Read, "/", s.Search, "c", s.Connect, "n", s.New, "e", s.Edit, "d", s.Delete, "y", s.Copy, "r", replaced, "q", s.Quit)
	}
	return fit(" "+help, m.width)
}

// keys draws pairs of a key and what it does.
func (m *model) keys(pairs ...string) string {
	var out []string
	for i := 0; i < len(pairs); i += 2 {
		out = append(out, fg(m.th.water).Bold(true).Render(pairs[i])+" "+fg(m.th.dim).Render(pairs[i+1]))
	}
	return strings.Join(out, fg(m.th.deep).Render("  ·  "))
}
