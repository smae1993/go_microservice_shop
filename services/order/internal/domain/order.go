package domain

import (
	"errors"
	"math"
)

type Status string

const (
	PendingStock    Status = "pending_stock"
	AwaitingPayment Status = "awaiting_payment"
	CommittingStock Status = "committing_stock"
	Confirmed       Status = "confirmed"
	Cancelling      Status = "cancelling"
	Cancelled       Status = "cancelled"
)

type Money struct{ amount int64 }

func NewMoney(n int64) (Money, error) {
	if n < 0 {
		return Money{}, errors.New("negative amount")
	}
	return Money{n}, nil
}
func (m Money) Amount() int64 { return m.amount }

type Item struct {
	productID, name string
	price           Money
	quantity        int
}

func NewItem(id, name string, price Money, qty int) (Item, error) {
	if id == "" || name == "" || qty <= 0 || price.amount > math.MaxInt64/int64(qty) {
		return Item{}, errors.New("invalid item")
	}
	return Item{id, name, price, qty}, nil
}
func (i Item) ProductID() string { return i.productID }
func (i Item) Name() string      { return i.name }
func (i Item) Price() Money      { return i.price }
func (i Item) Quantity() int     { return i.quantity }
func (i Item) Subtotal() int64   { return i.price.amount * int64(i.quantity) }

type Order struct {
	id, customerID string
	items          []Item
	total          Money
	status         Status
	paymentReady   bool
	reason         string
	events         []Event
}

func NewOrder(id, customer string, items []Item) (*Order, error) {
	if id == "" || customer == "" || len(items) == 0 {
		return nil, errors.New("empty order")
	}
	var sum int64
	seen := map[string]bool{}
	for _, i := range items {
		if i.quantity <= 0 || seen[i.productID] || sum > math.MaxInt64-i.Subtotal() {
			return nil, errors.New("invalid items")
		}
		seen[i.productID] = true
		sum += i.Subtotal()
	}
	o := &Order{id: id, customerID: customer, items: append([]Item(nil), items...), total: Money{sum}, status: PendingStock}
	o.record(OrderPlaced)
	return o, nil
}
func RestoreOrder(id, customer string, items []Item, status Status, ready bool, reason string) (*Order, error) {
	o, e := NewOrder(id, customer, items)
	if e != nil {
		return nil, e
	}
	switch status {
	case PendingStock, AwaitingPayment, CommittingStock, Confirmed, Cancelling, Cancelled:
	default:
		return nil, errors.New("invalid persisted status")
	}
	o.status = status
	o.paymentReady = ready
	o.reason = reason
	o.events = nil // restoring state never raises new domain events
	return o, nil
}
func (o *Order) ID() string         { return o.id }
func (o *Order) CustomerID() string { return o.customerID }
func (o *Order) Items() []Item      { return append([]Item(nil), o.items...) }
func (o *Order) Total() Money       { return o.total }
func (o *Order) Status() Status     { return o.status }
func (o *Order) PaymentReady() bool { return o.paymentReady }
func (o *Order) Reason() string     { return o.reason }
func (o *Order) MarkStockReserved() error {
	if o.status != PendingStock {
		return errors.New("not pending stock")
	}
	o.status = AwaitingPayment
	return nil
}
func (o *Order) MarkPaymentReady() error {
	if o.status != AwaitingPayment {
		return errors.New("not awaiting payment")
	}
	o.paymentReady = true
	return nil
}
func (o *Order) MarkPaid(amount int64) error {
	if o.status != AwaitingPayment || amount != o.total.amount {
		return errors.New("invalid payment")
	}
	o.status = CommittingStock
	o.paymentReady = false
	return nil
}
func (o *Order) Confirm() error {
	if o.status != CommittingStock {
		return errors.New("not committing stock")
	}
	o.status = Confirmed
	o.record(OrderConfirmed)
	return nil
}
func (o *Order) RejectStock(reason string) error {
	if o.status != PendingStock {
		return errors.New("not pending stock")
	}
	o.status = Cancelled
	o.record(OrderCancelled)
	o.reason = reason
	return nil
}
func (o *Order) StartCancellation(reason string) error {
	if o.status != AwaitingPayment {
		return errors.New("not awaiting payment")
	}
	o.status = Cancelling
	o.paymentReady = false
	o.reason = reason
	return nil
}
func (o *Order) FinishCancellation() error {
	if o.status != Cancelling {
		return errors.New("not cancelling")
	}
	o.status = Cancelled
	o.record(OrderCancelled)
	return nil
}
