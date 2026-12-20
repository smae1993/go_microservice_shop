package httpadapter

import (
	"net/http"

	"shop/platform/httpx"
	"shop/services/order/internal/application"
)

func Register(m *http.ServeMux, s *application.Service) {
	m.HandleFunc("POST /api/orders", func(w http.ResponseWriter, r *http.Request) {
		var in application.Input
		if e := httpx.Read(w, r, &in); e != nil {
			httpx.Error(w, e)
			return
		}
		v, e := s.Place(r.Context(), httpx.User(r), r.Header.Get("Idempotency-Key"), in)
		if e != nil {
			httpx.Error(w, e)
			return
		}
		httpx.JSON(w, 202, v)
	})
	m.HandleFunc("GET /api/orders", func(w http.ResponseWriter, r *http.Request) {
		v, e := s.List(r.Context(), httpx.User(r))
		if e != nil {
			httpx.Error(w, e)
			return
		}
		httpx.JSON(w, 200, v)
	})
	m.HandleFunc("GET /api/orders/{id}", func(w http.ResponseWriter, r *http.Request) {
		v, e := s.Get(r.Context(), httpx.User(r), r.PathValue("id"))
		if e != nil {
			httpx.Error(w, e)
			return
		}
		httpx.JSON(w, 200, v)
	})
}
