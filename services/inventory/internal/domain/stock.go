package domain

import "errors"

type StockItem struct {
	id               string
	onHand, reserved int
}

func RestoreStock(id string, onHand, reserved int) (*StockItem, error) {
	if id == "" || onHand < 0 || reserved < 0 || reserved > onHand {
		return nil, errors.New("invalid stock")
	}
	return &StockItem{id, onHand, reserved}, nil
}
func (s *StockItem) ID() string     { return s.id }
func (s *StockItem) OnHand() int    { return s.onHand }
func (s *StockItem) Reserved() int  { return s.reserved }
func (s *StockItem) Available() int { return s.onHand - s.reserved }
func (s *StockItem) Reserve(q int) error {
	if q <= 0 || q > s.Available() {
		return errors.New("insufficient stock")
	}
	s.reserved += q
	return nil
}
func (s *StockItem) Release(q int) error {
	if q <= 0 || q > s.reserved {
		return errors.New("invalid release")
	}
	s.reserved -= q
	return nil
}
func (s *StockItem) Commit(q int) error {
	if q <= 0 || q > s.reserved {
		return errors.New("invalid commit")
	}
	s.reserved -= q
	s.onHand -= q
	return nil
}
