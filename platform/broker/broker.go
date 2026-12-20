package broker

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"shop/contracts/events"
	"shop/platform/fault"
	sqlitedb "shop/platform/sqlite"
)

var ErrPermanent = fault.Permanent

func pause(ctx context.Context, d time.Duration) bool {
	select {
	case <-ctx.Done():
		return false
	case <-time.After(d):
		return true
	}
}
func connect(url string) (*amqp.Connection, *amqp.Channel, error) {
	c, e := amqp.Dial(url)
	if e != nil {
		return nil, nil, e
	}
	ch, e := c.Channel()
	if e != nil {
		c.Close()
		return nil, nil, e
	}
	fail := func(err error) (*amqp.Connection, *amqp.Channel, error) { c.Close(); return nil, nil, err }
	if _, e = ch.QueueDeclare("dead", true, false, false, false, nil); e != nil {
		return fail(e)
	}
	for _, q := range []string{events.OrderQueue, events.InventoryQueue, events.PaymentQueue} {
		if _, e = ch.QueueDeclare(q, true, false, false, false, amqp.Table{"x-dead-letter-exchange": "", "x-dead-letter-routing-key": "dead"}); e != nil {
			return fail(e)
		}
	}
	return c, ch, nil
}
func Relay(ctx context.Context, url string, db *sql.DB) {
	for ctx.Err() == nil {
		if err := relay(ctx, url, db); err != nil {
			log.Printf("outbox: %v", err)
		}
		if !pause(ctx, time.Second) {
			return
		}
	}
}
func relay(ctx context.Context, url string, db *sql.DB) error {
	c, ch, e := connect(url)
	if e != nil {
		return e
	}
	defer c.Close()
	if e = ch.Confirm(false); e != nil {
		return e
	}
	conf := ch.NotifyPublish(make(chan amqp.Confirmation, 1))
	returns := ch.NotifyReturn(make(chan amqp.Return, 1))
	publish := func(parent context.Context, to string, b []byte) error {
		pctx, cancel := context.WithTimeout(parent, 5*time.Second)
		defer cancel()
		if err := ch.PublishWithContext(pctx, "", to, true, false, amqp.Publishing{ContentType: "application/json", DeliveryMode: amqp.Persistent, Body: b}); err != nil {
			return err
		}
		select {
		case <-pctx.Done():
			return pctx.Err()
		case r, ok := <-returns:
			if !ok {
				return errors.New("return channel closed")
			}
			return fmt.Errorf("unroutable: %s", r.ReplyText)
		case a, ok := <-conf:
			if !ok || !a.Ack {
				return errors.New("publish not confirmed")
			}
			select {
			case r, ok := <-returns:
				if ok {
					return fmt.Errorf("unroutable: %s", r.ReplyText)
				}
				return errors.New("return channel closed")
			default:
				if m, err := events.Decode(b); err == nil {
					log.Printf("published %s -> %s (%s)", m.Kind, to, m.OrderID)
				}
				return nil
			}
		}
	}
	for ctx.Err() == nil {
		found, err := sqlitedb.RelayOne(ctx, db, publish)
		if err != nil {
			return err
		}
		if !found && !pause(ctx, 250*time.Millisecond) {
			return nil
		}
	}
	return nil
}
func Consume(ctx context.Context, url, queue string, handle func(context.Context, events.Envelope) error) {
	for ctx.Err() == nil {
		if err := consume(ctx, url, queue, handle); err != nil {
			log.Printf("consumer %s: %v", queue, err)
		}
		if !pause(ctx, time.Second) {
			return
		}
	}
}
func consume(ctx context.Context, url, queue string, handle func(context.Context, events.Envelope) error) error {
	c, ch, e := connect(url)
	if e != nil {
		return e
	}
	defer c.Close()
	if e = ch.Qos(1, 0, false); e != nil {
		return e
	}
	deliveries, e := ch.Consume(queue, "", false, false, false, false, nil)
	if e != nil {
		return e
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		case d, ok := <-deliveries:
			if !ok {
				return errors.New("delivery channel closed")
			}
			msg, err := events.Decode(d.Body)
			if err != nil || msg.To != queue {
				log.Printf("invalid message: %v", err)
				if e = d.Nack(false, false); e != nil {
					return e
				}
				continue
			}
			err = handle(ctx, msg)
			if err == nil {
				if e = d.Ack(false); e != nil {
					return e
				}
				log.Printf("consumed %s <- %s (%s)", queue, msg.Kind, msg.OrderID)
				continue
			}
			log.Printf("%s %s: %v", queue, msg.ID, err)
			if errors.Is(err, ErrPermanent) {
				if e = d.Nack(false, false); e != nil {
					return e
				}
				continue
			}
			if !pause(ctx, time.Second) {
				return nil
			}
			if e = d.Nack(false, true); e != nil {
				return e
			}
		}
	}
}
