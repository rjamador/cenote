package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/rjamador/cenote/internal/store"
	"github.com/rjamador/cenote/internal/text"
	"github.com/rjamador/cenote/internal/tui"
)

// export writes the memories to a new file. With "-", or without a name when the
// output is not a terminal, it writes them to the output.
func export(st *store.Store, args []string, stdout io.Writer, messages *text.Messages) error {
	path := ""
	if len(args) > 0 {
		path = args[0]
	} else if isTerminal(stdout) {
		path = "cenote-" + time.Now().Format(time.DateOnly) + ".json"
	}
	if path == "" || path == "-" {
		_, err := st.Export(stdout)
		return err
	}
	// Only its owner can read it, like the database, and nothing is overwritten.
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if errors.Is(err, os.ErrExist) {
		return fmt.Errorf(messages.FileExists, path)
	}
	if err != nil {
		return err
	}
	count, err := st.Export(f)
	if err = errors.Join(err, f.Sync(), f.Close()); err != nil {
		os.Remove(path) // half a copy is worse than none
		return err
	}
	out := tui.NewPrinter(stdout, messages)
	out.Done(fmt.Sprintf(messages.Exported, count), tui.ShortPath(path))
	out.Note(messages.ExportedNote)
	return nil
}

func load(st *store.Store, path string, in io.Reader, stdout io.Writer, messages *text.Messages) error {
	if path != "-" {
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		in = f
	}
	added, skipped, err := st.Import(in)
	if err != nil {
		return err
	}
	tui.NewPrinter(stdout, messages).Done(fmt.Sprintf(messages.Imported, added, skipped), "")
	return nil
}
