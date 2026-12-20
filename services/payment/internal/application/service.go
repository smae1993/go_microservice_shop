package application

import (
	"context"
	"errors"
	"fmt"

	"shop/contracts/events"
	"shop/platform/fault"
	"shop/services/payment/internal/domain"
)

type Transaction interface {
	Find(string) (*domain.Payment, error)
	Save(*domain.Payment) error
	Enqueue(events.Envelope) error
}
type Repository interface {
	Process(context.Context, events.Envelope, func(Transaction) error) error
	Within(context.Context, string, func(Transaction) error) error
	Get(context.Context, string, string) (*domain.Payment, error)
}
type Verification struct {
	Success   bool
	Amount    int64
	Reference string
}

// In production this port verifies a gateway callback. Here a fake adapter is used.
type DemoGateway interface {
	Verify(context.Context, *domain.Payment, string) (Verification, error)
}
type Service struct {
	repo    Repository
	gateway DemoGateway
	ids     func() string
}

func New(r Repository, g DemoGateway, ids func() string) *Service { return &Service{r, g, ids} }

type View struct {
	ID        string        `json:"id"`
	OrderID   string        `json:"order_id"`
	Amount    int64         `json:"amount"`
	Status    domain.Status `json:"status"`
	Reference string        `json:"reference,omitempty"`
}

func view(p *domain.Payment) View {
	return View{p.ID(), p.OrderID(), p.Amount(), p.Status(), p.Reference()}
}
func (s *Service) Handle(ctx context.Context, m events.Envelope) error {
	if m.Kind != events.CreatePayment {
		return fault.Permanent
	}
	return s.repo.Process(ctx, m, func(tx Transaction) error {
		p, e := tx.Find(m.OrderID)
		if e == nil {
			if p.Amount() != m.Amount || p.CustomerID() != m.CustomerID {
				return fault.Permanent
			}
			return nil
		}
		if !errors.Is(e, fault.NotFound) {
			return e
		}
		p, e = domain.NewPayment(s.ids(), m.OrderID, m.CustomerID, m.Amount)
		if e != nil {
			return fmt.Errorf("%w: %v", fault.Permanent, e)
		}
		if e = tx.Save(p); e != nil {
			return e
		}
		return tx.Enqueue(events.New(events.PaymentReady, events.OrderQueue, m.OrderID))
	})
}
func (s *Service) Get(ctx context.Context, customer, order string) (View, error) {
	if customer == "" {
		return View{}, fault.Unauthorized
	}
	p, e := s.repo.Get(ctx, customer, order)
	if e != nil {
		return View{}, e
	}
	return view(p), nil
}
func (s *Service) Simulate(ctx context.Context, customer, order, outcome string) (View, error) {
	if customer == "" {
		return View{}, fault.Unauthorized
	}
	if outcome != "success" && outcome != "failure" {
		return View{}, fault.Invalid
	}
	var result View
	e := s.repo.Within(ctx, order, func(tx Transaction) error {
		p, e := tx.Find(order)
		if e != nil {
			return e
		}
		if p.CustomerID() != customer {
			return fault.NotFound
		}
		if p.Status() != domain.Pending {
			if (outcome == "success" && p.Status() == domain.Succeeded) || (outcome == "failure" && p.Status() == domain.Failed) {
				result = view(p)
				return nil
			}
			return fault.Conflict
		}
		v, e := s.gateway.Verify(ctx, p, outcome)
		if e != nil {
			return e
		}
		kind := events.PaymentFailed
		if v.Success {
			kind = events.PaymentSucceeded
			e = p.Succeed(v.Amount, v.Reference)
		} else {
			e = p.Fail()
		}
		if e != nil {
			return e
		}
		if e = tx.Save(p); e != nil {
			return e
		}
		msg := events.New(kind, events.OrderQueue, order)
		msg.Amount = p.Amount()
		if !v.Success {
			msg.Reason = "demo payment failed"
		}
		if e = tx.Enqueue(msg); e != nil {
			return e
		}
		result = view(p)
		return nil
	})
	return result, e
}
