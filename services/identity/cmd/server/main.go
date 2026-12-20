package main

import (
	"log"
	"net/http"

	"shop/platform/httpx"
	"shop/platform/id"
	pg "shop/platform/postgres"
	h "shop/services/identity/internal/adapters/http"
	repo "shop/services/identity/internal/adapters/postgres"
	"shop/services/identity/internal/adapters/security"
	"shop/services/identity/internal/application"
)

func main() {
	ctx, cancel := httpx.Context()
	defer cancel()
	db, e := pg.Open(ctx, httpx.Env("DATABASE_URL", ""))
	if e != nil {
		log.Fatal(e)
	}
	defer db.Close()
	if e = pg.Migrate(ctx, db, repo.Schema(), false); e != nil {
		log.Fatal(e)
	}
	secret := httpx.Env("JWT_SECRET", "")
	if len(secret) < 32 {
		log.Fatal("JWT_SECRET must contain at least 32 bytes")
	}
	s := application.New(repo.Repository{DB: db}, security.Password{}, security.Tokens{Secret: secret}, id.New)
	m := http.NewServeMux()
	httpx.Health(m, db.PingContext)
	h.Register(m, s)
	if e = httpx.Serve(ctx, ":8080", m); e != nil {
		log.Fatal(e)
	}
}
