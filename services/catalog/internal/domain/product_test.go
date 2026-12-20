package domain

import "testing"

func TestPriceAndPublish(t *testing.T) {
	if _, e := NewMoney(-1); e == nil {
		t.Fatal("negative price")
	}
	m, _ := NewMoney(100)
	p, e := NewProduct("id", "Mouse", "SKU", m)
	if e != nil || p.Active() {
		t.Fatal(p, e)
	}
	p.Publish()
	n, _ := NewMoney(200)
	p.ChangePrice(n)
	if !p.Active() || p.Price().Amount() != 200 {
		t.Fatal(p)
	}
	p.Deactivate()
	if p.Active() {
		t.Fatal(p)
	}
}
