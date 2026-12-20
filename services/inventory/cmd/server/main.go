package main

import (
	"log"
	"net/http"

	"shop/platform/broker"
	"shop/platform/httpx"
	pg "shop/platform/postgres"
	h "shop/services/inventory/internal/adapters/http"
	repo "shop/services/inventory/internal/adapters/postgres"
	"shop/services/inventory/internal/application"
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
	s := application.New(repo.Repository{DB: db})
	url := httpx.Env("AMQP_URL", "")
	go broker.Relay(ctx, url, db)
	go broker.Consume(ctx, url, "inventory", s.Handle)
	m := http.NewServeMux()
	httpx.Health(m, db.PingContext)
	h.Register(m, s)
	if e = httpx.Serve(ctx, ":8080", m); e != nil {
		log.Fatal(e)
	}
}
