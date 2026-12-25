package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"shop/platform/fault"
	sqlitedb "shop/platform/sqlite"
)

func TestRepositorySeededCatalog(t *testing.T) {
	ctx := context.Background()
	db, err := sqlitedb.Open(ctx, filepath.Join(t.TempDir(), "catalog.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = sqlitedb.Migrate(ctx, db, Migrations, "migrations"); err != nil {
		t.Fatal(err)
	}

	repo := Repository{DB: db}
	list, err := repo.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 3 {
		t.Fatalf("len(List) = %d, want 3", len(list))
	}
	p, err := repo.Get(ctx, "mouse")
	if err != nil {
		t.Fatal(err)
	}
	if p.Price().Amount() != 5000000 || !p.Active() {
		t.Fatalf("unexpected mouse product: %d %v", p.Price().Amount(), p.Active())
	}
	if _, err = repo.Get(ctx, "unknown"); !errors.Is(err, fault.NotFound) {
		t.Fatalf("Get unknown err = %v, want fault.NotFound", err)
	}
}
