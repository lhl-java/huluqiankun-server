package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/lhl-java/huluqiankun-server/go/huli_lobby/internal/lobby"
)

func main() {
	addr := flag.String("addr", envOr("HULI_LOBBY_ADDR", ":19280"), "listen address")
	battleURL := flag.String("battle-url", envOr("HULI_BATTLE_URL", "http://127.0.0.1:19300"), "battle server HTTP base URL")
	battleWsURL := flag.String("battle-ws-url", envOr("HULI_BATTLE_WS_URL", "ws://127.0.0.1:19300"), "public battle WebSocket base URL (ws:// or wss://)")
	secret := flag.String("secret", envOr("HULI_SHARED_SECRET", "huli-dev-shared-secret"), "shared internal secret")
	dataFile := flag.String("data-file", envOr("HULI_LOBBY_DATA_FILE", ""), "optional JSON persistence file")
	flag.Parse()

	srv, err := lobby.NewServer(lobby.ServerConfig{
		BattleServerURL: *battleURL,
		BattleWsBaseURL: *battleWsURL,
		SharedSecret:    *secret,
		DataFile:        *dataFile,
	})
	if err != nil {
		log.Fatalf("init huli_lobby failed: %v", err)
	}

	httpSrv := &http.Server{
		Addr:              *addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Printf("[huli_lobby] listening on %s (battle=%s, ws=%s)", *addr, *battleURL, *battleWsURL)
	if err := httpSrv.ListenAndServe(); err != nil {
		log.Fatalf("server exited: %v", err)
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
