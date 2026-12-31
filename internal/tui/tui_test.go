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
	"left": {Code: tea.KeyLeft}, "right": {Code: tea.KeyRight}, "space": {Code: tea.KeySpace},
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
					for _, keys := range [][]string{nil, {"r"}, {"enter"}, {"G"}, {"esc", "d"}, {"esc", "/"}, {"o", "n"}, {"z", "z"}, {"esc"}, {"2"}, {"right"}, {"space"}, {"r"}, {"esc", "3"}, {"G"}, {"4"}, {"down"}, {"enter"}, {"1", "esc"}, {"t"}, {"enter"}, {"d"}, {"esc", "esc"}} {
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

func TestTrash(t *testing.T) {
	m := newTest(t, "one", "two")
	press(m, "d", "y")
	if m.current != 1 || m.trashed != 1 || !strings.Contains(screen(m), "Press u to undo") {
		t.Fatalf("after deleting:\n%s", screen(m))
	}
	press(m, "u")
	if m.current != 2 || m.trashed != 0 || m.item().Title != "two" {
		t.Fatal("u must undo")
	}
	press(m, "u")                     // nothing to undo
	press(m, "d", "y", "d", "y", "z") // another key hides the message
	if !m.empty() || !strings.Contains(screen(m), "trash (2)") {
		t.Fatalf("with everything in the trash:\n%s", screen(m))
	}
	press(m, "t")
	if len(m.items) != 2 || !strings.Contains(screen(m), "Trash · kept 30 days") {
		t.Fatalf("the trash:\n%s", screen(m))
	}
	press(m, "e", "u")
	if m.current != 1 || len(m.items) != 1 || !m.trash {
		t.Error("u must restore the selected one, and stay")
	}
	press(m, "d", "y")
	if m.trashed != 0 || m.current != 1 || !strings.Contains(screen(m), "The trash is empty.") {
		t.Errorf("d must delete for good:\n%s", screen(m))
	}
	press(m, "u", "2")
	if m.trash || m.view != viewGraph || len(m.items) != 1 {
		t.Error("the other views must leave the trash")
	}
}

func TestWheel(t *testing.T) {
	m := newTest(t, "one", "two", "three")
	if _, _, err := m.st.Save(store.Draft{Title: "long", Content: strings.Repeat("line\n", 200)}, 0); err != nil {
		t.Fatal(err)
	}
	m.reload()
	m.move(0)
	wheel := func(x int, button tea.MouseButton) {
		m.Update(tea.MouseWheelMsg{X: x, Y: 10, Button: button})
	}
	if v := m.View(); !v.AltScreen || v.MouseMode == tea.MouseModeNone {
		t.Error("the terminal would scroll to what was there before")
	}
	wheel(m.width-5, tea.MouseWheelDown)
	if m.scroll != wheelLines || m.selected != 0 {
		t.Errorf("over the text: scroll %d, selected %d", m.scroll, m.selected)
	}
	wheel(m.width-5, tea.MouseWheelUp)
	wheel(m.width-5, tea.MouseWheelUp)
	wheel(5, tea.MouseWheelDown)
	if m.scroll != 0 || m.selected != 1 {
		t.Errorf("over the list: scroll %d, selected %d", m.scroll, m.selected)
	}
	press(m, "d")
	wheel(5, tea.MouseWheelDown)
	if m.confirm != m.item().ID {
		t.Error("the wheel must not change what is going to be deleted")
	}
	press(m, "x")
	for _, v := range []string{"2", "3", "4"} { // nothing breaks at the ends
		press(m, v)
		wheel(5, tea.MouseWheelUp)
		wheel(5, tea.MouseWheelDown)
		screen(m)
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

func TestGraph(t *testing.T) {
	m := newTest(t)
	for _, d := range []store.Draft{
		{Title: "one", Content: "x", Tags: []string{"p", "a", "b"}},
		{Title: "two", Content: "x", Tags: []string{"p", "a", "b"}},
		{Title: "three", Content: "x", Tags: []string{"q"}, Related: []int64{1}},
		{Title: "four", Content: "x", Tags: []string{"r"}},
	} {
		if _, _, err := m.st.Save(d, 0); err != nil {
			t.Fatal(err)
		}
	}
	m.reload()
	m.pick(1)
	press(m, "2")
	if len(m.graph.edges) != 2 || !strings.Contains(screen(m), "↔ related") {
		t.Fatalf("edges = %+v\n%s", m.graph.edges, screen(m))
	}
	// Every node can be reached with the arrows.
	seen, pending := map[int]bool{0: true}, []int{0}
	width, height := m.mapSize()
	for len(pending) > 0 {
		at := pending[0]
		pending = pending[1:]
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			if to := m.graph.toward(at, d[0], d[1], width, height); !seen[to] {
				seen[to], pending = true, append(pending, to)
			}
		}
	}
	if len(seen) != 4 {
		t.Errorf("the arrows reach only %d nodes", len(seen))
	}
	press(m, "space")
	if n := len(m.graph.place(width, height)); n != 3 {
		t.Errorf("around #1 there are %d nodes, want 3", n)
	}
	press(m, "/", "#", "a", "enter", "2")
	if len(m.graph.nodes) != 2 || len(m.graph.edges) != 1 || len(m.graph.projects) != 3 {
		t.Errorf("a search changed what connects: %+v", m.graph)
	}
	press(m, "esc", "esc")
	m.pick(1)
	press(m, "2", "enter")
	if m.view != viewList || m.focus != onReader || m.item().ID != 1 {
		t.Error("enter must open the memory")
	}
}

func TestOverviewAndReview(t *testing.T) {
	m := newTest(t, "one", "two")
	m.st.Log(store.Use{Client: "agent-x", Tool: "read", Memory: 1, Tokens: 1234})
	m.st.Log(store.Use{Client: "agent-x", Tool: "search", Query: "lost thing"})
	m.st.Save(store.Draft{Title: "bad", Content: "password: hunter2hunter2"}, 0)
	m.reload()
	press(m, "3")
	page := ansi.Strip(strings.Join(m.page(120), "\n"))
	for _, want := range []string{"≈1.2k", "agent-x", "lost thing", "#1 one"} {
		if !strings.Contains(page, want) {
			t.Errorf("the overview does not have %q:\n%s", want, page)
		}
	}
	press(m, "4")
	if s := screen(m); !strings.Contains(s, "Possible secret") || strings.Contains(s, "hunter2") {
		t.Errorf("review:\n%s", s)
	}
	press(m, "enter")
	if m.item().Title != "bad" || m.focus != onReader {
		t.Error("enter must open the memory")
	}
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

// The views keep what they computed: it must not outlive a change.
func TestViewsSeeChanges(t *testing.T) {
	m := newTest(t, "one", "two", "three")
	press(m, "4")
	before := len(m.data.memories)
	if !m.data.reviewed || before == 0 {
		t.Fatalf("nothing was reviewed: %+v", m.data)
	}
	press(m, "2")
	if !m.data.loaded || !m.data.reviewed {
		t.Error("another view started again from nothing")
	}
	press(m, "1", "d", "y", "3")
	if got := len(m.data.memories); got != before-1 {
		t.Errorf("%d memories after deleting one of %d", got, before)
	}
}
