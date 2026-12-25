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
	sqlitedb "shop/platform/sqlite"
	"shop/services/order/internal/adapters/catalog"
	h "shop/services/order/internal/adapters/http"
	repo "shop/services/order/internal/adapters/sqlite"
	"shop/services/order/internal/application"
)

func main() {
	ctx, cancel := httpx.Context()
	defer cancel()
	db, e := sqlitedb.Open(ctx, httpx.Env("DATABASE_URL", "./data/order.db"))
	if e != nil {
		log.Fatal(e)
	}
	defer db.Close()
	if e = sqlitedb.Migrate(ctx, db, repo.Migrations, "migrations"); e != nil {
		log.Fatal(e)
	}
	conn, e := grpc.NewClient(httpx.Env("CATALOG_GRPC", "127.0.0.1:7090"), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if e != nil {
		log.Fatal(e)
	}
	defer conn.Close()
	s := application.New(repo.Repository{DB: db}, catalog.Client{RPC: pb.NewCatalogServiceClient(conn)}, id.New)
	url := httpx.Env("AMQP_URL", "amqp://shop:shop_demo@127.0.0.1:5672/")
	go broker.Relay(ctx, url, db)
	go broker.Consume(ctx, url, "order", s.Handle)
	m := http.NewServeMux()
	httpx.Health(m, db.PingContext)
	h.Register(m, s)
	if e = httpx.Serve(ctx, ":"+httpx.Env("HTTP_PORT", "7084"), m); e != nil {
		log.Fatal(e)
	}
}
