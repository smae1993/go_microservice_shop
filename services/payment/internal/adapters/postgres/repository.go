package postgres

import (
	"context"
	"database/sql"
	_ "embed"

	"shop/contracts/events"
	"shop/platform/fault"
	pg "shop/platform/postgres"
	"shop/services/payment/internal/application"
	"shop/services/payment/internal/domain"
)

//go:embed schema.sql
var Schema string

type Repository struct{ DB *sql.DB }
type transaction struct {
	ctx context.Context
	tx  *sql.Tx
}

func (r Repository) Within(ctx context.Context, order string, fn func(application.Transaction) error) error {
	return pg.Tx(ctx, r.DB, func(tx *sql.Tx) error {
		if _, e := tx.ExecContext(ctx, `SELECT pg_advisory_xact_lock(hashtext($1)::bigint)`, order); e != nil {
			return e
		}
		return fn(transaction{ctx, tx})
	})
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
func scan(row *sql.Row) (*domain.Payment, error) {
	var id, order, customer, status, ref string
	var amount int64
	e := row.Scan(&id, &order, &customer, &amount, &status, &ref)
	if e == sql.ErrNoRows {
		return nil, fault.NotFound
	}
	if e != nil {
		return nil, e
	}
	return domain.RestorePayment(id, order, customer, amount, domain.Status(status), ref)
}

const columns = `SELECT id,order_id,customer_id,amount,status,reference FROM payments WHERE order_id=$1`

func (t transaction) Find(id string) (*domain.Payment, error) {
	return scan(t.tx.QueryRowContext(t.ctx, columns+` FOR UPDATE`, id))
}
func (t transaction) Save(p *domain.Payment) error {
	_, e := t.tx.ExecContext(t.ctx, `INSERT INTO payments(id,order_id,customer_id,amount,status,reference) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(order_id) DO UPDATE SET status=EXCLUDED.status,reference=EXCLUDED.reference`, p.ID(), p.OrderID(), p.CustomerID(), p.Amount(), p.Status(), p.Reference())
	return e
}
func (t transaction) Enqueue(m events.Envelope) error { return pg.Enqueue(t.ctx, t.tx, m) }
func (r Repository) Get(ctx context.Context, customer, order string) (*domain.Payment, error) {
	return scan(r.DB.QueryRowContext(ctx, columns+` AND customer_id=$2`, order, customer))
}
