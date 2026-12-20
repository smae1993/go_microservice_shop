package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	_ "github.com/lib/pq"

	"shop/contracts/events"
)

func Open(ctx context.Context, dsn string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(10)
	for i := 0; i < 30; i++ {
		if err = db.PingContext(ctx); err == nil {
			return db, nil
		}
		select {
		case <-ctx.Done():
			db.Close()
			return nil, ctx.Err()
		case <-time.After(time.Second):
		}
	}
	db.Close()
	return nil, err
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

const MessagingSchema = `CREATE TABLE IF NOT EXISTS inbox_messages (id TEXT PRIMARY KEY, received_at TIMESTAMPTZ NOT NULL DEFAULT now()); CREATE TABLE IF NOT EXISTS outbox_messages (id TEXT PRIMARY KEY, destination TEXT NOT NULL, body JSONB NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now(), published_at TIMESTAMPTZ); CREATE INDEX IF NOT EXISTS outbox_pending_idx ON outbox_messages(created_at) WHERE published_at IS NULL;`

func Migrate(ctx context.Context, db *sql.DB, schema string, messaging bool) error {
	if messaging {
		schema += MessagingSchema
	}
	_, err := db.ExecContext(ctx, schema)
	return err
}
func Seen(ctx context.Context, tx *sql.Tx, id string) (bool, error) {
	r, e := tx.ExecContext(ctx, `INSERT INTO inbox_messages(id) VALUES($1) ON CONFLICT DO NOTHING`, id)
	if e != nil {
		return false, e
	}
	n, e := r.RowsAffected()
	return n == 0, e
}
func Enqueue(ctx context.Context, tx *sql.Tx, e events.Envelope) error {
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO outbox_messages(id,destination,body) VALUES($1,$2,$3::jsonb) ON CONFLICT DO NOTHING`, e.ID, e.To, string(b))
	return err
}
func RelayOne(ctx context.Context, db *sql.DB, publish func(context.Context, string, []byte) error) (bool, error) {
	found := false
	err := Tx(ctx, db, func(tx *sql.Tx) error {
		var id, to string
		var body []byte
		err := tx.QueryRowContext(ctx, `SELECT id,destination,body FROM outbox_messages WHERE published_at IS NULL ORDER BY created_at,id LIMIT 1 FOR UPDATE SKIP LOCKED`).Scan(&id, &to, &body)
		if err == sql.ErrNoRows {
			return nil
		}
		if err != nil {
			return err
		}
		found = true
		if err = publish(ctx, to, body); err != nil {
			return fmt.Errorf("publish: %w", err)
		}
		_, err = tx.ExecContext(ctx, `UPDATE outbox_messages SET published_at=now() WHERE id=$1`, id)
		return err
	})
	return found, err
}
