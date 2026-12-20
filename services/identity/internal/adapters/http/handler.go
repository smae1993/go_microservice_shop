package httpadapter

import (
	"net/http"

	"shop/platform/httpx"
	"shop/services/identity/internal/application"
)

func Register(m *http.ServeMux, s *application.Service) {
	m.HandleFunc("POST /api/auth/register", func(w http.ResponseWriter, r *http.Request) {
		var in application.Credentials
		if e := httpx.Read(w, r, &in); e != nil {
			httpx.Error(w, e)
			return
		}
		v, e := s.Register(r.Context(), in)
		if e != nil {
			httpx.Error(w, e)
			return
		}
		httpx.JSON(w, 201, v)
	})
	m.HandleFunc("POST /api/auth/login", func(w http.ResponseWriter, r *http.Request) {
		var in application.Credentials
		if e := httpx.Read(w, r, &in); e != nil {
			httpx.Error(w, e)
			return
		}
		v, e := s.Login(r.Context(), in)
		if e != nil {
			httpx.Error(w, e)
			return
		}
		httpx.JSON(w, 200, v)
	})
}
