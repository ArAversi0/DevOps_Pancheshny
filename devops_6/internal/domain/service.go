package domain

import (
	"context"
	"errors"
	"github.com/google/uuid"
	"sync"
	"time"
)

var ErrNotFound = errors.New("not found")
var ErrInvalid = errors.New("invalid input")

type Payment struct {
	ID        string  `json:"id,omitempty"`
	Amount    float64 `json:"amount"`
	Currency  string  `json:"currency"`
	Status    string  `json:"status"`
	CreatedOn int64   `json:"created_on,omitempty"`
	SenderID  string  `json:"sender_id"`
}
type OrderItem struct {
	ProductCode string  `json:"product_code"`
	Name        string  `json:"name"`
	UnitPrice   float32 `json:"unit_price"`
	Quantity    int32   `json:"quantity"`
}
type Order struct {
	ID           string      `json:"id,omitempty"`
	CustomerID   string      `json:"customer_id"`
	Status       string      `json:"status"`
	CreatedOn    int64       `json:"created_on,omitempty"`
	RestaurantID string      `json:"restaurant_id"`
	OrderItems   []OrderItem `json:"order_items,omitempty"`
}
type PaymentService interface {
	Create(context.Context, Payment) (string, error)
	GetByID(context.Context, string) (Payment, error)
	ChangeStatus(context.Context, string, string) error
}
type OrderService interface {
	Create(context.Context, Order) (string, error)
	GetByID(context.Context, string) (Order, error)
	ChangeStatus(context.Context, string, string) error
}
type PaymentRepository interface {
	Put(Payment)
	Get(string) (Payment, error)
	SetStatus(string, string) error
}
type OrderRepository interface {
	Put(Order)
	Get(string) (Order, error)
	SetStatus(string, string) error
}
type paymentRepo struct {
	mu   sync.RWMutex
	data map[string]Payment
}

func NewPaymentRepository() PaymentRepository { return &paymentRepo{data: map[string]Payment{}} }
func (r *paymentRepo) Put(p Payment)          { r.mu.Lock(); defer r.mu.Unlock(); r.data[p.ID] = p }
func (r *paymentRepo) Get(id string) (Payment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.data[id]
	if !ok {
		return Payment{}, ErrNotFound
	}
	return p, nil
}
func (r *paymentRepo) SetStatus(id, s string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.data[id]
	if !ok {
		return ErrNotFound
	}
	p.Status = s
	r.data[id] = p
	return nil
}

type orderRepo struct {
	mu   sync.RWMutex
	data map[string]Order
}

func NewOrderRepository() OrderRepository { return &orderRepo{data: map[string]Order{}} }
func (r *orderRepo) Put(o Order)          { r.mu.Lock(); defer r.mu.Unlock(); r.data[o.ID] = o }
func (r *orderRepo) Get(id string) (Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	o, ok := r.data[id]
	if !ok {
		return Order{}, ErrNotFound
	}
	return o, nil
}
func (r *orderRepo) SetStatus(id, s string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	o, ok := r.data[id]
	if !ok {
		return ErrNotFound
	}
	o.Status = s
	r.data[id] = o
	return nil
}

type paymentService struct{ r PaymentRepository }

func NewPaymentService(r PaymentRepository) PaymentService { return &paymentService{r} }
func (s *paymentService) Create(_ context.Context, p Payment) (string, error) {
	if p.Amount <= 0 || p.Currency == "" || p.SenderID == "" {
		return "", ErrInvalid
	}
	p.ID = uuid.NewString()
	p.Status = "Pending"
	p.CreatedOn = time.Now().Unix()
	s.r.Put(p)
	return p.ID, nil
}
func (s *paymentService) GetByID(_ context.Context, id string) (Payment, error) { return s.r.Get(id) }
func (s *paymentService) ChangeStatus(_ context.Context, id, status string) error {
	if status == "" {
		return ErrInvalid
	}
	return s.r.SetStatus(id, status)
}

type orderService struct{ r OrderRepository }

func NewOrderService(r OrderRepository) OrderService { return &orderService{r} }
func (s *orderService) Create(_ context.Context, o Order) (string, error) {
	if o.CustomerID == "" || o.RestaurantID == "" {
		return "", ErrInvalid
	}
	o.ID = uuid.NewString()
	o.Status = "Pending"
	o.CreatedOn = time.Now().Unix()
	s.r.Put(o)
	return o.ID, nil
}
func (s *orderService) GetByID(_ context.Context, id string) (Order, error) { return s.r.Get(id) }
func (s *orderService) ChangeStatus(_ context.Context, id, status string) error {
	if status == "" {
		return ErrInvalid
	}
	return s.r.SetStatus(id, status)
}
