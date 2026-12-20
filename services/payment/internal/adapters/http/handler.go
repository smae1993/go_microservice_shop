package httpadapter

import (
	"net/http"

	"shop/platform/httpx"
	"shop/services/payment/internal/application"
)

func Register(m *http.ServeMux, s *application.Service, demo bool) {
	m.HandleFunc("GET /api/payments/{order}", func(w http.ResponseWriter, r *http.Request) {
		v, e := s.Get(r.Context(), httpx.User(r), r.PathValue("order"))
		if e != nil {
			httpx.Error(w, e)
			return
		}
		httpx.JSON(w, 200, v)
	})
	if demo {
		m.HandleFunc("POST /api/payments/{order}/simulate", func(w http.ResponseWriter, r *http.Request) {
			var in struct {
				Outcome string `json:"outcome"`
			}
			if e := httpx.Read(w, r, &in); e != nil {
				httpx.Error(w, e)
				return
			}
			v, e := s.Simulate(r.Context(), httpx.User(r), r.PathValue("order"), in.Outcome)
			if e != nil {
				httpx.Error(w, e)
				return
			}
			httpx.JSON(w, 200, v)
		})
	}
}
