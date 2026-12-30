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
		{"help", "Usage:", false},
		{"version", "cenote ", false},
		{"search nowhere", "Nothing found.\n", false},
		{"search lines", "#1  Red\n    two lines\n", false},
		{"search", "Usage:", true},
		{"wat", "Usage:", true},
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
