package application

import (
	"context"
	"testing"

	"shop/contracts/events"
	"shop/platform/fault"
	"shop/services/payment/internal/domain"
)

type mem struct {
	p    *domain.Payment
	out  []events.Envelope
	seen map[string]bool
}

func (m *mem) Within(_ context.Context, _ string, fn func(Transaction) error) error { return fn(m) }
func (m *mem) Process(_ context.Context, e events.Envelope, fn func(Transaction) error) error {
	if m.seen[e.ID] {
		return nil
	}
	err := fn(m)
	if err == nil {
		m.seen[e.ID] = true
	}
	return err
}
func (m *mem) Get(_ context.Context, customer, id string) (*domain.Payment, error) {
	if m.p == nil || m.p.CustomerID() != customer {
		return nil, fault.NotFound
	}
	return m.p, nil
}
func (m *mem) Find(id string) (*domain.Payment, error) {
	if m.p == nil {
		return nil, fault.NotFound
	}
	return m.p, nil
}
func (m *mem) Save(p *domain.Payment) error    { m.p = p; return nil }
func (m *mem) Enqueue(e events.Envelope) error { m.out = append(m.out, e); return nil }

type demo struct{}

func (demo) Verify(_ context.Context, p *domain.Payment, outcome string) (Verification, error) {
	return Verification{outcome == "success", p.Amount(), "ref"}, nil
}
func TestPaymentOwnerAndIdempotency(t *testing.T) {
	m := &mem{seen: map[string]bool{}}
	s := New(m, demo{}, func() string { return "p" })
	ctx := context.Background()
	msg := events.New(events.CreatePayment, events.PaymentQueue, "o")
	msg.CustomerID = "u"
	msg.Amount = 100
	if e := s.Handle(ctx, msg); e != nil {
		t.Fatal(e)
	}
	if _, e := s.Simulate(ctx, "other", "o", "success"); e != fault.NotFound {
		t.Fatal(e)
	}
	for i := 0; i < 2; i++ {
		v, e := s.Simulate(ctx, "u", "o", "success")
		if e != nil || v.Status != domain.Succeeded {
			t.Fatal(v, e)
		}
	}
	if len(m.out) != 2 || m.out[1].Kind != events.PaymentSucceeded {
		t.Fatal(m.out)
	}
	if _, e := s.Simulate(ctx, "u", "o", "failure"); e != fault.Conflict {
		t.Fatal(e)
	}
}
