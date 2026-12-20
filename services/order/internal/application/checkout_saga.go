package application

import (
	"context"
	"fmt"

	"shop/contracts/events"
	"shop/platform/fault"
	"shop/services/order/internal/domain"
)

func (s *Service) Handle(ctx context.Context, msg events.Envelope) error {
	return s.repo.Process(ctx, msg, func(o *domain.Order) ([]events.Envelope, error) {
		var next events.Envelope
		var e error
		switch msg.Kind {
		case events.Reserved:
			e = o.MarkStockReserved()
			next = events.New(events.CreatePayment, events.PaymentQueue, o.ID())
			next.CustomerID = o.CustomerID()
			next.Amount = o.Total().Amount()
		case events.Rejected:
			e = o.RejectStock(msg.Reason)
		case events.PaymentReady: // May arrive after success/failure if messages are reordered.
			if o.Status() != domain.AwaitingPayment {
				return nil, nil
			}
			e = o.MarkPaymentReady()
		case events.PaymentSucceeded:
			e = o.MarkPaid(msg.Amount)
			next = events.New(events.Commit, events.InventoryQueue, o.ID())
		case events.PaymentFailed:
			e = o.StartCancellation(msg.Reason)
			next = events.New(events.Release, events.InventoryQueue, o.ID())
		case events.Committed:
			e = o.Confirm()
		case events.Released:
			e = o.FinishCancellation()
		default:
			return nil, fmt.Errorf("%w: unknown order event", fault.Permanent)
		}
		if e != nil {
			return nil, fmt.Errorf("%w: %v", fault.Permanent, e)
		}
		if next.Kind != "" {
			return []events.Envelope{next}, nil
		}
		return nil, nil
	})
}
