package events

import (
	"encoding/json"
	"fmt"
)

const (
	OrderQueue       = "order"
	InventoryQueue   = "inventory"
	PaymentQueue     = "payment"
	Reserve          = "inventory.reserve.v1"
	Reserved         = "inventory.reserved.v1"
	Rejected         = "inventory.rejected.v1"
	Commit           = "inventory.commit.v1"
	Committed        = "inventory.committed.v1"
	Release          = "inventory.release.v1"
	Released         = "inventory.released.v1"
	CreatePayment    = "payment.create.v1"
	PaymentReady     = "payment.ready.v1"
	PaymentSucceeded = "payment.succeeded.v1"
	PaymentFailed    = "payment.failed.v1"
)

type Item struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}
type Envelope struct {
	ID         string `json:"message_id"`
	Kind       string `json:"type"`
	To         string `json:"destination"`
	OrderID    string `json:"order_id"`
	CustomerID string `json:"customer_id,omitempty"`
	Items      []Item `json:"items,omitempty"`
	Amount     int64  `json:"amount,omitempty"`
	Reason     string `json:"reason,omitempty"`
}

// One logical message per order and transition in this single-attempt checkout.
func New(kind, to, orderID string) Envelope {
	return Envelope{ID: orderID + ":" + kind, Kind: kind, To: to, OrderID: orderID}
}
func Decode(b []byte) (Envelope, error) {
	var e Envelope
	err := json.Unmarshal(b, &e)
	if err != nil {
		return e, err
	}
	if e.OrderID == "" || e.Kind == "" || e.ID == "" || e.To == "" {
		return e, fmt.Errorf("invalid envelope")
	}
	return e, nil
}
