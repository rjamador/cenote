// Command cenote is a local memory shared by AI agents and the person who uses
// them.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/rjamador/cenote/internal/mcpserver"
	"github.com/rjamador/cenote/internal/store"
	"github.com/rjamador/cenote/internal/text"
	"github.com/rjamador/cenote/internal/tui"
)

// version is set by the release build.
var version string

func main() {
	messages := text.For(text.Locale())
	if err := run(os.Args[1:], os.Stdout, messages); err != nil {
		tui.NewPrinter(os.Stderr, messages).Error(err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer, messages *text.Messages) error {
	command := ""
	if len(args) > 0 {
		command, args = args[0], args[1:]
	}
	if command == "help" || isHelp(command) || slices.ContainsFunc(args, isHelp) {
		tui.NewPrinter(stdout, messages).Help()
		return nil
	}
	switch command {
	case "version", "--version":
		fmt.Fprintln(stdout, "cenote", buildVersion())
		return nil
	case "setup":
		return connect(args, stdout, messages)
	case "uninstall":
		return uninstall(args, person(stdout), stdout, messages)
	case "", "search":
	case "mcp":
		if len(args) > 0 {
			return fmt.Errorf(messages.BadOption, args[0])
		}
	case "read":
		if len(args) != 1 {
			return errors.New(messages.NeedsID)
		}
	case "restore":
		if len(args) != 1 {
			return errors.New(messages.NeedsTrashID)
		}
	case "import":
		if len(args) != 1 {
			return errors.New(messages.NeedsFile)
		}
	case "export":
		if len(args) > 1 {
			return fmt.Errorf(messages.BadOption, args[1])
		}
		if len(args) == 1 && strings.HasPrefix(args[0], "--") {
			return fmt.Errorf(messages.BadOption, args[0])
		}
	case "trash":
		for _, arg := range args {
			if arg != "--empty" && arg != "--yes" {
				return fmt.Errorf(messages.BadOption, arg)
			}
		}
	default:
		return fmt.Errorf(messages.BadCommand, command)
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
		return search(st, args, stdout, messages)
	case "read":
		return read(st, args[0], stdout, messages)
	case "restore":
		return restore(st, args[0], stdout, messages)
	case "import":
		return load(st, args[0], os.Stdin, stdout, messages)
	case "export":
		return export(st, args, stdout, messages)
	case "trash":
		return trash(st, args, person(stdout), stdout, messages)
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

func isHelp(arg string) bool { return arg == "-h" || arg == "--help" }

// search shows a few memories, which are what a person can read at a glance.
// Without words, they are the most recent ones.
func search(st *store.Store, args []string, stdout io.Writer, messages *text.Messages) error {
	limit := 10
	var words []string
	for _, arg := range args {
		switch {
		case arg == "--all":
			limit = math.MaxInt32
		case strings.HasPrefix(arg, "--"):
			return fmt.Errorf(messages.BadOption, arg)
		default:
			words = append(words, arg)
		}
	}
	text := strings.Join(words, " ")
	query := store.ParseQuery(text)
	query.Limit = math.MaxInt32 // to say how many there are
	results, err := st.Search(query)
	if err != nil {
		return err
	}
	tui.NewPrinter(stdout, messages).Results(results, text, limit)
	return nil
}

func parseID(arg string, messages *text.Messages) (int64, error) {
	id, err := strconv.ParseInt(strings.TrimPrefix(arg, "#"), 10, 64)
	if err != nil {
		return 0, fmt.Errorf(messages.BadID, arg)
	}
	return id, nil
}

func read(st *store.Store, arg string, stdout io.Writer, messages *text.Messages) error {
	id, err := parseID(arg, messages)
	if err != nil {
		return err
	}
	m, err := st.Get(id)
	if errors.Is(err, store.ErrNotFound) {
		return fmt.Errorf(messages.NoMemory, id)
	}
	if err != nil {
		return err
	}
	ids, err := st.Related(id)
	if err != nil {
		return err
	}
	var related []store.Memory
	for _, other := range ids {
		if r, err := st.Get(other); err == nil {
			related = append(related, r)
		}
	}
	tui.NewPrinter(stdout, messages).Memory(&m, related)
	return nil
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
