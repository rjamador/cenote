package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"
)

// TrashDays is how long a deleted memory can be brought back.
const TrashDays = 30

// Trashed is a deleted memory that can still be restored.
type Trashed struct {
	Memory
	Deleted time.Time
}

// trashed is what the trash keeps of a memory. It lives out of the table of
// memories, so nothing else in the program has to know about it.
type trashed struct {
	Title      string   `json:"title"`
	Content    string   `json:"content"`
	Tags       []string `json:"tags"`
	Author     string   `json:"author"`
	Created    int64    `json:"created"`
	Updated    int64    `json:"updated"`
	ReplacedBy int64    `json:"replaced_by,omitempty"`
	Replaces   []int64  `json:"replaces,omitempty"` // the ones that it had replaced
	Links      []Link   `json:"links,omitempty"`
}

// Delete moves a memory to the trash. One that it replaced is current again.
func (s *Store) Delete(id int64) error {
	return s.tx(func(tx *sql.Tx) error {
		m, err := scan(tx.QueryRow("SELECT "+columns+" FROM memories m WHERE m.id = ?", id))
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		if err != nil {
			return err
		}
		t := trashed{Title: m.Title, Content: m.Content, Tags: m.Tags, Author: m.Author,
			Created: m.Created.Unix(), Updated: m.Updated.Unix(), ReplacedBy: m.ReplacedBy}
		if t.Replaces, err = numbers(tx, "SELECT id FROM memories WHERE replaced_by = ?", id); err != nil {
			return err
		}
		if t.Links, err = links(tx, "WHERE source = ?1 OR target = ?1", id); err != nil {
			return err
		}
		if err := put(tx, id, t, time.Now()); err != nil {
			return err
		}
		_, err = tx.Exec("DELETE FROM memories WHERE id = ?", id)
		return err
	})
}

// Restore brings a memory back from the trash, with its ID and its connections.
func (s *Store) Restore(id int64) error {
	return s.tx(func(tx *sql.Tx) error {
		t, _, err := take(tx, id)
		if err != nil {
			return err
		}
		if _, err := tx.Exec("DELETE FROM trash WHERE id = ?", id); err != nil {
			return err
		}
		if _, err := tx.Exec(`INSERT INTO memories(id, title, content, tags, author, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)`, id, t.Title, t.Content, strings.Join(t.Tags, ","), t.Author, t.Created, t.Updated); err != nil {
			return err
		}
		// The other end may be in the trash too: then it has to remember the
		// connection, for when it comes back.
		connect := func(other int64, now func() error, later func(*trashed)) error {
			var exists bool
			if err := tx.QueryRow("SELECT EXISTS (SELECT 1 FROM memories WHERE id = ?)", other).Scan(&exists); err != nil {
				return err
			}
			if exists {
				return now()
			}
			o, deleted, err := take(tx, other)
			if errors.Is(err, ErrNotFound) {
				return nil // deleted for good
			}
			if err != nil {
				return err
			}
			later(&o)
			return put(tx, other, o, deleted)
		}
		replace := func(old, by int64) func() error {
			return func() error {
				_, err := tx.Exec("UPDATE memories SET replaced_by = ? WHERE id = ? AND replaced_by IS NULL", by, old)
				return err
			}
		}
		if t.ReplacedBy != 0 {
			if err := connect(t.ReplacedBy, replace(id, t.ReplacedBy), func(o *trashed) {
				if !slices.Contains(o.Replaces, id) {
					o.Replaces = append(o.Replaces, id)
				}
			}); err != nil {
				return err
			}
		}
		for _, old := range t.Replaces {
			if err := connect(old, replace(old, id), func(o *trashed) { o.ReplacedBy = id }); err != nil {
				return err
			}
		}
		for _, l := range t.Links {
			other := l.Source
			if other == id {
				other = l.Target
			}
			if err := connect(other, func() error {
				_, err := tx.Exec("INSERT OR IGNORE INTO links(source, target, relation) VALUES (?, ?, ?)", l.Source, l.Target, l.Relation)
				return err
			}, func(o *trashed) {
				if !slices.Contains(o.Links, l) {
					o.Links = append(o.Links, l)
				}
			}); err != nil {
				return err
			}
		}
		return nil
	})
}

// Trash returns the deleted memories, the last one first.
func (s *Store) Trash() ([]Trashed, error) {
	rows, err := s.db.Query("SELECT id, deleted_at, data FROM trash ORDER BY deleted_at DESC, id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Trashed
	for rows.Next() {
		var id, deleted int64
		var data []byte
		if err := rows.Scan(&id, &deleted, &data); err != nil {
			return nil, err
		}
		var t trashed
		if err := json.Unmarshal(data, &t); err != nil {
			return nil, err
		}
		out = append(out, Trashed{Deleted: time.Unix(deleted, 0), Memory: Memory{ID: id, Title: t.Title, Content: t.Content,
			Tags: t.Tags, Author: t.Author, Created: time.Unix(t.Created, 0), Updated: time.Unix(t.Updated, 0)}})
	}
	return out, rows.Err()
}

// TrashCount returns how many memories are in the trash.
func (s *Store) TrashCount() (n int, err error) {
	err = s.db.QueryRow("SELECT COUNT(*) FROM trash").Scan(&n)
	return n, err
}

// Erase deletes for good a memory that is in the trash.
func (s *Store) Erase(id int64) error {
	return affected(s.db.Exec("DELETE FROM trash WHERE id = ?", id))
}

// EmptyTrash deletes for good all that is in the trash.
func (s *Store) EmptyTrash() error {
	_, err := s.db.Exec("DELETE FROM trash")
	return err
}

func forgetOldTrash(tx *sql.Tx) error {
	_, err := tx.Exec("DELETE FROM trash WHERE deleted_at < ?", time.Now().AddDate(0, 0, -TrashDays).Unix())
	return err
}

func take(tx *sql.Tx, id int64) (t trashed, deleted time.Time, err error) {
	var at int64
	var data []byte
	err = tx.QueryRow("SELECT deleted_at, data FROM trash WHERE id = ?", id).Scan(&at, &data)
	if errors.Is(err, sql.ErrNoRows) {
		return t, deleted, ErrNotFound
	}
	if err != nil {
		return t, deleted, err
	}
	return t, time.Unix(at, 0), json.Unmarshal(data, &t)
}

func put(tx *sql.Tx, id int64, t trashed, deleted time.Time) error {
	data, err := json.Marshal(t)
	if err != nil {
		return err
	}
	_, err = tx.Exec("INSERT OR REPLACE INTO trash(id, deleted_at, data) VALUES (?, ?, ?)", id, deleted.Unix(), string(data))
	return err
}
