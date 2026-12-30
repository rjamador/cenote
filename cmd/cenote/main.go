// Command cenote is a local memory shared by AI agents and the person who uses
// them.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"strings"
	"syscall"

	"github.com/charmbracelet/x/ansi"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/rjamador/cenote/internal/mcpserver"
	"github.com/rjamador/cenote/internal/store"
	"github.com/rjamador/cenote/internal/text"
	"github.com/rjamador/cenote/internal/tui"
)

// version is set by the release build.
var version string

func main() {
	if err := run(os.Args[1:], os.Stdout, text.For(text.Locale())); err != nil {
		fmt.Fprintln(os.Stderr, "cenote:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer, messages *text.Messages) error {
	command := ""
	if len(args) > 0 {
		command, args = args[0], args[1:]
	}
	switch {
	case command == "help" || command == "-h" || command == "--help":
		fmt.Fprint(stdout, messages.Usage)
		return nil
	case command == "version" || command == "--version":
		fmt.Fprintln(stdout, "cenote", buildVersion())
		return nil
	case command == "setup":
		return connect(args, stdout, messages)
	case (command == "" || command == "mcp") && len(args) == 0,
		command == "search" && len(args) > 0:
	default:
		return errors.New("\n" + messages.Usage)
	}

	path, err := databasePath()
	if err != nil {
		return err
	}
	st, err := store.Open(path)
	if err != nil {
		return err
	}
	defer st.Close()

	switch command {
	case "mcp":
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		err := mcpserver.New(st, buildVersion()).Run(ctx, &mcp.StdioTransport{})
		if ctx.Err() != nil {
			return nil // asked to stop
		}
		return err
	case "search":
		return search(st, strings.Join(args, " "), stdout, messages)
	}
	tokens, err := mcpserver.SessionTokens(st)
	if err != nil {
		return err
	}
	return tui.Run(st, messages, tokens)
}

func databasePath() (string, error) {
	if path := os.Getenv("CENOTE_DB"); path != "" {
		return path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".cenote", "memory.db"), nil
}

func search(st *store.Store, words string, stdout io.Writer, messages *text.Messages) error {
	results, err := st.Search(store.ParseQuery(words))
	if err != nil {
		return err
	}
	if len(results) == 0 {
		fmt.Fprintln(stdout, messages.NoResults)
	}
	for _, r := range results {
		fmt.Fprintf(stdout, "#%d  %s\n    %s\n", r.ID, oneLine(r.Title), oneLine(r.Snippet))
	}
	return nil
}

// oneLine removes line breaks, and also escape sequences that could control the
// terminal.
func oneLine(s string) string {
	s = strings.Join(strings.Fields(ansi.Strip(s)), " ")
	return strings.Map(func(r rune) rune {
		if r < ' ' || r >= 0x7f && r < 0xa0 {
			return -1
		}
		return r
	}, s)
}

func buildVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return info.Main.Version
	}
	return "(devel)"
}
