package sqlite

import (
	"context"
	"database/sql"
	"embed"
	"errors"

	"shop/contracts/events"
	"shop/platform/fault"
	sqlitedb "shop/platform/sqlite"
	"shop/services/payment/internal/adapters/sqlite/dbgen"
	"shop/services/payment/internal/application"
	"shop/services/payment/internal/domain"
)

//go:embed migrations/*.sql
var Migrations embed.FS

type Repository struct{ DB *sql.DB }
type transaction struct {
	ctx context.Context
	tx  *sql.Tx
	q   *dbgen.Queries
}

func (r Repository) Within(ctx context.Context, _ string, fn func(application.Transaction) error) error {
	return sqlitedb.Tx(ctx, r.DB, func(tx *sql.Tx) error {
		return fn(transaction{ctx: ctx, tx: tx, q: dbgen.New(tx)})
	})
}

func (r Repository) Process(ctx context.Context, msg events.Envelope, fn func(application.Transaction) error) error {
	return sqlitedb.Tx(ctx, r.DB, func(tx *sql.Tx) error {
		seen, err := sqlitedb.Seen(ctx, tx, msg.ID)
		if err != nil || seen {
			return err
		}
		return fn(transaction{ctx: ctx, tx: tx, q: dbgen.New(tx)})
	})
}

func toDomainPayment(row dbgen.Payment) (*domain.Payment, error) {
	return domain.RestorePayment(row.ID, row.OrderID, row.CustomerID, row.Amount, domain.Status(row.Status), row.Reference)
}

func (t transaction) Find(id string) (*domain.Payment, error) {
	row, err := t.q.GetPaymentByOrderID(t.ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fault.NotFound
	}
	if err != nil {
		return nil, err
	}
	return toDomainPayment(row)
}

func (t transaction) Save(p *domain.Payment) error {
	return t.q.UpsertPayment(t.ctx, dbgen.UpsertPaymentParams{
		ID:         p.ID(),
		OrderID:    p.OrderID(),
		CustomerID: p.CustomerID(),
		Amount:     p.Amount(),
		Status:     string(p.Status()),
		Reference:  p.Reference(),
	})
}

func (t transaction) Enqueue(m events.Envelope) error { return sqlitedb.Enqueue(t.ctx, t.tx, m) }

func (r Repository) Get(ctx context.Context, customer, order string) (*domain.Payment, error) {
	row, err := dbgen.New(r.DB).GetPaymentByOrderIDAndCustomer(ctx, dbgen.GetPaymentByOrderIDAndCustomerParams{
		OrderID:    order,
		CustomerID: customer,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fault.NotFound
	}
	if err != nil {
		return nil, err
	}
	return toDomainPayment(row)
}
