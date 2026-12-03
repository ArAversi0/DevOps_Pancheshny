package transport

import (
	"context"
	"example.com/devops_6/internal/domain"
	"github.com/go-kit/kit/endpoint"
)

type GetRequest struct {
	ID string `json:"id"`
}
type StatusRequest struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}
type IDResponse struct {
	ID string `json:"id"`
}
type Endpoints struct{ Create, Get, Change endpoint.Endpoint }

func PaymentEndpoints(s domain.PaymentService) Endpoints {
	return Endpoints{
		Create: func(c context.Context, r interface{}) (interface{}, error) {
			id, e := s.Create(c, r.(domain.Payment))
			return IDResponse{id}, e
		},
		Get: func(c context.Context, r interface{}) (interface{}, error) { return s.GetByID(c, r.(GetRequest).ID) },
		Change: func(c context.Context, r interface{}) (interface{}, error) {
			q := r.(StatusRequest)
			return struct{}{}, s.ChangeStatus(c, q.ID, q.Status)
		}}
}
func OrderEndpoints(s domain.OrderService) Endpoints {
	return Endpoints{
		Create: func(c context.Context, r interface{}) (interface{}, error) {
			id, e := s.Create(c, r.(domain.Order))
			return IDResponse{id}, e
		},
		Get: func(c context.Context, r interface{}) (interface{}, error) { return s.GetByID(c, r.(GetRequest).ID) },
		Change: func(c context.Context, r interface{}) (interface{}, error) {
			q := r.(StatusRequest)
			return struct{}{}, s.ChangeStatus(c, q.ID, q.Status)
		}}
}
