package main

import (
	"encoding/json"
	"flag"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type gwBucket struct {
	tokens   float64
	lastSeen time.Time
}

type gatewayGuard struct {
	mu          sync.Mutex
	ratePerSec  float64
	burst       float64
	maxWSPerIP  int
	buckets     map[string]*gwBucket
	wsConnsByIP map[string]int
}

func newGatewayGuard(ratePerSec, burst float64, maxWSPerIP int) *gatewayGuard {
	if ratePerSec <= 0 {
		ratePerSec = 80
	}
	if burst <= 0 {
		burst = 160
	}
	if maxWSPerIP <= 0 {
		maxWSPerIP = 32
	}
	return &gatewayGuard{
		ratePerSec:  ratePerSec,
		burst:       burst,
		maxWSPerIP:  maxWSPerIP,
		buckets:     make(map[string]*gwBucket),
		wsConnsByIP: make(map[string]int),
	}
}

func (g *gatewayGuard) allowHTTP(ip string) bool {
	now := time.Now()
	g.mu.Lock()
	defer g.mu.Unlock()
	if len(g.buckets) > 8192 {
		cutoff := now.Add(-5 * time.Minute)
		for k, b := range g.buckets {
			if b.lastSeen.Before(cutoff) {
				delete(g.buckets, k)
			}
		}
	}
	b, ok := g.buckets[ip]
	if !ok {
		b = &gwBucket{tokens: g.burst, lastSeen: now}
		g.buckets[ip] = b
	}
	b.tokens += now.Sub(b.lastSeen).Seconds() * g.ratePerSec
	if b.tokens > g.burst {
		b.tokens = g.burst
	}
	b.lastSeen = now
	if b.tokens < 1.0 {
		return false
	}
	b.tokens -= 1.0
	return true
}

func (g *gatewayGuard) acquireWS(ip string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.wsConnsByIP[ip] >= g.maxWSPerIP {
		return false
	}
	g.wsConnsByIP[ip]++
	return true
}

func (g *gatewayGuard) releaseWS(ip string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.wsConnsByIP[ip] <= 1 {
		delete(g.wsConnsByIP, ip)
	} else {
		g.wsConnsByIP[ip]--
	}
}

func clientIP(r *http.Request) string {
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		if idx := strings.Index(xff, ","); idx > 0 {
			xff = strings.TrimSpace(xff[:idx])
		}
		if xff != "" {
			return xff
		}
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}

func auditGW(event, ip, path string) {
	b, _ := json.Marshal(map[string]any{
		"ts":      time.Now().UTC().Format(time.RFC3339),
		"service": "huli_ws_gateway",
		"audit":   event,
		"ip":      ip,
		"path":    path,
	})
	log.Println(string(b))
}

// NewGatewayHandler creates a single-origin HTTP + WebSocket gateway for WebGL / MiniGames
// (WeChat/Douyin/Kuaishou/Poki/Discord) fronting huli_lobby and server-battle.
func NewGatewayHandler(lobbyURL, battleURL *url.URL) http.Handler {
	lobbyProxy := httputil.NewSingleHostReverseProxy(lobbyURL)
	battleProxy := httputil.NewSingleHostReverseProxy(battleURL)
	maxWS := envInt("HULI_MAX_WS_CONNS_PER_IP", 32)
	guard := newGatewayGuard(80, 160, maxWS)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Platform, X-Request-Nonce, X-Channel-Signature")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.URL.Path == "/health" {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			_, _ = w.Write([]byte(`{"status":"ok","service":"huli_ws_gateway","protocol":"https+wss"}`))
			return
		}
		if r.URL.Path == "/internal" || strings.HasPrefix(r.URL.Path, "/internal/") {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"error":"internal routes forbidden on public gateway"}`))
			return
		}
		ip := clientIP(r)
		if !guard.allowHTTP(ip) {
			auditGW("gateway_rate_limited", ip, r.URL.Path)
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":"rate limit exceeded"}`))
			return
		}
		if r.URL.Path == "/ws" && strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
			if !guard.acquireWS(ip) {
				auditGW("gateway_ws_ip_cap", ip, r.URL.Path)
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"error":"too many concurrent websocket connections from IP"}`))
				return
			}
			defer guard.releaseWS(ip)
			proxyWebSocket(w, r, battleURL.Host)
			return
		}
		const maxGatewayHTTPBodyBytes int64 = 1 << 20
		if r.ContentLength > maxGatewayHTTPBodyBytes {
			http.Error(w, "request body too large", http.StatusRequestEntityTooLarge)
			return
		}
		if r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, maxGatewayHTTPBodyBytes)
		}
		if strings.HasPrefix(r.URL.Path, "/api/battles/") || r.URL.Path == "/api/catalog" {
			battleProxy.ServeHTTP(w, r)
			return
		}
		lobbyProxy.ServeHTTP(w, r)
	})
}

func proxyWebSocket(w http.ResponseWriter, r *http.Request, backendHost string) {
	hj, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "websocket hijack unsupported", http.StatusInternalServerError)
		return
	}
	backendConn, err := net.DialTimeout("tcp", backendHost, 5*time.Second)
	if err != nil {
		http.Error(w, "battle backend unreachable", http.StatusBadGateway)
		return
	}
	clientConn, clientBuf, err := hj.Hijack()
	if err != nil {
		_ = backendConn.Close()
		return
	}
	defer clientConn.Close()
	defer backendConn.Close()

	_ = backendConn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	if err := r.Write(backendConn); err != nil {
		return
	}
	_ = backendConn.SetWriteDeadline(time.Time{})
	errCh := make(chan error, 2)
	go func() {
		_, err := io.Copy(backendConn, clientBuf)
		errCh <- err
	}()
	go func() {
		_, err := io.Copy(clientConn, backendConn)
		errCh <- err
	}()
	<-errCh
}

func main() {
	addr := flag.String("addr", envOr("HULI_GATEWAY_ADDR", ":19290"), "gateway listen address")
	lobbyRaw := flag.String("lobby-url", envOr("HULI_LOBBY_URL", "http://127.0.0.1:19280"), "huli_lobby HTTP URL")
	battleRaw := flag.String("battle-url", envOr("HULI_BATTLE_URL", "http://127.0.0.1:19300"), "server-battle HTTP/WS URL")
	tlsCert := flag.String("tls-cert", "", "optional TLS cert for HTTPS/WSS")
	tlsKey := flag.String("tls-key", "", "optional TLS key for HTTPS/WSS")
	flag.Parse()

	lobbyURL, err := url.Parse(*lobbyRaw)
	if err != nil {
		log.Fatalf("invalid lobby-url: %v", err)
	}
	battleURL, err := url.Parse(*battleRaw)
	if err != nil {
		log.Fatalf("invalid battle-url: %v", err)
	}

	srv := &http.Server{
		Addr:              *addr,
		Handler:           NewGatewayHandler(lobbyURL, battleURL),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("[huli_ws_gateway] listening on %s (lobby=%s, battle=%s)", *addr, *lobbyRaw, *battleRaw)
	if *tlsCert != "" && *tlsKey != "" {
		err = srv.ListenAndServeTLS(*tlsCert, *tlsKey)
	} else {
		err = srv.ListenAndServe()
	}
	if err != nil {
		log.Fatalf("gateway exited: %v", err)
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}
