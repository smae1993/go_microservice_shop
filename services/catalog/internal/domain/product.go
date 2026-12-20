package domain

import (
	"errors"
	"strings"
)

type Money struct{ amount int64 }

func NewMoney(amount int64) (Money, error) {
	if amount < 0 {
		return Money{}, errors.New("negative amount")
	}
	return Money{amount}, nil
}
func (m Money) Amount() int64 { return m.amount }

type Product struct {
	id, name, sku string
	price         Money
	active        bool
}

func NewProduct(id, name, sku string, price Money) (*Product, error) {
	if id == "" || strings.TrimSpace(name) == "" || strings.TrimSpace(sku) == "" {
		return nil, errors.New("invalid product")
	}
	return &Product{id, name, sku, price, false}, nil
}
func RestoreProduct(id, name, sku string, price Money, active bool) *Product {
	return &Product{id, name, sku, price, active}
}
func (p *Product) ID() string          { return p.id }
func (p *Product) Name() string        { return p.name }
func (p *Product) SKU() string         { return p.sku }
func (p *Product) Price() Money        { return p.price }
func (p *Product) Active() bool        { return p.active }
func (p *Product) ChangePrice(m Money) { p.price = m }
func (p *Product) Publish()            { p.active = true }
func (p *Product) Deactivate()         { p.active = false }
