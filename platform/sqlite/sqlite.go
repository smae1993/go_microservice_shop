package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	driver "modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	"shop/contracts/events"
)

func buildDSN(raw string) (dsn string, inMemory bool, err error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", false, errors.New("sqlite database path is required")
	}
	raw = strings.TrimPrefix(raw, "sqlite://")

	base, rawQuery, _ := strings.Cut(raw, "?")
	fsPath := strings.TrimPrefix(base, "file:")
	inMemory = fsPath == ":memory:"

	if !inMemory {
		dir := filepath.Dir(fsPath)
		if dir != "" && dir != "." {
			if err = os.MkdirAll(dir, 0o755); err != nil {
				return "", false, fmt.Errorf("create sqlite dir %q: %w", dir, err)
			}
		}
	}

	q, err := url.ParseQuery(rawQuery)
	if err != nil {
		return "", false, fmt.Errorf("parse sqlite dsn query: %w", err)
	}
	if !q.Has("_pragma") {
		q.Add("_pragma", "busy_timeout(5000)")
		q.Add("_pragma", "foreign_keys(1)")
		if !inMemory {
			q.Add("_pragma", "journal_mode(WAL)")
			q.Add("_pragma", "synchronous(NORMAL)")
		}
	}
	if !q.Has("_txlock") {
		q.Set("_txlock", "immediate")
	}

	return base + "?" + q.Encode(), inMemory, nil
}

func Open(ctx context.Context, path string) (*sql.DB, error) {
	dsn, inMemory, err := buildDSN(path)
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	if inMemory {
		db.SetMaxOpenConns(1)
		db.SetMaxIdleConns(1)
	} else {
		db.SetMaxOpenConns(4)
		db.SetMaxIdleConns(4)
	}
	if err = db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func Tx(ctx context.Context, db *sql.DB, fn func(*sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

func IsUniqueViolation(err error) bool {
	var se *driver.Error
	if !errors.As(err, &se) {
		return false
	}
	code := se.Code()
	return code == sqlite3.SQLITE_CONSTRAINT_UNIQUE || code == sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY
}

const MessagingSchema = `
CREATE TABLE IF NOT EXISTS inbox_messages (
    id TEXT PRIMARY KEY,
    received_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now'))
);
CREATE TABLE IF NOT EXISTS outbox_messages (
    id TEXT PRIMARY KEY,
    destination TEXT NOT NULL,
    body TEXT NOT NULL,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ','now')),
    published_at TEXT
);
CREATE INDEX IF NOT EXISTS outbox_pending_idx
    ON outbox_messages(created_at, id) WHERE published_at IS NULL;
`

func Migrate(ctx context.Context, db *sql.DB, schema string, messaging bool) error {
	if messaging {
		schema += "\n" + MessagingSchema
	}
	_, err := db.ExecContext(ctx, schema)
	return err
}

func Seen(ctx context.Context, tx *sql.Tx, id string) (bool, error) {
	r, err := tx.ExecContext(ctx, `INSERT INTO inbox_messages(id) VALUES(?) ON CONFLICT DO NOTHING`, id)
	if err != nil {
		return false, err
	}
	n, err := r.RowsAffected()
	return n == 0, err
}

func Enqueue(ctx context.Context, tx *sql.Tx, e events.Envelope) error {
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO outbox_messages(id,destination,body) VALUES(?,?,?) ON CONFLICT DO NOTHING`, e.ID, e.To, string(b))
	return err
}

// RelayOne reads one pending outbox row, publishes it outside any DB lock, then marks it published.
// Suitable for single-replica SQLite services; consumers deduplicate via inbox_messages.
func RelayOne(ctx context.Context, db *sql.DB, publish func(context.Context, string, []byte) error) (bool, error) {
	var id, to, body string
	err := db.QueryRowContext(ctx, `SELECT id,destination,body FROM outbox_messages WHERE published_at IS NULL ORDER BY created_at,id LIMIT 1`).Scan(&id, &to, &body)
	if err == sql.ErrNoRows {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err = publish(ctx, to, []byte(body)); err != nil {
		return true, fmt.Errorf("publish: %w", err)
	}
	_, err = db.ExecContext(ctx, `UPDATE outbox_messages SET published_at=strftime('%Y-%m-%dT%H:%M:%fZ','now') WHERE id=?`, id)
	return true, err
}
