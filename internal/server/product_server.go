package server

import (
	"connectRpcWithGo/internal/storage/postgres"
	"context"
	"errors"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5"

	pb "connectRpcWithGo/internal/pb"
)

type ProductServer struct {
	repo *postgres.ProductRepository
}

func NewProductServer(repo *postgres.ProductRepository) *ProductServer {
	return &ProductServer{repo: repo}
}

func (s *ProductServer) CreateProduct(ctx context.Context, req *connect.Request[pb.CreateProductRequest]) (*connect.Response[pb.Product], error) {
	product, err := s.repo.Create(ctx, req.Msg)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(product), nil
}

func (s *ProductServer) GetProduct(ctx context.Context, req *connect.Request[pb.GetProductRequest]) (*connect.Response[pb.Product], error) {
	product, err := s.repo.GetByID(ctx, req.Msg.Id)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	if product == nil {
		return nil, connect.NewError(connect.CodeNotFound, errors.New("product not found"))
	}
	return connect.NewResponse(product), nil
}

func (s *ProductServer) UpdateProduct(ctx context.Context, req *connect.Request[pb.UpdateProductRequest]) (*connect.Response[pb.Product], error) {
	product, err := s.repo.Update(ctx, req.Msg)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, connect.NewError(connect.CodeNotFound, errors.New("product not found"))
		}
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(product), nil
}

func (s *ProductServer) DeleteProduct(ctx context.Context, req *connect.Request[pb.DeleteProductRequest]) (*connect.Response[pb.DeleteProductResponse], error) {
	success, err := s.repo.Delete(ctx, req.Msg.Id)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&pb.DeleteProductResponse{Success: success}), nil
}

func (s *ProductServer) ListProducts(ctx context.Context, req *connect.Request[pb.ListProductsRequest]) (*connect.Response[pb.ListProductsResponse], error) {
	products, total, err := s.repo.List(ctx, req.Msg.Limit, req.Msg.Offset)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return connect.NewResponse(&pb.ListProductsResponse{Products: products, Total: total}), nil
}
