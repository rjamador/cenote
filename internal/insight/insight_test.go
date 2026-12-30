package insight

import (
	"fmt"
	"maps"
	"math/rand/v2"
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

func TestEverySecretHasItsHint(t *testing.T) {
	x := strings.Repeat("x1", 20)
	for _, secret := range []string{
		"AKIA" + strings.Repeat("Z", 16), "ghp_" + x, "gho_" + x, "ghu_" + x, "ghs_" + x, "ghr_" + x, "github_pat_" + x,
		"sk-" + x, "xoxb-" + x, "AIza" + x[:35], "-----BEGIN RSA PRIVATE" + " KEY-----", "Password: hunter22", "passwd=hunter22", "CONTRASEÑA: hunter22",
	} {
		if !hasSecret(store.Memory{Content: "uses " + secret}) {
			t.Errorf("%.12s… is not found", secret)
		}
	}
}

// The fast way must find the same pairs as comparing all of them.
func TestDuplicatesMissesNothing(t *testing.T) {
	random := rand.New(rand.NewPCG(1, 2))
	var memories []store.Memory
	for i := range 300 {
		size := 1 + random.IntN(12)
		var s strings.Builder
		for range size {
			fmt.Fprintf(&s, "w%d ", random.IntN(16))
		}
		memories = append(memories, memory(int64(i+1), s.String()))
	}
	set := func(m store.Memory) map[string]bool {
		out := map[string]bool{}
		for w := range strings.FieldsSeq(strings.ToLower(m.Title + " " + m.Content)) {
			out[w] = true
		}
		return out
	}
	want := map[[2]int64]bool{}
	for i, a := range memories {
		for _, b := range memories[:i] {
			x, y, common := set(a), set(b), 0
			for w := range x {
				if y[w] {
					common++
				}
			}
			if min(len(x), len(y)) >= 5 && float64(common) >= sameText*float64(len(x)+len(y)-common) {
				want[[2]int64{a.ID, b.ID}] = true
			}
		}
	}
	got := map[[2]int64]bool{}
	for _, f := range duplicates(memories) {
		got[[2]int64{f.ID, f.Other}] = true
	}
	if len(want) < 20 || !maps.Equal(got, want) {
		t.Errorf("found %d pairs, want %d", len(got), len(want))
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
