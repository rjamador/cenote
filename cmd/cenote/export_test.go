package main

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/rjamador/cenote/internal/store"
	"github.com/rjamador/cenote/internal/text"
)

func TestExportAndImport(t *testing.T) {
	dir := t.TempDir()
	open := func(name string) *store.Store {
		st, err := store.Open(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { st.Close() })
		return st
	}
	from, to, file := open("from.db"), open("to.db"), filepath.Join(dir, "copy.json")
	if _, _, err := from.Save(store.Draft{Title: "one", Content: "text"}, 0); err != nil {
		t.Fatal(err)
	}
	messages := text.For("en")

	var out strings.Builder
	if err := export(from, []string{file}, &out, messages); err != nil || !strings.Contains(out.String(), "1 memories exported") {
		t.Fatalf("export printed %q, %v", out.String(), err)
	}
	if info, err := os.Stat(file); err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("the file: %v, %v", info, err)
	}
	if err := export(from, []string{file}, &out, messages); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Errorf("a file was overwritten: %v", err)
	}

	out.Reset()
	if err := load(to, file, nil, &out, messages); err != nil || !strings.Contains(out.String(), "1 added, 0 already here") {
		t.Errorf("import printed %q, %v", out.String(), err)
	}
	// Through a pipe, without files.
	out.Reset()
	if err := export(from, nil, &out, messages); err != nil {
		t.Fatal(err)
	}
	in := strings.NewReader(out.String())
	out.Reset()
	if err := load(to, "-", in, &out, messages); err != nil || !strings.Contains(out.String(), "0 added, 1 already here") {
		t.Errorf("import printed %q, %v", out.String(), err)
	}
	if err := load(to, filepath.Join(dir, "nothing.json"), nil, &out, messages); err == nil {
		t.Error("a missing file was accepted")
	}
}
