package tui

import (
	"image/color"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// canvas is a grid of cells to draw on. Lines use braille characters, which
// divide each cell in 2x4 dots; text goes over them.
type canvas struct {
	width, height int
	cells         []cell
}

type cell struct {
	dots  rune // braille pattern, without its base
	line  color.Color
	rank  int    // of the line: a higher one keeps the color
	text  string // one character
	style lipgloss.Style
	taken bool // by a character, or by the second half of a wide one
}

func newCanvas(width, height int) *canvas {
	return &canvas{width, height, make([]cell, max(width*height, 0))}
}

func (c *canvas) at(x, y int) *cell {
	if x < 0 || y < 0 || x >= c.width || y >= c.height {
		return nil
	}
	return &c.cells[y*c.width+x]
}

// line joins the centers of two cells.
func (c *canvas) line(x0, y0, x1, y1 int, color color.Color, rank int) {
	x0, y0, x1, y1 = x0*2+1, y0*4+2, x1*2+1, y1*4+2
	dx, dy := abs(x1-x0), -abs(y1-y0)
	sx, sy := sign(x1-x0), sign(y1-y0)
	bits := [4][2]rune{{0x01, 0x08}, {0x02, 0x10}, {0x04, 0x20}, {0x40, 0x80}}
	for err := dx + dy; ; {
		if cl := c.at(x0/2, y0/4); cl != nil {
			cl.dots |= bits[y0%4][x0%2]
			if cl.line == nil || rank >= cl.rank {
				cl.line, cl.rank = color, rank
			}
		}
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
}

// free says if a text of this width fits without covering another.
func (c *canvas) free(x, y, width int) bool {
	for i := range width {
		if cl := c.at(x+i, y); cl == nil || cl.taken {
			return false
		}
	}
	return true
}

// write puts a text on the canvas. What does not fit is left out.
func (c *canvas) write(x, y int, s string, style lipgloss.Style) {
	for len(s) > 0 {
		char, width, n, _ := ansi.DecodeSequence(s, 0, nil)
		s = s[n:]
		if width == 0 {
			continue
		}
		if c.at(x, y) == nil || c.at(x+width-1, y) == nil {
			return
		}
		*c.at(x, y) = cell{text: char, style: style, taken: true}
		for i := 1; i < width; i++ {
			*c.at(x+i, y) = cell{taken: true}
		}
		x += width
	}
}

func (c *canvas) lines() []string {
	out := make([]string, c.height)
	for y := range c.height {
		var b strings.Builder
		for x := range c.width {
			switch cl := c.at(x, y); {
			case cl.text != "":
				b.WriteString(cl.style.Render(cl.text))
			case cl.taken: // the second half of a wide character
			case cl.dots != 0:
				b.WriteString(fg(cl.line).Render(string(0x2800 + cl.dots)))
			default:
				b.WriteByte(' ')
			}
		}
		out[y] = b.String()
	}
	return out
}

func abs(n int) int { return max(n, -n) }

func sign(n int) int {
	switch {
	case n > 0:
		return 1
	case n < 0:
		return -1
	}
	return 0
}
