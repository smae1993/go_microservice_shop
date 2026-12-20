package application

import (
	"context"

	"shop/contracts/events"
	"shop/services/order/internal/domain"
)

type ProductSnapshot struct {
	ID, Name  string
	UnitPrice int64
	Active    bool
}
type CatalogReader interface {
	GetProduct(context.Context, string) (ProductSnapshot, error)
}

// Repository owns local transaction boundaries; decisions remain in application/domain.
type Repository interface {
	FindRequest(context.Context, string, string, string) (*domain.Order, error)
	Create(context.Context, *domain.Order, string, string, events.Envelope) (*domain.Order, error)
	Get(context.Context, string, string) (*domain.Order, error)
	List(context.Context, string) ([]*domain.Order, error)
	Process(context.Context, events.Envelope, func(*domain.Order) ([]events.Envelope, error)) error
}
