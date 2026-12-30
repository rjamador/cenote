package tui

import (
	"cmp"
	"fmt"
	"image/color"
	"math"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/rjamador/cenote/internal/insight"
	"github.com/rjamador/cenote/internal/store"
)

// mapLimit is how many memories the map shows: more would be only noise.
const mapLimit = 200

type point struct{ x, y float64 }

// graph is the map of the memories in the list and their connections.
type graph struct {
	nodes    []store.Memory // the same order as model.items
	edges    []insight.Edge
	spots    []point // of the nodes, from 0 to 1
	projects []string
	focus    int64 // memory whose surroundings are shown, or 0 for the whole map
}

// newGraph connects the memories of the list. What is common and what is not, and
// the look of each project, depend on all the memories: a search must not change
// them.
func newGraph(items []store.Result, data analysis) graph {
	var g graph
	for _, r := range items[:min(len(items), mapLimit)] {
		g.nodes = append(g.nodes, r.Memory)
	}
	for _, e := range insight.Edges(data.memories, data.links) {
		if g.index(e.From) >= 0 && g.index(e.To) >= 0 {
			g.edges = append(g.edges, e)
		}
	}
	g.spots = layout(g.nodes, g.edges)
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

// layout places the nodes with simulated forces: all of them repel, the ones
// that are connected attract, and each project pulls its own together. The
// result is the same every time.
func layout(nodes []store.Memory, edges []insight.Edge) []point {
	n := len(nodes)
	spots := make([]point, n)
	if n == 0 {
		return spots
	}
	index, group := map[int64]int{}, map[string]int{}
	groups := make([]int, n)
	for i, m := range nodes {
		index[m.ID] = i
		p := insight.Project(m)
		if _, ok := group[p]; !ok {
			group[p] = len(group)
		}
		groups[i] = group[p]
	}
	for i := range spots {
		// Projects start around a circle, and their memories in a spiral.
		a := 2 * math.Pi * float64(groups[i]) / float64(len(group))
		b, r := float64(i)*2.4, 0.02*math.Sqrt(float64(i+1))
		spots[i] = point{0.5 + 0.35*math.Cos(a) + r*math.Cos(b), 0.5 + 0.35*math.Sin(a) + r*math.Sin(b)}
	}
	ideal := 0.7 / math.Sqrt(float64(n))
	const steps = 250
	for step := range steps {
		moves := make([]point, n)
		centers, sizes := make([]point, len(group)), make([]float64, len(group))
		for i, s := range spots {
			centers[groups[i]].x += s.x
			centers[groups[i]].y += s.y
			sizes[groups[i]]++
		}
		for i := range n {
			for j := i + 1; j < n; j++ {
				dx, dy := spots[i].x-spots[j].x, spots[i].y-spots[j].y
				d2 := max(dx*dx+dy*dy, 1e-6)
				f := ideal * ideal / d2
				moves[i].x += dx * f
				moves[i].y += dy * f
				moves[j].x -= dx * f
				moves[j].y -= dy * f
			}
			c := groups[i]
			moves[i].x += (centers[c].x/sizes[c]-spots[i].x)*0.8 + (0.5-spots[i].x)*0.4
			moves[i].y += (centers[c].y/sizes[c]-spots[i].y)*0.8 + (0.5-spots[i].y)*0.4
		}
		for _, e := range edges {
			i, j := index[e.From], index[e.To]
			dx, dy := spots[j].x-spots[i].x, spots[j].y-spots[i].y
			f := math.Hypot(dx, dy) / ideal * 0.5
			moves[i].x += dx * f
			moves[i].y += dy * f
			moves[j].x -= dx * f
			moves[j].y -= dy * f
		}
		limit := 0.08 * (1 - float64(step)/steps)
		for i := range spots {
			d := max(math.Hypot(moves[i].x, moves[i].y), 1e-9)
			spots[i].x += moves[i].x / d * min(d, limit)
			spots[i].y += moves[i].y / d * min(d, limit)
		}
	}
	low, high := spots[0], spots[0]
	for _, s := range spots {
		low.x, low.y = min(low.x, s.x), min(low.y, s.y)
		high.x, high.y = max(high.x, s.x), max(high.y, s.y)
	}
	for i, s := range spots {
		spots[i] = point{0.5, 0.5}
		if high.x-low.x > 1e-6 {
			spots[i].x = (s.x - low.x) / (high.x - low.x)
		}
		if high.y-low.y > 1e-6 {
			spots[i].y = (s.y - low.y) / (high.y - low.y)
		}
	}
	return spots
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
	return slices.IndexFunc(g.nodes, func(m store.Memory) bool { return m.ID == id })
}

type spot struct{ x, y int }

// place gives a cell to each visible node, by its position in nodes.
func (g *graph) place(width, height int) map[int]spot {
	out := map[int]spot{}
	if i := g.index(g.focus); g.focus != 0 && i >= 0 {
		out[i] = spot{width / 2, height / 2}
		around := g.neighbors(g.focus)
		around = around[:min(len(around), max(height/2, 4)*2)]
		for k, e := range around {
			// Half of the angles go to each side, so that titles have room.
			side, row, rows := 1.0, k/2, (len(around)+1)/2
			if k%2 == 1 {
				side, rows = -1, len(around)/2
			}
			t := (float64(row)+0.5)/float64(rows)*2 - 1 // from -1 to 1
			x := float64(width)/2 + side*float64(width)*0.22*math.Sqrt(1-0.7*t*t)
			y := float64(height-1)/2 + t*float64(height-3)/2
			out[g.index(e.Other(g.focus))] = spot{int(math.Round(x)), int(math.Round(y))}
		}
		return out
	}
	used := map[spot]bool{}
	for i, s := range g.spots {
		at := spot{2 + int(s.x*float64(width-5)), 1 + int(s.y*float64(height-3))}
		// Two nodes in a cell: the second one takes the nearest that is free.
	search:
		for r := 0; r < width+height; r++ {
			for dy := -r; dy <= r; dy++ {
				for dx := -r; dx <= r; dx++ {
					to := spot{at.x + dx*2, at.y + dy}
					if max(abs(dx), abs(dy)) == r && !used[to] && to.x >= 0 && to.x < width && to.y >= 0 && to.y < height {
						used[to], out[i] = true, to
						break search
					}
				}
			}
		}
	}
	return out
}

// toward returns the nearest node in a direction, or the same one.
func (g *graph) toward(from, dx, dy, width, height int) int {
	spots := g.place(width, height)
	at, ok := spots[from]
	if !ok {
		return from
	}
	best, bestCost := from, math.Inf(1)
	for i := range g.nodes {
		s, ok := spots[i]
		if !ok || i == from {
			continue
		}
		x, y := float64(s.x-at.x)/2, float64(s.y-at.y) // cells are twice as tall
		along, across := x*float64(dx)+y*float64(dy), math.Abs(x*float64(dy))+math.Abs(y*float64(dx))
		if along <= 0 || across > along*2 {
			continue
		}
		if cost := along + across*2; cost < bestCost {
			best, bestCost = i, cost
		}
	}
	return best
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

	// label writes the title of a node where it covers nothing. If there is no
	// such place, only the selected one is written, over the rest.
	label := func(i int, style lipgloss.Style, force bool) {
		s, center := spots[i], g.focus != 0 && g.nodes[i].ID == g.focus
		text := func(room int) (string, int) {
			out := ansi.Truncate(" "+plain(g.nodes[i].Title)+" ", max(room, 0), "… ")
			return out, ansi.StringWidth(out)
		}
		// A title cut to a couple of words says nothing.
		enough := func(i, w int) bool { return w >= 14 || w == ansi.StringWidth(plain(g.nodes[i].Title))+2 }
		right, left := width-s.x-1, s.x
		most := 30
		if g.focus != 0 {
			most = max(width/4, 12)
		}
		sideways := []bool{true, false} // to the right first
		if left > right {
			sideways = []bool{false, true}
		}
		if !center {
			for _, toRight := range sideways {
				if toRight {
					if l, w := text(min(right, most)); enough(i, w) && c.free(s.x+1, s.y, w) {
						c.write(s.x+1, s.y, l, style)
						return
					}
				} else if l, w := text(min(left, most)); enough(i, w) && c.free(s.x-w, s.y, w) {
					c.write(s.x-w, s.y, l, style)
					return
				}
			}
		}
		if !force && !center {
			return
		}
		l, w := text(min(width, max(most, width/3)))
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
	bright := fg(t.surface).Background(t.selected).Bold(true)
	if s, ok := spots[selected]; ok {
		label(selected, bright, true)
		symbol, _ := t.project(g, insight.Project(g.nodes[selected]))
		c.write(s.x, s.y, symbol, bright)
	}
	for i := range g.nodes {
		if _, ok := spots[i]; ok && i != selected && (near[i] || g.focus != 0) {
			label(i, fg(t.text), false)
		}
	}
	if g.focus == 0 {
		// The name of each project, next to the node that is highest.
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
	return c.lines()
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
		for _, l := range strings.Split(ansi.Wrap(m.msg.NoConnections, inner, ""), "\n") {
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
