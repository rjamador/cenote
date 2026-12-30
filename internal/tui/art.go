package tui

import (
	"image/color"
	"math"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
)

// picture is pixel art: rows of colors, where nil is transparent. A cell of the
// terminal holds two pixels, one above the other, so they look square.
type picture [][]color.Color

func newPicture(width, height int) picture {
	p := make(picture, height)
	for y := range p {
		p[y] = make([]color.Color, width)
	}
	return p
}

func (p picture) set(x, y int, c color.Color) {
	if y >= 0 && y < len(p) && x >= 0 && x < len(p[y]) {
		p[y][x] = c
	}
}

// lines draws the picture, two rows of pixels in each line.
func (p picture) lines() []string {
	var out []string
	for y := 0; y < len(p); y += 2 {
		var b strings.Builder
		for x := 0; x < len(p[y]); {
			above, below := p.pair(x, y)
			n := 1 // equal cells are drawn together
			for x+n < len(p[y]) {
				if a, b := p.pair(x+n, y); a != above || b != below {
					break
				}
				n++
			}
			switch {
			case above == nil && below == nil:
				b.WriteString(strings.Repeat(" ", n))
			case below == nil:
				b.WriteString(fg(above).Render(strings.Repeat("▀", n)))
			case above == nil:
				b.WriteString(fg(below).Render(strings.Repeat("▄", n)))
			case above == below:
				b.WriteString(fg(above).Render(strings.Repeat("█", n)))
			default:
				b.WriteString(fg(above).Background(below).Render(strings.Repeat("▀", n)))
			}
			x += n
		}
		out = append(out, b.String())
	}
	return out
}

func (p picture) pair(x, y int) (above, below color.Color) {
	above = p[y][x]
	if y+1 < len(p) {
		below = p[y+1][x]
	}
	return above, below
}

const (
	sceneWidth  = 60
	sceneHeight = 17 // lines
)

func shades(from, to string, n int) []color.Color {
	return lipgloss.Blend1D(n, lipgloss.Color(from), lipgloss.Color(to))
}

// Colors of the scene. It has its own light, so it is the same on any background.
var (
	rock    = shades("#2C4478", "#131F42", 6)
	air     = shades("#5FB4E8", "#17356F", 8)
	shade   = shades("#1D3B73", "#0F2148", 8)
	pool    = shades("#5FD8F0", "#142C7A", 12)
	leaves  = shades("#5EEAD4", "#0F5F5C", 4)
	foam    = lipgloss.Color("#D6F7FF")
	glow    = lipgloss.Color("#FFE8A3")
	glowDim = lipgloss.Color("#7FB2E8")
)

// grain is a number from 0 to 1 that looks random but is always the same.
func grain(x, y int) float64 {
	n := uint32(x)*374761393 + uint32(y)*668265263
	n = (n ^ n>>13) * 1274126177
	return float64((n^n>>16)&0xffff) / 0xffff
}

// scene draws a cenote cut in half: the jungle above, the light that falls
// through the opening, and the water. Each light at the bottom is an offering
// that the water keeps, as Cenote keeps memories. The surface moves with phase.
func scene(phase, offerings int) picture {
	const (
		w, h    = sceneWidth, sceneHeight * 2
		ground  = 7  // where the rock starts
		surface = 18 // of the water
		middle  = w / 2
	)
	p := newPicture(w, h)

	// How far the hole goes to each side of the middle, row by row.
	hole := func(x, y int) bool {
		side := 0
		if x >= middle {
			side = 1
		}
		var reach float64
		switch {
		case y < ground+4:
			reach = 9
		case y < surface+3: // the cave opens below the mouth
			reach = 9 + 14*math.Sqrt(float64(y-ground-3)/float64(surface-ground))
		default: // and closes towards the bottom
			d := float64(y-surface-3) / float64(h-surface-5)
			reach = 24.5 * math.Sqrt(max(1-d*d*0.8, 0))
		}
		reach += math.Round(grain(side, y/2)*3) - 1
		return y >= ground && y < h-2 && math.Abs(float64(x)-middle+0.5) < reach
	}
	light := func(x, y int) bool { // the beam widens as it falls, a bit to one side
		d := float64(y - ground)
		edge := float64((x+y)%2) * 1.6 // dots along the edge make it soft
		return math.Abs(float64(x)-middle+0.5-d*0.18) < 4.5+d*0.2+edge
	}

	for y := ground; y < h; y++ {
		// The piece of land has round corners below.
		cut := max(y-(h-5), 0)
		for x := cut * cut / 2; x < w-cut*cut/2; x++ {
			switch {
			case !hole(x, y):
				tone := (y-ground)*4/(h-ground) + int(grain(x/3, y/2)*2.4)
				p[y][x] = rock[min(tone, len(rock)-1)]
			case y < surface:
				tones := shade
				if light(x, y) {
					tones = air
				}
				p[y][x] = tones[min((y-ground)*len(tones)/(surface-ground), len(tones)-1)]
			default:
				tone := (y - surface) * len(pool) / (h - 2 - surface)
				if !light(x, y) {
					tone += 2
				}
				if grain(x/2, y) > 0.86 { // uneven water
					tone++
				}
				p[y][x] = pool[min(tone, len(pool)-1)]
			}
		}
	}

	// Stalactites, where the roof of the cave is.
	for _, s := range [][2]int{{11, 3}, {14, 2}, {17, 4}, {43, 3}, {46, 4}, {49, 2}} {
		for y := ground; y < surface; y++ {
			if !hole(s[0], y) {
				continue
			}
			for d := range s[1] {
				if y+d < surface-1 {
					p.set(s[0], y+d, rock[2])
				}
				if d < s[1]/2 {
					p.set(s[0]+1, y+d, rock[3])
				}
			}
			break
		}
	}

	// The surface: a line of light that breaks and moves.
	for x := range w {
		if hole(x, surface) {
			if (x+phase)%7 < 4 {
				p[surface][x] = foam
			}
			if (x+phase*2)%11 < 3 && hole(x, surface+3) {
				p[surface+3][x] = pool[0]
			}
		}
	}

	// Offerings at the bottom.
	places := [][2]int{{31, 30}, {23, 29}, {40, 29}, {27, 28}, {36, 28}, {45, 27}, {17, 27}, {32, 27}, {21, 26}}
	for _, at := range places[:min(offerings, len(places))] {
		p.set(at[0]-1, at[1], glowDim)
		p.set(at[0]+1, at[1], glowDim)
		p.set(at[0], at[1]-1, glowDim)
		p.set(at[0], at[1], glow)
	}

	// The jungle: round treetops, grass on the edge, and vines.
	for _, tree := range [][3]int{{5, 4, 4}, {13, 5, 3}, {47, 4, 4}, {55, 5, 3}, {40, 6, 2}} {
		for y := tree[1] - tree[2]; y <= ground; y++ {
			for x := tree[0] - tree[2] - 1; x <= tree[0]+tree[2]+1; x++ {
				dx, dy := float64(x-tree[0])/1.25, float64(y-tree[1])
				if dx*dx+dy*dy <= float64(tree[2]*tree[2])-0.5 {
					tone := int((dy+dx*0.5)/float64(tree[2])*1.6+1.4) + int(grain(x, y)*1.5)
					p.set(x, y, leaves[max(min(tone, 3), 0)])
				}
			}
		}
	}
	for x := range w {
		if !hole(x, ground) {
			p[ground][x] = leaves[1+int(grain(x, 1)*2.9)]
			if grain(x, 2) > 0.55 {
				p[ground+1][x] = leaves[3]
			}
			if grain(x, 3) > 0.6 && p[ground-1][x] == nil {
				p[ground-1][x] = leaves[int(grain(x, 4)*2.9)]
			}
		}
	}
	for _, vine := range [][2]int{{21, 8}, {23, 5}, {36, 4}, {38, 9}} {
		for d := range vine[1] {
			x := vine[0] + int(math.Round(math.Sin(float64(d)*0.9)*0.6))
			p.set(x, ground+d, leaves[1+(d+vine[0])%3])
		}
	}
	return p
}

// calm fills a screen that has nothing to list: a cenote, if it fits, and what
// there is to say.
func (t theme) calm(says []string, phase, offerings, width, height int) []string {
	if !t.flat && width >= sceneWidth+2 && height >= sceneHeight+len(says)+3 {
		says = slices.Concat(scene(phase, offerings).lines(), []string{""}, says)
	}
	return center(says, width, height)
}
