package sqlite

import (
	"context"
	"database/sql"
	"embed"
	"errors"

	"shop/contracts/events"
	"shop/platform/fault"
	sqlitedb "shop/platform/sqlite"
	"shop/services/inventory/internal/adapters/sqlite/dbgen"
	"shop/services/inventory/internal/application"
	"shop/services/inventory/internal/domain"
)

//go:embed migrations/*.sql
var Migrations embed.FS

type Repository struct{ DB *sql.DB }
type transaction struct {
	ctx context.Context
	tx  *sql.Tx
	q   *dbgen.Queries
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

func (t transaction) Reservation(id string) (*domain.Reservation, error) {
	res, err := t.q.GetReservation(t.ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fault.NotFound
	}
	if err != nil {
		return nil, err
	}
	rows, err := t.q.ListReservationItems(t.ctx, id)
	if err != nil {
		return nil, err
	}
	lines := make([]domain.Line, 0, len(rows))
	for _, row := range rows {
		lines = append(lines, domain.Line{
			ProductID: row.ProductID,
			Quantity:  int(row.Quantity),
		})
	}
	return domain.RestoreReservation(res.OrderID, lines, domain.ReservationStatus(res.Status), res.Reason)
}

func (t transaction) Stock(id string) (*domain.StockItem, error) {
	row, err := t.q.GetStockItem(t.ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fault.NotFound
	}
	if err != nil {
		return nil, err
	}
	return domain.RestoreStock(row.ProductID, int(row.OnHand), int(row.Reserved))
}

func (t transaction) SaveStock(s *domain.StockItem) error {
	return t.q.UpdateStockItem(t.ctx, dbgen.UpdateStockItemParams{
		OnHand:    int64(s.OnHand()),
		Reserved:  int64(s.Reserved()),
		ProductID: s.ID(),
	})
}

func (t transaction) SaveReservation(r *domain.Reservation) error {
	if err := t.q.UpsertReservation(t.ctx, dbgen.UpsertReservationParams{
		OrderID: r.OrderID(),
		Status:  string(r.Status()),
		Reason:  r.Reason(),
	}); err != nil {
		return err
	}
	for _, l := range r.Lines() {
		if err := t.q.InsertReservationItemIfAbsent(t.ctx, dbgen.InsertReservationItemIfAbsentParams{
			OrderID:   r.OrderID(),
			ProductID: l.ProductID,
			Quantity:  int64(l.Quantity),
		}); err != nil {
			return err
		}
	}
	return nil
}

func (t transaction) Enqueue(m events.Envelope) error { return sqlitedb.Enqueue(t.ctx, t.tx, m) }

func (r Repository) List(ctx context.Context) ([]*domain.StockItem, error) {
	rows, err := dbgen.New(r.DB).ListStockItems(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*domain.StockItem, 0, len(rows))
	for _, row := range rows {
		s, err := domain.RestoreStock(row.ProductID, int(row.OnHand), int(row.Reserved))
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}
