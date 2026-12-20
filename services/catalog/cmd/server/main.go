package main

import (
	"log"
	"net"
	"net/http"

	"google.golang.org/grpc"

	"shop/platform/httpx"
	pg "shop/platform/postgres"
	g "shop/services/catalog/internal/adapters/grpc"
	h "shop/services/catalog/internal/adapters/http"
	repo "shop/services/catalog/internal/adapters/postgres"
	"shop/services/catalog/internal/application"
)

func main() {
	ctx, cancel := httpx.Context()
	defer cancel()
	db, e := pg.Open(ctx, httpx.Env("DATABASE_URL", ""))
	if e != nil {
		log.Fatal(e)
	}
	defer db.Close()
	if e = pg.Migrate(ctx, db, repo.Schema, false); e != nil {
		log.Fatal(e)
	}
	s := application.New(repo.Repository{DB: db})
	lis, e := net.Listen("tcp", ":9090")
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
	if e = httpx.Serve(ctx, ":8080", m); e != nil {
		log.Fatal(e)
	}
}
