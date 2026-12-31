// Package tui is the interface for people: a list of memories and a reader.
package tui

import (
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"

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

	trash   bool  // the list shows the deleted memories
	trashed int   // how many there are
	undo    int64 // the last one that was deleted here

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
	flat := m.th.flat
	m.th = newTheme(dark)
	m.th.flat = flat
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
	changes, err := m.st.ChangeCount()
	if err != nil {
		m.fail(err)
		return
	}
	if changes != m.changes {
		m.changes, m.data = changes, analysis{}
	}
	items, err := m.find()
	if err != nil {
		m.fail(err)
		return
	}
	m.items = items
	if m.current, m.outdated, err = m.st.Count(); err != nil {
		m.fail(err)
	}
	if m.trashed, err = m.st.TrashCount(); err != nil {
		m.fail(err)
	}
	m.pick(id)
	m.refresh()
}

// find returns what the list has to show.
func (m *model) find() ([]store.Result, error) {
	if m.trash {
		deleted, err := m.st.Trash()
		items := make([]store.Result, len(deleted))
		for i, d := range deleted {
			items[i].Memory = d.Memory
		}
		return items, err
	}
	q := store.ParseQuery(m.input.Value())
	q.Replaced, q.Limit = m.replaced, listLimit
	return m.st.Search(q)
}

// showTrash changes between the memories and the deleted ones.
func (m *model) showTrash(on bool) {
	if m.trash == on {
		return
	}
	m.trash, m.view, m.focus = on, viewList, onList
	m.items, m.selected, m.scroll = nil, 0, 0
	m.input.Reset()
	m.phase++
	m.reload()
}

func (m *model) restore(id int64) {
	if err := m.st.Restore(id); err != nil {
		m.fail(err)
		return
	}
	m.data, m.undo = analysis{}, 0
	m.focus = onList
	m.reload()
	if !m.trash {
		m.pick(id)
	}
	m.say(m.msg.Restored, id)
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
	case tea.ColorProfileMsg:
		m.th.flat = msg.Profile < colorprofile.ANSI
		return m, nil
	case tickMsg:
		if m.empty() || m.view == viewReview && len(m.data.findings) == 0 {
			m.phase++ // the water of the picture moves
		}
		// Agents may save memories while this is open.
		if n, err := m.st.ChangeCount(); err == nil && n != m.changes {
			m.phase++
			m.reload()
		}
		return m, tick()
	case tea.MouseWheelMsg:
		m.wheel(msg)
		return m, nil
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

// lines that the text moves with each step of the mouse wheel.
const wheelLines = 3

// wheel scrolls what is below the pointer.
func (m *model) wheel(msg tea.MouseWheelMsg) {
	step, key := 1, "down"
	switch msg.Button {
	case tea.MouseWheelUp:
		step, key = -1, "up"
	case tea.MouseWheelDown:
	default: // to the sides
		return
	}
	if m.confirm != 0 { // the question is about the selected memory
		return
	}
	switch {
	case m.view == viewGraph:
	case m.view == viewStats:
		for range wheelLines {
			m.statsKey(key)
		}
	case m.view == viewReview:
		m.reviewKey(key)
	case m.wide() && msg.X >= m.listWidth(), !m.wide() && m.focus == onReader:
		m.scrollBy(step * wheelLines)
	default:
		m.move(m.selected + step)
	}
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
	if m.trash {
		switch key {
		case "e", "r":
			return nil // what is deleted cannot be edited
		case "u":
			if r := m.item(); r != nil {
				m.restore(r.ID)
			}
			return nil
		case "esc":
			if m.focus == onList {
				m.showTrash(false)
				return nil
			}
		case "1", "2", "3", "4", "c", "/", "n":
			m.showTrash(false)
		}
	}
	switch key {
	case "t":
		m.showTrash(!m.trash)
		return nil
	case "u":
		if m.undo != 0 {
			m.restore(m.undo)
		}
		return nil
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
	remove, done := m.st.Delete, m.msg.Deleted
	if m.trash {
		remove, done = m.st.Erase, m.msg.Erased
	}
	if err := remove(id); err != nil {
		m.fail(err)
		return
	}
	m.undo = 0
	if !m.trash {
		m.undo = id
	}
	m.data = analysis{}
	m.focus = onList
	m.say(done, id)
	m.reload()
}

func (m *model) View() tea.View {
	return fullScreen(m.draw(), "cenote")
}

// fullScreen gives a frame a screen of its own. It also takes the mouse wheel:
// otherwise Terminal.app scrolls up to what was there before the program.
func fullScreen(frame, title string) tea.View {
	v := tea.NewView(frame)
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	v.WindowTitle = title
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
		var out strings.Builder
		out.WriteString("  ")
		for i, name := range []string{m.msg.TabList, m.msg.TabGraph, m.msg.TabStats, m.msg.TabReview} {
			switch {
			case view(i) == m.view:
				out.WriteString(fg(t.surface).Background(t.selected).Bold(true).Render(fmt.Sprintf(" %d %s ", i+1, name)))
			case names:
				out.WriteString(fg(t.water).Render(fmt.Sprintf(" %d", i+1)) + fg(t.dim).Render(" "+name+" "))
			default:
				out.WriteString(fg(t.water).Render(fmt.Sprintf(" %d ", i+1)))
			}
		}
		return out.String()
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

func (m *model) drawHelp() string {
	t, s := m.th, m.msg
	if m.confirm != 0 {
		yes, question := "y", s.ConfirmDelete
		if m.trash {
			question = s.ConfirmErase
		}
		if s.Yes == "borrar" {
			yes = "s"
		}
		return fit(" "+fg(t.alert).Bold(true).Render(fmt.Sprintf(question, m.confirm))+"  "+m.keys(yes, s.Yes, "esc", s.No), m.width)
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
	recent := []string{"r", replaced, "q", s.Quit}
	if m.trashed > 0 {
		recent = append([]string{"t", fmt.Sprintf("%s (%d)", s.Trash, m.trashed)}, recent...)
	}
	var help string
	switch {
	case m.trash && len(m.items) == 0:
		help = m.keys("esc", s.Back, "q", s.Quit)
	case m.trash && m.focus == onList:
		help = m.keys("↑↓", s.Move, "enter", s.Read, "u", s.Restore, "d", s.Delete, "esc", s.Back, "q", s.Quit)
	case m.trash:
		help = m.keys("↑↓", s.Scroll, "u", s.Restore, "d", s.Delete, "esc", s.Back, "q", s.Quit)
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
		help = m.keys(append([]string{"n", s.New, "/", s.Search}, recent...)...)
	default:
		help = m.keys(append([]string{"↑↓", s.Move, "enter", s.Read, "/", s.Search, "c", s.Connect, "n", s.New, "e", s.Edit, "d", s.Delete, "y", s.Copy}, recent...)...)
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
