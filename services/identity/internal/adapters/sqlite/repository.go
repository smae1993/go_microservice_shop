package sqlite

import (
	"context"
	"database/sql"
	"embed"
	"errors"

	"shop/platform/fault"
	sqlitedb "shop/platform/sqlite"
	"shop/services/identity/internal/adapters/sqlite/dbgen"
	"shop/services/identity/internal/domain"
)

//go:embed migrations/*.sql
var Migrations embed.FS

type Repository struct{ DB *sql.DB }

func (r Repository) Create(ctx context.Context, u *domain.User) error {
	q := dbgen.New(r.DB)
	err := q.CreateUser(ctx, dbgen.CreateUserParams{
		ID:           u.ID(),
		Email:        u.Email().String(),
		PasswordHash: u.Hash(),
		Active:       u.Active(),
	})
	if sqlitedb.IsUniqueViolation(err) {
		return fault.Conflict
	}
	return err
}

func (r Repository) ByEmail(ctx context.Context, email domain.Email) (*domain.User, error) {
	row, err := dbgen.New(r.DB).GetUserByEmail(ctx, email.String())
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fault.NotFound
	}
	if err != nil {
		return nil, err
	}
	return domain.RestoreUser(row.ID, email, row.PasswordHash, row.Active), nil
}
