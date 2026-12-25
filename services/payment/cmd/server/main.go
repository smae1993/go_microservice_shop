package main

import (
	"log"
	"net/http"

	"shop/platform/broker"
	"shop/platform/httpx"
	"shop/platform/id"
	sqlitedb "shop/platform/sqlite"
	"shop/services/payment/internal/adapters/gateway"
	h "shop/services/payment/internal/adapters/http"
	repo "shop/services/payment/internal/adapters/sqlite"
	"shop/services/payment/internal/application"
)

func main() {
	ctx, cancel := httpx.Context()
	defer cancel()
	db, e := sqlitedb.Open(ctx, httpx.Env("DATABASE_URL", "./data/payment.db"))
	if e != nil {
		log.Fatal(e)
	}
	defer db.Close()
	if e = sqlitedb.Migrate(ctx, db, repo.Migrations, "migrations"); e != nil {
		log.Fatal(e)
	}
	s := application.New(repo.Repository{DB: db}, gateway.Demo{}, func() string { return "pay-" + id.New() })
	url := httpx.Env("AMQP_URL", "amqp://shop:shop_demo@127.0.0.1:5672/")
	go broker.Relay(ctx, url, db)
	go broker.Consume(ctx, url, "payment", s.Handle)
	m := http.NewServeMux()
	httpx.Health(m, db.PingContext)
	h.Register(m, s, httpx.Env("DEMO_PAYMENT", "false") == "true")
	if e = httpx.Serve(ctx, ":"+httpx.Env("HTTP_PORT", "7085"), m); e != nil {
		log.Fatal(e)
	}
}
