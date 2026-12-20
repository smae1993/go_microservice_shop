package postgres

import (
	"context"
	"database/sql"
	"embed"
	"errors"

	"github.com/lib/pq"

	"shop/platform/fault"
	"shop/services/identity/internal/domain"
)

//go:embed schema.sql
var schemaFS embed.FS

func Schema() string { b, _ := schemaFS.ReadFile("schema.sql"); return string(b) }

type Repository struct{ DB *sql.DB }

func (r Repository) Create(ctx context.Context, u *domain.User) error {
	_, e := r.DB.ExecContext(ctx, `INSERT INTO users(id,email,password_hash,active) VALUES($1,$2,$3,$4)`, u.ID(), u.Email().String(), u.Hash(), u.Active())
	var pe *pq.Error
	if errors.As(e, &pe) && pe.Code == "23505" {
		return fault.Conflict
	}
	return e
}
func (r Repository) ByEmail(ctx context.Context, email domain.Email) (*domain.User, error) {
	var id, hash string
	var active bool
	e := r.DB.QueryRowContext(ctx, `SELECT id,password_hash,active FROM users WHERE email=$1`, email.String()).Scan(&id, &hash, &active)
	if e == sql.ErrNoRows {
		return nil, fault.NotFound
	}
	if e != nil {
		return nil, e
	}
	return domain.RestoreUser(id, email, hash, active), nil
}
