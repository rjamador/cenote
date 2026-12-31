package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/rjamador/cenote/internal/store"
	"github.com/rjamador/cenote/internal/text"
	"github.com/rjamador/cenote/internal/tui"
)

// trash shows the deleted memories or, with --empty, deletes them for good.
func trash(st *store.Store, args []string, in io.Reader, stdout io.Writer, messages *text.Messages) error {
	deleted, err := st.Trash()
	if err != nil {
		return err
	}
	out := tui.NewPrinter(stdout, messages)
	if !slices.Contains(args, "--empty") || len(deleted) == 0 {
		out.Trash(deleted)
		return nil
	}
	if !slices.Contains(args, "--yes") {
		if in == nil {
			return errors.New(messages.EmptyTrashHow)
		}
		out.Ask(fmt.Sprintf(messages.EmptyTrashAsk, len(deleted)))
		if !saysYes(bufio.NewScanner(in)) {
			out.Note(messages.SetupNothing)
			return nil
		}
	}
	if err := st.EmptyTrash(); err != nil {
		return err
	}
	out.Done(messages.TrashEmptied, "")
	return nil
}

func restore(st *store.Store, arg string, stdout io.Writer, messages *text.Messages) error {
	id, err := parseID(arg, messages)
	if err != nil {
		return err
	}
	err = st.Restore(id)
	if errors.Is(err, store.ErrNotFound) {
		return fmt.Errorf(messages.NotInTrash, id)
	}
	if err != nil {
		return err
	}
	tui.NewPrinter(stdout, messages).Done(fmt.Sprintf(messages.Restored, id), "")
	return nil
}

// person returns where to read answers from, or nil if nobody can answer.
func person(stdout io.Writer) io.Reader {
	if isTerminal(os.Stdin) && isTerminal(stdout) {
		return os.Stdin
	}
	return nil
}

func answer(in *bufio.Scanner) string {
	in.Scan()
	return strings.ToLower(strings.TrimSpace(in.Text()))
}

func saysYes(in *bufio.Scanner) bool {
	return slices.Contains([]string{"y", "yes", "s", "si", "sí"}, answer(in))
}
