package sqlite

import (
	"context"
	"database/sql"
	_ "embed"

	"shop/platform/fault"
	sqlitedb "shop/platform/sqlite"
	"shop/services/identity/internal/domain"
)

//go:embed schema.sql
var Schema string

type Repository struct{ DB *sql.DB }

func (r Repository) Create(ctx context.Context, u *domain.User) error {
	_, e := r.DB.ExecContext(ctx, `INSERT INTO users(id,email,password_hash,active) VALUES(?,?,?,?)`, u.ID(), u.Email().String(), u.Hash(), u.Active())
	if sqlitedb.IsUniqueViolation(e) {
		return fault.Conflict
	}
	return e
}

func (r Repository) ByEmail(ctx context.Context, email domain.Email) (*domain.User, error) {
	var id, hash string
	var active bool
	e := r.DB.QueryRowContext(ctx, `SELECT id,password_hash,active FROM users WHERE email=?`, email.String()).Scan(&id, &hash, &active)
	if e == sql.ErrNoRows {
		return nil, fault.NotFound
	}
	if e != nil {
		return nil, e
	}
	return domain.RestoreUser(id, email, hash, active), nil
}
