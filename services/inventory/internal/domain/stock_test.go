package domain

import "testing"

func TestStockLifecycle(t *testing.T) {
	s, _ := RestoreStock("mouse", 10, 0)
	if e := s.Reserve(11); e == nil {
		t.Fatal("oversell")
	}
	if e := s.Reserve(3); e != nil {
		t.Fatal(e)
	}
	if s.Available() != 7 || s.OnHand() != 10 {
		t.Fatal(s)
	}
	if e := s.Release(2); e != nil {
		t.Fatal(e)
	}
	if e := s.Commit(1); e != nil {
		t.Fatal(e)
	}
	if s.Available() != 9 || s.Reserved() != 0 || s.OnHand() != 9 {
		t.Fatal(s)
	}
}
func TestInvalidStock(t *testing.T) {
	if _, e := RestoreStock("mouse", 2, 3); e == nil {
		t.Fatal("invalid")
	}
	s, _ := RestoreStock("mouse", 3, 0)
	if s.Commit(1) == nil || s.Release(1) == nil || s.Reserve(0) == nil {
		t.Fatal("invalid transition")
	}
}
func TestReservationFinal(t *testing.T) {
	r, e := NewReservation("o", []Line{{"mouse", 3}})
	if e != nil {
		t.Fatal(e)
	}
	if e = r.Release(); e != nil || r.Commit() == nil {
		t.Fatal(r, e)
	}
}
