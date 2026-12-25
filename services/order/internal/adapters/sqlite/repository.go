package sqlite

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"

	"shop/contracts/events"
	"shop/platform/fault"
	sqlitedb "shop/platform/sqlite"
	"shop/services/order/internal/adapters/sqlite/dbgen"
	"shop/services/order/internal/domain"
)

//go:embed migrations/*.sql
var Migrations embed.FS

type Repository struct{ DB *sql.DB }

func loadOrder(ctx context.Context, q *dbgen.Queries, id, customerID, status string, total int64, paymentReady bool, reason string) (*domain.Order, error) {
	rows, err := q.ListOrderItemsByOrderID(ctx, id)
	if err != nil {
		return nil, err
	}
	items := make([]domain.Item, 0, len(rows))
	for _, row := range rows {
		m, err := domain.NewMoney(row.UnitPrice)
		if err != nil {
			return nil, err
		}
		item, err := domain.NewItem(row.ProductID, row.Name, m, int(row.Quantity))
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	o, err := domain.RestoreOrder(id, customerID, items, domain.Status(status), paymentReady, reason)
	if err == nil && o.Total().Amount() != total {
		return nil, fmt.Errorf("persisted total mismatch")
	}
	return o, err
}

func loadByID(ctx context.Context, q *dbgen.Queries, id string) (*domain.Order, error) {
	row, err := q.GetOrderByID(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fault.NotFound
	}
	if err != nil {
		return nil, err
	}
	return loadOrder(ctx, q, row.ID, row.CustomerID, row.Status, row.Total, row.PaymentReady, row.Reason)
}

func loadByIDAndCustomer(ctx context.Context, q *dbgen.Queries, id, customer string) (*domain.Order, error) {
	row, err := q.GetOrderByIDAndCustomer(ctx, dbgen.GetOrderByIDAndCustomerParams{
		ID:         id,
		CustomerID: customer,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fault.NotFound
	}
	if err != nil {
		return nil, err
	}
	return loadOrder(ctx, q, row.ID, row.CustomerID, row.Status, row.Total, row.PaymentReady, row.Reason)
}

func (r Repository) Create(ctx context.Context, o *domain.Order, key, hash string, msg events.Envelope) (*domain.Order, error) {
	result := o
	err := sqlitedb.Tx(ctx, r.DB, func(tx *sql.Tx) error {
		q := dbgen.New(tx)
		res, err := q.InsertOrderIfAbsent(ctx, dbgen.InsertOrderIfAbsentParams{
			ID:          o.ID(),
			CustomerID:  o.CustomerID(),
			RequestKey:  key,
			RequestHash: hash,
			Status:      string(o.Status()),
			Total:       o.Total().Amount(),
		})
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 {
			existing, err := q.FindOrderRequest(ctx, dbgen.FindOrderRequestParams{
				CustomerID: o.CustomerID(),
				RequestKey: key,
			})
			if err != nil {
				return err
			}
			if existing.RequestHash != hash {
				return fmt.Errorf("%w: reused key with different items", fault.Conflict)
			}
			result, err = loadByIDAndCustomer(ctx, q, existing.ID, o.CustomerID())
			return err
		}
		for _, i := range o.Items() {
			if err = q.InsertOrderItem(ctx, dbgen.InsertOrderItemParams{
				OrderID:   o.ID(),
				ProductID: i.ProductID(),
				Name:      i.Name(),
				UnitPrice: i.Price().Amount(),
				Quantity:  int64(i.Quantity()),
			}); err != nil {
				return err
			}
		}
		if err = saveEvents(ctx, q, o); err != nil {
			return err
		}
		return sqlitedb.Enqueue(ctx, tx, msg)
	})
	return result, err
}

func (r Repository) Get(ctx context.Context, customer, id string) (*domain.Order, error) {
	if customer == "" {
		return nil, fault.Unauthorized
	}
	return loadByIDAndCustomer(ctx, dbgen.New(r.DB), id, customer)
}

func (r Repository) List(ctx context.Context, customer string) ([]*domain.Order, error) {
	if customer == "" {
		return nil, fault.Unauthorized
	}
	q := dbgen.New(r.DB)
	rows, err := q.ListOrdersByCustomer(ctx, customer)
	if err != nil {
		return nil, err
	}
	os := make([]*domain.Order, 0, len(rows))
	for _, row := range rows {
		o, err := loadOrder(ctx, q, row.ID, row.CustomerID, row.Status, row.Total, row.PaymentReady, row.Reason)
		if err != nil {
			return nil, err
		}
		os = append(os, o)
	}
	return os, nil
}

func (r Repository) Process(ctx context.Context, msg events.Envelope, apply func(*domain.Order) ([]events.Envelope, error)) error {
	return sqlitedb.Tx(ctx, r.DB, func(tx *sql.Tx) error {
		seen, err := sqlitedb.Seen(ctx, tx, msg.ID)
		if err != nil || seen {
			return err
		}
		q := dbgen.New(tx)
		o, err := loadByID(ctx, q, msg.OrderID)
		if errors.Is(err, fault.NotFound) {
			return fmt.Errorf("%w: order missing", fault.Permanent)
		}
		if err != nil {
			return err
		}
		next, err := apply(o)
		if err != nil {
			return err
		}
		if err = q.UpdateOrder(ctx, dbgen.UpdateOrderParams{
			Status:       string(o.Status()),
			PaymentReady: o.PaymentReady(),
			Reason:       o.Reason(),
			ID:           o.ID(),
		}); err != nil {
			return err
		}
		if err = saveEvents(ctx, q, o); err != nil {
			return err
		}
		for _, m := range next {
			if err = sqlitedb.Enqueue(ctx, tx, m); err != nil {
				return err
			}
		}
		return nil
	})
}

func saveEvents(ctx context.Context, q *dbgen.Queries, o *domain.Order) error {
	for _, event := range o.Events() {
		if err := q.InsertOrderEventIfAbsent(ctx, dbgen.InsertOrderEventIfAbsentParams{
			OrderID: event.OrderID,
			Kind:    string(event.Kind),
		}); err != nil {
			return err
		}
	}
	return nil
}

func (r Repository) FindRequest(ctx context.Context, customer, key, hash string) (*domain.Order, error) {
	q := dbgen.New(r.DB)
	existing, err := q.FindOrderRequest(ctx, dbgen.FindOrderRequestParams{
		CustomerID: customer,
		RequestKey: key,
	})
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fault.NotFound
	}
	if err != nil {
		return nil, err
	}
	if existing.RequestHash != hash {
		return nil, fmt.Errorf("%w: reused key with different items", fault.Conflict)
	}
	return loadByIDAndCustomer(ctx, q, existing.ID, customer)
}
