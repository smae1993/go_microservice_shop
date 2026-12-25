package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"shop/contracts/events"
	"shop/platform/fault"
	sqlitedb "shop/platform/sqlite"
	"shop/services/order/internal/domain"
)

func TestRepositoryIdempotencyAndSagaUpdate(t *testing.T) {
	ctx := context.Background()
	db, err := sqlitedb.Open(ctx, filepath.Join(t.TempDir(), "order.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = sqlitedb.Migrate(ctx, db, Migrations, "migrations"); err != nil {
		t.Fatal(err)
	}

	repo := Repository{DB: db}
	price, _ := domain.NewMoney(5000000)
	item, _ := domain.NewItem("mouse", "ماوس بی‌سیم", price, 2)
	o1, _ := domain.NewOrder("o1", "u1", []domain.Item{item})
	created, err := repo.Create(ctx, o1, "k1", "h1", events.New(events.Reserve, events.InventoryQueue, "o1"))
	if err != nil || created.ID() != "o1" {
		t.Fatalf("Create = (%v, %v)", created, err)
	}

	// Same key + same hash returns existing order.
	o2, _ := domain.NewOrder("o2", "u1", []domain.Item{item})
	replay, err := repo.Create(ctx, o2, "k1", "h1", events.New(events.Reserve, events.InventoryQueue, "o2"))
	if err != nil || replay.ID() != "o1" {
		t.Fatalf("replay Create = (%v, %v), want o1", replay, err)
	}

	// Same key + different hash returns Conflict.
	o3, _ := domain.NewOrder("o3", "u1", []domain.Item{item})
	if _, err = repo.Create(ctx, o3, "k1", "h-other", events.New(events.Reserve, events.InventoryQueue, "o3")); !errors.Is(err, fault.Conflict) {
		t.Fatalf("conflict Create err = %v, want fault.Conflict", err)
	}

	// List returns the order.
	list, err := repo.List(ctx, "u1")
	if err != nil || len(list) != 1 {
		t.Fatalf("List = (%d, %v), want 1", len(list), err)
	}

	// Process updates status and enqueues next event.
	msg := events.New(events.Reserved, events.OrderQueue, "o1")
	if err = repo.Process(ctx, msg, func(o *domain.Order) ([]events.Envelope, error) {
		if err := o.MarkStockReserved(); err != nil {
			return nil, err
		}
		return []events.Envelope{events.New(events.CreatePayment, events.PaymentQueue, o.ID())}, nil
	}); err != nil {
		t.Fatal(err)
	}

	got, err := repo.Get(ctx, "u1", "o1")
	if err != nil || got.Status() != domain.AwaitingPayment {
		t.Fatalf("Get after Process = (%v, %v), want awaiting_payment", got, err)
	}
	if _, err = repo.Get(ctx, "u2", "o1"); !errors.Is(err, fault.NotFound) {
		t.Fatalf("Get wrong customer err = %v, want fault.NotFound", err)
	}
}
