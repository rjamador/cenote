package insight

import (
	"fmt"
	"strings"
	"testing"

	"github.com/rjamador/cenote/internal/store"
)

func memory(id int64, content string, tags ...string) store.Memory {
	return store.Memory{ID: id, Title: fmt.Sprint("Memory ", id), Content: content, Tags: tags}
}

func TestTokens(t *testing.T) {
	for s, want := range map[string]int{"": 0, "a": 1, "four": 1, "fives": 2, "ñandú": 2, "漢字": 2} {
		if got := Tokens(s); got != want {
			t.Errorf("Tokens(%q) = %d, want %d", s, got, want)
		}
	}
}

func TestEdges(t *testing.T) {
	memories := []store.Memory{
		memory(1, "", "orbit", "sqlite", "queue"),
		memory(2, "", "orbit", "sqlite", "queue"),
		memory(3, "", "orbit", "css"),
		memory(4, "", "shop", "css"),
		memory(5, "", "shop"),
	}
	memories[4].ReplacedBy = 4
	links := []store.Link{{Source: 3, Target: 4, Relation: "relates_to"}, {Source: 4, Target: 3, Relation: "depends_on"},
		{Source: 1, Target: 99, Relation: "relates_to"}}
	got := map[string]Kind{}
	for _, e := range Edges(memories, links) {
		got[fmt.Sprint(e.From, "-", e.To)] = e.Kind
	}
	// One for each pair, the strongest; nothing to memories that are not there;
	// and sharing only the project does not count.
	want := map[string]Kind{"4-5": Replaces, "4-3": DependsOn, "1-2": Similar}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("edges = %v, want %v", got, want)
	}
}

func TestSimilarIsBounded(t *testing.T) {
	var memories []store.Memory
	for i := range 40 {
		memories = append(memories, memory(int64(i+1), "", "p", "same", "topic"))
	}
	if n := len(Edges(memories, nil)); n > 40*similarPerMemory {
		t.Errorf("%d edges for 40 memories", n)
	}
}

func TestReview(t *testing.T) {
	text := "the deploy fails when the cache of the builder is older than the lock file"
	memories := []store.Memory{
		memory(1, text, "a"),
		memory(2, text+" again", "a"),
		memory(3, "key: ghp_"+strings.Repeat("a1", 18), "a"),
		memory(4, strings.Repeat("word ", 3000), "a"),
		memory(5, "no tags"),
		memory(6, "The password: ask the team. Set token = next()", "a"),
	}
	got := fmt.Sprint(Review(memories, []store.Link{{Source: 1, Target: 5, Relation: "contradicts"}}))
	want := fmt.Sprint([]Finding{{ID: 3, Problem: Secret}, {ID: 1, Problem: Conflict, Other: 5},
		{ID: 2, Problem: Duplicate, Other: 1}, {ID: 4, Problem: Heavy, Tokens: 3750}, {ID: 5, Problem: Untagged}})
	if got != want {
		t.Errorf("review = %v\nwant     %v", got, want)
	}
}

func BenchmarkReview(b *testing.B) {
	var memories []store.Memory
	for i := range 1000 {
		var s strings.Builder
		for j := range 200 {
			fmt.Fprintf(&s, "w%d ", (i*31+j*j)%5000)
		}
		memories = append(memories, memory(int64(i+1), s.String(), "p", fmt.Sprint("t", i%50), fmt.Sprint("u", i%7)))
	}
	for b.Loop() {
		Review(memories, nil)
		Edges(memories, nil)
	}
}
