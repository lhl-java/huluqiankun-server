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
	storageDriver := flag.String("storage-driver", envOr("DAO_STORAGE_DRIVER", "json"), "storage driver: json | sqlite | postgres | mysql")
	storageDSN := flag.String("storage-dsn", envOr("DAO_DB_DSN", ""), "optional production database DSN")
	production := flag.Bool("production", os.Getenv("HULI_ENV") == "production" || os.Getenv("DAO_AUTH_MODE") == "prod", "enforce production security defaults (receipts, signed authTicket, no query token, non-default secret)")
	requireReceipt := flag.Bool("require-payment-receipt", os.Getenv("HULI_REQUIRE_PAYMENT_RECEIPT") == "1" || os.Getenv("DAO_PAY_MODE") == "prod", "require HMAC-signed platform receipt on /api/shop/topup (enable in production)")
	requireAuthTicket := flag.Bool("require-auth-ticket", os.Getenv("HULI_REQUIRE_AUTH_TICKET") == "1" || os.Getenv("DAO_AUTH_MODE") == "prod", "require HMAC-signed authTicket on /api/auth/login")
	disallowQueryToken := flag.Bool("disallow-query-token", os.Getenv("HULI_DISALLOW_QUERY_TOKEN") == "1", "reject ?token= query authentication and require Authorization: Bearer header")
	flag.Parse()

	srv, err := lobby.NewServer(lobby.ServerConfig{
		BattleServerURL:       *battleURL,
		BattleWsBaseURL:       *battleWsURL,
		SharedSecret:          *secret,
		DataFile:              *dataFile,
		StorageDriver:         *storageDriver,
		StorageDSN:            *storageDSN,
		ProductionMode:        *production,
		RequirePaymentReceipt: *requireReceipt,
		RequireAuthTicket:     *requireAuthTicket,
		DisallowQueryToken:    *disallowQueryToken,
		ChannelSDK:            lobby.ChannelSDKConfigFromEnv(*secret, *production),
	})
	if err != nil {
		log.Fatalf("init huli_lobby failed: %v", err)
	}
	defer srv.Close()

	httpSrv := &http.Server{
		Addr:              *addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       60 * time.Second,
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
