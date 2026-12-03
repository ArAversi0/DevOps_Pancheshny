package domain

import (
	"context"
	"errors"
	"testing"
)

func TestPaymentLifecycle(t *testing.T) {
	s := NewPaymentService(NewPaymentRepository())
	c := context.Background()
	id, err := s.Create(c, Payment{Amount: 125.5, Currency: "RUB", SenderID: "user-1"})
	if err != nil {
		t.Fatal(err)
	}
	p, err := s.GetByID(c, id)
	if err != nil || p.Status != "Pending" || p.CreatedOn == 0 {
		t.Fatalf("initial: %+v %v", p, err)
	}
	if err = s.ChangeStatus(c, id, "Completed"); err != nil {
		t.Fatal(err)
	}
	p, err = s.GetByID(c, id)
	if err != nil || p.Status != "Completed" {
		t.Fatalf("updated: %+v %v", p, err)
	}
	if _, err = s.GetByID(c, "missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing: %v", err)
	}
	if _, err = s.Create(c, Payment{}); !errors.Is(err, ErrInvalid) {
		t.Fatalf("invalid: %v", err)
	}
}
