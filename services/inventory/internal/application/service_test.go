package application

import (
	"context"
	"testing"

	"shop/contracts/events"
	"shop/platform/fault"
	"shop/services/inventory/internal/domain"
)

type mem struct {
	stocks       map[string]*domain.StockItem
	reservations map[string]*domain.Reservation
	seen         map[string]bool
	out          []events.Envelope
}

func newMem() *mem {
	a, _ := domain.RestoreStock("a", 10, 0)
	b, _ := domain.RestoreStock("b", 1, 0)
	return &mem{stocks: map[string]*domain.StockItem{"a": a, "b": b}, reservations: map[string]*domain.Reservation{}, seen: map[string]bool{}}
}
func (m *mem) Process(_ context.Context, e events.Envelope, f func(Transaction) error) error {
	if m.seen[e.ID] {
		return nil
	}
	if err := f(m); err != nil {
		return err
	}
	m.seen[e.ID] = true
	return nil
}
func (m *mem) List(context.Context) ([]*domain.StockItem, error) { return nil, nil }
func (m *mem) Reservation(id string) (*domain.Reservation, error) {
	r := m.reservations[id]
	if r == nil {
		return nil, fault.NotFound
	}
	return domain.RestoreReservation(r.OrderID(), r.Lines(), r.Status(), r.Reason())
}
func (m *mem) Stock(id string) (*domain.StockItem, error) {
	s := m.stocks[id]
	if s == nil {
		return nil, fault.NotFound
	}
	return domain.RestoreStock(s.ID(), s.OnHand(), s.Reserved())
}
func (m *mem) SaveStock(s *domain.StockItem) error { m.stocks[s.ID()] = s; return nil }
func (m *mem) SaveReservation(r *domain.Reservation) error {
	m.reservations[r.OrderID()] = r
	return nil
}
func (m *mem) Enqueue(e events.Envelope) error { m.out = append(m.out, e); return nil }
func reserveMessage(id string, items ...events.Item) events.Envelope {
	m := events.New(events.Reserve, events.InventoryQueue, id)
	m.Items = items
	return m
}
func TestRejectAllOrNothing(t *testing.T) {
	m := newMem()
	s := New(m)
	msg := reserveMessage("o", events.Item{ProductID: "a", Quantity: 2}, events.Item{ProductID: "b", Quantity: 2})
	if e := s.Handle(context.Background(), msg); e != nil {
		t.Fatal(e)
	}
	if m.stocks["a"].Reserved() != 0 || m.out[0].Kind != events.Rejected || m.reservations["o"].Status() != domain.Rejected {
		t.Fatal(m)
	}
}
func TestReserveAndCommitIdempotent(t *testing.T) {
	m := newMem()
	s := New(m)
	ctx := context.Background()
	msg := reserveMessage("o", events.Item{ProductID: "a", Quantity: 3})
	for i := 0; i < 2; i++ {
		if e := s.Handle(ctx, msg); e != nil {
			t.Fatal(e)
		}
	}
	if m.stocks["a"].Reserved() != 3 || len(m.out) != 1 {
		t.Fatal(m)
	}
	c := events.New(events.Commit, events.InventoryQueue, "o")
	for i := 0; i < 2; i++ {
		if e := s.Handle(ctx, c); e != nil {
			t.Fatal(e)
		}
	}
	if m.stocks["a"].OnHand() != 7 || m.stocks["a"].Reserved() != 0 || len(m.out) != 2 {
		t.Fatal(m)
	}
}
func TestRelease(t *testing.T) {
	m := newMem()
	s := New(m)
	ctx := context.Background()
	if e := s.Handle(ctx, reserveMessage("o", events.Item{ProductID: "a", Quantity: 3})); e != nil {
		t.Fatal(e)
	}
	if e := s.Handle(ctx, events.New(events.Release, events.InventoryQueue, "o")); e != nil {
		t.Fatal(e)
	}
	if m.stocks["a"].OnHand() != 10 || m.stocks["a"].Reserved() != 0 {
		t.Fatal(m)
	}
}
