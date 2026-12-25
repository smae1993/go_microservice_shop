package sqlite

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"testing"

	"shop/contracts/events"
	"shop/platform/fault"
	sqlitedb "shop/platform/sqlite"
	"shop/services/payment/internal/application"
	"shop/services/payment/internal/domain"
)

func TestRepositoryUpsertAndConcurrency(t *testing.T) {
	ctx := context.Background()
	db, err := sqlitedb.Open(ctx, filepath.Join(t.TempDir(), "payment.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = sqlitedb.Migrate(ctx, db, Migrations, "migrations"); err != nil {
		t.Fatal(err)
	}

	repo := Repository{DB: db}
	msg := events.New(events.CreatePayment, events.PaymentQueue, "o1")
	if err = repo.Process(ctx, msg, func(tx application.Transaction) error {
		p, err := domain.NewPayment("pay-1", "o1", "u1", 5000000)
		if err != nil {
			return err
		}
		if err = tx.Save(p); err != nil {
			return err
		}
		return tx.Enqueue(events.New(events.PaymentReady, events.OrderQueue, "o1"))
	}); err != nil {
		t.Fatal(err)
	}

	// Concurrent updates serialize cleanly via BEGIN IMMEDIATE.
	var wg sync.WaitGroup
	errs := make(chan error, 5)
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			errs <- repo.Within(ctx, "o1", func(tx application.Transaction) error {
				p, err := tx.Find("o1")
				if err != nil {
					return err
				}
				if p.Status() == domain.Pending {
					if err = p.Succeed(5000000, fmt.Sprintf("ref-%d", i)); err != nil {
						return err
					}
					return tx.Save(p)
				}
				return nil
			})
		}(i)
	}
	wg.Wait()
	close(errs)
	for err = range errs {
		if err != nil {
			t.Fatalf("Within error: %v", err)
		}
	}

	got, err := repo.Get(ctx, "u1", "o1")
	if err != nil || got.Status() != domain.Succeeded {
		t.Fatalf("Get = (%v, %v), want succeeded", got, err)
	}
	if _, err = repo.Get(ctx, "u2", "o1"); !errors.Is(err, fault.NotFound) {
		t.Fatalf("Get wrong customer err = %v, want fault.NotFound", err)
	}
}
