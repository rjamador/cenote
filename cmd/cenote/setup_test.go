package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rjamador/cenote/internal/setup"
	"github.com/rjamador/cenote/internal/text"
)

func TestSetup(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	for _, name := range []string{"APPDATA", "XDG_CONFIG_HOME", "CODEX_HOME", "CLAUDE_CONFIG_DIR", "PATH"} {
		t.Setenv(name, "")
	}
	thisProgram = func() (setup.Server, error) {
		return setup.Server{Command: "/bin/cenote", Args: []string{"mcp"}}, nil
	}
	t.Cleanup(func() { thisProgram = setup.ThisProgram })
	cursor, codex := filepath.Join(home, ".cursor", "mcp.json"), filepath.Join(home, ".codex", "config.toml")

	do := func(args, want string, fails bool) {
		t.Helper()
		var out strings.Builder
		err := run(strings.Fields("setup "+args), &out, text.For("en"))
		got := out.String()
		if err != nil {
			got += err.Error()
		}
		if (err != nil) != fails || !strings.Contains(got, want) {
			t.Errorf("cenote setup %s printed %q", args, got)
		}
	}
	do("--list", "No known AI client", false)
	for _, dir := range []string{".cursor", ".codex"} {
		if err := os.Mkdir(filepath.Join(home, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	do("", "○ cursor          Cursor\n", false) // no terminal: it only shows the list
	do("cursor", "Connected Cursor", false)
	do("cursor", "Nothing to change.", false)
	do("--list", "● cursor          Cursor          connected", false)
	if _, err := os.Stat(codex); err == nil {
		t.Error("a client that nobody chose was connected")
	}
	do("--remove cursor", "Disconnected Cursor", false)
	do("wat", "unknown client", true)
	do("--remove", "say which clients", true)
	do("--wat", "unknown option", true)
	if err := os.WriteFile(cursor, []byte("{oops"), 0o600); err != nil {
		t.Fatal(err)
	}
	do("cursor codex", "Connected Codex", true)
	if data, _ := os.ReadFile(cursor); string(data) != "{oops" {
		t.Errorf("a broken file was changed: %s", data)
	}
}
