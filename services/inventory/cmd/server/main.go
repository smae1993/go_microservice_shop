package main

import (
	"log"
	"net/http"

	"shop/platform/broker"
	"shop/platform/httpx"
	sqlitedb "shop/platform/sqlite"
	h "shop/services/inventory/internal/adapters/http"
	repo "shop/services/inventory/internal/adapters/sqlite"
	"shop/services/inventory/internal/application"
)

func main() {
	ctx, cancel := httpx.Context()
	defer cancel()
	db, e := sqlitedb.Open(ctx, httpx.Env("DATABASE_URL", "./data/inventory.db"))
	if e != nil {
		log.Fatal(e)
	}
	defer db.Close()
	if e = sqlitedb.Migrate(ctx, db, repo.Migrations, "migrations"); e != nil {
		log.Fatal(e)
	}
	s := application.New(repo.Repository{DB: db})
	url := httpx.Env("AMQP_URL", "amqp://shop:shop_demo@127.0.0.1:5672/")
	go broker.Relay(ctx, url, db)
	go broker.Consume(ctx, url, "inventory", s.Handle)
	m := http.NewServeMux()
	httpx.Health(m, db.PingContext)
	h.Register(m, s)
	if e = httpx.Serve(ctx, ":"+httpx.Env("HTTP_PORT", "7083"), m); e != nil {
		log.Fatal(e)
	}
}
