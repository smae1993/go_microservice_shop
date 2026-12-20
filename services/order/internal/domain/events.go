package domain

// Events are local domain facts; no JSON, RabbitMQ or external contract here.
type EventKind string

const (
	OrderPlaced    EventKind = "OrderPlaced"
	OrderConfirmed EventKind = "OrderConfirmed"
	OrderCancelled EventKind = "OrderCancelled"
)

type Event struct {
	Kind    EventKind
	OrderID string
}

func (o *Order) record(kind EventKind) { o.events = append(o.events, Event{kind, o.id}) }
func (o *Order) Events() []Event       { return append([]Event(nil), o.events...) }
