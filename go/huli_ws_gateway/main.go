package main

import (
	"flag"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strings"
	"time"
)

// NewGatewayHandler creates a single-origin HTTP + WebSocket gateway for WebGL / MiniGames
// (WeChat/Douyin/Kuaishou/Poki/Discord) fronting huli_lobby and server-battle.
func NewGatewayHandler(lobbyURL, battleURL *url.URL) http.Handler {
	lobbyProxy := httputil.NewSingleHostReverseProxy(lobbyURL)
	battleProxy := httputil.NewSingleHostReverseProxy(battleURL)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Platform")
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
		if r.URL.Path == "/ws" && strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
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
