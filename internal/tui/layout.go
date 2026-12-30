package tui

import (
	"math"

	"github.com/rjamador/cenote/internal/insight"
	"github.com/rjamador/cenote/internal/store"
)

type point struct{ x, y float64 }

// layout places the nodes with simulated forces: all of them repel, the ones
// that are connected attract, and each project pulls its own together. The
// result is the same every time.
func layout(nodes []store.Memory, edges []insight.Edge, at map[int64]int) []point {
	n := len(nodes)
	spots := make([]point, n)
	if n == 0 {
		return spots
	}
	group := map[string]int{}
	groups := make([]int, n)
	for i, m := range nodes {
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
			i, j := at[e.From], at[e.To]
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
