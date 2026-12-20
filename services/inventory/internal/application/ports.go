package application

import (
	"context"

	"shop/contracts/events"
	"shop/services/inventory/internal/domain"
)

type Transaction interface {
	Reservation(string) (*domain.Reservation, error)
	Stock(string) (*domain.StockItem, error)
	SaveStock(*domain.StockItem) error
	SaveReservation(*domain.Reservation) error
	Enqueue(events.Envelope) error
}
type Repository interface {
	Process(context.Context, events.Envelope, func(Transaction) error) error
	List(context.Context) ([]*domain.StockItem, error)
}
