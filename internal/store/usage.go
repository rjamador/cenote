package store

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Link is a connection that an agent or a person made between two memories.
type Link struct {
	Source   int64  `json:"source"`
	Target   int64  `json:"target"`
	Relation string `json:"relation"` // relates_to, depends_on, contradicts or supersedes
}

func relate(tx *sql.Tx, id int64, others []int64) error {
	for _, other := range others {
		if other == id {
			continue
		}
		var exists bool
		if err := tx.QueryRow("SELECT EXISTS (SELECT 1 FROM memories WHERE id = ?)", other).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return fmt.Errorf("cannot relate to #%d: %w", other, ErrNotFound)
		}
		if _, err := tx.Exec("INSERT OR IGNORE INTO links(source, target, relation) VALUES (?, ?, 'relates_to')", id, other); err != nil {
			return err
		}
	}
	return nil
}

// Links returns every connection.
func (s *Store) Links() ([]Link, error) { return links(s.db, "") }

// Related returns the IDs of the memories connected with one, in any direction.
func (s *Store) Related(id int64) ([]int64, error) {
	return numbers(s.db, "SELECT target FROM links WHERE source = ?1 UNION SELECT source FROM links WHERE target = ?1 ORDER BY 1", id)
}

// querier is the database or a transaction.
type querier interface {
	Query(query string, args ...any) (*sql.Rows, error)
}

func links(q querier, where string, args ...any) ([]Link, error) {
	rows, err := q.Query("SELECT source, target, relation FROM links "+where+" ORDER BY source, target, relation", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Link
	for rows.Next() {
		var l Link
		if err := rows.Scan(&l.Source, &l.Target, &l.Relation); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

func numbers(q querier, query string, args ...any) ([]int64, error) {
	rows, err := q.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var n int64
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// Use is one call that an agent made.
type Use struct {
	At      time.Time
	Client  string
	Tool    string
	Memory  int64 // the memory that was read or saved, or 0
	Query   string
	Results int
	Tokens  int // estimated size of the answer
}

// Log records a use, now, and forgets those older than a year.
func (s *Store) Log(u Use) error {
	now := time.Now()
	return s.tx(func(tx *sql.Tx) error {
		_, err := tx.Exec("INSERT INTO uses(at, client, tool, memory, query, results, tokens) VALUES (?, ?, ?, NULLIF(?, 0), ?, ?, ?)",
			now.Unix(), u.Client, u.Tool, u.Memory, u.Query, u.Results, u.Tokens)
		_, err2 := tx.Exec("DELETE FROM uses WHERE at < ?", now.AddDate(-1, 0, 0).Unix())
		return errors.Join(err, err2)
	})
}

// Uses returns what agents did since a moment, oldest first.
func (s *Store) Uses(since time.Time) ([]Use, error) {
	rows, err := s.db.Query("SELECT at, client, tool, COALESCE(memory, 0), query, results, tokens FROM uses WHERE at >= ? ORDER BY at, id", since.Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Use
	for rows.Next() {
		var u Use
		var at int64
		if err := rows.Scan(&at, &u.Client, &u.Tool, &u.Memory, &u.Query, &u.Results, &u.Tokens); err != nil {
			return nil, err
		}
		u.At = time.Unix(at, 0)
		out = append(out, u)
	}
	return out, rows.Err()
}
