package store

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func TestExportAndImport(t *testing.T) {
	from := open(t)
	save(t, from, "deleted", "x")
	if err := from.Delete(1); err != nil {
		t.Fatal(err)
	}
	old := save(t, from, "old", "alpha", "db")
	other := save(t, from, "Señal <b> & \"x\"", "line\n\n  two \t\n", "a", "b")
	if _, _, err := from.Save(Draft{Title: "new", Content: "gamma", Author: "me", Related: []int64{other}}, old); err != nil {
		t.Fatal(err)
	}
	var file bytes.Buffer
	if n, err := from.Export(&file); err != nil || n != 3 {
		t.Fatalf("Export = %d, %v", n, err)
	}
	if strings.Contains(file.String(), "deleted") {
		t.Error("the trash was exported")
	}

	// A new database is the same, also in its IDs, and importing twice too.
	to := open(t)
	for _, want := range []string{"3 0", "0 3"} {
		added, skipped, err := to.Import(bytes.NewReader(file.Bytes()))
		if err != nil || fmt.Sprint(added, skipped) != want {
			t.Fatalf("Import = %d, %d, %v", added, skipped, err)
		}
		if got, want := fmt.Sprint(to.all(t)), fmt.Sprint(from.all(t)); got != want {
			t.Fatalf("got\n%s\nwant\n%s", got, want)
		}
	}
	if id := save(t, to, "next", "x"); id != 5 {
		t.Errorf("the next ID is %d", id)
	}

	// With other memories there, IDs change but the connections stay.
	mixed := open(t)
	save(t, mixed, "mine", "x")
	mine := save(t, mixed, "old", "alpha") // it was not replaced here yet
	if _, _, err := mixed.Import(bytes.NewReader(file.Bytes())); err != nil {
		t.Fatal(err)
	}
	m, _ := mixed.Get(mine)
	by, err := mixed.Get(m.ReplacedBy)
	if err != nil || by.Title != "new" || by.Author != "me" {
		t.Errorf("replaced by %+v, %v", by, err)
	}
	if related, _ := mixed.Related(by.ID); len(related) != 1 {
		t.Errorf("related = %v", related)
	}
}

func TestImportRefusesBadFiles(t *testing.T) {
	memory := func(id int, title, rest string) string {
		return fmt.Sprintf(`{"id":%d,"title":%q,"content":"c%d","created":"2026-01-02T03:04:05Z","updated":"2026-01-02T03:04:05Z"%s}`, id, title, id, rest)
	}
	file := func(memories ...string) string {
		return `{"format":"cenote","version":1,"memories":[` + strings.Join(memories, ",") + `],"links":[{"source":1,"target":1,"relation":"relates_to"},{"source":1,"target":2,"relation":"wat"},{"source":1,"target":9,"relation":"relates_to"}]}`
	}
	s := open(t)
	for name, bad := range map[string]string{
		"not JSON":        "oops",
		"something else":  `{"memories":[]}`,
		"newer":           `{"format":"cenote","version":2}`,
		"repeated ID":     file(memory(1, "a", ""), memory(1, "b", "")),
		"negative ID":     file(memory(-1, "a", "")),
		"half is good":    file(memory(1, "a", ""), memory(2, " ", "")),
		"date is a joke":  strings.Replace(file(memory(1, "a", "")), "2026-01-02T03:04:05Z", "yesterday", 1),
		"cut in the half": file(memory(1, "a", ""))[:60],
	} {
		if _, _, err := s.Import(strings.NewReader(bad)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if current, _, _ := s.Count(); current != 0 {
		t.Errorf("%d memories were left", current)
	}

	// Two that replace each other would both be hidden for ever.
	circle := file(memory(1, "a", `,"replaced_by":2`), memory(2, "b", `,"replaced_by":3`), memory(3, "c", `,"replaced_by":1`))
	if _, _, err := s.Import(strings.NewReader(circle)); err != nil {
		t.Fatal(err)
	}
	if current, replaced, _ := s.Count(); current != 1 || replaced != 2 {
		t.Errorf("Count = %d, %d", current, replaced)
	}
	if links, _ := s.Links(); len(links) != 0 {
		t.Errorf("links = %v", links)
	}
}
