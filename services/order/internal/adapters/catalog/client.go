package catalog

import (
	"context"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "shop/contracts/catalogpb"
	"shop/platform/fault"
	"shop/services/order/internal/application"
)

type Client struct{ RPC pb.CatalogServiceClient }

func (c Client) GetProduct(ctx context.Context, id string) (application.ProductSnapshot, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	p, e := c.RPC.GetProduct(ctx, &pb.GetProductRequest{Id: id})
	if status.Code(e) == codes.NotFound {
		return application.ProductSnapshot{}, fault.Invalid
	}
	if e != nil {
		return application.ProductSnapshot{}, e
	}
	return application.ProductSnapshot{ID: p.Id, Name: p.Name, UnitPrice: p.UnitPrice, Active: p.Active}, nil
}
