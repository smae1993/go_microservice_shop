package domain

import "testing"

func TestPaymentVerification(t *testing.T) {
	p, e := NewPayment("p", "o", "u", 1000)
	if e != nil {
		t.Fatal(e)
	}
	if p.Succeed(1, "r") == nil || p.Status() != Pending {
		t.Fatal("amount mismatch")
	}
	if e = p.Succeed(1000, "r"); e != nil {
		t.Fatal(e)
	}
	if p.Fail() == nil || p.Succeed(1000, "r") == nil {
		t.Fatal("terminal state changed")
	}
}
func TestFailure(t *testing.T) {
	p, _ := NewPayment("p", "o", "u", 1000)
	if e := p.Fail(); e != nil || p.Status() != Failed || p.Succeed(1000, "r") == nil {
		t.Fatal(p, e)
	}
}
