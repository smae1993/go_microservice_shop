package application

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"shop/contracts/events"
	"shop/platform/fault"
	"shop/services/inventory/internal/domain"
)

type Service struct{ repo Repository }

func New(r Repository) *Service { return &Service{r} }

type StockView struct {
	ProductID string `json:"product_id"`
	OnHand    int    `json:"on_hand"`
	Reserved  int    `json:"reserved"`
	Available int    `json:"available"`
}

func (s *Service) List(ctx context.Context) ([]StockView, error) {
	items, e := s.repo.List(ctx)
	if e != nil {
		return nil, e
	}
	out := make([]StockView, 0, len(items))
	for _, i := range items {
		out = append(out, StockView{i.ID(), i.OnHand(), i.Reserved(), i.Available()})
	}
	return out, nil
}
func (s *Service) Handle(ctx context.Context, msg events.Envelope) error {
	return s.repo.Process(ctx, msg, func(tx Transaction) error {
		switch msg.Kind {
		case events.Reserve:
			return reserve(tx, msg)
		case events.Commit, events.Release:
			return finalize(tx, msg)
		default:
			return fault.Permanent
		}
	})
}
func reserve(tx Transaction, msg events.Envelope) error {
	old, e := tx.Reservation(msg.OrderID)
	if e == nil && old != nil {
		return nil
	}
	if !errors.Is(e, fault.NotFound) {
		return e
	}
	if len(msg.Items) == 0 || len(msg.Items) > 20 {
		return fault.Permanent
	}
	counts := map[string]int{}
	for _, i := range msg.Items {
		if i.ProductID == "" || i.Quantity < 1 || i.Quantity > 100 || counts[i.ProductID]+i.Quantity > 100 {
			return fault.Permanent
		}
		counts[i.ProductID] += i.Quantity
	}
	lines := make([]domain.Line, 0, len(counts))
	for id, q := range counts {
		lines = append(lines, domain.Line{ProductID: id, Quantity: q})
	}
	sort.Slice(lines, func(i, j int) bool { return lines[i].ProductID < lines[j].ProductID })
	r, e := domain.NewReservation(msg.OrderID, lines)
	if e != nil {
		return fmt.Errorf("%w: %v", fault.Permanent, e)
	}
	var stocks []*domain.StockItem
	reason := ""
	for _, l := range lines {
		stock, e := tx.Stock(l.ProductID)
		if errors.Is(e, fault.NotFound) {
			reason = "product stock missing"
			break
		}
		if e != nil {
			return e
		}
		if e = stock.Reserve(l.Quantity); e != nil {
			reason = "insufficient stock"
			break
		}
		stocks = append(stocks, stock)
	}
	kind := events.Reserved
	if reason != "" {
		if e = r.Reject(reason); e != nil {
			return e
		}
		kind = events.Rejected
	} else {
		for _, stock := range stocks {
			if e = tx.SaveStock(stock); e != nil {
				return e
			}
		}
	}
	if e = tx.SaveReservation(r); e != nil {
		return e
	}
	out := events.New(kind, events.OrderQueue, msg.OrderID)
	out.Reason = reason
	return tx.Enqueue(out)
}
func finalize(tx Transaction, msg events.Envelope) error {
	r, e := tx.Reservation(msg.OrderID)
	if errors.Is(e, fault.NotFound) {
		return fmt.Errorf("%w: reservation missing", fault.Permanent)
	}
	if e != nil {
		return e
	}
	if (msg.Kind == events.Commit && r.Status() == domain.Committed) || (msg.Kind == events.Release && r.Status() == domain.Released) {
		return nil
	}
	if r.Status() != domain.Reserved {
		return fmt.Errorf("%w: invalid reservation state", fault.Permanent)
	}
	kind := events.Committed
	for _, l := range r.Lines() {
		stock, e := tx.Stock(l.ProductID)
		if e != nil {
			return e
		}
		if msg.Kind == events.Commit {
			e = stock.Commit(l.Quantity)
		} else {
			e = stock.Release(l.Quantity)
		}
		if e != nil {
			return e
		}
		if e = tx.SaveStock(stock); e != nil {
			return e
		}
	}
	if msg.Kind == events.Commit {
		e = r.Commit()
	} else {
		kind = events.Released
		e = r.Release()
	}
	if e != nil {
		return e
	}
	if e = tx.SaveReservation(r); e != nil {
		return e
	}
	return tx.Enqueue(events.New(kind, events.OrderQueue, msg.OrderID))
}
