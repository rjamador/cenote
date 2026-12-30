package tui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/rjamador/cenote/internal/store"
	"github.com/rjamador/cenote/internal/text"
)

func newTest(t *testing.T, titles ...string) *model {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "memory.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	for _, title := range titles {
		if _, _, err := st.Save(store.Draft{Title: title, Content: "about " + title, Tags: []string{"go"}, Author: "test"}, 0); err != nil {
			t.Fatal(err)
		}
	}
	m := newModel(st, text.For("en"))
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 34})
	return m
}

var special = map[string]tea.Key{
	"enter": {Code: tea.KeyEnter}, "esc": {Code: tea.KeyEscape}, "up": {Code: tea.KeyUp}, "down": {Code: tea.KeyDown},
}

func press(m *model, keys ...string) {
	for _, k := range keys {
		key, ok := special[k]
		if !ok {
			key = tea.Key{Text: k, Code: []rune(k)[0]}
		}
		m.Update(tea.KeyPressMsg(key))
	}
}

func screen(m *model) string { return ansi.Strip(m.draw()) }

// Every frame must fill the window exactly, or the terminal shows it broken.
func TestFramesFitTheWindow(t *testing.T) {
	nasty := "# 標題 😀 é\tx\r\n- `code` **bold** \x1b[31mred\x1b]0;title\x07\n```\n" + strings.Repeat("long", 60) + "\n\n  indented\n```\n> quote " + strings.Repeat("wörd ", 80)
	for name, m := range map[string]*model{
		"empty": newTest(t),
		"full":  newTest(t, "one", "two "+strings.Repeat("漢字", 60), "three\x1b[2J", "4", "5", "6", "7", "8", "9", "10", "11", "12"),
	} {
		if name == "full" {
			id, _, err := m.st.Save(store.Draft{Title: nasty, Content: nasty, Tags: []string{strings.Repeat("tag ", 30), "b", "c"}}, 1)
			if err != nil {
				t.Fatal(err)
			}
			m.reload()
			m.pick(id)
		}
		for _, dark := range []bool{true, false} {
			m.setTheme(dark)
			for _, width := range []int{1, minWidth, 57, wideFrom - 1, wideFrom, 131} {
				for _, height := range []int{1, minHeight, 25, 26, 45} {
					m.Update(tea.WindowSizeMsg{Width: width, Height: height})
					for _, keys := range [][]string{nil, {"r"}, {"enter"}, {"G"}, {"esc", "d"}, {"esc", "/"}, {"o", "n"}, {"z", "z"}, {"esc"}} {
						press(m, keys...)
						if width < minWidth || height < minHeight {
							continue
						}
						lines := strings.Split(m.draw(), "\n")
						if len(lines) != height {
							t.Fatalf("%s %dx%d after %q: %d lines", name, width, height, keys, len(lines))
						}
						for i, line := range lines {
							if w := ansi.StringWidth(line); w != width {
								t.Fatalf("%s %dx%d after %q: line %d has width %d: %q", name, width, height, keys, i, w, ansi.Strip(line))
							}
						}
					}
				}
			}
		}
	}
}

func TestStoredTextCannotControlTheTerminal(t *testing.T) {
	if got := plain("a\x1b]52;c;aGk=\x07b\x1b[2Jc\rd\u009b2Je\tf\n"); strings.ContainsAny(got, "\x1b\x07\r\u009b") {
		t.Errorf("plain left control characters: %q", got)
	}
}

func TestSearch(t *testing.T) {
	m := newTest(t, "alpha", "beta", "gamma")
	press(m, "/", "b", "e", "t")
	if len(m.items) != 1 || m.item().Title != "beta" || !strings.Contains(screen(m), "Results") {
		t.Fatalf("items = %+v", m.items)
	}
	press(m, "enter")
	if m.focus != onList || len(m.items) != 1 {
		t.Error("enter must keep the results")
	}
	press(m, "esc")
	if len(m.items) != 3 {
		t.Error("esc must clear the search")
	}
	press(m, "/", "q", "d")
	if m.input.Value() != "qd" || m.confirm != 0 {
		t.Error("shortcuts must be text while searching")
	}
}

func TestDeleteNeedsConfirmation(t *testing.T) {
	m := newTest(t, "one", "two")
	press(m, "d", "x")
	if m.current != 2 || m.confirm != 0 {
		t.Fatal("another key must cancel")
	}
	press(m, "d", "y")
	if m.current != 1 || m.item().Title != "one" {
		t.Errorf("after deleting: %d, %+v", m.current, m.item())
	}
}

func TestFollowsOtherProcesses(t *testing.T) {
	m := newTest(t)
	path := filepath.Join(t.TempDir(), "shared.db")
	mine, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer mine.Close()
	agent, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer agent.Close()
	m.st = mine
	m.reload()
	if _, _, err := agent.Save(store.Draft{Title: "from an agent", Content: "x"}, 0); err != nil {
		t.Fatal(err)
	}
	m.Update(tickMsg{})
	if !strings.Contains(screen(m), "from an agent") {
		t.Error("the new memory is not shown")
	}
}

func draftFile(t *testing.T, s string) string {
	path := filepath.Join(t.TempDir(), "draft.md")
	if err := os.WriteFile(path, []byte(s), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestEditor(t *testing.T) {
	m := newTest(t, "one")
	original := m.item().Memory
	path := draftFile(t, "New title\ntags: a, b\n\nfirst\n\nlast\n")
	m.Update(editedMsg{id: original.ID, path: path, original: format(original), verbatim: true})
	got, _ := m.st.Get(original.ID)
	if got.Title != "New title" || got.Content != "first\n\nlast" || strings.Join(got.Tags, "|") != "a|b" || got.Author != "test" {
		t.Errorf("edited = %+v", got)
	}
	if _, err := os.Stat(path); err == nil {
		t.Error("the draft was not removed")
	}

	path = draftFile(t, "Second\nno tags line\n")
	m.Update(editedMsg{path: path, original: "Title\ntags: \n\n", verbatim: true})
	if r := m.item(); r.Title != "Second" || r.Content != "no tags line" || r.Author != "human" {
		t.Errorf("new = %+v", r)
	}

	for _, msg := range []editedMsg{
		{path: draftFile(t, "only a title"), verbatim: true},
		{path: draftFile(t, "a\n\nb"), err: errors.New("editor crashed")},
	} {
		m.Update(msg)
		if _, err := os.Stat(msg.path); err != nil || !m.failed || !strings.Contains(m.status, msg.path) {
			t.Errorf("a draft that cannot be saved must stay: %q", m.status)
		}
	}
	if m.current != 2 {
		t.Errorf("there are %d memories", m.current)
	}
}

func TestUnchangedEditKeepsContent(t *testing.T) {
	for _, content := range []string{"x", "x\n", "\n\n x\n\n", "tags: no"} {
		d := parse(format(store.Memory{Title: "t", Content: content}))
		if d.Title != "t" || d.Content != content {
			t.Errorf("%q came back as %q", content, d.Content)
		}
	}
}

func TestAge(t *testing.T) {
	for d, want := range map[time.Duration]string{time.Second: "", -time.Hour: "", 5 * time.Minute: "5m", 3 * time.Hour: "3h", 50 * time.Hour: "2d"} {
		if got := age(d); got != want {
			t.Errorf("age(%v) = %q, want %q", d, got, want)
		}
	}
}
