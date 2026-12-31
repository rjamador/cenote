// Package store keeps memories in a single SQLite file and finds them with
// full-text search.
package store

import (
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// ErrNotFound is returned when no memory has the requested ID.
var ErrNotFound = errors.New("memory not found")

// Memory is a text that was saved, exactly as it was written.
type Memory struct {
	ID         int64
	Title      string
	Content    string
	Tags       []string
	Author     string // who saved it: an MCP client, or "human"
	ReplacedBy int64  // the newer memory that replaces this one, or 0
	Created    time.Time
	Updated    time.Time
}

// Draft is what a caller provides to save a memory.
type Draft struct {
	Title   string
	Content string
	Tags    []string
	Author  string
	Related []int64 // memories to connect it with
}

func (d *Draft) clean() error {
	d.Title = strings.Join(strings.Fields(d.Title), " ")
	d.Tags = cleanTags(d.Tags)
	if d.Title == "" {
		return errors.New("title is empty")
	}
	if strings.TrimSpace(d.Content) == "" {
		return errors.New("content is empty")
	}
	return nil
}

func cleanTags(tags []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, tag := range tags {
		// A comma separates tags where they are stored.
		for t := range strings.SplitSeq(tag, ",") {
			t = strings.ToLower(strings.Join(strings.Fields(t), " "))
			if t != "" && !seen[t] {
				seen[t] = true
				out = append(out, t)
			}
		}
	}
	return out
}

// Store is an open database. It is safe for concurrent use, also by several
// processes.
type Store struct{ db *sql.DB }

// migrations bring a database up to date, one version at a time. The position
// of the last one that ran is in user_version. Never change a released one.
var migrations = []string{`
CREATE TABLE memories (
	-- AUTOINCREMENT: agents write IDs down, so a deleted one is never reused.
	id          INTEGER PRIMARY KEY AUTOINCREMENT,
	title       TEXT NOT NULL,
	content     TEXT NOT NULL,
	tags        TEXT NOT NULL DEFAULT '',
	author      TEXT NOT NULL DEFAULT '',
	replaced_by INTEGER REFERENCES memories(id) ON DELETE SET NULL,
	created_at  INTEGER NOT NULL,
	updated_at  INTEGER NOT NULL
);
CREATE INDEX memories_updated ON memories(updated_at);
CREATE INDEX memories_replaced ON memories(replaced_by);

CREATE VIRTUAL TABLE memories_fts USING fts5(
	title, content, tags,
	content='memories', content_rowid='id',
	tokenize='porter unicode61 remove_diacritics 2'
);
CREATE TRIGGER memories_ai AFTER INSERT ON memories BEGIN
	INSERT INTO memories_fts(rowid, title, content, tags)
	VALUES (new.id, new.title, new.content, new.tags);
END;
CREATE TRIGGER memories_ad AFTER DELETE ON memories BEGIN
	INSERT INTO memories_fts(memories_fts, rowid, title, content, tags)
	VALUES ('delete', old.id, old.title, old.content, old.tags);
END;
CREATE TRIGGER memories_au AFTER UPDATE OF title, content, tags ON memories BEGIN
	INSERT INTO memories_fts(memories_fts, rowid, title, content, tags)
	VALUES ('delete', old.id, old.title, old.content, old.tags);
	INSERT INTO memories_fts(rowid, title, content, tags)
	VALUES (new.id, new.title, new.content, new.tags);
END;
`, `
CREATE TABLE links (
	source   INTEGER NOT NULL REFERENCES memories(id) ON DELETE CASCADE,
	target   INTEGER NOT NULL REFERENCES memories(id) ON DELETE CASCADE,
	relation TEXT NOT NULL,
	PRIMARY KEY (source, target, relation),
	CHECK (source <> target)
) WITHOUT ROWID;
CREATE INDEX links_target ON links(target);

-- What agents asked for. It never leaves this file.
CREATE TABLE uses (
	id      INTEGER PRIMARY KEY,
	at      INTEGER NOT NULL,
	client  TEXT NOT NULL,
	tool    TEXT NOT NULL,
	memory  INTEGER REFERENCES memories(id) ON DELETE SET NULL,
	query   TEXT NOT NULL DEFAULT '',
	results INTEGER NOT NULL DEFAULT 0,
	tokens  INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX uses_at ON uses(at);
CREATE INDEX uses_memory ON uses(memory);
`, `
-- The project of a memory is its first tag: see firstTag.
CREATE INDEX memories_project ON memories(substr(tags, 1, instr(tags || ',', ',') - 1));
`, `
-- Deleted memories, as JSON, until they are too old: see trash.go.
CREATE TABLE trash (
	id         INTEGER PRIMARY KEY,
	deleted_at INTEGER NOT NULL,
	data       TEXT NOT NULL
);
`}

// Open opens the database at path and creates it if it does not exist.
func Open(path string) (*Store, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	// Create the file here so that only its owner can read it.
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	f.Close()

	uriPath := filepath.ToSlash(path)
	if !strings.HasPrefix(uriPath, "/") {
		uriPath = "/" + uriPath // C:/... on Windows
	}
	dsn := url.URL{Scheme: "file", Path: uriPath, RawQuery: url.Values{
		"_pragma": {"busy_timeout(5000)", "journal_mode(WAL)", "synchronous(NORMAL)", "foreign_keys(1)"},
		"_txlock": {"immediate"},
	}.Encode()}
	db, err := sql.Open("sqlite", dsn.String())
	if err != nil {
		return nil, err
	}
	// One connection: ChangeCount only makes sense for a given connection.
	db.SetMaxOpenConns(1)
	s := &Store{db}
	// SQLite does not wait for its lock while it turns WAL on, so agents that
	// start together for the first time need to try again.
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		if err = s.migrate(); !isBusy(err) || time.Now().After(deadline) {
			break
		}
	}
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("open %s: %w", path, err)
	}
	return s, nil
}

func isBusy(err error) bool {
	var e *sqlite.Error
	return errors.As(err, &e) && e.Code()&0xff == sqlite3.SQLITE_BUSY
}

func (s *Store) migrate() error {
	return s.tx(func(tx *sql.Tx) error {
		var version int
		if err := tx.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
			return err
		}
		if version > len(migrations) {
			return errors.New("the database was made by a newer version of cenote")
		}
		for ; version < len(migrations); version++ {
			if _, err := tx.Exec(migrations[version] + fmt.Sprintf("PRAGMA user_version = %d;", version+1)); err != nil {
				return err
			}
		}
		return forgetOldTrash(tx)
	})
}

func (s *Store) tx(fn func(*sql.Tx) error) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }

// Save stores a new memory. If replaces is not 0, that memory is kept but
// marked as replaced by the new one. Saving the same current title and content
// again returns the existing ID, with created set to false.
func (s *Store) Save(d Draft, replaces int64) (id int64, created bool, err error) {
	if err := d.clean(); err != nil {
		return 0, false, err
	}
	err = s.tx(func(tx *sql.Tx) error {
		if replaces != 0 {
			var by sql.NullInt64
			err := tx.QueryRow("SELECT replaced_by FROM memories WHERE id = ?", replaces).Scan(&by)
			if errors.Is(err, sql.ErrNoRows) {
				return fmt.Errorf("cannot replace #%d: %w", replaces, ErrNotFound)
			}
			if err != nil {
				return err
			}
			if by.Valid {
				return fmt.Errorf("#%d was already replaced by #%d: replace that one instead", replaces, by.Int64)
			}
		} else {
			err := tx.QueryRow(`SELECT id FROM memories
				WHERE title = ? AND content = ? AND replaced_by IS NULL`, d.Title, d.Content).Scan(&id)
			if err == nil {
				return relate(tx, id, d.Related)
			}
			if !errors.Is(err, sql.ErrNoRows) {
				return err
			}
		}
		now := time.Now().Unix()
		res, err := tx.Exec(`INSERT INTO memories(title, content, tags, author, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?)`, d.Title, d.Content, strings.Join(d.Tags, ","), d.Author, now, now)
		if err != nil {
			return err
		}
		if id, err = res.LastInsertId(); err != nil {
			return err
		}
		created = true
		if replaces != 0 {
			if _, err := tx.Exec("UPDATE memories SET replaced_by = ? WHERE id = ?", id, replaces); err != nil {
				return err
			}
		}
		return relate(tx, id, d.Related)
	})
	if err != nil {
		return 0, false, err
	}
	return id, created, nil
}

// Update rewrites the title, content and tags of a memory. Its author stays.
func (s *Store) Update(id int64, d Draft) error {
	if err := d.clean(); err != nil {
		return err
	}
	return affected(s.db.Exec("UPDATE memories SET title = ?, content = ?, tags = ?, updated_at = ? WHERE id = ?",
		d.Title, d.Content, strings.Join(d.Tags, ","), time.Now().Unix(), id))
}

func affected(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil {
		return err
	} else if n == 0 {
		return ErrNotFound
	}
	return nil
}

const columns = "m.id, m.title, m.content, m.tags, m.author, COALESCE(m.replaced_by, 0), m.created_at, m.updated_at"

func scan(row interface{ Scan(...any) error }, extra ...any) (Memory, error) {
	var m Memory
	var tags string
	var created, updated int64
	dest := append([]any{&m.ID, &m.Title, &m.Content, &tags, &m.Author, &m.ReplacedBy, &created, &updated}, extra...)
	if err := row.Scan(dest...); err != nil {
		return Memory{}, err
	}
	m.Tags = cleanTags([]string{tags})
	m.Created, m.Updated = time.Unix(created, 0), time.Unix(updated, 0)
	return m, nil
}

// Get returns one memory.
func (s *Store) Get(id int64) (Memory, error) {
	m, err := scan(s.db.QueryRow("SELECT "+columns+" FROM memories m WHERE m.id = ?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return Memory{}, ErrNotFound
	}
	return m, err
}

// Count returns how many memories are current, and how many were replaced.
func (s *Store) Count() (current, replaced int, err error) {
	err = s.db.QueryRow("SELECT COUNT(*) - COUNT(replaced_by), COUNT(replaced_by) FROM memories").Scan(&current, &replaced)
	return current, replaced, err
}

// ChangeCount returns a number that is different after another process writes to
// the database.
func (s *Store) ChangeCount() (n int64, err error) {
	err = s.db.QueryRow("PRAGMA data_version").Scan(&n)
	return n, err
}
