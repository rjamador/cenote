package tui

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/rjamador/cenote/internal/setup"
	"github.com/rjamador/cenote/internal/text"
)

func TestChooser(t *testing.T) {
	choices := []Choice{
		{Client: setup.Client{Name: "One", Path: "/one"}},
		{Client: setup.Client{Name: "Two", Path: "/two"}, State: setup.Connected, On: true},
		{Client: setup.Client{Name: "Three", Path: "/three"}, Err: errors.New("broken")},
	}
	m := newChooser(choices, []string{"Four"}, text.For("en"))
	for _, size := range [][2]int{{36, 14}, {60, 20}, {140, 45}} {
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		lines := strings.Split(m.draw(), "\n")
		if len(lines) != size[1] {
			t.Errorf("%v: %d lines", size, len(lines))
		}
		for _, l := range lines {
			if ansi.StringWidth(l) > size[0] {
				t.Errorf("%v: too wide: %q", size, ansi.Strip(l))
			}
		}
	}
	key := func(code rune) { m.Update(tea.KeyPressMsg{Code: code}) }
	key(tea.KeySpace)
	key(tea.KeyDown)
	key(tea.KeySpace)
	key(tea.KeyDown)
	key(tea.KeySpace)
	key(tea.KeyDown)
	if !choices[0].On || choices[1].On || choices[2].On {
		t.Errorf("choices = %+v", choices)
	}
	if !choices[0].Changes() || !choices[1].Changes() || choices[2].Changes() {
		t.Error("wrong changes")
	}
	key('a')
	if !choices[0].On || !choices[1].On || choices[2].On {
		t.Errorf("all = %+v", choices)
	}
	key(tea.KeyEsc)
	if m.accepted {
		t.Error("esc accepted")
	}
	key(tea.KeyEnter)
	if !m.accepted {
		t.Error("enter did not accept")
	}
}
