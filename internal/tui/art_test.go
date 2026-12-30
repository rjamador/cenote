package tui

import (
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
)

func TestScene(t *testing.T) {
	lines := scene(3, 99).lines()
	if len(lines) != sceneHeight {
		t.Errorf("%d lines", len(lines))
	}
	for _, l := range lines {
		if w := ansi.StringWidth(l); w != sceneWidth {
			t.Errorf("a line of width %d", w)
		}
	}
	still := scene(0, 0).lines()
	if slices.Equal(still, scene(1, 0).lines()) {
		t.Error("the water does not move")
	}
	if slices.Equal(still, scene(0, 1).lines()) {
		t.Error("an offering cannot be seen")
	}
}

func TestNoPicturesWithoutColors(t *testing.T) {
	m := newTest(t)
	if !strings.Contains(screen(m), "▀") {
		t.Error("no picture in the empty screen")
	}
	m.Update(tea.ColorProfileMsg{Profile: colorprofile.ASCII})
	m.setTheme(false)
	if s := screen(m); strings.ContainsAny(s, "▀█") || !strings.Contains(s, "The water is still.") {
		t.Errorf("a picture without colors:\n%s", s)
	}
}
