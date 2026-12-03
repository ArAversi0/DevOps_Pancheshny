package main

import (
	"context"
	"errors"
	"example.com/devops_6/api"
	"example.com/devops_6/internal/domain"
	"example.com/devops_6/internal/transport"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"log"
	"net"
	"net/http"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	p := transport.PaymentEndpoints(domain.NewPaymentService(domain.NewPaymentRepository()))
	o := transport.OrderEndpoints(domain.NewOrderService(domain.NewOrderRepository()))
	h := &http.Server{Addr: ":8080", Handler: transport.HTTP(p, o), ReadHeaderTimeout: 5 * time.Second}
	lis, err := net.Listen("tcp", ":9090")
	if err != nil {
		log.Fatal(err)
	}
	g := grpc.NewServer()
	api.RegisterPaymentServiceServer(g, transport.GRPC(p))
	reflection.Register(g)
	errs := make(chan error, 2)
	go func() { log.Print("HTTP :8080"); errs <- h.ListenAndServe() }()
	go func() { log.Print("gRPC :9090"); errs <- g.Serve(lis) }()
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	select {
	case <-ctx.Done():
	case err := <-errs:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Print(err)
		}
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = h.Shutdown(shutdown)
	g.GracefulStop()
}
