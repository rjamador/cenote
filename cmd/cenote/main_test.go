package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/rjamador/cenote/internal/store"
	"github.com/rjamador/cenote/internal/text"
)

func TestCommands(t *testing.T) {
	path := filepath.Join(t.TempDir(), "memory.db")
	t.Setenv("CENOTE_DB", path)
	st, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if _, _, err := st.Save(store.Draft{Title: "Red\x1b[31m", Content: "two\nlines"}, 0); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		args, want string
		fails      bool
	}{
		{"help", "cenote search <words>", false},
		{"version", "cenote ", false},
		{"search nowhere", "Nothing found.\n", false},
		{"search lines", " #1  Red\n", false},
		{"search lines", "two lines\n", false},
		{"search", "Recent  1 of 1", false},
		{"search --wat", `unknown option "--wat"`, true},
		{"read 1", "Red\n\ntwo\nlines\n", false},
		{"read #1", "Red\n", false},
		{"read 9", "no memory #9", true},
		{"read x", "not the number", true},
		{"import", "say which file", true},
		{"import /does/not/exist", "exist", true},
		{"export --wat", "unknown option", true},
		{"export", `"title": "Red`, false},
		{"trash", "The trash is empty.", false},
		{"restore 1", "#1 is not in the trash", true},
		{"restore", "say which one", true},
		{"trash --wat", "unknown option", true},
		{"read", "say which one", true},
		{"--help", "cenote read <id>", false},
		{"setup --help", "cenote read <id>", false},
		{"wat", `unknown command "wat"`, true},
		{"mcp x", "unknown option", true},
	} {
		var out strings.Builder
		err := run(strings.Fields(tt.args), &out, text.For("en"))
		got := out.String()
		if err != nil {
			got += err.Error()
		}
		if (err != nil) != tt.fails || !strings.Contains(got, tt.want) {
			t.Errorf("cenote %s printed %q", tt.args, got)
		}
	}
}
