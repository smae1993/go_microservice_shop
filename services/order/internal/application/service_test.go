package application

import (
	"context"
	"testing"

	"shop/contracts/events"
	"shop/platform/fault"
	"shop/services/order/internal/domain"
)

type fakeRepo struct {
	o    *domain.Order
	hash string
	out  []events.Envelope
	seen map[string]bool
}

func (f *fakeRepo) FindRequest(_ context.Context, customer, key, hash string) (*domain.Order, error) {
	if f.o == nil {
		return nil, fault.NotFound
	}
	if f.hash != hash {
		return nil, fault.Conflict
	}
	return f.o, nil
}
func (f *fakeRepo) Create(_ context.Context, o *domain.Order, key, hash string, m events.Envelope) (*domain.Order, error) {
	f.o = o
	f.hash = hash
	f.out = append(f.out, m)
	return o, nil
}
func (f *fakeRepo) Get(_ context.Context, customer, id string) (*domain.Order, error) {
	return f.o, nil
}
func (f *fakeRepo) List(context.Context, string) ([]*domain.Order, error) {
	return []*domain.Order{f.o}, nil
}
func (f *fakeRepo) Process(_ context.Context, m events.Envelope, fn func(*domain.Order) ([]events.Envelope, error)) error {
	if f.seen[m.ID] {
		return nil
	}
	next, e := fn(f.o)
	if e == nil {
		f.seen[m.ID] = true
		f.out = append(f.out, next...)
	}
	return e
}

type fakeCatalog struct{ calls int }

func (f *fakeCatalog) GetProduct(_ context.Context, id string) (ProductSnapshot, error) {
	f.calls++
	return ProductSnapshot{id, "Mouse", 5000000, true}, nil
}
func setup(t *testing.T) (*Service, *fakeRepo, *fakeCatalog, View) {
	t.Helper()
	r := &fakeRepo{seen: map[string]bool{}}
	c := &fakeCatalog{}
	s := New(r, c, func() string { return "o1" })
	v, e := s.Place(context.Background(), "u1", "key", Input{[]events.Item{{ProductID: "mouse", Quantity: 1}, {ProductID: "mouse", Quantity: 2}}})
	if e != nil || v.Total != 15000000 || len(v.Items) != 1 || v.Items[0].Quantity != 3 || r.out[0].Kind != events.Reserve || c.calls != 1 {
		t.Fatal(v, e)
	}
	return s, r, c, v
}
func TestPlaceIdempotency(t *testing.T) {
	s, r, c, _ := setup(t)
	v, e := s.Place(context.Background(), "u1", "key", Input{[]events.Item{{ProductID: "mouse", Quantity: 3}}})
	if e != nil || v.ID != "o1" || c.calls != 1 || len(r.out) != 1 {
		t.Fatal(v, e)
	}
	if _, e = s.Place(context.Background(), "u1", "key", Input{[]events.Item{{ProductID: "mouse", Quantity: 4}}}); e != fault.Conflict {
		t.Fatal(e)
	}
}
func TestSagaSuccess(t *testing.T) {
	s, r, _, v := setup(t)
	ctx := context.Background()
	for _, kind := range []string{events.Reserved, events.PaymentReady, events.PaymentSucceeded, events.Committed} {
		m := events.New(kind, events.OrderQueue, v.ID)
		m.Amount = v.Total
		if e := s.Handle(ctx, m); e != nil {
			t.Fatal(e)
		}
		if e := s.Handle(ctx, m); e != nil {
			t.Fatal(e)
		}
	}
	if r.o.Status() != domain.Confirmed || len(r.out) != 3 || r.out[1].Kind != events.CreatePayment || r.out[2].Kind != events.Commit {
		t.Fatal(r.o.Status(), r.out)
	}
}
func TestSagaFailure(t *testing.T) {
	s, r, _, v := setup(t)
	for _, kind := range []string{events.Reserved, events.PaymentFailed, events.Released} {
		m := events.New(kind, events.OrderQueue, v.ID)
		m.Reason = "failed"
		if e := s.Handle(context.Background(), m); e != nil {
			t.Fatal(e)
		}
	}
	if r.o.Status() != domain.Cancelled || r.out[2].Kind != events.Release {
		t.Fatal(r.o.Status(), r.out)
	}
}
func TestSagaStockRejected(t *testing.T) {
	s, r, _, v := setup(t)
	m := events.New(events.Rejected, events.OrderQueue, v.ID)
	m.Reason = "insufficient"
	if e := s.Handle(context.Background(), m); e != nil {
		t.Fatal(e)
	}
	if r.o.Status() != domain.Cancelled || len(r.out) != 1 {
		t.Fatal(r.o.Status(), r.out)
	}
}
