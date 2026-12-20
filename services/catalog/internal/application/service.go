package application

import (
	"context"

	"shop/services/catalog/internal/domain"
)

type Repository interface {
	Get(context.Context, string) (*domain.Product, error)
	List(context.Context) ([]*domain.Product, error)
}
type Service struct{ repo Repository }

func New(r Repository) *Service { return &Service{r} }

type Product struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	SKU       string `json:"sku"`
	UnitPrice int64  `json:"unit_price"`
	Active    bool   `json:"active"`
}

func dto(p *domain.Product) Product {
	return Product{p.ID(), p.Name(), p.SKU(), p.Price().Amount(), p.Active()}
}
func (s *Service) Get(ctx context.Context, id string) (Product, error) {
	p, e := s.repo.Get(ctx, id)
	if e != nil {
		return Product{}, e
	}
	return dto(p), nil
}
func (s *Service) List(ctx context.Context) ([]Product, error) {
	ps, e := s.repo.List(ctx)
	if e != nil {
		return nil, e
	}
	out := make([]Product, 0, len(ps))
	for _, p := range ps {
		if p.Active() {
			out = append(out, dto(p))
		}
	}
	return out, nil
}
