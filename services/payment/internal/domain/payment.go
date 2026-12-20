package domain

import "errors"

type Status string

const (
	Pending   Status = "pending"
	Succeeded Status = "succeeded"
	Failed    Status = "failed"
)

type Payment struct {
	id, orderID, customerID string
	amount                  int64
	status                  Status
	reference               string
}

func NewPayment(id, orderID, customerID string, amount int64) (*Payment, error) {
	if id == "" || orderID == "" || customerID == "" || amount < 0 {
		return nil, errors.New("invalid payment")
	}
	return &Payment{id, orderID, customerID, amount, Pending, ""}, nil
}
func RestorePayment(id, orderID, customerID string, amount int64, status Status, ref string) (*Payment, error) {
	p, e := NewPayment(id, orderID, customerID, amount)
	if e != nil {
		return nil, e
	}
	switch status {
	case Pending, Failed, Succeeded:
	default:
		return nil, errors.New("invalid status")
	}
	if status == Succeeded && ref == "" {
		return nil, errors.New("missing reference")
	}
	p.status = status
	p.reference = ref
	return p, nil
}
func (p *Payment) ID() string         { return p.id }
func (p *Payment) OrderID() string    { return p.orderID }
func (p *Payment) CustomerID() string { return p.customerID }
func (p *Payment) Amount() int64      { return p.amount }
func (p *Payment) Status() Status     { return p.status }
func (p *Payment) Reference() string  { return p.reference }
func (p *Payment) Succeed(verifiedAmount int64, ref string) error {
	if p.status != Pending || verifiedAmount != p.amount || ref == "" {
		return errors.New("invalid payment confirmation")
	}
	p.status = Succeeded
	p.reference = ref
	return nil
}
func (p *Payment) Fail() error {
	if p.status != Pending {
		return errors.New("payment is final")
	}
	p.status = Failed
	return nil
}
