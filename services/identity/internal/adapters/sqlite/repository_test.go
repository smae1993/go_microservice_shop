package sqlite

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"shop/platform/fault"
	sqlitedb "shop/platform/sqlite"
	"shop/services/identity/internal/domain"
)

func TestRepositoryCreateAndDuplicate(t *testing.T) {
	ctx := context.Background()
	db, err := sqlitedb.Open(ctx, filepath.Join(t.TempDir(), "identity.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = sqlitedb.Migrate(ctx, db, Migrations, "migrations"); err != nil {
		t.Fatal(err)
	}

	repo := Repository{DB: db}
	email, err := domain.NewEmail("demo@example.com")
	if err != nil {
		t.Fatal(err)
	}
	u1, err := domain.NewUser("u1", email, "hash1")
	if err != nil {
		t.Fatal(err)
	}
	if err = repo.Create(ctx, u1); err != nil {
		t.Fatal(err)
	}

	u2, err := domain.NewUser("u2", email, "hash2")
	if err != nil {
		t.Fatal(err)
	}
	if err = repo.Create(ctx, u2); !errors.Is(err, fault.Conflict) {
		t.Fatalf("duplicate Create err = %v, want fault.Conflict", err)
	}

	got, err := repo.ByEmail(ctx, email)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID() != "u1" || !got.Active() {
		t.Fatalf("ByEmail got (%q, %v), want (u1, true)", got.ID(), got.Active())
	}

	missing, _ := domain.NewEmail("missing@example.com")
	if _, err = repo.ByEmail(ctx, missing); !errors.Is(err, fault.NotFound) {
		t.Fatalf("missing ByEmail err = %v, want fault.NotFound", err)
	}
}
