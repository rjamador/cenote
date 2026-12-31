package main

import (
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rjamador/cenote/internal/store"
	"github.com/rjamador/cenote/internal/text"
)

func TestTrash(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "memory.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	for _, title := range []string{"one", "two"} {
		id, _, err := st.Save(store.Draft{Title: title, Content: "x"}, 0)
		if err != nil {
			t.Fatal(err)
		}
		if err := st.Delete(id); err != nil {
			t.Fatal(err)
		}
	}
	do := func(args string, in io.Reader, want string, fails bool, left int) {
		t.Helper()
		var out strings.Builder
		err := trash(st, strings.Fields(args), in, &out, text.For("en"))
		if id, ok := strings.CutPrefix(args, "restore "); ok {
			err = restore(st, id, &out, text.For("en"))
		}
		got := out.String()
		if err != nil {
			got += err.Error()
		}
		if n, _ := st.TrashCount(); (err != nil) != fails || !strings.Contains(got, want) || n != left {
			t.Errorf("trash %s left %d and printed %q", args, n, got)
		}
	}
	do("", nil, "two  29 days left", false, 2)
	do("restore 1", nil, "Restored #1", false, 1)
	do("--empty", nil, "--yes", true, 1)
	do("--empty", strings.NewReader("\n"), "Nothing to change.", false, 1)
	do("--empty", strings.NewReader("y\n"), "The trash is empty now", false, 0)
}
