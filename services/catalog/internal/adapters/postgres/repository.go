package postgres

import (
	"context"
	"database/sql"
	_ "embed"

	"shop/platform/fault"
	"shop/services/catalog/internal/domain"
)

//go:embed schema.sql
var Schema string

type Repository struct{ DB *sql.DB }
type scanner interface{ Scan(...any) error }

func scan(s scanner) (*domain.Product, error) {
	var id, name, sku string
	var amount int64
	var active bool
	if e := s.Scan(&id, &name, &sku, &amount, &active); e != nil {
		return nil, e
	}
	m, e := domain.NewMoney(amount)
	if e != nil {
		return nil, e
	}
	return domain.RestoreProduct(id, name, sku, m, active), nil
}
func (r Repository) Get(ctx context.Context, id string) (*domain.Product, error) {
	p, e := scan(r.DB.QueryRowContext(ctx, `SELECT id,name,sku,unit_price,active FROM products WHERE id=$1`, id))
	if e == sql.ErrNoRows {
		return nil, fault.NotFound
	}
	return p, e
}
func (r Repository) List(ctx context.Context) ([]*domain.Product, error) {
	rows, e := r.DB.QueryContext(ctx, `SELECT id,name,sku,unit_price,active FROM products ORDER BY id`)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var ps []*domain.Product
	for rows.Next() {
		p, e := scan(rows)
		if e != nil {
			return nil, e
		}
		ps = append(ps, p)
	}
	return ps, rows.Err()
}
