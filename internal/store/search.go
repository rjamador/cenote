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

// ParseQuery reads what a person types: a word such as #go is a tag, and the
// rest is text.
func ParseQuery(s string) Query {
	var q Query
	var words []string
	for w := range strings.FieldsSeq(s) {
		if tag, ok := strings.CutPrefix(w, "#"); ok && tag != "" && q.Tag == "" {
			q.Tag = tag
			continue
		}
		words = append(words, w)
	}
	q.Text = strings.Join(words, " ")
	return q
}

// Result is a memory that was found.
type Result struct {
	Memory
	Snippet string // the part of the content that matches best
}

// firstTag is the first tag of a memory, which by convention is its project.
const firstTag = "substr(m.tags, 1, instr(m.tags || ',', ',') - 1)"

// projects lists every project. SQLite would read the whole index for a SELECT
// DISTINCT: this jumps from each project to the next one.
const projects = `WITH RECURSIVE p(name) AS (
	SELECT min(` + firstTag + `) FROM memories m
	UNION ALL
	SELECT (SELECT min(` + firstTag + `) FROM memories m WHERE ` + firstTag + ` > p.name) FROM p WHERE p.name IS NOT NULL
) SELECT name FROM p WHERE name <> ''`

// projectsIn returns the projects that a text names.
func (s *Store) projectsIn(text string) ([]any, error) {
	rows, err := s.db.Query(projects)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	text = " " + strings.Join(splitWords(text), " ") + " "
	var out []any
	for rows.Next() {
		var tag string
		if err := rows.Scan(&tag); err != nil {
			return nil, err
		}
		if words := splitWords(tag); len(words) > 0 && strings.Contains(text, " "+strings.Join(words, " ")+" ") {
			out = append(out, tag)
		}
	}
	return out, rows.Err()
}

// Search returns the memories that match, best first. A memory matches if it
// has any of the words; the more of them it has, the better. If the text names
// a project, its memories go first: a project has many memories, so its name
// alone would weigh very little.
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
	if match != "" {
		named, err := s.projectsIn(q.Text)
		if err != nil {
			return nil, err
		}
		if len(named) > 0 {
			order = firstTag + " IN (?" + strings.Repeat(", ?", len(named)-1) + ") DESC, " + order
			args = append(args, named...)
		}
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
	for w := range strings.FieldsSeq(`
		a an and are as at be by did do does for from how in is it of on or that the this to
		was we were what when where which who why will with
		al como con cual cuando de del donde el en es esta este la las lo los para por porque
		que se si sin son su sus un una uno y cómo cuál cuándo dónde qué está`) {
		m[w] = true
	}
	return m
}()

func splitWords(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.IsMark(r)
	})
}

// matchExpr turns free text into an FTS5 query. Every word is quoted, so no
// input can be read as FTS5 syntax.
func matchExpr(text string) string {
	words := splitWords(text)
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
