package main

import (
	"log"
	"net/http"

	"shop/platform/httpx"
	"shop/platform/id"
	sqlitedb "shop/platform/sqlite"
	h "shop/services/identity/internal/adapters/http"
	"shop/services/identity/internal/adapters/security"
	repo "shop/services/identity/internal/adapters/sqlite"
	"shop/services/identity/internal/application"
)

func main() {
	ctx, cancel := httpx.Context()
	defer cancel()
	db, e := sqlitedb.Open(ctx, httpx.Env("DATABASE_URL", "./data/identity.db"))
	if e != nil {
		log.Fatal(e)
	}
	defer db.Close()
	if e = sqlitedb.Migrate(ctx, db, repo.Migrations, "migrations"); e != nil {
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
	if e = httpx.Serve(ctx, ":"+httpx.Env("HTTP_PORT", "7081"), m); e != nil {
		log.Fatal(e)
	}
}
