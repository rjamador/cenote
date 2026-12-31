package tui

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"github.com/charmbracelet/x/term"

	"github.com/rjamador/cenote/internal/setup"
	"github.com/rjamador/cenote/internal/store"
	"github.com/rjamador/cenote/internal/text"
)

// Printer writes what the commands say, with the look of the interface. Out of a
// terminal it writes plain text, and cuts nothing.
type Printer struct {
	out   io.Writer
	msg   *text.Messages
	th    theme
	now   func() time.Time
	width int // 0 if it is not a terminal
}

// NewPrinter adapts to where the text goes.
func NewPrinter(out io.Writer, messages *text.Messages) *Printer {
	p := &Printer{out: colorprofile.NewWriter(out, os.Environ()), msg: messages, th: newTheme(true), now: time.Now}
	if f, ok := out.(*os.File); ok && term.IsTerminal(f.Fd()) {
		p.width = 80
		if w, _, err := term.GetSize(f.Fd()); err == nil && w > 0 {
			p.width = min(w, 100)
		}
		if term.IsTerminal(os.Stdin.Fd()) {
			p.th = newTheme(lipgloss.HasDarkBackground(os.Stdin, f))
		}
	}
	return p
}

// line writes a line that is never wider than the terminal.
func (p *Printer) line(s string) {
	if p.width > 0 {
		s = ansi.Truncate(s, p.width, "…")
	}
	fmt.Fprintln(p.out, s)
}

func oneLine(s string) string { return strings.Join(strings.Fields(plain(s)), " ") }

var (
	columns  = regexp.MustCompile(`^  (.+?)  +(.+)$`)
	argument = regexp.MustCompile(`<[^>]+>|--\w+`)
)

// Help writes the commands.
func (p *Printer) Help() {
	t := p.th
	about, rest, _ := strings.Cut(p.msg.Usage, "\n")
	p.line("")
	p.line(" " + t.gradient("◉ cenote", lipgloss.NewStyle().Bold(true), t.surface, t.mid) + "  " + fg(t.dim).Render(about))
	for l := range strings.SplitSeq(strings.TrimRight(rest, "\n"), "\n") {
		m := columns.FindStringSubmatchIndex(l)
		if m == nil {
			p.line(" " + fg(t.water).Bold(true).Render(strings.TrimSuffix(l, ":")))
			continue
		}
		column := ansi.StringWidth(l[:m[4]])
		command, last := "", 0
		name := l[m[2]:m[3]]
		for _, a := range argument.FindAllStringIndex(name, -1) {
			command += fg(t.text).Render(name[last:a[0]]) + fg(t.code).Render(name[a[0]:a[1]])
			last = a[1]
		}
		command += fg(t.text).Render(name[last:])
		// What does not fit goes on below, in its own column.
		about := []string{l[m[4]:m[5]]}
		if room := p.width - column - 1; p.width > 0 && room >= 20 {
			about = strings.Split(ansi.Wrap(about[0], room, ""), "\n")
		}
		for i, a := range about {
			if i > 0 {
				command = ""
			}
			p.line(" " + "  " + command + strings.Repeat(" ", column-2-ansi.StringWidth(command)) + fg(t.dim).Render(a))
		}
	}
	p.line("")
}

// Results writes the memories that a search found, best first, up to a limit.
func (p *Printer) Results(results []store.Result, query string, limit int) {
	t, s := p.th, p.msg
	if len(results) == 0 {
		p.line(fg(t.dim).Render(s.NoResults))
		return
	}
	shown := results[:min(limit, len(results))]
	marks := highlighter(store.ParseQuery(query).Text)
	digits := 0
	for _, r := range shown {
		digits = max(digits, len(fmt.Sprint(r.ID))+1)
	}
	margin := strings.Repeat(" ", digits+3)

	title := s.List
	if query != "" {
		title = oneLine(query)
	}
	p.line("")
	p.line(" " + t.gradient("◉ "+title, lipgloss.NewStyle().Bold(true), t.surface, t.mid) + "  " + fg(t.dim).Render(fmt.Sprintf(s.Found, len(shown), len(results))))
	for _, r := range shown {
		p.line("")
		name := oneLine(r.Title)
		p.line(" " + fg(t.water).Bold(true).Render(fmt.Sprintf("%*s", digits, fmt.Sprintf("#%d", r.ID))) + "  " + t.paint(name, fg(t.text).Bold(true), marks))
		meta := age(p.now().Sub(r.Updated))
		if meta == "" {
			meta = s.Now
		}
		meta = fg(t.dim).Render(meta)
		if len(r.Tags) > 0 {
			meta += fg(t.dim).Render(" · ") + fg(t.code).Render(oneLine(strings.Join(r.Tags, " ")))
		}
		p.line(margin + meta)
		// The text is only worth a line if the title does not show the match.
		if marks != nil && !marks.MatchString(name) {
			if at := marks.FindStringIndex(oneLine(r.Snippet)); at != nil {
				p.line(margin + t.paint(around(oneLine(r.Snippet), at[0]), fg(t.dim), marks))
			}
		}
	}

	p.line("")
	hint := " " + fg(t.text).Render(fmt.Sprintf("cenote read %d", shown[0].ID)) + "  " + fg(t.dim).Render(s.ReadOne)
	if more := len(results) - len(shown); more > 0 {
		command := "cenote search --all"
		if query != "" {
			command += " " + oneLine(query)
		}
		hint += fg(t.deep).Render("  ·  ") + fg(t.text).Render(command) + "  " + fg(t.dim).Render(fmt.Sprintf(s.SeeAll, more))
	}
	p.line(hint)
	p.line("")
}

// around cuts the start of a text so that a place in it is near the beginning.
func around(s string, at int) string {
	if at < 30 {
		return s
	}
	if space := strings.LastIndexByte(s[:at-20], ' '); space >= 0 {
		return "…" + s[space+1:]
	}
	return s
}

// Memory writes a whole memory and what it connects to. Out of a terminal the
// text is exactly what was saved, without marks of its own.
func (p *Printer) Memory(m *store.Memory, related []store.Memory) {
	t := p.th
	if p.width == 0 {
		fmt.Fprintf(p.out, "%s\n\n%s\n", oneLine(m.Title), strings.TrimRight(plain(m.Content), "\n"))
		return
	}
	p.line("")
	for _, l := range t.memory(m, p.msg, p.now(), nil, p.width-2) {
		p.line(" " + l)
	}
	if len(related) > 0 {
		p.line("")
		p.line(" " + fg(t.water).Bold(true).Render(p.msg.Connections))
		for _, r := range related {
			p.line(" " + fg(t.water).Render(fmt.Sprintf("#%d", r.ID)) + "  " + fg(t.text).Render(oneLine(r.Title)))
		}
	}
	p.line("")
}

// Done says that something was made. The detail matters less.
func (p *Printer) Done(what, detail string) {
	s := fg(p.th.water).Bold(true).Render("✓") + " " + fg(p.th.text).Render(what)
	if detail != "" {
		s += "  " + fg(p.th.dim).Render(detail)
	}
	p.line(s)
}

// Note writes something of little importance.
func (p *Printer) Note(s string) { fmt.Fprintln(p.out, fg(p.th.dim).Render(s)) }

// Error writes what went wrong, one problem per line.
func (p *Printer) Error(err error) {
	for l := range strings.SplitSeq(plain(err.Error()), "\n") {
		fmt.Fprintln(p.out, fg(p.th.alert).Bold(true).Render("✗")+" "+fg(p.th.text).Render(l))
	}
}

// Trash writes the deleted memories and how long they can be brought back.
func (p *Printer) Trash(deleted []store.Trashed) {
	t, s := p.th, p.msg
	if len(deleted) == 0 {
		p.Note(s.TrashEmpty)
		return
	}
	p.line("")
	p.line(" " + t.gradient("◉ "+s.Trash, lipgloss.NewStyle().Bold(true), t.surface, t.mid) + "  " + fg(t.dim).Render(fmt.Sprint(len(deleted))))
	p.line("")
	for _, d := range deleted {
		left := max(int(d.Deleted.AddDate(0, 0, store.TrashDays).Sub(p.now()).Hours()/24), 0)
		p.line(" " + fg(t.water).Bold(true).Render(fmt.Sprintf("%5s", fmt.Sprintf("#%d", d.ID))) + "  " + fg(t.text).Render(oneLine(d.Title)) + "  " + fg(t.dim).Render(fmt.Sprintf(s.DaysLeft, left)))
	}
	p.line("")
	p.line(" " + fg(t.text).Render(fmt.Sprintf("cenote restore %d", deleted[0].ID)) + "  " + fg(t.dim).Render(s.Restore) + fg(t.deep).Render("  ·  ") + fg(t.text).Render("cenote trash --empty") + "  " + fg(t.dim).Render(s.EmptyTrash))
	p.line("")
}

// Uninstall says what is going to be removed, before asking. A count below zero is
// unknown.
func (p *Printer) Uninstall(clients []string, program, database string, count int, exists bool) {
	t, s := p.th, p.msg
	agents, memories := strings.Join(clients, ", "), s.UninstallNone
	if agents == "" {
		agents = s.UninstallNone
	}
	if exists {
		memories = ShortPath(database)
		if count >= 0 {
			memories = fmt.Sprintf("%d · %s", count, memories)
		}
	}
	p.line("")
	p.line(" " + t.gradient("◉ "+s.UninstallTitle, lipgloss.NewStyle().Bold(true), t.surface, t.mid))
	p.line("")
	for _, row := range [][2]string{{s.UninstallAgents, agents}, {s.UninstallProgram, ShortPath(program)}, {s.UninstallMemories, memories}} {
		p.line(" " + fg(t.water).Bold(true).Render(fmt.Sprintf("%-10s", row[0])) + fg(t.text).Render(row[1]))
	}
	p.line("")
}

// Ask writes a question and leaves the cursor after it.
func (p *Printer) Ask(question string) {
	fmt.Fprint(p.out, " "+fg(p.th.text).Render(question)+" ")
}

// Clients writes the clients of this computer and which ones are connected.
func (p *Printer) Clients(choices []Choice) {
	t, s := p.th, p.msg
	for _, c := range choices {
		mark, note := fg(t.dim).Render("○"), ""
		switch {
		case c.Err != nil:
			mark, note = fg(t.alert).Render("✗"), fg(t.alert).Render(c.Err.Error())
		case c.State == setup.Connected:
			mark, note = fg(t.water).Render("●"), fg(t.dim).Render(s.SetupConnected)
		case c.State == setup.Outdated:
			mark, note = fg(t.water).Render("●"), fg(t.dim).Render(s.SetupOutdated)
		}
		name := c.Name
		if note != "" {
			name = fmt.Sprintf("%-15s ", name)
		}
		p.line(mark + " " + fg(t.code).Render(fmt.Sprintf("%-15s", c.ID)) + " " + fg(t.text).Render(name) + note)
	}
}
