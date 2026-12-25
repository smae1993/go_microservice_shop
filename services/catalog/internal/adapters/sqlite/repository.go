package sqlite

import (
	"context"
	"database/sql"
	"embed"
	"errors"

	"shop/platform/fault"
	"shop/services/catalog/internal/adapters/sqlite/dbgen"
	"shop/services/catalog/internal/domain"
)

//go:embed migrations/*.sql
var Migrations embed.FS

type Repository struct{ DB *sql.DB }

func toDomainProduct(row dbgen.Product) (*domain.Product, error) {
	m, err := domain.NewMoney(row.UnitPrice)
	if err != nil {
		return nil, err
	}
	return domain.RestoreProduct(row.ID, row.Name, row.Sku, m, row.Active), nil
}

func (r Repository) Get(ctx context.Context, id string) (*domain.Product, error) {
	row, err := dbgen.New(r.DB).GetProduct(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, fault.NotFound
	}
	if err != nil {
		return nil, err
	}
	return toDomainProduct(row)
}

func (r Repository) List(ctx context.Context) ([]*domain.Product, error) {
	rows, err := dbgen.New(r.DB).ListProducts(ctx)
	if err != nil {
		return nil, err
	}
	ps := make([]*domain.Product, 0, len(rows))
	for _, row := range rows {
		p, err := toDomainProduct(row)
		if err != nil {
			return nil, err
		}
		ps = append(ps, p)
	}
	return ps, nil
}
