package main

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/rjamador/cenote/internal/setup"
	"github.com/rjamador/cenote/internal/store"
	"github.com/rjamador/cenote/internal/text"
)

func TestUninstall(t *testing.T) {
	for name, tt := range map[string]struct {
		args, answers              string
		fails                      bool
		keepsProgram, keepsMemory  bool
		brokenClient, sharedFolder bool
		want                       string
	}{
		"keeps the memories":       {answers: "y\n\n", keepsMemory: true, want: "still in"},
		"deletes the memories":     {answers: "y\ndelete\n", want: "Deleted your memories"},
		"needs the whole word":     {answers: "y\ny\n", keepsMemory: true, want: "still in"},
		"no":                       {answers: "\n", keepsProgram: true, keepsMemory: true, want: "Nothing to change."},
		"no answer at all":         {answers: "", keepsProgram: true, keepsMemory: true, want: "Nothing to change."},
		"nobody to ask":            {fails: true, answers: "none", keepsProgram: true, keepsMemory: true, want: "--yes"},
		"without questions":        {args: "--yes", answers: "none", keepsMemory: true, want: "Disconnected Cursor"},
		"without questions, all":   {args: "--yes --delete-memories", answers: "none", want: "Deleted your memories"},
		"asks once with an option": {args: "--delete-memories", answers: "y\n", want: "Deleted your memories"},
		"unknown option":           {args: "--wat", fails: true, keepsProgram: true, keepsMemory: true, want: "unknown option"},
		"broken settings":          {args: "--yes --delete-memories", brokenClient: true, fails: true, keepsProgram: true, keepsMemory: true, want: "nothing else was deleted"},
		"folder of others":         {args: "--yes", sharedFolder: true, keepsMemory: true, want: "Deleted the program"},
	} {
		t.Run(name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("USERPROFILE", home)
			for _, name := range []string{"APPDATA", "XDG_CONFIG_HOME", "CODEX_HOME", "CLAUDE_CONFIG_DIR", "PATH", "ZDOTDIR", "CENOTE_DB"} {
				t.Setenv(name, "")
			}
			bin := filepath.Join(home, "bin")
			program, cursor := filepath.Join(bin, "cenote"), filepath.Join(home, ".cursor", "mcp.json")
			profile, db := filepath.Join(home, ".zshrc"), filepath.Join(home, ".cenote", "memory.db")
			write := func(path, content string) {
				t.Helper()
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			const before = "alias a=b\n"
			installed := before + "\n# Cenote\nexport PATH=\"" + bin + ":$PATH\"\n"
			write(program, "")
			write(profile, installed)
			write(cursor, `{"mcpServers":{"cenote":{"command":"/old/cenote","args":["mcp"]},"other":{}}}`)
			if tt.brokenClient {
				write(cursor, `{"cenote": oops`)
			}
			if tt.sharedFolder {
				write(filepath.Join(bin, "other"), "")
			}
			// Settings that are broken but have nothing to do with Cenote.
			write(filepath.Join(home, ".gemini", "settings.json"), "{oops")
			st, err := store.Open(db)
			if err != nil {
				t.Fatal(err)
			}
			if _, _, err := st.Save(store.Draft{Title: "a", Content: "b"}, 0); err != nil {
				t.Fatal(err)
			}
			st.Close()
			thisProgram = func() (setup.Server, error) {
				return setup.Server{Command: program, Args: []string{"mcp"}}, nil
			}
			t.Cleanup(func() { thisProgram = setup.ThisProgram })

			var in io.Reader
			if tt.answers != "none" {
				in = strings.NewReader(tt.answers)
			}
			var out strings.Builder
			err = uninstall(strings.Fields(tt.args), in, &out, text.For("en"))
			got := out.String()
			if err != nil {
				got += err.Error()
			}
			if (err != nil) != tt.fails || !strings.Contains(got, tt.want) {
				t.Errorf("printed %q", got)
			}
			exists := func(path string) bool { _, err := os.Stat(path); return err == nil }
			if exists(program) != tt.keepsProgram {
				t.Errorf("the program exists: %v", exists(program))
			}
			if exists(db) != tt.keepsMemory || !tt.keepsMemory && exists(filepath.Dir(db)) {
				t.Errorf("the memories exist: %v", exists(db))
			}
			settings, _ := os.ReadFile(cursor)
			if strings.Contains(string(settings), "/old/cenote") != (tt.keepsProgram && !tt.brokenClient) {
				t.Errorf("settings of the client: %s", settings)
			}
			if !tt.brokenClient && !strings.Contains(string(settings), `"other"`) {
				t.Error("the entry of another server was lost")
			}
			if runtime.GOOS == "windows" {
				return // its PATH is not in a file
			}
			want := before
			if tt.keepsProgram || tt.sharedFolder {
				want = installed
			}
			if data, _ := os.ReadFile(profile); string(data) != want {
				t.Errorf("profile = %q", data)
			}
		})
	}
}
