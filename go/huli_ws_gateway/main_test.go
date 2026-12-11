package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestGatewayHealthCORSAndRouting(t *testing.T) {
	lobbyHit := false
	lobbyMock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		lobbyHit = true
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"from":"lobby"}`))
	}))
	defer lobbyMock.Close()

	battleHit := false
	battleMock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		battleHit = true
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"from":"battle"}`))
	}))
	defer battleMock.Close()

	lu, _ := url.Parse(lobbyMock.URL)
	bu, _ := url.Parse(battleMock.URL)
	gw := httptest.NewServer(NewGatewayHandler(lu, bu))
	defer gw.Close()

	// Health
	resp, err := http.Get(gw.URL + "/health")
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("gateway health failed: %v", err)
	}
	_ = resp.Body.Close()

	// CORS preflight
	optReq, _ := http.NewRequest(http.MethodOptions, gw.URL+"/api/auth/login", nil)
	optResp, err := http.DefaultClient.Do(optReq)
	if err != nil || optResp.StatusCode != http.StatusNoContent {
		t.Fatalf("gateway CORS failed: %v", err)
	}
	_ = optResp.Body.Close()

	// Lobby route
	resp, _ = http.Get(gw.URL + "/api/shop/catalog")
	_ = resp.Body.Close()
	if !lobbyHit {
		t.Fatal("expected /api/shop/catalog to route to lobby")
	}

	// Battle route
	resp, _ = http.Get(gw.URL + "/api/battles/bat_1")
	_ = resp.Body.Close()
	if !battleHit {
		t.Fatal("expected /api/battles/ to route to battle")
	}

	// Security boundary: /internal/* routes MUST be blocked with 403 on public gateway
	lobbyHit = false
	battleHit = false
	for _, blocked := range []string{"/internal/gift-revoke", "/internal/settlement", "/internal/rooms"} {
		resp, err = http.Post(gw.URL+blocked, "application/json", nil)
		if err != nil || resp.StatusCode != http.StatusForbidden {
			t.Fatalf("expected 403 for %s on public gateway, got err=%v status=%v", blocked, err, resp)
		}
		_ = resp.Body.Close()
	}
	if lobbyHit || battleHit {
		t.Fatal("blocked /internal/* request leaked to backend")
	}

	// Oversized HTTP request (> 1 MiB) MUST be rejected before proxying
	oversized := strings.NewReader(strings.Repeat("x", (1<<20)+64))
	resp, err = http.Post(gw.URL+"/api/auth/login", "application/json", oversized)
	if err != nil || resp.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 413 for >1 MiB body on gateway, got err=%v status=%v", err, resp)
	}
	_ = resp.Body.Close()
}
