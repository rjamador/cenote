package tui

import (
	"cmp"
	"fmt"
	"image/color"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/rjamador/cenote/internal/insight"
	"github.com/rjamador/cenote/internal/store"
)

// mapLimit is how many memories the map shows: more would be only noise.
const mapLimit = 200

// graph is the map of the memories in the list and their connections.
type graph struct {
	nodes    []store.Memory // the same order as model.items
	at       map[int64]int  // position in nodes of each ID
	edges    []insight.Edge
	spots    []point // of the nodes, from 0 to 1
	projects []string
	focus    int64 // memory whose surroundings are shown, or 0 for the whole map
}

// newGraph connects the memories of the list. What is common and what is not, and
// the look of each project, depend on all the memories: a search must not change
// them.
func newGraph(items []store.Result, data analysis) graph {
	g := graph{at: map[int64]int{}}
	for i, r := range items[:min(len(items), mapLimit)] {
		g.at[r.ID] = i
		g.nodes = append(g.nodes, r.Memory)
	}
	for _, e := range data.edges {
		if g.index(e.From) >= 0 && g.index(e.To) >= 0 {
			g.edges = append(g.edges, e)
		}
	}
	g.spots = layout(g.nodes, g.edges, g.at)
	count := map[string]int{}
	for _, n := range data.memories {
		if p := insight.Project(n); p != "" {
			count[p]++
		}
	}
	for p := range count {
		g.projects = append(g.projects, p)
	}
	slices.SortFunc(g.projects, func(a, b string) int {
		return cmp.Or(cmp.Compare(count[b], count[a]), cmp.Compare(a, b))
	})
	return g
}

// neighbors returns the connections of a memory, the strongest first.
func (g *graph) neighbors(id int64) []insight.Edge {
	var out []insight.Edge
	for _, e := range g.edges {
		if e.From == id || e.To == id {
			out = append(out, e)
		}
	}
	slices.SortStableFunc(out, func(a, b insight.Edge) int {
		return cmp.Or(cmp.Compare(a.Kind, b.Kind), cmp.Compare(b.Score, a.Score))
	})
	return out
}

func (g *graph) index(id int64) int {
	if i, ok := g.at[id]; ok {
		return i
	}
	return -1
}

// symbols and colors tell projects apart, also without seeing the colors.
var symbols = []string{"●", "◆", "■", "▲", "▼", "◇", "□", "△"}

func (t theme) project(g *graph, name string) (string, color.Color) {
	if i := slices.Index(g.projects, name); i >= 0 && i < len(symbols) {
		return symbols[i], t.projects[i]
	}
	return "•", t.dim
}

func (t theme) edge(k insight.Kind) color.Color {
	switch k {
	case insight.Replaces, insight.Contradicts:
		return t.alert
	case insight.Similar:
		return t.deep
	}
	return t.water
}

func (m *model) relation(e insight.Edge, id int64) string {
	s := m.msg
	switch e.Kind {
	case insight.Replaces:
		if e.From == id {
			return "→ " + s.RelReplaces
		}
		return "← " + s.RelReplacedBy
	case insight.Contradicts:
		return "≠ " + s.RelContradicts
	case insight.DependsOn:
		if e.From == id {
			return "→ " + s.RelDependsOn
		}
		return "← " + s.RelNeededBy
	case insight.RelatesTo:
		return "↔ " + s.RelRelated
	}
	return "~ " + strings.Join(e.Shared, " ")
}

func (m *model) sideWidth() int {
	if m.width < wideFrom {
		return 0
	}
	return min(max(m.width/3, 32), 46)
}

func (m *model) pageHeight() int { return m.height - 3 } // header, waves, help

// mapSize is the inside of the box with the map.
func (m *model) mapSize() (width, height int) {
	return m.width - m.sideWidth() - 2, m.pageHeight() - 2
}

func (m *model) drawGraph() string {
	t := m.th
	width, height := m.mapSize()
	title := m.msg.TabGraph
	if q := strings.TrimSpace(m.input.Value()); q != "" {
		title += " · " + plain(q)
	}
	footer := fmt.Sprintf("%d ─ %d", len(m.graph.nodes), len(m.graph.edges))
	if len(m.items) > mapLimit {
		footer = fmt.Sprintf("%d/%d", mapLimit, len(m.items))
	}
	if len(m.graph.nodes) == 0 {
		empty := center([]string{fg(t.dim).Render(ansi.Truncate(m.msg.NotFound, width, "…"))}, m.width-2, height)
		return pane(title, "", empty, m.width, height+2, t.mid, t.water)
	}
	box := pane(title, footer, m.drawMap(width, height), width+2, height+2, t.mid, t.water)
	if m.sideWidth() == 0 {
		return box
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, box, m.drawSide(m.sideWidth(), height+2))
}

func (m *model) drawMap(width, height int) []string {
	t, g := m.th, &m.graph
	c := newCanvas(width, height)
	spots := g.place(width, height)
	selected := m.selected
	var chosen int64
	if selected < len(g.nodes) {
		chosen = g.nodes[selected].ID
	}
	near := map[int]bool{}
	for _, e := range g.edges {
		i, j := g.index(e.From), g.index(e.To)
		a, okA := spots[i]
		b, okB := spots[j]
		if !okA || !okB {
			continue
		}
		col, rank := t.edge(e.Kind), 1
		if e.From == chosen || e.To == chosen {
			near[i], near[j] = true, true
			rank = 2
			if e.Kind == insight.Similar {
				col = t.mid
			}
		} else if g.focus != 0 && e.From != g.focus && e.To != g.focus {
			continue // around one memory, only its own connections matter
		}
		c.line(a.x, a.y, b.x, b.y, col, rank)
	}
	for i, n := range g.nodes {
		s, ok := spots[i]
		if !ok {
			continue
		}
		symbol, col := t.project(g, insight.Project(n))
		if n.ReplacedBy != 0 {
			symbol = "○"
		}
		c.write(s.x, s.y, symbol, fg(col).Bold(true))
	}

	bright := fg(t.surface).Background(t.selected).Bold(true)
	if s, ok := spots[selected]; ok {
		g.label(c, spots[selected], selected, bright, true)
		symbol, _ := t.project(g, insight.Project(g.nodes[selected]))
		c.write(s.x, s.y, symbol, bright)
	}
	for i := range g.nodes {
		if _, ok := spots[i]; ok && i != selected && (near[i] || g.focus != 0) {
			g.label(c, spots[i], i, fg(t.text), false)
		}
	}
	if g.focus == 0 {
		t.projectNames(c, g, spots)
	}
	return c.lines()
}

// label writes the title of a node where it covers nothing. If there is no such
// place, only the selected one is written, over the rest.
func (g *graph) label(c *canvas, s spot, i int, style lipgloss.Style, force bool) {
	title := " " + plain(g.nodes[i].Title) + " "
	cut := func(room int) (string, int) {
		out := ansi.Truncate(title, max(room, 0), "… ")
		return out, ansi.StringWidth(out)
	}
	width, height := c.width, c.height
	center, most := g.nodes[i].ID == g.focus, 30
	if g.focus != 0 {
		most = max(width/4, 12)
	}
	if !center {
		left, right := s.x, width-s.x-1
		sides := []bool{true, false} // to the right first
		if left > right {
			sides = []bool{false, true}
		}
		for _, toRight := range sides {
			x, room := s.x+1, right
			if !toRight {
				room = left
			}
			l, w := cut(min(room, most))
			if !toRight {
				x = s.x - w
			}
			// A title cut to a couple of words says nothing.
			if (w >= 14 || w == ansi.StringWidth(title)) && c.free(x, s.y, w) {
				c.write(x, s.y, l, style)
				return
			}
		}
		if !force {
			return
		}
	}
	l, w := cut(min(width, max(most, width/3)))
	x := max(min(s.x-w/2, width-w), 0)
	for _, y := range []int{s.y + 1, s.y - 1} {
		if c.free(x, y, w) {
			c.write(x, y, l, style)
			return
		}
	}
	if s.y+1 < height {
		c.write(x, s.y+1, l, style)
	} else {
		c.write(x, s.y-1, l, style)
	}
}

// projectNames writes the name of each project next to its highest node.
func (t theme) projectNames(c *canvas, g *graph, spots map[int]spot) {
	width := c.width
	for _, p := range g.projects[:min(len(g.projects), len(symbols))] {
		top := -1
		for i, n := range g.nodes {
			if insight.Project(n) == p && (top < 0 || spots[i].y < spots[top].y) {
				top = i
			}
		}
		if top < 0 {
			continue
		}
		name := ansi.Truncate(plain(p), 20, "…")
		w, s := ansi.StringWidth(name), spots[top]
		if x := max(min(s.x-w/2, width-w), 0); c.free(x, s.y-1, w) {
			_, col := t.project(g, p)
			c.write(x, s.y-1, name, fg(col).Italic(true))
		}
	}
}

// drawSide explains the selected memory and its connections.
func (m *model) drawSide(width, height int) string {
	t, g := m.th, &m.graph
	if m.selected >= len(g.nodes) {
		return pane("", "", nil, width, height, t.deep, t.water)
	}
	n, inner := g.nodes[m.selected], width-4
	var lines []string
	add := func(s string) { lines = append(lines, " "+s) }
	title := strings.Split(ansi.Wrap(plain(n.Title), inner, ""), "\n")
	for _, l := range title[:min(len(title), 3)] {
		add(fg(t.surface).Bold(true).Render(l))
	}
	add(fg(t.dim).Render(fmt.Sprintf(m.msg.AboutTokens, short(insight.Tokens(n.Content)))))
	add("")

	var legend []string
	present := map[string]int{}
	for _, o := range g.nodes {
		if p := insight.Project(o); p != "" {
			present[p]++
		}
	}
	for _, p := range g.projects {
		count := present[p]
		if count == 0 {
			continue
		}
		if len(legend) == min(len(symbols), (height-2)/4) {
			legend = append(legend, fg(t.dim).Render(fmt.Sprintf("  +%d", len(present)-len(legend))))
			break
		}
		symbol, col := t.project(g, p)
		legend = append(legend, fg(col).Render(symbol+" ")+spread(fg(t.text).Render(plain(p)), fg(t.dim).Render(fmt.Sprintf(" %d", count)), inner-2))
	}

	edges := g.neighbors(n.ID)
	add(fg(t.water).Bold(true).Render(fmt.Sprintf("%s · %d", m.msg.Connections, len(edges))))
	if len(edges) == 0 {
		for l := range strings.SplitSeq(ansi.Wrap(m.msg.NoConnections, inner, ""), "\n") {
			add(fg(t.dim).Render(l))
		}
	}
	room := (height - 2 - len(lines) - len(legend) - 2) / 2
	for k, e := range edges {
		if k >= room {
			add(fg(t.dim).Render(fmt.Sprintf("+%d", len(edges)-k)))
			break
		}
		other := g.nodes[g.index(e.Other(n.ID))]
		symbol, col := t.project(g, insight.Project(other))
		c := t.edge(e.Kind)
		if e.Kind == insight.Similar {
			c = t.dim
		}
		add(fg(col).Render(symbol) + " " + fg(t.text).Render(ansi.Truncate(plain(other.Title), inner-2, "…")))
		add("  " + fg(c).Render(ansi.Truncate(plain(m.relation(e, n.ID)), inner-2, "…")))
	}
	for len(lines) < height-2-len(legend) {
		lines = append(lines, "")
	}
	for _, l := range legend {
		add(l)
	}
	return pane(fmt.Sprintf("#%d", n.ID), "", lines, width, height, t.deep, t.water)
}

func (m *model) graphKey(key string) {
	width, height := m.mapSize()
	g := &m.graph
	switch key {
	case "up", "k":
		m.move(g.toward(m.selected, 0, -1, width, height))
	case "down", "j":
		m.move(g.toward(m.selected, 0, 1, width, height))
	case "left", "h":
		m.move(g.toward(m.selected, -1, 0, width, height))
	case "right", "l":
		m.move(g.toward(m.selected, 1, 0, width, height))
	case "space", "f":
		if r := m.item(); r != nil {
			if g.focus == r.ID {
				g.focus = 0
			} else {
				g.focus = r.ID
			}
		}
	case "enter":
		if m.item() != nil {
			m.view, m.focus = viewList, onReader
			m.arrange()
		}
	}
}
