package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"

	"shop/contracts/events"
	"shop/platform/fault"
	"shop/services/order/internal/domain"
)

type Service struct {
	repo    Repository
	catalog CatalogReader
	ids     func() string
}

func New(r Repository, c CatalogReader, ids func() string) *Service { return &Service{r, c, ids} }

type Input struct {
	Items []events.Item `json:"items"`
}
type ItemView struct {
	ProductID string `json:"product_id"`
	Name      string `json:"name"`
	UnitPrice int64  `json:"unit_price"`
	Quantity  int    `json:"quantity"`
}
type View struct {
	ID           string        `json:"id"`
	Status       domain.Status `json:"status"`
	Total        int64         `json:"total"`
	PaymentReady bool          `json:"payment_ready"`
	Reason       string        `json:"reason,omitempty"`
	Items        []ItemView    `json:"items"`
}

func view(o *domain.Order) View {
	v := View{ID: o.ID(), Status: o.Status(), Total: o.Total().Amount(), PaymentReady: o.PaymentReady(), Reason: o.Reason(), Items: []ItemView{}}
	for _, i := range o.Items() {
		v.Items = append(v.Items, ItemView{i.ProductID(), i.Name(), i.Price().Amount(), i.Quantity()})
	}
	return v
}
func normalize(items []events.Item) ([]events.Item, error) {
	if len(items) == 0 || len(items) > 20 {
		return nil, fault.Invalid
	}
	counts := map[string]int{}
	for _, i := range items {
		if i.ProductID == "" || len(i.ProductID) > 100 || i.Quantity < 1 || i.Quantity > 100 || counts[i.ProductID]+i.Quantity > 100 {
			return nil, fault.Invalid
		}
		counts[i.ProductID] += i.Quantity
	}
	out := make([]events.Item, 0, len(counts))
	for id, q := range counts {
		out = append(out, events.Item{ProductID: id, Quantity: q})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ProductID < out[j].ProductID })
	return out, nil
}
func (s *Service) Place(ctx context.Context, customer, key string, in Input) (View, error) {
	if customer == "" {
		return View{}, fault.Unauthorized
	}
	if key == "" || len(key) > 100 {
		return View{}, fmt.Errorf("%w: Idempotency-Key required", fault.Invalid)
	}
	items, e := normalize(in.Items)
	if e != nil {
		return View{}, e
	}
	b, _ := json.Marshal(items)
	sum := sha256.Sum256(b)
	hash := hex.EncodeToString(sum[:])
	if prior, e := s.repo.FindRequest(ctx, customer, key, hash); e == nil {
		return view(prior), nil
	} else if !errors.Is(e, fault.NotFound) {
		return View{}, e
	}
	var domainItems []domain.Item
	for _, i := range items {
		p, e := s.catalog.GetProduct(ctx, i.ProductID)
		if e != nil {
			return View{}, e
		}
		if !p.Active || p.ID != i.ProductID {
			return View{}, fmt.Errorf("%w: product unavailable", fault.Invalid)
		}
		price, e := domain.NewMoney(p.UnitPrice)
		if e != nil {
			return View{}, e
		}
		di, e := domain.NewItem(p.ID, p.Name, price, i.Quantity)
		if e != nil {
			return View{}, fmt.Errorf("%w: %v", fault.Invalid, e)
		}
		domainItems = append(domainItems, di)
	}
	o, e := domain.NewOrder(s.ids(), customer, domainItems)
	if e != nil {
		return View{}, fmt.Errorf("%w: %v", fault.Invalid, e)
	}
	cmd := events.New(events.Reserve, events.InventoryQueue, o.ID())
	cmd.Items = items
	o, e = s.repo.Create(ctx, o, key, hash, cmd)
	if e != nil {
		return View{}, e
	}
	return view(o), nil
}
func (s *Service) Get(ctx context.Context, customer, id string) (View, error) {
	o, e := s.repo.Get(ctx, customer, id)
	if e != nil {
		return View{}, e
	}
	return view(o), nil
}
func (s *Service) List(ctx context.Context, customer string) ([]View, error) {
	os, e := s.repo.List(ctx, customer)
	if e != nil {
		return nil, e
	}
	out := make([]View, 0, len(os))
	for _, o := range os {
		out = append(out, view(o))
	}
	return out, nil
}
