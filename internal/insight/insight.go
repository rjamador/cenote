// Package insight finds out things about a set of memories: how they connect,
// how big they are and which ones need attention.
package insight

import (
	"cmp"
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/rjamador/cenote/internal/store"
)

// Tokens estimates how many tokens a language model needs for a text. Each model
// counts in its own way, so this is only good to compare and to get an idea:
// about four letters per token, fewer outside English, one for each ideogram.
func Tokens(s string) int {
	quarters := 0
	for _, r := range s {
		switch {
		case r < 0x80:
			quarters++
		case r < 0x2E80:
			quarters += 2
		default:
			quarters += 4
		}
	}
	return (quarters + 3) / 4
}

// Project returns the project of a memory: by convention, its first tag.
func Project(m store.Memory) string {
	if len(m.Tags) == 0 {
		return ""
	}
	return m.Tags[0]
}

// Kind says why two memories are connected.
type Kind int

// From the strongest reason to the weakest.
const (
	Replaces Kind = iota // From replaces To
	Contradicts
	DependsOn
	RelatesTo
	Similar // they share uncommon tags
)

// Edge connects two memories.
type Edge struct {
	From, To int64
	Kind     Kind
	Score    float64  // of Similar, from 0 to 1
	Shared   []string // of Similar: the tags, most uncommon first
}

// Other returns the memory at the other end.
func (e Edge) Other(id int64) int64 {
	if e.From == id {
		return e.To
	}
	return e.From
}

const (
	similarPerMemory = 3    // more would turn the map into a tangle
	minSimilarity    = 0.35 // sharing only the project is not enough
	commonTag        = 400  // a tag in more memories than this says nothing
)

// Edges returns the connections between the given memories, at most one for each
// pair: the strongest.
func Edges(memories []store.Memory, links []store.Link) []Edge {
	known := map[int64]bool{}
	for _, m := range memories {
		known[m.ID] = true
	}
	type pair [2]int64
	seen := map[pair]bool{}
	var out []Edge
	add := func(e Edge) {
		key := pair{min(e.From, e.To), max(e.From, e.To)}
		if known[e.From] && known[e.To] && !seen[key] {
			seen[key] = true
			out = append(out, e)
		}
	}
	for _, m := range memories {
		if m.ReplacedBy != 0 {
			add(Edge{From: m.ReplacedBy, To: m.ID, Kind: Replaces})
		}
	}
	kinds := map[string]Kind{"supersedes": Replaces, "contradicts": Contradicts, "depends_on": DependsOn}
	explicit := []Edge{}
	for _, l := range links {
		kind, ok := kinds[l.Relation]
		if !ok {
			kind = RelatesTo
		}
		explicit = append(explicit, Edge{From: l.Source, To: l.Target, Kind: kind})
	}
	slices.SortStableFunc(explicit, func(a, b Edge) int { return cmp.Compare(a.Kind, b.Kind) })
	for _, e := range explicit {
		add(e)
	}
	for _, e := range similar(memories) {
		add(e)
	}
	return out
}

// similar connects each memory with those whose tags are most like its own. A
// tag counts more the fewer memories have it.
func similar(memories []store.Memory) []Edge {
	byTag := map[string][]int{}
	for i, m := range memories {
		for _, tag := range m.Tags {
			byTag[tag] = append(byTag[tag], i)
		}
	}
	weight := func(tag string) float64 {
		return math.Log(1 + float64(len(memories))/float64(len(byTag[tag])))
	}
	norm := make([]float64, len(memories))
	for i, m := range memories {
		for _, tag := range m.Tags {
			norm[i] += weight(tag) * weight(tag)
		}
		norm[i] = math.Sqrt(norm[i])
	}
	var out []Edge
	for i, m := range memories {
		dot, shared := map[int]float64{}, map[int][]string{}
		for _, tag := range m.Tags {
			if len(byTag[tag]) > commonTag {
				continue
			}
			for _, j := range byTag[tag] {
				if j != i {
					dot[j] += weight(tag) * weight(tag)
					shared[j] = append(shared[j], tag)
				}
			}
		}
		var best []Edge
		for j, d := range dot {
			if score := d / (norm[i] * norm[j]); score >= minSimilarity && len(shared[j]) > 1 {
				best = append(best, Edge{From: m.ID, To: memories[j].ID, Kind: Similar, Score: score, Shared: shared[j]})
			}
		}
		slices.SortFunc(best, func(a, b Edge) int { return cmp.Or(cmp.Compare(b.Score, a.Score), cmp.Compare(a.To, b.To)) })
		for _, e := range best[:min(len(best), similarPerMemory)] {
			slices.SortStableFunc(e.Shared, func(a, b string) int { return cmp.Compare(len(byTag[a]), len(byTag[b])) })
			out = append(out, e)
		}
	}
	return out
}

// Problem is a reason to look at a memory.
type Problem int

// From the most urgent to the least.
const (
	Secret    Problem = iota // it seems to hold a password or a key
	Conflict                 // it contradicts Other
	Duplicate                // it says almost the same as Other
	Heavy                    // it takes many tokens to read
	Untagged                 // it has no tags, so it has no project
)

// Finding is a memory that needs attention.
type Finding struct {
	ID      int64
	Problem Problem
	Other   int64
	Tokens  int // of Heavy
}

const (
	heavyTokens = 2000
	sameText    = 0.6 // share of words in common of a duplicate
)

var secrets = regexp.MustCompile(`AKIA[0-9A-Z]{16}|gh[pousr]_[A-Za-z0-9]{30,}|github_pat_[A-Za-z0-9_]{30,}` +
	`|\bsk-[A-Za-z0-9_-]{20,}|xox[abprs]-[A-Za-z0-9-]{10,}|AIza[0-9A-Za-z_-]{35}|-----BEGIN [A-Z ]*PRIVATE KEY-----` +
	`|(?i)\b(?:password|passwd|contraseña)\s*[:=]\s*["']?[^\s"'<$*]{6,}`)

// What any secret has in lower case. Looking for it first is much faster than the
// regular expression, and most memories have none.
var secretHints = []string{"akia", "ghp_", "gho_", "ghu_", "ghs_", "ghr_", "github_pat_", "sk-", "xox", "aiza", "private key", "passw", "contraseña"}

func hasSecret(m store.Memory) bool {
	text := m.Title + "\n" + m.Content
	lower := strings.ToLower(text)
	return slices.ContainsFunc(secretHints, func(hint string) bool { return strings.Contains(lower, hint) }) &&
		secrets.MatchString(text)
}

// Review lists the current memories that need attention, most urgent first.
func Review(memories []store.Memory, links []store.Link) []Finding {
	var out []Finding
	current := map[int64]bool{}
	var texts []store.Memory
	for _, m := range memories {
		if hasSecret(m) {
			out = append(out, Finding{ID: m.ID, Problem: Secret})
		}
		if m.ReplacedBy != 0 {
			continue // outdated, but a secret in it was still a secret
		}
		current[m.ID] = true
		texts = append(texts, m)
		if n := Tokens(m.Content); n > heavyTokens {
			out = append(out, Finding{ID: m.ID, Problem: Heavy, Tokens: n})
		}
		if len(m.Tags) == 0 {
			out = append(out, Finding{ID: m.ID, Problem: Untagged})
		}
	}
	for _, l := range links {
		if l.Relation == "contradicts" && current[l.Source] && current[l.Target] {
			out = append(out, Finding{ID: l.Source, Problem: Conflict, Other: l.Target})
		}
	}
	out = append(out, duplicates(texts)...)
	slices.SortStableFunc(out, func(a, b Finding) int {
		return cmp.Or(cmp.Compare(a.Problem, b.Problem), cmp.Compare(b.Tokens, a.Tokens))
	})
	return out
}

// duplicates finds the pairs of memories that say almost the same. Comparing all
// of them would be slow, so it looks only at pairs that share an uncommon word.
// Nothing is missed: if two sets have most words in common, they also have one
// among the least common words of each.
func duplicates(memories []store.Memory) []Finding {
	// Every word becomes a number, so that sorted lists can be compared fast.
	numbers := map[string]int32{}
	var times []int32 // memories that have each word
	words := make([][]int32, len(memories))
	for i, m := range memories {
		for w := range strings.FieldsFuncSeq(strings.ToLower(m.Title+" "+m.Content), func(r rune) bool {
			return !unicode.IsLetter(r) && !unicode.IsNumber(r)
		}) {
			n, ok := numbers[w]
			if !ok {
				n = int32(len(numbers))
				numbers[w] = n
				times = append(times, 0)
			}
			words[i] = append(words[i], n)
		}
		slices.Sort(words[i])
		words[i] = slices.Compact(words[i])
		for _, n := range words[i] {
			times[n]++
		}
	}
	// Number the words again, from the least common to the most.
	order := make([]int32, len(times))
	for n := range order {
		order[n] = int32(n)
	}
	slices.SortFunc(order, func(a, b int32) int { return cmp.Or(cmp.Compare(times[a], times[b]), cmp.Compare(a, b)) })
	rank := make([]int32, len(times))
	for r, n := range order {
		rank[n] = int32(r)
	}
	for _, list := range words {
		for k, n := range list {
			list[k] = rank[n]
		}
		slices.Sort(list)
	}

	var out []Finding
	having := make([][]int32, len(times)) // earlier memories, by each of their uncommon words
	compared := make([]int, len(memories))
	for i, list := range words {
		uncommon := list[:len(list)-int(math.Ceil(sameText*float64(len(list))))+min(len(list), 1)]
		for _, w := range uncommon {
			for _, j := range having[w] {
				if compared[j] == i+1 {
					continue
				}
				compared[j] = i + 1
				if sameWords(words[j], list) {
					a, b := memories[i].ID, memories[j].ID
					out = append(out, Finding{ID: max(a, b), Problem: Duplicate, Other: min(a, b)})
				}
			}
			having[w] = append(having[w], int32(i))
		}
	}
	return out
}

// sameWords says if two sorted sets have at least the share sameText in common.
func sameWords(a, b []int32) bool {
	if len(a) > len(b) {
		a, b = b, a
	}
	// Too few words to tell, or sizes too different to be the same.
	if len(a) < 5 || float64(len(a)) < sameText*float64(len(b)) {
		return false
	}
	// common / (len(a) + len(b) - common) >= sameText
	need := int(math.Ceil(sameText * float64(len(a)+len(b)) / (1 + sameText)))
	common := 0
	for i, j := 0, 0; i < len(a) && j < len(b); {
		if common+min(len(a)-i, len(b)-j) < need {
			return false // not reachable any more
		}
		switch {
		case a[i] == b[j]:
			common, i, j = common+1, i+1, j+1
		case a[i] < b[j]:
			i++
		default:
			j++
		}
	}
	return common >= need
}
