package store

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

func open(t testing.TB) *Store {
	t.Helper()
	// Characters with a meaning in URIs must work in the path.
	s, err := Open(filepath.Join(t.TempDir(), "a b#c%20", "memory.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func save(t testing.TB, s *Store, title, content string, tags ...string) int64 {
	t.Helper()
	id, _, err := s.Save(Draft{Title: title, Content: content, Tags: tags, Author: "test"}, 0)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func ids(t *testing.T, s *Store, q Query) string {
	t.Helper()
	found, err := s.Search(q)
	if err != nil {
		t.Fatalf("Search(%+v): %v", q, err)
	}
	var out []string
	for _, r := range found {
		out = append(out, fmt.Sprint(r.ID))
	}
	return strings.Join(out, " ")
}

func TestSaveKeepsContentVerbatim(t *testing.T) {
	s := open(t)
	content := "  línea 1\r\n\n\tcode()  \n"
	id := save(t, s, " A \n title ", content, "Go", "go", "a,b", " ")
	m, err := s.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	if m.Content != content {
		t.Errorf("content = %q", m.Content)
	}
	if m.Title != "A title" || strings.Join(m.Tags, "|") != "go|a|b" || m.Author != "test" {
		t.Errorf("memory = %+v", m)
	}
}

func TestSaveTwice(t *testing.T) {
	s := open(t)
	a, b := save(t, s, "x", "y"), save(t, s, "x", "y")
	if a != b {
		t.Errorf("saved twice: #%d and #%d", a, b)
	}
	for _, d := range []Draft{{Title: " ", Content: "x"}, {Title: "x", Content: "\n"}} {
		if _, _, err := s.Save(d, 0); err == nil {
			t.Errorf("Save(%+v) accepted an empty field", d)
		}
	}
}

func TestReplace(t *testing.T) {
	s := open(t)
	old := save(t, s, "Database", "We use Postgres")
	newer, _, err := s.Save(Draft{Title: "Database", Content: "We use SQLite"}, old)
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(t, s, Query{Text: "database"}); got != fmt.Sprint(newer) {
		t.Errorf("search found %s, want only the new one", got)
	}
	if got := ids(t, s, Query{Text: "postgres", Replaced: true}); got != fmt.Sprint(old) {
		t.Errorf("search with Replaced found %q", got)
	}
	if _, _, err := s.Save(Draft{Title: "Database", Content: "Other"}, old); err == nil || !strings.Contains(err.Error(), "already replaced") {
		t.Errorf("replacing twice: %v", err)
	}
	if _, _, err := s.Save(Draft{Title: "a", Content: "b"}, 99); !errors.Is(err, ErrNotFound) {
		t.Errorf("replacing a missing one: %v", err)
	}
	if current, replaced, _ := s.Count(); current != 1 || replaced != 1 {
		t.Errorf("Count = %d, %d", current, replaced)
	}
	if err := s.Delete(newer); err != nil {
		t.Fatal(err)
	}
	if got := ids(t, s, Query{Text: "postgres"}); got != fmt.Sprint(old) {
		t.Errorf("after deleting the new one, found %q", got)
	}
}

func TestUpdateAndDelete(t *testing.T) {
	s := open(t)
	id := save(t, s, "one", "alpha")
	if err := s.Update(id, Draft{Title: "two", Content: "beta"}); err != nil {
		t.Fatal(err)
	}
	if ids(t, s, Query{Text: "alpha"}) != "" || ids(t, s, Query{Text: "beta"}) == "" {
		t.Error("the index does not follow updates")
	}
	if err := s.Delete(id); err != nil {
		t.Fatal(err)
	}
	if ids(t, s, Query{Text: "beta"}) != "" {
		t.Error("the index does not follow deletions")
	}
	if save(t, s, "three", "gamma") == id {
		t.Error("the ID of a deleted memory was reused")
	}
	if !errors.Is(s.Delete(id), ErrNotFound) || !errors.Is(s.Update(id, Draft{Title: "a", Content: "b"}), ErrNotFound) {
		t.Error("want ErrNotFound for a deleted memory")
	}
}

func TestSearch(t *testing.T) {
	s := open(t)
	decision := save(t, s, "Decisión de base de datos", "Elegimos SQLite por su simplicidad", "almena")
	errs := save(t, s, "Error in CI", "x509: certificate signed by unknown authority", "ci")
	for _, tt := range []struct {
		text string
		want int64
	}{
		{"decision", decision}, // without the accent
		{"decisiones", decision},
		{"sqli", decision}, // while typing
		{"¿qué base de datos elegimos?", decision},
		{"certificates", errs},
		{"x509", errs},
		{`"unknown" OR (authority*`, errs}, // FTS5 syntax is only text
		{"ALMENA", decision},
	} {
		if got := ids(t, s, Query{Text: tt.text}); got != fmt.Sprint(tt.want) {
			t.Errorf("search %q found %q, want %d", tt.text, got, tt.want)
		}
	}
	for _, text := range []string{`"`, "* ()", "zzz", "NOT -"} {
		if got := ids(t, s, Query{Text: text}); got != "" {
			t.Errorf("search %q found %q", text, got)
		}
	}
	if got := ids(t, s, Query{}); got != fmt.Sprint(errs, decision) {
		t.Errorf("recent = %q", got)
	}
	if got := ids(t, s, Query{Tag: "CI"}); got != fmt.Sprint(errs) {
		t.Errorf("tag = %q", got)
	}
	if got := ids(t, s, Query{Tag: "c"}); got != "" {
		t.Errorf("part of a tag matched %q", got)
	}
}

// A rare word must not beat the project that the search names.
func TestSearchPutsTheNamedProjectFirst(t *testing.T) {
	s := open(t)
	save(t, s, "Arena", "Decisiones del usuario", "arena-caos")
	want := map[string]bool{}
	for i := range 10 {
		want[fmt.Sprint(save(t, s, fmt.Sprint("Almena ", i), "decision", "almena", "go"))] = true
	}
	found := strings.Fields(ids(t, s, Query{Text: "decisiones almena"}))
	if len(found) != 11 || found[10] != "1" {
		t.Errorf("found %v, want #1 last", found)
	}
	if got := strings.Fields(ids(t, s, Query{Text: "decision arena caos"})); got[0] != "1" {
		t.Errorf("a project of two words: found %v, want #1 first", got)
	}
}

func TestParseQuery(t *testing.T) {
	if q := ParseQuery("  error #Go in # ci"); q.Tag != "Go" || q.Text != "error in # ci" {
		t.Errorf("ParseQuery = %+v", q)
	}
}

func TestSeveralProcesses(t *testing.T) {
	path := filepath.Join(t.TempDir(), "memory.db")
	const stores, each = 4, 25
	var wg sync.WaitGroup
	for i := range stores {
		wg.Go(func() {
			s, err := Open(path) // also races to create the schema
			if err != nil {
				t.Error(err)
				return
			}
			defer s.Close()
			for j := range each {
				if _, _, err := s.Save(Draft{Title: fmt.Sprint(i, "-", j), Content: "x"}, 0); err != nil {
					t.Error(err)
				}
			}
		})
	}
	wg.Wait()
	a, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	if n, _, _ := a.Count(); n != stores*each {
		t.Errorf("Count = %d, want %d", n, stores*each)
	}
	b, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	before, _ := a.ChangeCount()
	save(t, b, "from b", "x")
	if after, _ := a.ChangeCount(); after == before {
		t.Error("ChangeCount does not notice another connection")
	}
}

func TestPrivateFile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no Unix permissions")
	}
	path := filepath.Join(t.TempDir(), "memory.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	save(t, s, "a", "b")
	for _, suffix := range []string{"", "-wal", "-shm"} {
		info, err := os.Stat(path + suffix)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Errorf("memory.db%s has mode %v", suffix, info.Mode().Perm())
		}
	}
}

func TestNewerDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "memory.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	s.db.Exec("PRAGMA user_version = 99")
	s.Close()
	if _, err := Open(path); err == nil || !strings.Contains(err.Error(), "newer version") {
		t.Errorf("err = %v", err)
	}
}

func BenchmarkSearch(b *testing.B) {
	s := open(b)
	words := strings.Fields("server deploy cache index query timeout retry token schema build release config memory agent panel route field error test layout")
	for i := range 10_000 {
		var text strings.Builder
		for j := range 200 {
			text.WriteString(words[(i*7+j*j+i*j)%len(words)] + fmt.Sprint((i+j)%997) + " ")
		}
		save(b, s, fmt.Sprintf("Note %d", i), text.String(), "bench")
	}
	for b.Loop() {
		if _, err := s.Search(Query{Text: "cache42 timeout17"}); err != nil {
			b.Fatal(err)
		}
	}
}

func TestMigrateFromTheFirstVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "memory.db")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(migrations[0] + `PRAGMA user_version = 1;
		INSERT INTO memories(title, content, created_at, updated_at) VALUES ('kept', 'old data', 1, 1)`); err != nil {
		t.Fatal(err)
	}
	db.Close()
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if got := ids(t, s, Query{Text: "old data"}); got != "1" {
		t.Errorf("found %q after migrating", got)
	}
	if _, _, err := s.Save(Draft{Title: "new", Content: "x", Related: []int64{1}}, 0); err != nil {
		t.Error(err)
	}
}

func TestLinks(t *testing.T) {
	s := open(t)
	a, b := save(t, s, "a", "x"), save(t, s, "b", "x")
	for range 2 { // the second time, the memory already exists
		if _, _, err := s.Save(Draft{Title: "c", Content: "x", Related: []int64{a, b, a}}, 0); err != nil {
			t.Fatal(err)
		}
	}
	if links, _ := s.Links(); len(links) != 2 {
		t.Errorf("links = %+v", links)
	}
	if _, _, err := s.Save(Draft{Title: "d", Content: "x", Related: []int64{99}}, 0); !errors.Is(err, ErrNotFound) {
		t.Errorf("a link to nothing: %v", err)
	}
	if n, _, _ := s.Count(); n != 3 {
		t.Error("a memory with a broken link was saved")
	}
	s.Delete(a)
	if links, _ := s.Links(); len(links) != 1 {
		t.Errorf("links after deleting = %+v", links)
	}
}

func TestUses(t *testing.T) {
	s := open(t)
	id := save(t, s, "a", "x")
	s.db.Exec("INSERT INTO uses(at, client, tool) VALUES (1, 'old', 'read')")
	for _, u := range []Use{{Client: "c", Tool: "read", Memory: id, Tokens: 7}, {Client: "c", Tool: "search", Query: "q"}} {
		if err := s.Log(u); err != nil {
			t.Fatal(err)
		}
	}
	uses, err := s.Uses(time.Now().Add(-time.Hour))
	if err != nil || len(uses) != 2 || uses[0].Memory != id || uses[0].Tokens != 7 || uses[1].Query != "q" {
		t.Errorf("uses = %+v, %v", uses, err)
	}
	if all, _ := s.Uses(time.Unix(0, 0)); len(all) != 2 {
		t.Error("uses older than a year were kept")
	}
}
