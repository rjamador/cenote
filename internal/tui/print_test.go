package tui

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"github.com/rjamador/cenote/internal/store"
	"github.com/rjamador/cenote/internal/text"
)

func TestHelpIsAligned(t *testing.T) {
	for _, lang := range []string{"en", "es"} {
		var out bytes.Buffer
		NewPrinter(&out, text.For(lang)).Help()
		column := 0
		for _, l := range strings.Split(out.String(), "\n") {
			if !strings.HasPrefix(l, "   ") {
				continue
			}
			i := strings.LastIndex(l, "  ") + 2
			if at := ansi.StringWidth(l[:i]); column != 0 && at != column {
				t.Errorf("%s: starts at %d and not at %d: %q", lang, at, column, l)
			} else {
				column = at
			}
		}
		if column == 0 {
			t.Error("no commands")
		}
	}
}

func TestPrinter(t *testing.T) {
	now := time.Date(2026, 1, 9, 0, 0, 0, 0, time.UTC)
	long := strings.Repeat("palabra ", 40)
	var results []store.Result
	for i := range 12 {
		results = append(results, store.Result{
			Memory:  store.Memory{ID: int64(i + 1), Title: "Title " + long, Content: long + "needle " + long, Tags: []string{"one", "two"}, Updated: now.Add(-48 * time.Hour)},
			Snippet: long + "needle " + long,
		})
	}
	for _, lang := range []string{"en", "es"} {
		for _, width := range []int{0, 24, 40, 100} {
			var out bytes.Buffer
			p := NewPrinter(&out, text.For(lang))
			p.width, p.now = width, func() time.Time { return now }
			p.Help()
			p.Results(results, "needle", 10)
			p.Memory(&results[0].Memory, []store.Memory{results[1].Memory})
			got := out.String()
			if strings.Contains(got, "\x1b") {
				t.Fatalf("colors outside of a terminal: %q", got)
			}
			if width == 0 {
				if n := strings.Count(got, "Title palabra"); n != 11 { // ten results and the one that is read
					t.Errorf("%d titles, want 11", n)
				}
				continue
			}
			for _, l := range strings.Split(got, "\n") {
				if ansi.StringWidth(l) > width {
					t.Errorf("%s: wider than %d: %q", lang, width, l)
				}
			}
			if width == 100 && (!strings.Contains(got, "needle") || !strings.Contains(got, "10 ") || !strings.Contains(got, "#2  Title")) {
				t.Errorf("something is missing:\n%s", got)
			}
		}
	}
}
