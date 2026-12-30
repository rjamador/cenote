package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strings"

	"github.com/rjamador/cenote/internal/setup"
	"github.com/rjamador/cenote/internal/store"
	"github.com/rjamador/cenote/internal/text"
	"github.com/rjamador/cenote/internal/tui"
)

// uninstall is "cenote uninstall": it disconnects the agents and deletes the
// program. The memories stay, unless the person asks for them to go too. It needs
// no network. Without someone to answer, in is nil.
func uninstall(args []string, in io.Reader, stdout io.Writer, messages *text.Messages) error {
	yes, deleteMemories := false, false
	for _, arg := range args {
		switch arg {
		case "--yes":
			yes = true
		case "--delete-memories":
			deleteMemories = true
		default:
			return fmt.Errorf(messages.BadOption, arg)
		}
	}
	if !yes && in == nil {
		return errors.New(messages.UninstallHow)
	}
	program, err := thisProgram()
	if err != nil {
		return err
	}
	connected, err := connectedClients(program)
	if err != nil {
		return err
	}
	db, err := databasePath()
	if err != nil {
		return err
	}
	count, exists := countMemories(db)

	out := tui.NewPrinter(stdout, messages)
	if !yes {
		var names []string
		for _, c := range connected {
			names = append(names, c.Name)
		}
		out.Uninstall(names, program.Command, db, count, exists)
		answers := bufio.NewScanner(in)
		ask := func(question string) string {
			out.Ask(question)
			answers.Scan()
			return strings.ToLower(strings.TrimSpace(answers.Text()))
		}
		if !slices.Contains([]string{"y", "yes", "s", "si", "sí"}, ask(messages.UninstallAsk)) {
			out.Note(messages.SetupNothing)
			return nil
		}
		// A whole word, because this cannot be undone.
		if exists && !deleteMemories {
			deleteMemories = ask(fmt.Sprintf(messages.UninstallAskMemories, messages.UninstallWord)) == messages.UninstallWord
		}
	}

	// First the agents, which would go on looking for the program, and last the
	// memories, so that no error leaves someone without them and with the rest.
	if len(connected) > 0 {
		if err := apply(connected, program, out, messages); err != nil {
			return errors.Join(err, errors.New(messages.UninstallBlocked))
		}
	}
	cleaned, err := setup.RemoveProgram(program.Command)
	if err != nil {
		return err
	}
	out.Done(messages.UninstallProgramDone, tui.ShortPath(program.Command))
	for _, path := range cleaned {
		out.Done(messages.UninstallPathDone, tui.ShortPath(path))
	}
	if exists && deleteMemories {
		if err := setup.RemoveMemories(db); err != nil {
			return err
		}
		out.Done(messages.UninstallMemoriesDone, tui.ShortPath(db))
	} else if exists {
		out.Note(fmt.Sprintf(messages.UninstallKept, tui.ShortPath(db)))
	}
	if other, err := exec.LookPath("cenote"); err == nil {
		out.Note(fmt.Sprintf(messages.UninstallOther, tui.ShortPath(other)))
	}
	return nil
}

// connectedClients returns the clients to disconnect. One whose settings cannot
// be understood only matters if they name Cenote.
func connectedClients(program setup.Server) ([]tui.Choice, error) {
	clients, err := setup.Clients()
	if err != nil {
		return nil, err
	}
	var connected []tui.Choice
	for _, c := range clients {
		state, err := c.State(program)
		if err != nil && c.Mentioned() || state != setup.Disconnected {
			connected = append(connected, tui.Choice{Client: c, State: state, Err: err})
		}
	}
	return connected, nil
}

// countMemories does not create the database if there is none. A count of -1 means
// that it could not be read, which is not a reason to stop.
func countMemories(db string) (count int, exists bool) {
	if _, err := os.Stat(db); err != nil {
		return 0, false
	}
	st, err := store.Open(db)
	if err != nil {
		return -1, true
	}
	defer st.Close()
	current, replaced, err := st.Count()
	if err != nil {
		return -1, true
	}
	return current + replaced, true
}
