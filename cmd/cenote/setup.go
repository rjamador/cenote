package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/charmbracelet/x/term"

	"github.com/rjamador/cenote/internal/setup"
	"github.com/rjamador/cenote/internal/text"
	"github.com/rjamador/cenote/internal/tui"
)

// thisProgram is replaced in the tests, which run from a temporary program.
var thisProgram = setup.ThisProgram

// connect is "cenote setup": it connects the AI clients that the person picks,
// in a menu or by name, and never any other.
func connect(args []string, stdout io.Writer, messages *text.Messages) error {
	remove, list := false, false
	var ids []string
	for _, arg := range args {
		switch {
		case arg == "--remove":
			remove = true
		case arg == "--list":
			list = true
		case strings.HasPrefix(arg, "-"):
			return errors.New("\n" + messages.Usage)
		default:
			ids = append(ids, arg)
		}
	}
	if list && (remove || len(ids) > 0) || remove && len(ids) == 0 {
		return errors.New("\n" + messages.Usage)
	}
	server, err := thisProgram()
	if err != nil {
		return err
	}
	clients, err := setup.Clients()
	if err != nil {
		return err
	}

	var choices []tui.Choice
	var missing, known []string
	for _, c := range clients {
		known = append(known, c.ID)
		if len(ids) > 0 && !slices.Contains(ids, c.ID) {
			continue
		}
		state, err := c.State(server)
		// Whoever names a client knows that it is there.
		if len(ids) == 0 && !c.Detected && state == setup.Disconnected && err == nil {
			missing = append(missing, c.Name)
			continue
		}
		on := state != setup.Disconnected
		if len(ids) > 0 {
			on = !remove
		}
		choices = append(choices, tui.Choice{Client: c, State: state, Err: err, On: on})
	}
	for _, id := range ids {
		if !slices.Contains(known, id) {
			return fmt.Errorf(messages.SetupUnknown, id, strings.Join(known, ", "))
		}
	}
	if len(choices) == 0 {
		fmt.Fprintln(stdout, messages.SetupNone)
		return nil
	}

	if len(ids) == 0 {
		if list || !isTerminal(os.Stdin) || !isTerminal(stdout) {
			for _, c := range choices {
				note := map[setup.State]string{setup.Connected: messages.SetupConnected, setup.Outdated: messages.SetupOutdated}[c.State]
				if c.Err != nil {
					note = c.Err.Error()
				}
				fmt.Fprintln(stdout, strings.TrimRight(fmt.Sprintf("%-15s %-15s %s", c.ID, c.Name, note), " "))
			}
			return nil
		}
		if ok, err := tui.Choose(choices, missing, messages); err != nil || !ok {
			return err
		}
	}
	return apply(choices, server, stdout, messages)
}

// apply makes the changes, and goes on if one fails.
func apply(choices []tui.Choice, server setup.Server, stdout io.Writer, messages *text.Messages) error {
	var failed error
	changed, connected := false, false
	for _, c := range choices {
		if c.Err != nil {
			// In the menu it could not be chosen, and it was shown there.
			failed = errors.Join(failed, fmt.Errorf("%s (%s): %w", c.Name, c.Path, c.Err))
			continue
		}
		if !c.Changes() {
			continue
		}
		do, done := c.Disconnect, messages.SetupRemoved
		if c.On {
			do, done = func() error { return c.Connect(server) }, messages.SetupDone
		}
		if err := do(); err != nil {
			failed = errors.Join(failed, fmt.Errorf("%s (%s): %w", c.Name, c.Path, err))
			continue
		}
		changed, connected = true, connected || c.On
		fmt.Fprintf(stdout, done, c.Name, c.Path)
	}
	if connected {
		fmt.Fprintln(stdout, messages.SetupRestart)
	}
	if !changed && failed == nil {
		fmt.Fprintln(stdout, messages.SetupNothing)
	}
	return failed
}

func isTerminal(f any) bool {
	file, ok := f.(*os.File)
	return ok && term.IsTerminal(file.Fd())
}
