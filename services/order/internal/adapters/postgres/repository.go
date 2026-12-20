package postgres

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"

	"shop/contracts/events"
	"shop/platform/fault"
	pg "shop/platform/postgres"
	"shop/services/order/internal/domain"
)

//go:embed schema.sql
var Schema string

type Repository struct{ DB *sql.DB }
type querier interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func load(ctx context.Context, q querier, id, customer string, lock bool) (*domain.Order, error) {
	query := `SELECT customer_id,status,total,payment_ready,reason FROM orders WHERE id=$1`
	args := []any{id}
	if customer != "" {
		query += ` AND customer_id=$2`
		args = append(args, customer)
	}
	if lock {
		query += ` FOR UPDATE`
	}
	var c, status, reason string
	var total int64
	var ready bool
	e := q.QueryRowContext(ctx, query, args...).Scan(&c, &status, &total, &ready, &reason)
	if e == sql.ErrNoRows {
		return nil, fault.NotFound
	}
	if e != nil {
		return nil, e
	}
	rows, e := q.QueryContext(ctx, `SELECT product_id,name,unit_price,quantity FROM order_items WHERE order_id=$1 ORDER BY product_id`, id)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var items []domain.Item
	for rows.Next() {
		var pid, name string
		var p int64
		var qty int
		if e = rows.Scan(&pid, &name, &p, &qty); e != nil {
			return nil, e
		}
		m, e := domain.NewMoney(p)
		if e != nil {
			return nil, e
		}
		i, e := domain.NewItem(pid, name, m, qty)
		if e != nil {
			return nil, e
		}
		items = append(items, i)
	}
	if e = rows.Err(); e != nil {
		return nil, e
	}
	o, e := domain.RestoreOrder(id, c, items, domain.Status(status), ready, reason)
	if e == nil && o.Total().Amount() != total {
		return nil, fmt.Errorf("persisted total mismatch")
	}
	return o, e
}
func (r Repository) Create(ctx context.Context, o *domain.Order, key, hash string, msg events.Envelope) (*domain.Order, error) {
	result := o
	e := pg.Tx(ctx, r.DB, func(tx *sql.Tx) error {
		res, e := tx.ExecContext(ctx, `INSERT INTO orders(id,customer_id,request_key,request_hash,status,total) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(customer_id,request_key) DO NOTHING`, o.ID(), o.CustomerID(), key, hash, o.Status(), o.Total().Amount())
		if e != nil {
			return e
		}
		n, e := res.RowsAffected()
		if e != nil {
			return e
		}
		if n == 0 {
			var id, old string
			if e = tx.QueryRowContext(ctx, `SELECT id,request_hash FROM orders WHERE customer_id=$1 AND request_key=$2`, o.CustomerID(), key).Scan(&id, &old); e != nil {
				return e
			}
			if old != hash {
				return fmt.Errorf("%w: reused key with different items", fault.Conflict)
			}
			result, e = load(ctx, tx, id, o.CustomerID(), false)
			return e
		}
		for _, i := range o.Items() {
			if _, e = tx.ExecContext(ctx, `INSERT INTO order_items(order_id,product_id,name,unit_price,quantity) VALUES($1,$2,$3,$4,$5)`, o.ID(), i.ProductID(), i.Name(), i.Price().Amount(), i.Quantity()); e != nil {
				return e
			}
		}
		if e = saveEvents(ctx, tx, o); e != nil {
			return e
		}
		return pg.Enqueue(ctx, tx, msg)
	})
	return result, e
}
func (r Repository) Get(ctx context.Context, customer, id string) (*domain.Order, error) {
	if customer == "" {
		return nil, fault.Unauthorized
	}
	return load(ctx, r.DB, id, customer, false)
}
func (r Repository) List(ctx context.Context, customer string) ([]*domain.Order, error) {
	if customer == "" {
		return nil, fault.Unauthorized
	}
	rows, e := r.DB.QueryContext(ctx, `SELECT id FROM orders WHERE customer_id=$1 ORDER BY created_at DESC LIMIT 50`, customer)
	if e != nil {
		return nil, e
	}
	var ids []string
	for rows.Next() {
		var id string
		if e = rows.Scan(&id); e != nil {
			rows.Close()
			return nil, e
		}
		ids = append(ids, id)
	}
	e = rows.Err()
	rows.Close()
	if e != nil {
		return nil, e
	}
	var os []*domain.Order
	for _, id := range ids {
		o, e := r.Get(ctx, customer, id)
		if e != nil {
			return nil, e
		}
		os = append(os, o)
	}
	return os, nil
}
func (r Repository) Process(ctx context.Context, msg events.Envelope, apply func(*domain.Order) ([]events.Envelope, error)) error {
	return pg.Tx(ctx, r.DB, func(tx *sql.Tx) error {
		seen, e := pg.Seen(ctx, tx, msg.ID)
		if e != nil || seen {
			return e
		}
		o, e := load(ctx, tx, msg.OrderID, "", true)
		if e == fault.NotFound {
			return fmt.Errorf("%w: order missing", fault.Permanent)
		}
		if e != nil {
			return e
		}
		next, e := apply(o)
		if e != nil {
			return e
		}
		if _, e = tx.ExecContext(ctx, `UPDATE orders SET status=$2,payment_ready=$3,reason=$4 WHERE id=$1`, o.ID(), o.Status(), o.PaymentReady(), o.Reason()); e != nil {
			return e
		}
		if e = saveEvents(ctx, tx, o); e != nil {
			return e
		}
		for _, m := range next {
			if e = pg.Enqueue(ctx, tx, m); e != nil {
				return e
			}
		}
		return nil
	})
}

func saveEvents(ctx context.Context, tx *sql.Tx, o *domain.Order) error {
	for _, event := range o.Events() {
		if _, e := tx.ExecContext(ctx, `INSERT INTO order_events(order_id,kind) VALUES($1,$2) ON CONFLICT DO NOTHING`, event.OrderID, event.Kind); e != nil {
			return e
		}
	}
	return nil
}
func (r Repository) FindRequest(ctx context.Context, customer, key, hash string) (*domain.Order, error) {
	var id, old string
	e := r.DB.QueryRowContext(ctx, `SELECT id,request_hash FROM orders WHERE customer_id=$1 AND request_key=$2`, customer, key).Scan(&id, &old)
	if e == sql.ErrNoRows {
		return nil, fault.NotFound
	}
	if e != nil {
		return nil, e
	}
	if old != hash {
		return nil, fmt.Errorf("%w: reused key with different items", fault.Conflict)
	}
	return load(ctx, r.DB, id, customer, false)
}
