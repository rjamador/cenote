package tui

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/rjamador/cenote/internal/store"
)

// editedMsg says that the editor was closed.
type editedMsg struct {
	id       int64 // 0 for a new memory
	path     string
	original string // the text that the editor was opened with
	verbatim bool   // the content ended without a line break
	err      error
}

// edit opens a text in the user's editor.
func edit(id int64, text string, verbatim bool) tea.Cmd {
	msg := editedMsg{id: id, original: text, verbatim: verbatim}
	f, err := os.CreateTemp("", "cenote-*.md") // readable only by the user
	if err == nil {
		msg.path = f.Name()
		_, err = f.WriteString(text)
		err = errors.Join(err, f.Close())
	}
	if err != nil {
		msg.err = err
		return func() tea.Msg { return msg }
	}
	args := append(editorCommand(), msg.path)
	return tea.ExecProcess(exec.Command(args[0], args[1:]...), func(err error) tea.Msg {
		msg.err = err
		return msg
	})
}

func editorCommand() []string {
	for _, name := range []string{"VISUAL", "EDITOR"} {
		if args := strings.Fields(os.Getenv(name)); len(args) > 0 {
			return args // may have options, as in "code --wait"
		}
	}
	if runtime.GOOS == "windows" {
		return []string{"notepad"}
	}
	return []string{"vi"}
}

// format writes a memory the way people edit it: title, tags, content.
func format(m store.Memory) string {
	return m.Title + "\ntags: " + strings.Join(m.Tags, ", ") + "\n\n" + m.Content
}

// parse is the opposite of format. The tags line is optional.
func parse(text string) store.Draft {
	title, rest, _ := strings.Cut(strings.TrimLeft(text, "\r\n"), "\n")
	d := store.Draft{Title: title, Author: "human"}
	if line, after, _ := strings.Cut(rest, "\n"); strings.HasPrefix(strings.ToLower(line), "tags:") {
		d.Tags = []string{strings.TrimSpace(line[len("tags:"):])}
		rest = after
	}
	if line, after, ok := strings.Cut(rest, "\n"); ok && strings.TrimSpace(line) == "" {
		rest = after
	}
	d.Content = rest
	return d
}

// edited saves what came back from the editor. If that fails, the file stays so
// that no text is lost.
func (m *model) edited(msg editedMsg) {
	keep := func(reason any) {
		m.status, m.failed = fmt.Sprintf(m.msg.EditorFailed, reason, msg.path), true
	}
	if msg.err != nil {
		keep(msg.err)
		return
	}
	data, err := os.ReadFile(msg.path)
	if err != nil {
		keep(err)
		return
	}
	edited := string(data)
	if msg.verbatim {
		edited = strings.TrimSuffix(edited, "\n") // editors add one
	}
	if edited == msg.original || msg.id == 0 && strings.TrimSpace(edited) == strings.TrimSpace(msg.original) {
		os.Remove(msg.path)
		m.say("%s", m.msg.Unchanged)
		return
	}
	m.view = viewList
	d, id := parse(edited), msg.id
	if strings.TrimSpace(d.Title) == "" || strings.TrimSpace(d.Content) == "" {
		keep(m.msg.NoContent)
		return
	}
	if id == 0 {
		id, _, err = m.st.Save(d, 0)
	} else {
		err = m.st.Update(id, d)
	}
	if err != nil {
		keep(err)
		return
	}
	os.Remove(msg.path)
	m.data = analysis{}
	if msg.id == 0 {
		m.input.Reset() // the new memory may not match the search
	}
	m.reload()
	m.pick(id)
	m.say(m.msg.Saved, id)
}
