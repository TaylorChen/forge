package gateway

import (
	"os"
	"path/filepath"
)

// Generate produces an HTTP gateway main.go that reverse proxies to an upstream HTTP server,
// with optional JWT auth, per-IP rate limiting, and circuit breaker policy controlled by env vars.
// Env:
//
//	GATEWAY_ADDR           (default :8081)
//	GATEWAY_UPSTREAM       (default http://localhost:8080)
//	GATEWAY_JWT_SECRET     (optional; if set, JWT auth required)
//	GATEWAY_RATE           (float RPS; if <=0 disabled)
//	GATEWAY_BURST          (int; default 0)
//	GATEWAY_CB_ENABLED     (true|false; default true)
//	GATEWAY_CB_TIMEOUT_SEC (int; default 5)
func Generate(outFile, jwtSecret string, rate float64, burst int) error {
	if outFile == "" {
		outFile = filepath.Join("cmd", "gateway", "main.go")
	}
	if err := os.MkdirAll(filepath.Dir(outFile), 0o755); err != nil {
		return err
	}
	content := `package main

import (
	"crypto/subtle"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	jwt "github.com/golang-jwt/jwt/v5"
	"github.com/sony/gobreaker"
	"golang.org/x/time/rate"
)

func getenv(key, def string) string { if v := strings.TrimSpace(os.Getenv(key)); v != "" { return v }; return def }

// breaker transport wraps RoundTripper with a circuit breaker.
type breakerTransport struct{ rt http.RoundTripper; cb *gobreaker.CircuitBreaker }
func (t *breakerTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	v, err := t.cb.Execute(func() (interface{}, error) {
		resp, e := t.rt.RoundTrip(r)
		if e != nil { return nil, e }
		if resp.StatusCode >= 500 { return nil, http.ErrHandlerTimeout }
		return resp, nil
	})
	if err != nil { return nil, err }
	return v.(*http.Response), nil
}

// per-IP limiter registry
var rlMu = make(chan struct{}, 1)
var clients = map[string]*rate.Limiter{}
func getLimiter(ip string, rps rate.Limit, burst int) *rate.Limiter {
	rlMu <- struct{}{}
	defer func(){ <-rlMu }()
	lim, ok := clients[ip]
	if !ok { lim = rate.NewLimiter(rps, burst); clients[ip] = lim }
	return lim
}

func clientIP(r *http.Request) string {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil { return r.RemoteAddr }
	return ip
}

func main(){
	addr := getenv("GATEWAY_ADDR", ":8081")
	upstream := getenv("GATEWAY_UPSTREAM", "http://localhost:8080")
	jwtSecret := os.Getenv("GATEWAY_JWT_SECRET")
	rateStr := os.Getenv("GATEWAY_RATE")
	burstStr := os.Getenv("GATEWAY_BURST")
	cbEnabled := getenv("GATEWAY_CB_ENABLED", "true")
	cbTimeoutStr := getenv("GATEWAY_CB_TIMEOUT_SEC", "5")

	var rps rate.Limit
	if rateStr != "" { if f, err := strconv.ParseFloat(rateStr, 64); err == nil { rps = rate.Limit(f) } }
	burst := 0
	if burstStr != "" { if b, err := strconv.Atoi(burstStr); err == nil { burst = b } }
	cbTimeout := 5
	if i, err := strconv.Atoi(cbTimeoutStr); err == nil { cbTimeout = i }

	target, err := url.Parse(upstream)
	if err != nil { log.Fatal(err) }
	proxy := httputil.NewSingleHostReverseProxy(target)

	// attach breaker transport if enabled
	if strings.ToLower(cbEnabled) == "true" {
		tr := &http.Transport{Proxy: http.ProxyFromEnvironment}
		proxy.Transport = &breakerTransport{rt: tr, cb: gobreaker.NewCircuitBreaker(gobreaker.Settings{Name: "gateway", Timeout: time.Duration(cbTimeout)*time.Second})}
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request){
		// Rate limit (per IP)
		if rps > 0 {
			ip := clientIP(r)
			if !getLimiter(ip, rps, burst).Allow() { w.WriteHeader(http.StatusTooManyRequests); return }
		}
		// JWT (optional)
		if jwtSecret != "" {
			auth := r.Header.Get("Authorization")
			if !strings.HasPrefix(auth, "Bearer ") { w.WriteHeader(http.StatusUnauthorized); return }
			tok := strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
			_, err := jwt.Parse(tok, func(t *jwt.Token)(interface{}, error){ if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok { return nil, jwt.ErrTokenInvalidClaims }; return []byte(jwtSecret), nil })
			if err != nil { w.WriteHeader(http.StatusUnauthorized); return }
			// optional simple CSRF/timestamp check could be added here
		}
		// Basic request ID passthrough
		if rid := r.Header.Get("X-Request-ID"); rid == "" { w.Header().Set("X-Request-ID", strconv.FormatInt(time.Now().UnixNano(), 36)) } else { w.Header().Set("X-Request-ID", rid) }
		proxy.ServeHTTP(w, r)
	})
	log.Printf("Gateway on %s -> %s", addr, upstream)
	log.Fatal(http.ListenAndServe(addr, nil))
}
`
	return os.WriteFile(outFile, []byte(content), 0o644)
}
