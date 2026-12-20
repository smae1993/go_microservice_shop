package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"time"

	"shop/platform/auth"
	"shop/platform/httpx"
)

type Route struct {
	prefix  string
	private bool
	proxy   *httputil.ReverseProxy
}

func route(prefix, target string, private bool) Route {
	u, e := url.Parse(target)
	if e != nil {
		log.Fatal(e)
	}
	p := httputil.NewSingleHostReverseProxy(u)
	p.ErrorHandler = func(w http.ResponseWriter, r *http.Request, e error) {
		log.Printf("proxy %s: %v", prefix, e)
		httpx.JSON(w, 502, map[string]string{"error": "service unavailable"})
	}
	return Route{prefix, private, p}
}
func main() {
	ctx, cancel := httpx.Context()
	defer cancel()
	secret := httpx.Env("JWT_SECRET", "")
	if len(secret) < 32 {
		log.Fatal("JWT_SECRET must contain at least 32 bytes")
	}
	routes := []Route{
		route("/api/auth", httpx.Env("IDENTITY_URL", "http://127.0.0.1:7081"), false),
		route("/api/products", httpx.Env("CATALOG_URL", "http://127.0.0.1:7082"), false),
		route("/api/stock", httpx.Env("INVENTORY_URL", "http://127.0.0.1:7083"), false),
		route("/api/orders", httpx.Env("ORDER_URL", "http://127.0.0.1:7084"), true),
		route("/api/payments", httpx.Env("PAYMENT_URL", "http://127.0.0.1:7085"), true),
	}
	m := http.NewServeMux()
	httpx.Health(m, nil)
	m.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		r.Header.Del("X-User-ID")
		for _, rt := range routes {
			if r.URL.Path != rt.prefix && !strings.HasPrefix(r.URL.Path, rt.prefix+"/") {
				continue
			}
			if rt.private {
				a := r.Header.Get("Authorization")
				if !strings.HasPrefix(a, "Bearer ") {
					httpx.Error(w, httpx.ErrUnauthorized)
					return
				}
				user, e := auth.Verify(secret, strings.TrimPrefix(a, "Bearer "), time.Now())
				if e != nil {
					httpx.Error(w, httpx.ErrUnauthorized)
					return
				}
				r.Header.Set("X-User-ID", user)
			}
			r.Header.Del("Authorization")
			rt.proxy.ServeHTTP(w, r)
			return
		}
		httpx.Error(w, httpx.ErrNotFound)
	})
	if e := httpx.Serve(ctx, ":"+httpx.Env("HTTP_PORT", "7080"), m); e != nil {
		log.Fatal(e)
	}
}
