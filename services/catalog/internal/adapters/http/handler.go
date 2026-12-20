package httpadapter

import (
	"net/http"

	"shop/platform/httpx"
	"shop/services/catalog/internal/application"
)

func Register(m *http.ServeMux, s *application.Service) {
	m.HandleFunc("GET /api/products", func(w http.ResponseWriter, r *http.Request) {
		v, e := s.List(r.Context())
		if e != nil {
			httpx.Error(w, e)
			return
		}
		httpx.JSON(w, 200, v)
	})
	m.HandleFunc("GET /api/products/{id}", func(w http.ResponseWriter, r *http.Request) {
		v, e := s.Get(r.Context(), r.PathValue("id"))
		if e != nil {
			httpx.Error(w, e)
			return
		}
		httpx.JSON(w, 200, v)
	})
}
