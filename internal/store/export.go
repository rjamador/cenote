package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"
)

const (
	exportFormat  = "cenote"
	exportVersion = 1
)

var relations = []string{"relates_to", "depends_on", "contradicts", "supersedes"}

type exported struct {
	Format   string           `json:"format"`
	Version  int              `json:"version"`
	Exported time.Time        `json:"exported"`
	Memories []exportedMemory `json:"memories"`
	Links    []Link           `json:"links"`
}

type exportedMemory struct {
	ID         int64     `json:"id"`
	Title      string    `json:"title"`
	Content    string    `json:"content"`
	Tags       []string  `json:"tags"`
	Author     string    `json:"author"`
	ReplacedBy int64     `json:"replaced_by,omitempty"`
	Created    time.Time `json:"created"`
	Updated    time.Time `json:"updated"`
}

// Export writes every memory and connection as JSON, also the replaced ones. The
// trash and the log of use are left out.
func (s *Store) Export(w io.Writer) (count int, err error) {
	file := exported{Format: exportFormat, Version: exportVersion, Exported: time.Now().UTC().Truncate(time.Second),
		Memories: []exportedMemory{}, Links: []Link{}}
	err = s.tx(func(tx *sql.Tx) error { // so that nobody writes between both queries
		rows, err := tx.Query("SELECT " + columns + " FROM memories m ORDER BY m.id")
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			m, err := scan(rows)
			if err != nil {
				return err
			}
			file.Memories = append(file.Memories, exportedMemory{m.ID, m.Title, m.Content, m.Tags, m.Author, m.ReplacedBy, m.Created.UTC(), m.Updated.UTC()})
		}
		if err := rows.Err(); err != nil {
			return err
		}
		found, err := links(tx, "")
		file.Links = append(file.Links, found...)
		return err
	})
	if err != nil {
		return 0, err
	}
	e := json.NewEncoder(w)
	e.SetEscapeHTML(false)
	e.SetIndent("", "  ")
	return len(file.Memories), e.Encode(file)
}

// Import adds the memories of an export, all of them or none. The ones that are
// already here, with the same title and content, stay as they are. In a new
// database every memory keeps its ID.
func (s *Store) Import(r io.Reader) (added, skipped int, err error) {
	var file exported
	if err := json.NewDecoder(r).Decode(&file); err != nil {
		return 0, 0, fmt.Errorf("it is not a file made by \"cenote export\": %w", err)
	}
	if file.Format != exportFormat || file.Version < 1 {
		return 0, 0, errors.New("it is not a file made by \"cenote export\"")
	}
	if file.Version > exportVersion {
		return 0, 0, errors.New("the file was made by a newer version of cenote")
	}
	err = s.tx(func(tx *sql.Tx) error {
		var used bool // IDs are never reused, not even those of deleted memories
		if err := tx.QueryRow("SELECT EXISTS (SELECT 1 FROM sqlite_sequence WHERE name = 'memories' AND seq > 0)").Scan(&used); err != nil {
			return err
		}
		ids := map[int64]int64{} // from the file to this database
		for _, m := range file.Memories {
			if _, twice := ids[m.ID]; twice || m.ID < 1 {
				return fmt.Errorf("the file has a wrong or repeated ID: %d", m.ID)
			}
			d := Draft{Title: m.Title, Content: m.Content, Tags: m.Tags}
			if err := d.clean(); err != nil {
				return fmt.Errorf("memory #%d of the file: %w", m.ID, err)
			}
			var here int64
			err := tx.QueryRow("SELECT id FROM memories WHERE title = ? AND content = ? ORDER BY replaced_by IS NOT NULL, id LIMIT 1", d.Title, d.Content).Scan(&here)
			if err == nil {
				ids[m.ID] = here
				skipped++
				continue
			}
			if !errors.Is(err, sql.ErrNoRows) {
				return err
			}
			id := sql.NullInt64{Int64: m.ID, Valid: !used}
			res, err := tx.Exec(`INSERT INTO memories(id, title, content, tags, author, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, ?)`, id, d.Title, d.Content, strings.Join(d.Tags, ","), m.Author, m.Created.Unix(), m.Updated.Unix())
			if err != nil {
				return err
			}
			if ids[m.ID], err = res.LastInsertId(); err != nil {
				return err
			}
			added++
		}
		for _, m := range file.Memories {
			by := ids[m.ReplacedBy]
			if by == 0 {
				continue
			}
			// Not if both would end up replaced by each other, in one step or more.
			if _, err := tx.Exec(`UPDATE memories SET replaced_by = ?1 WHERE id = ?2 AND replaced_by IS NULL AND ?2 NOT IN (
				WITH RECURSIVE chain(id) AS (SELECT ?1 UNION SELECT m.replaced_by FROM memories m JOIN chain ON m.id = chain.id WHERE m.replaced_by IS NOT NULL)
				SELECT id FROM chain)`, by, ids[m.ID]); err != nil {
				return err
			}
		}
		for _, l := range file.Links {
			from, to := ids[l.Source], ids[l.Target]
			if from == 0 || to == 0 || from == to || !slices.Contains(relations, l.Relation) {
				continue
			}
			if _, err := tx.Exec("INSERT OR IGNORE INTO links(source, target, relation) VALUES (?, ?, ?)", from, to, l.Relation); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, 0, err
	}
	return added, skipped, nil
}
