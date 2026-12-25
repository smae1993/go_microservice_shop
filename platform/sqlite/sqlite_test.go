package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"shop/contracts/events"
)

func TestOpenPragmasAndCreatesDir(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "nested", "test.db")
	db, err := Open(ctx, path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer db.Close()

	var journal string
	if err = db.QueryRowContext(ctx, `PRAGMA journal_mode`).Scan(&journal); err != nil {
		t.Fatal(err)
	}
	if journal != "wal" {
		t.Fatalf("journal_mode = %q, want wal", journal)
	}
	var fk int
	if err = db.QueryRowContext(ctx, `PRAGMA foreign_keys`).Scan(&fk); err != nil {
		t.Fatal(err)
	}
	if fk != 1 {
		t.Fatalf("foreign_keys = %d, want 1", fk)
	}
	var busy int
	if err = db.QueryRowContext(ctx, `PRAGMA busy_timeout`).Scan(&busy); err != nil {
		t.Fatal(err)
	}
	if busy < 5000 {
		t.Fatalf("busy_timeout = %d, want >= 5000", busy)
	}
}

func TestSeenUniqueAndRelayWithoutBlockingWriters(t *testing.T) {
	ctx := context.Background()
	db, err := Open(ctx, filepath.Join(t.TempDir(), "msg.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	migrations := fstest.MapFS{
		"migrations/00001_init.sql": &fstest.MapFile{Data: []byte(`
-- +goose Up
CREATE TABLE IF NOT EXISTS t (id TEXT PRIMARY KEY, email TEXT NOT NULL UNIQUE);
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

-- +goose Down
DROP INDEX IF EXISTS outbox_pending_idx;
DROP TABLE IF EXISTS outbox_messages;
DROP TABLE IF EXISTS inbox_messages;
DROP TABLE IF EXISTS t;
`)},
	}
	if err = Migrate(ctx, db, migrations, "migrations"); err != nil {
		t.Fatal(err)
	}
	// Re-running Migrate must be a no-op once applied.
	if err = Migrate(ctx, db, migrations, "migrations"); err != nil {
		t.Fatalf("idempotent Migrate: %v", err)
	}

	// Seen deduplication.
	if err = Tx(ctx, db, func(tx *sql.Tx) error {
		seen, err := Seen(ctx, tx, "m1")
		if err != nil || seen {
			t.Fatalf("first Seen = (%v, %v), want (false, nil)", seen, err)
		}
		seen, err = Seen(ctx, tx, "m1")
		if err != nil || !seen {
			t.Fatalf("second Seen = (%v, %v), want (true, nil)", seen, err)
		}
		return Enqueue(ctx, tx, events.New(events.Reserve, events.InventoryQueue, "o1"))
	}); err != nil {
		t.Fatal(err)
	}

	// Unique violation detection.
	if _, err = db.ExecContext(ctx, `INSERT INTO t(id,email) VALUES('1','a@example.com')`); err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, `INSERT INTO t(id,email) VALUES('2','a@example.com')`)
	if !IsUniqueViolation(err) {
		t.Fatalf("expected unique violation, got %v", err)
	}
	if IsUniqueViolation(errors.New("other")) {
		t.Fatal("unexpected unique violation for generic error")
	}

	// Failed publish leaves row pending.
	found, err := RelayOne(ctx, db, func(context.Context, string, []byte) error {
		return errors.New("broker down")
	})
	if !found || err == nil {
		t.Fatalf("RelayOne on failure = (%v, %v), want (true, err)", found, err)
	}

	// Publish must NOT hold a DB write lock.
	entered := make(chan struct{})
	release := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		found, err := RelayOne(ctx, db, func(_ context.Context, to string, body []byte) error {
			close(entered)
			<-release
			if to != events.InventoryQueue {
				return errors.New("wrong queue")
			}
			_, err := events.Decode(body)
			return err
		})
		if err != nil {
			done <- err
			return
		}
		if !found {
			done <- errors.New("expected pending message")
			return
		}
		done <- nil
	}()

	<-entered
	wctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if _, err = db.ExecContext(wctx, `INSERT INTO t(id,email) VALUES('3','b@example.com')`); err != nil {
		t.Fatalf("concurrent write blocked during publish: %v", err)
	}
	close(release)
	if err = <-done; err != nil {
		t.Fatalf("RelayOne: %v", err)
	}

	// Queue should now be empty.
	found, err = RelayOne(ctx, db, func(context.Context, string, []byte) error {
		return errors.New("should not be called")
	})
	if found || err != nil {
		t.Fatalf("RelayOne after publish = (%v, %v), want (false, nil)", found, err)
	}
}
