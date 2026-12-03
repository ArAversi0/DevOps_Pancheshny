package transport

import (
	"context"
	"encoding/json"
	"errors"
	"example.com/devops_6/internal/domain"
	kithttp "github.com/go-kit/kit/transport/http"
	"net/http"
	"strings"
)

func HTTP(pay, order Endpoints) http.Handler {
	mux := http.NewServeMux()
	register := func(base string, e Endpoints, payment bool) {
		opts := []kithttp.ServerOption{kithttp.ServerErrorEncoder(encodeError)}
		create := kithttp.NewServer(e.Create, func(_ context.Context, r *http.Request) (interface{}, error) {
			defer r.Body.Close()
			if payment {
				var p domain.Payment
				err := json.NewDecoder(r.Body).Decode(&p)
				if err != nil {
					return nil, domain.ErrInvalid
				}
				return p, nil
			}
			var o domain.Order
			err := json.NewDecoder(r.Body).Decode(&o)
			if err != nil {
				return nil, domain.ErrInvalid
			}
			return o, nil
		}, encode, opts...)
		get := kithttp.NewServer(e.Get, func(_ context.Context, r *http.Request) (interface{}, error) {
			return GetRequest{strings.TrimPrefix(r.URL.Path, base+"/")}, nil
		}, encode, opts...)
		change := kithttp.NewServer(e.Change, func(_ context.Context, r *http.Request) (interface{}, error) {
			defer r.Body.Close()
			var q StatusRequest
			if json.NewDecoder(r.Body).Decode(&q) != nil {
				return nil, domain.ErrInvalid
			}
			q.ID = strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, base+"/"), "/status")
			return q, nil
		}, encode, opts...)
		mux.HandleFunc(base, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodPost {
				http.Error(w, "method not allowed", 405)
				return
			}
			create.ServeHTTP(w, r)
		})
		mux.HandleFunc(base+"/", func(w http.ResponseWriter, r *http.Request) {
			if strings.HasSuffix(r.URL.Path, "/status") && r.Method == http.MethodPatch {
				change.ServeHTTP(w, r)
				return
			}
			if r.Method == http.MethodGet {
				get.ServeHTTP(w, r)
				return
			}
			http.Error(w, "method not allowed", 405)
		})
	}
	register("/payments", pay, true)
	register("/orders", order, false)
	return mux
}
func encode(_ context.Context, w http.ResponseWriter, v interface{}) error {
	w.Header().Set("Content-Type", "application/json")
	return json.NewEncoder(w).Encode(v)
}
func encodeError(_ context.Context, e error, w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	code := 500
	if errors.Is(e, domain.ErrNotFound) {
		code = 404
	}
	if errors.Is(e, domain.ErrInvalid) {
		code = 400
	}
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": e.Error()})
}
