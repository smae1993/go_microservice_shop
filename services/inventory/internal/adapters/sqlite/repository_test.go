package sqlite

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"testing"

	"shop/contracts/events"
	sqlitedb "shop/platform/sqlite"
	"shop/services/inventory/internal/application"
	"shop/services/inventory/internal/domain"
)

func TestRepositoryConcurrencyAndForeignKeys(t *testing.T) {
	ctx := context.Background()
	db, err := sqlitedb.Open(ctx, filepath.Join(t.TempDir(), "inventory.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = sqlitedb.Migrate(ctx, db, Migrations, "migrations"); err != nil {
		t.Fatal(err)
	}

	// Foreign key enforcement must reject orphan reservation_items.
	if _, err = db.ExecContext(ctx, `INSERT INTO reservation_items(order_id,product_id,quantity) VALUES('missing','mouse',1)`); err == nil {
		t.Fatal("expected foreign key error for orphan reservation_item")
	}

	repo := Repository{DB: db}
	const workers = 6
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			orderID := fmt.Sprintf("ord-%d", i)
			msg := events.New(events.Reserve, events.InventoryQueue, orderID)
			errs <- repo.Process(ctx, msg, func(tx application.Transaction) error {
				s, err := tx.Stock("mouse")
				if err != nil {
					return err
				}
				if err = s.Reserve(1); err != nil {
					return err
				}
				if err = tx.SaveStock(s); err != nil {
					return err
				}
				r, err := domain.NewReservation(orderID, []domain.Line{{ProductID: "mouse", Quantity: 1}})
				if err != nil {
					return err
				}
				if err = tx.SaveReservation(r); err != nil {
					return err
				}
				return tx.Enqueue(events.New(events.Reserved, events.OrderQueue, orderID))
			})
		}(i)
	}
	wg.Wait()
	close(errs)
	for err = range errs {
		if err != nil {
			t.Fatalf("concurrent Process error: %v", err)
		}
	}

	// Duplicate message must be ignored.
	dup := events.New(events.Reserve, events.InventoryQueue, "ord-0")
	if err = repo.Process(ctx, dup, func(tx application.Transaction) error {
		return fmt.Errorf("duplicate message should be skipped")
	}); err != nil {
		t.Fatalf("duplicate Process: %v", err)
	}

	items, err := repo.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range items {
		if s.ID() == "mouse" {
			if s.Reserved() != workers || s.Available() != 10-workers {
				t.Fatalf("mouse stock reserved=%d available=%d, want %d/%d", s.Reserved(), s.Available(), workers, 10-workers)
			}
		}
	}
}
