package store

import (
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestTrash(t *testing.T) {
	s := open(t)
	old := save(t, s, "old", "alpha", "db")
	other := save(t, s, "other", "beta")
	newer, _, err := s.Save(Draft{Title: "new", Content: "gamma", Tags: []string{"db", "x"}, Author: "me", Related: []int64{other}}, old)
	if err != nil {
		t.Fatal(err)
	}
	before := fmt.Sprint(s.all(t))
	do := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}

	// In any order, everything comes back as it was.
	orders := [][]int64{{old, other, newer}, {old, newer, other}, {other, old, newer}, {other, newer, old}, {newer, old, other}, {newer, other, old}}
	for _, deleted := range orders {
		for _, restored := range orders {
			for _, id := range deleted {
				do(s.Delete(id))
			}
			if current, replaced, _ := s.Count(); current+replaced != 0 || ids(t, s, Query{Text: "alpha"}) != "" {
				t.Fatal("a deleted memory can still be seen")
			}
			for _, id := range restored {
				do(s.Restore(id))
			}
			if got := fmt.Sprint(s.all(t)); got != before {
				t.Fatalf("deleted %v, restored %v:\n%s\nwant\n%s", deleted, restored, got, before)
			}
		}
	}
	if ids(t, s, Query{Text: "gamma"}) != fmt.Sprint(newer) {
		t.Error("a restored memory cannot be found")
	}

	// The other end was deleted for good.
	do(s.Delete(other))
	do(s.Delete(newer))
	do(s.Erase(other))
	do(s.Restore(newer))
	if links, _ := s.Links(); len(links) != 0 {
		t.Errorf("links = %v", links)
	}
	if !errors.Is(s.Restore(other), ErrNotFound) || !errors.Is(s.Erase(other), ErrNotFound) || !errors.Is(s.Delete(other), ErrNotFound) {
		t.Error("want ErrNotFound for a memory that was deleted for good")
	}
	do(s.Delete(old))
	do(s.EmptyTrash())
	if n, _ := s.TrashCount(); n != 0 {
		t.Errorf("%d left", n)
	}
}

func TestOldTrashIsForgotten(t *testing.T) {
	s := open(t)
	for _, days := range []int{TrashDays - 1, TrashDays + 1} {
		id := save(t, s, fmt.Sprint(days), "x")
		if err := s.Delete(id); err != nil {
			t.Fatal(err)
		}
		if _, err := s.db.Exec("UPDATE trash SET deleted_at = ? WHERE id = ?", time.Now().AddDate(0, 0, -days).Unix(), id); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.migrate(); err != nil { // as when it opens
		t.Fatal(err)
	}
	if left, _ := s.Trash(); len(left) != 1 || left[0].Title != fmt.Sprint(TrashDays-1) {
		t.Errorf("left = %+v", left)
	}
}

// all returns every memory and link, to compare them.
func (s *Store) all(t *testing.T) (out []any) {
	t.Helper()
	found, err := s.Search(Query{Replaced: true, Limit: 1000})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range found {
		m, err := s.Get(r.ID)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, m)
	}
	links, err := s.Links()
	if err != nil {
		t.Fatal(err)
	}
	return append(out, links)
}
