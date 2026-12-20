package grpcadapter

import (
	"context"
	"errors"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "shop/contracts/catalogpb"
	"shop/platform/fault"
	"shop/services/catalog/internal/application"
)

type Server struct {
	pb.UnimplementedCatalogServiceServer
	Service *application.Service
}

func (s *Server) GetProduct(ctx context.Context, in *pb.GetProductRequest) (*pb.ProductResponse, error) {
	p, e := s.Service.Get(ctx, in.GetId())
	if errors.Is(e, fault.NotFound) {
		return nil, status.Error(codes.NotFound, "product not found")
	}
	if e != nil {
		return nil, status.Error(codes.Internal, "catalog error")
	}
	return &pb.ProductResponse{Id: p.ID, Name: p.Name, UnitPrice: p.UnitPrice, Active: p.Active}, nil
}
func Register(g *grpc.Server, s *application.Service) {
	pb.RegisterCatalogServiceServer(g, &Server{Service: s})
}
