package main

import (
	"log"
	"net/http"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "shop/contracts/catalogpb"
	"shop/platform/broker"
	"shop/platform/httpx"
	"shop/platform/id"
	pg "shop/platform/postgres"
	"shop/services/order/internal/adapters/catalog"
	h "shop/services/order/internal/adapters/http"
	repo "shop/services/order/internal/adapters/postgres"
	"shop/services/order/internal/application"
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
	conn, e := grpc.NewClient(httpx.Env("CATALOG_GRPC", "catalog:9090"), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if e != nil {
		log.Fatal(e)
	}
	defer conn.Close()
	s := application.New(repo.Repository{DB: db}, catalog.Client{RPC: pb.NewCatalogServiceClient(conn)}, id.New)
	url := httpx.Env("AMQP_URL", "")
	go broker.Relay(ctx, url, db)
	go broker.Consume(ctx, url, "order", s.Handle)
	m := http.NewServeMux()
	httpx.Health(m, db.PingContext)
	h.Register(m, s)
	if e = httpx.Serve(ctx, ":8080", m); e != nil {
		log.Fatal(e)
	}
}
