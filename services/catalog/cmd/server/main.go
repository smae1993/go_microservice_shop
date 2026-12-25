package main

import (
	"log"
	"net"
	"net/http"

	"google.golang.org/grpc"

	"shop/platform/httpx"
	sqlitedb "shop/platform/sqlite"
	g "shop/services/catalog/internal/adapters/grpc"
	h "shop/services/catalog/internal/adapters/http"
	repo "shop/services/catalog/internal/adapters/sqlite"
	"shop/services/catalog/internal/application"
)

func main() {
	ctx, cancel := httpx.Context()
	defer cancel()
	db, e := sqlitedb.Open(ctx, httpx.Env("DATABASE_URL", "./data/catalog.db"))
	if e != nil {
		log.Fatal(e)
	}
	defer db.Close()
	if e = sqlitedb.Migrate(ctx, db, repo.Migrations, "migrations"); e != nil {
		log.Fatal(e)
	}
	s := application.New(repo.Repository{DB: db})
	lis, e := net.Listen("tcp", ":"+httpx.Env("GRPC_PORT", "7090"))
	if e != nil {
		log.Fatal(e)
	}
	gs := grpc.NewServer()
	g.Register(gs, s)
	go func() {
		if e := gs.Serve(lis); e != nil {
			log.Printf("grpc: %v", e)
			cancel()
		}
	}()
	defer gs.Stop()
	m := http.NewServeMux()
	httpx.Health(m, db.PingContext)
	h.Register(m, s)
	if e = httpx.Serve(ctx, ":"+httpx.Env("HTTP_PORT", "7082"), m); e != nil {
		log.Fatal(e)
	}
}
