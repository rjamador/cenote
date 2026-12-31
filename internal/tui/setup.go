package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/rjamador/cenote/internal/setup"
	"github.com/rjamador/cenote/internal/text"
)

// Choice is a client in the setup menu.
type Choice struct {
	setup.Client
	State setup.State
	Err   error // its configuration cannot be used, so it cannot be chosen
	On    bool  // the person wants it connected
}

// Changes says if applying the choice does something.
func (c Choice) Changes() bool {
	return c.Err == nil && (c.On && c.State != setup.Connected || !c.On && c.State != setup.Disconnected)
}

// chooser is the setup menu.
type chooser struct {
	msg           *text.Messages
	th            theme
	choices       []Choice
	missing       []string // clients that are not in this computer
	selected      int
	phase         int
	width, height int
	accepted      bool
}

// Choose lets a person pick clients. It returns false if they cancel.
func Choose(choices []Choice, missing []string, messages *text.Messages) (bool, error) {
	m := newChooser(choices, missing, messages)
	_, err := tea.NewProgram(m).Run()
	return m.accepted, err
}

func newChooser(choices []Choice, missing []string, messages *text.Messages) *chooser {
	return &chooser{msg: messages, th: newTheme(true), choices: choices, missing: missing}
}

func (m *chooser) Init() tea.Cmd { return tea.Batch(tea.RequestBackgroundColor, tick()) }

func (m *chooser) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.BackgroundColorMsg:
		m.th = newTheme(msg.IsDark())
	case tickMsg:
		m.phase++
		return m, tick()
	case tea.MouseWheelMsg:
		switch msg.Button {
		case tea.MouseWheelUp:
			m.selected = max(m.selected-1, 0)
		case tea.MouseWheelDown:
			m.selected = min(m.selected+1, len(m.choices)-1)
		}
	case tea.KeyPressMsg:
		switch msg.String() {
		case "up", "k":
			m.selected = max(m.selected-1, 0)
		case "down", "j":
			m.selected = min(m.selected+1, len(m.choices)-1)
		case "space", "x":
			if c := &m.choices[m.selected]; c.Err == nil {
				c.On = !c.On
			}
		case "a":
			all := true
			for _, c := range m.choices {
				all = all && (c.On || c.Err != nil)
			}
			for i := range m.choices {
				m.choices[i].On = !all && m.choices[i].Err == nil
			}
		case "enter":
			m.accepted = true
			return m, tea.Quit
		case "esc", "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m *chooser) View() tea.View {
	return fullScreen(m.draw(), "cenote setup")
}

func (m *chooser) draw() string {
	if m.width == 0 {
		return ""
	}
	if m.width < minWidth || m.height < minHeight {
		return ansi.Truncate(m.msg.TooSmall, m.width, "")
	}
	t, s := m.th, m.msg
	header := spread(" "+t.gradient("◉ cenote", lipgloss.NewStyle().Bold(true), t.surface, t.mid), fg(t.dim).Render("setup "), m.width)
	width, height := m.width, m.height-3
	inner := width - 2

	var foot []string
	if len(m.missing) > 0 {
		for l := range strings.SplitSeq(ansi.Wrap(s.SetupMissing+" "+strings.Join(m.missing, ", "), inner-2, ""), "\n") {
			foot = append(foot, " "+fg(t.dim).Render(l))
		}
	}
	lines := []string{""}
	for l := range strings.SplitSeq(ansi.Wrap(s.SetupIntro, inner-2, ""), "\n") {
		lines = append(lines, " "+fg(t.text).Render(l))
	}
	lines = append(lines, "")
	room := height - 2 - len(lines) - len(foot) - 1
	if room < 3 { // the choices matter more than what is not there
		room, foot = height-2-len(lines), nil
	}
	each := 3
	if room < len(m.choices)*3 {
		each = 2
	}
	visible := max(room/each, 1)
	top := min(max(m.selected-visible/2, 0), max(len(m.choices)-visible, 0))
	for i := top; i < min(top+visible, len(m.choices)); i++ {
		lines = append(lines, m.row(m.choices[i], i == m.selected, inner)...)
		if each == 3 {
			lines = append(lines, "")
		}
	}
	for len(lines)+len(foot) < height-2 {
		lines = append(lines, "")
	}
	lines = append(lines, foot...)

	help := (&model{th: t, msg: s}).keys("space", s.SetupToggle, "a", s.SetupAll, "enter", s.SetupApply, "esc", s.SetupCancel)
	return strings.Join([]string{header, t.waves(m.width, m.phase), pane(s.SetupTitle, fmt.Sprintf("%d/%d", m.selected+1, len(m.choices)), lines, width, height, t.mid, t.water), fit(" "+help, m.width)}, "\n")
}

func (m *chooser) row(c Choice, selected bool, width int) []string {
	t, s := m.th, m.msg
	bar, title := "  ", fg(t.text)
	if selected {
		bar, title = fg(t.surface).Render("▌")+" ", fg(t.surface).Bold(true)
	}
	box := fg(t.dim).Render("○")
	if c.On {
		box = fg(t.water).Render("●")
	}
	note, tone := "", t.dim
	switch {
	case c.Err != nil:
		box, note, tone = fg(t.alert).Render("!"), c.Err.Error(), t.alert
	case c.On && c.State == setup.Disconnected:
		note, tone = s.SetupWillConnect, t.water
	case c.On && c.State == setup.Outdated:
		note, tone = s.SetupWillUpdate, t.water
	case c.On:
		note = s.SetupConnected
	case c.State != setup.Disconnected:
		note, tone = s.SetupWillRemove, t.alert
	}
	if note != "" {
		note = "  " + fg(tone).Render(note)
	}
	return []string{
		ansi.Truncate(bar+box+"  "+title.Render(c.Name)+note, width, "…"),
		ansi.Truncate(bar+"   "+fg(t.dim).Render(ShortPath(c.Path)), width, "…"),
	}
}

// ShortPath writes the home folder as ~.
func ShortPath(path string) string {
	if home, err := os.UserHomeDir(); err == nil {
		if rest, ok := strings.CutPrefix(path, home+string(filepath.Separator)); ok {
			return "~" + string(filepath.Separator) + rest
		}
	}
	return path
}
