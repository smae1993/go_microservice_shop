package main

import (
	"log"
	"net/http"

	"shop/platform/broker"
	"shop/platform/httpx"
	"shop/platform/id"
	pg "shop/platform/postgres"
	"shop/services/payment/internal/adapters/gateway"
	h "shop/services/payment/internal/adapters/http"
	repo "shop/services/payment/internal/adapters/postgres"
	"shop/services/payment/internal/application"
)

func main() {
	ctx, cancel := httpx.Context()
	defer cancel()
	db, e := pg.Open(ctx, httpx.Env("DATABASE_URL", ""))
	if e != nil {
		log.Fatal(e)
	}
	defer db.Close()
	if e = pg.Migrate(ctx, db, repo.Schema, true); e != nil {
		log.Fatal(e)
	}
	s := application.New(repo.Repository{DB: db}, gateway.Demo{}, func() string { return "pay-" + id.New() })
	url := httpx.Env("AMQP_URL", "")
	go broker.Relay(ctx, url, db)
	go broker.Consume(ctx, url, "payment", s.Handle)
	m := http.NewServeMux()
	httpx.Health(m, db.PingContext)
	h.Register(m, s, httpx.Env("DEMO_PAYMENT", "false") == "true")
	if e = httpx.Serve(ctx, ":8080", m); e != nil {
		log.Fatal(e)
	}
}
