package transport

import (
	"context"
	"errors"
	"example.com/devops_6/api"
	"example.com/devops_6/internal/domain"
	kitgrpc "github.com/go-kit/kit/transport/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type grpcServer struct {
	api.UnimplementedPaymentServiceServer
	create, get, change kitgrpc.Handler
}

func GRPC(e Endpoints) api.PaymentServiceServer {
	return &grpcServer{
		create: kitgrpc.NewServer(e.Create, func(_ context.Context, r interface{}) (interface{}, error) {
			q := r.(*api.CreateRequest)
			return domain.Payment{Amount: q.Amount, Currency: q.Currency, SenderID: q.SenderId}, nil
		}, func(_ context.Context, r interface{}) (interface{}, error) {
			return &api.CreateResponse{Id: r.(IDResponse).ID}, nil
		}),
		get: kitgrpc.NewServer(e.Get, func(_ context.Context, r interface{}) (interface{}, error) {
			return GetRequest{r.(*api.GetRequest).Id}, nil
		}, func(_ context.Context, r interface{}) (interface{}, error) {
			p := r.(domain.Payment)
			return &api.Payment{Id: p.ID, Amount: p.Amount, Currency: p.Currency, Status: p.Status, CreatedOn: p.CreatedOn, SenderId: p.SenderID}, nil
		}),
		change: kitgrpc.NewServer(e.Change, func(_ context.Context, r interface{}) (interface{}, error) {
			q := r.(*api.ChangeStatusRequest)
			return StatusRequest{q.Id, q.Status}, nil
		}, func(_ context.Context, _ interface{}) (interface{}, error) { return &api.ChangeStatusResponse{}, nil })}
}
func mapError(e error) error {
	if errors.Is(e, domain.ErrNotFound) {
		return status.Error(codes.NotFound, e.Error())
	}
	if errors.Is(e, domain.ErrInvalid) {
		return status.Error(codes.InvalidArgument, e.Error())
	}
	return e
}
func (s *grpcServer) Create(c context.Context, q *api.CreateRequest) (*api.CreateResponse, error) {
	_, r, e := s.create.ServeGRPC(c, q)
	if e != nil {
		return nil, mapError(e)
	}
	return r.(*api.CreateResponse), nil
}
func (s *grpcServer) GetByID(c context.Context, q *api.GetRequest) (*api.Payment, error) {
	_, r, e := s.get.ServeGRPC(c, q)
	if e != nil {
		return nil, mapError(e)
	}
	return r.(*api.Payment), nil
}
func (s *grpcServer) ChangeStatus(c context.Context, q *api.ChangeStatusRequest) (*api.ChangeStatusResponse, error) {
	_, r, e := s.change.ServeGRPC(c, q)
	if e != nil {
		return nil, mapError(e)
	}
	return r.(*api.ChangeStatusResponse), nil
}
