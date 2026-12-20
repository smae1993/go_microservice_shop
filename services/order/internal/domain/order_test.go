package domain

import (
	"math"
	"testing"
)

func fixture(t *testing.T) *Order {
	t.Helper()
	m, e := NewMoney(5000000)
	if e != nil {
		t.Fatal(e)
	}
	i, e := NewItem("mouse", "Mouse", m, 2)
	if e != nil {
		t.Fatal(e)
	}
	o, e := NewOrder("o", "u", []Item{i})
	if e != nil {
		t.Fatal(e)
	}
	return o
}
func TestOrderHappyPath(t *testing.T) {
	o := fixture(t)
	if o.Total().Amount() != 10000000 || o.Status() != PendingStock {
		t.Fatal(o)
	}
	if o.Confirm() == nil {
		t.Fatal("confirmed without payment")
	}
	if e := o.MarkStockReserved(); e != nil {
		t.Fatal(e)
	}
	if e := o.MarkPaymentReady(); e != nil {
		t.Fatal(e)
	}
	if o.MarkPaid(1) == nil || o.Status() != AwaitingPayment {
		t.Fatal("wrong amount accepted")
	}
	if e := o.MarkPaid(o.Total().Amount()); e != nil {
		t.Fatal(e)
	}
	if e := o.Confirm(); e != nil {
		t.Fatal(e)
	}
	if o.Status() != Confirmed || len(o.Events()) != 2 || o.Events()[1].Kind != OrderConfirmed {
		t.Fatal(o)
	}
}
func TestOrderFailure(t *testing.T) {
	o := fixture(t)
	if e := o.MarkStockReserved(); e != nil {
		t.Fatal(e)
	}
	if e := o.StartCancellation("failure"); e != nil {
		t.Fatal(e)
	}
	if e := o.FinishCancellation(); e != nil {
		t.Fatal(e)
	}
	if o.Status() != Cancelled || o.Confirm() == nil {
		t.Fatal(o)
	}
}
func TestRestoreNoNewEvent(t *testing.T) {
	o := fixture(t)
	r, e := RestoreOrder(o.ID(), o.CustomerID(), o.Items(), Confirmed, false, "")
	if e != nil || len(r.Events()) != 0 {
		t.Fatal(r, e)
	}
}
func TestInvalidOrder(t *testing.T) {
	if _, e := NewOrder("o", "u", nil); e == nil {
		t.Fatal("empty")
	}
	m, _ := NewMoney(math.MaxInt64)
	if _, e := NewItem("a", "A", m, 2); e == nil {
		t.Fatal("overflow")
	}
	o := fixture(t)
	if _, e := NewOrder("o", "u", append(o.Items(), o.Items()...)); e == nil {
		t.Fatal("duplicate lines")
	}
	items := o.Items()
	items[0] = Item{}
	if o.Items()[0].Quantity() != 2 {
		t.Fatal("mutable slice")
	}
}
