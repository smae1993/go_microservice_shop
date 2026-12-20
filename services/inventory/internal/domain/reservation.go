package domain

import "errors"

type ReservationStatus string

const (
	Reserved  ReservationStatus = "reserved"
	Rejected  ReservationStatus = "rejected"
	Committed ReservationStatus = "committed"
	Released  ReservationStatus = "released"
)

type Line struct {
	ProductID string
	Quantity  int
}
type Reservation struct {
	orderID string
	lines   []Line
	status  ReservationStatus
	reason  string
}

func NewReservation(orderID string, lines []Line) (*Reservation, error) {
	if orderID == "" || len(lines) == 0 {
		return nil, errors.New("invalid reservation")
	}
	seen := map[string]bool{}
	for _, l := range lines {
		if l.ProductID == "" || l.Quantity <= 0 || seen[l.ProductID] {
			return nil, errors.New("invalid line")
		}
		seen[l.ProductID] = true
	}
	return &Reservation{orderID, append([]Line(nil), lines...), Reserved, ""}, nil
}
func RestoreReservation(id string, lines []Line, status ReservationStatus, reason string) (*Reservation, error) {
	r, e := NewReservation(id, lines)
	if e != nil {
		return nil, e
	}
	switch status {
	case Reserved, Rejected, Committed, Released:
	default:
		return nil, errors.New("invalid reservation status")
	}
	r.status = status
	r.reason = reason
	return r, nil
}
func (r *Reservation) OrderID() string           { return r.orderID }
func (r *Reservation) Lines() []Line             { return append([]Line(nil), r.lines...) }
func (r *Reservation) Status() ReservationStatus { return r.status }
func (r *Reservation) Reason() string            { return r.reason }
func (r *Reservation) Reject(reason string) error {
	if r.status != Reserved {
		return errors.New("not reserved")
	}
	r.status = Rejected
	r.reason = reason
	return nil
}
func (r *Reservation) Commit() error {
	if r.status != Reserved {
		return errors.New("not reserved")
	}
	r.status = Committed
	return nil
}
func (r *Reservation) Release() error {
	if r.status != Reserved {
		return errors.New("not reserved")
	}
	r.status = Released
	return nil
}
