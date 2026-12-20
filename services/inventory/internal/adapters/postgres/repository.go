package postgres

import (
	"context"
	"database/sql"
	_ "embed"

	"shop/contracts/events"
	"shop/platform/fault"
	pg "shop/platform/postgres"
	"shop/services/inventory/internal/application"
	"shop/services/inventory/internal/domain"
)

//go:embed schema.sql
var Schema string

type Repository struct{ DB *sql.DB }
type transaction struct {
	ctx context.Context
	tx  *sql.Tx
}

func (r Repository) Process(ctx context.Context, msg events.Envelope, fn func(application.Transaction) error) error {
	return pg.Tx(ctx, r.DB, func(tx *sql.Tx) error {
		seen, e := pg.Seen(ctx, tx, msg.ID)
		if e != nil || seen {
			return e
		}
		if _, e = tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtext($1)::bigint)`, msg.OrderID); e != nil {
			return e
		}
		return fn(transaction{ctx, tx})
	})
}
func (t transaction) Reservation(id string) (*domain.Reservation, error) {
	var status, reason string
	e := t.tx.QueryRowContext(t.ctx, `SELECT status,reason FROM reservations WHERE order_id=$1`, id).Scan(&status, &reason)
	if e == sql.ErrNoRows {
		return nil, fault.NotFound
	}
	if e != nil {
		return nil, e
	}
	rows, e := t.tx.QueryContext(t.ctx, `SELECT product_id,quantity FROM reservation_items WHERE order_id=$1 ORDER BY product_id`, id)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var lines []domain.Line
	for rows.Next() {
		var l domain.Line
		if e = rows.Scan(&l.ProductID, &l.Quantity); e != nil {
			return nil, e
		}
		lines = append(lines, l)
	}
	if e = rows.Err(); e != nil {
		return nil, e
	}
	return domain.RestoreReservation(id, lines, domain.ReservationStatus(status), reason)
}
func (t transaction) Stock(id string) (*domain.StockItem, error) {
	var on, res int
	e := t.tx.QueryRowContext(t.ctx, `SELECT on_hand,reserved FROM stock_items WHERE product_id=$1 FOR UPDATE`, id).Scan(&on, &res)
	if e == sql.ErrNoRows {
		return nil, fault.NotFound
	}
	if e != nil {
		return nil, e
	}
	return domain.RestoreStock(id, on, res)
}
func (t transaction) SaveStock(s *domain.StockItem) error {
	_, e := t.tx.ExecContext(t.ctx, `UPDATE stock_items SET on_hand=$2,reserved=$3 WHERE product_id=$1`, s.ID(), s.OnHand(), s.Reserved())
	return e
}
func (t transaction) SaveReservation(r *domain.Reservation) error {
	_, e := t.tx.ExecContext(t.ctx, `INSERT INTO reservations(order_id,status,reason) VALUES($1,$2,$3) ON CONFLICT(order_id) DO UPDATE SET status=EXCLUDED.status,reason=EXCLUDED.reason`, r.OrderID(), r.Status(), r.Reason())
	if e != nil {
		return e
	}
	for _, l := range r.Lines() {
		if _, e = t.tx.ExecContext(t.ctx, `INSERT INTO reservation_items(order_id,product_id,quantity) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, r.OrderID(), l.ProductID, l.Quantity); e != nil {
			return e
		}
	}
	return nil
}
func (t transaction) Enqueue(m events.Envelope) error { return pg.Enqueue(t.ctx, t.tx, m) }
func (r Repository) List(ctx context.Context) ([]*domain.StockItem, error) {
	rows, e := r.DB.QueryContext(ctx, `SELECT product_id,on_hand,reserved FROM stock_items ORDER BY product_id`)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var out []*domain.StockItem
	for rows.Next() {
		var id string
		var on, res int
		if e = rows.Scan(&id, &on, &res); e != nil {
			return nil, e
		}
		s, e := domain.RestoreStock(id, on, res)
		if e != nil {
			return nil, e
		}
		out = append(out, s)
	}
	return out, rows.Err()
}
