package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"shop/platform/fault"
)

var (
	ErrNotFound     = fault.NotFound
	ErrConflict     = fault.Conflict
	ErrInvalid      = fault.Invalid
	ErrUnauthorized = fault.Unauthorized
)

func JSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func Read(w http.ResponseWriter, r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return ErrInvalid
	}
	if err := d.Decode(new(any)); err != io.EOF {
		return ErrInvalid
	}
	return nil
}
func Error(w http.ResponseWriter, err error) {
	code := 500
	msg := "internal error"
	switch {
	case errors.Is(err, ErrInvalid):
		code = 400
		msg = err.Error()
	case errors.Is(err, ErrUnauthorized):
		code = 401
		msg = err.Error()
	case errors.Is(err, ErrNotFound):
		code = 404
		msg = err.Error()
	case errors.Is(err, ErrConflict):
		code = 409
		msg = err.Error()
	default:
		log.Printf("request error: %v", err)
	}
	JSON(w, code, map[string]string{"error": msg})
}
func User(r *http.Request) string { return r.Header.Get("X-User-ID") }
func Env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
func Context() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
}
func Health(m *http.ServeMux, check func(context.Context) error) {
	m.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		if check != nil {
			if err := check(r.Context()); err != nil {
				JSON(w, 503, map[string]string{"status": "unready"})
				return
			}
		}
		JSON(w, 200, map[string]string{"status": "ok"})
	})
}
func Serve(ctx context.Context, addr string, h http.Handler) error {
	s := &http.Server{Addr: addr, Handler: h, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	go func() {
		<-ctx.Done()
		c, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = s.Shutdown(c)
	}()
	log.Printf("listening %s", addr)
	err := s.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return fmt.Errorf("http server: %w", err)
}
