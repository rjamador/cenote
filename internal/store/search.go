package store

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Query selects memories.
type Query struct {
	Text     string // words to look for; empty lists the most recent ones
	Tag      string // only memories with this tag
	Replaced bool   // include memories that were replaced
	Limit    int    // 0 means 20
}

// Result is a memory that was found.
type Result struct {
	Memory
	Snippet string // the part of the content that matches best
}

// Search returns the memories that match, best first. A memory matches if it
// has any of the words; the more of them it has, the better.
func (s *Store) Search(q Query) ([]Result, error) {
	if q.Limit <= 0 {
		q.Limit = 20
	}
	match := matchExpr(q.Text)
	if match == "" && strings.TrimSpace(q.Text) != "" {
		return nil, nil // only punctuation
	}

	var where []string
	var args []any
	from, snippet, order := "memories m", "''", "m.updated_at DESC, m.id DESC"
	if match != "" {
		from = "memories_fts JOIN memories m ON m.id = memories_fts.rowid"
		snippet = "snippet(memories_fts, 1, '', '', '…', 48)"
		order = "bm25(memories_fts, 4.0, 1.0, 2.0), m.updated_at DESC"
		where, args = append(where, "memories_fts MATCH ?"), append(args, match)
	}
	if !q.Replaced {
		where = append(where, "m.replaced_by IS NULL")
	}
	if tags := cleanTags([]string{q.Tag}); len(tags) > 0 {
		where, args = append(where, "instr(',' || m.tags || ',', ?) > 0"), append(args, ","+tags[0]+",")
	}
	query := "SELECT " + columns + ", " + snippet + " FROM " + from
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}
	rows, err := s.db.Query(query+" ORDER BY "+order+" LIMIT ?", append(args, q.Limit)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Result
	for rows.Next() {
		var r Result
		if r.Memory, err = scan(rows, &r.Snippet); err != nil {
			return nil, err
		}
		if match == "" {
			r.Snippet = firstRunes(r.Content, 240)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func firstRunes(s string, n int) string {
	for i := range s {
		if n == 0 {
			return s[:i] + "…"
		}
		n--
	}
	return s
}

// Words too common to say anything about a memory, in English and Spanish.
var stopWords = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(`
		a an and are as at be by did do does for from how in is it of on or that the this to
		was we were what when where which who why will with
		al como con cual cuando de del donde el en es esta este la las lo los para por porque
		que se si sin son su sus un una uno y cómo cuál cuándo dónde qué está`) {
		m[w] = true
	}
	return m
}()

// matchExpr turns free text into an FTS5 query. Every word is quoted, so no
// input can be read as FTS5 syntax.
func matchExpr(text string) string {
	words := strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.IsMark(r)
	})
	var useful, all []string
	seen := map[string]bool{}
	for _, w := range words {
		if seen[w] {
			continue
		}
		seen[w] = true
		term := `"` + w + `"`
		if utf8.RuneCountInString(w) >= 3 {
			term += "*" // also match longer words, so results appear while typing
		}
		// The tokenizer knows English plurals but not Spanish ones: "decisiones"
		// also looks for "decision".
		if stem, ok := strings.CutSuffix(w, "es"); ok && utf8.RuneCountInString(stem) >= 5 {
			term += ` OR "` + stem + `"*`
		}
		all = append(all, term)
		if !stopWords[w] {
			useful = append(useful, term)
		}
	}
	if len(useful) == 0 {
		useful = all
	}
	return strings.Join(useful, " OR ")
}
