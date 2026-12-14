package lobby

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// StateStore abstracts lobby persistence so local development uses zero-dependency atomic JSON
// while production can plug in SQLite WAL, PostgreSQL, or MySQL without changing lobby logic.
type StateStore interface {
	Driver() string
	Load() ([]byte, error)
	Save(data []byte) error
}

// FileJSONStore is the default zero-dependency atomic JSON persistence driver.
type FileJSONStore struct {
	Path string
}

func (f *FileJSONStore) Driver() string { return "json" }

func (f *FileJSONStore) Load() ([]byte, error) {
	if f.Path == "" {
		return nil, os.ErrNotExist
	}
	return os.ReadFile(f.Path)
}

func (f *FileJSONStore) Save(data []byte) error {
	if f.Path == "" {
		return nil
	}
	tmp := f.Path + ".tmp"
	if err := os.WriteFile(tmp, data, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, f.Path)
}

// StateStoreFactory constructs a StateStore for a given DSN (e.g. sqlite, postgres, mysql).
type StateStoreFactory func(dsn string) (StateStore, error)

var (
	storeFactoriesMu sync.RWMutex
	storeFactories   = map[string]StateStoreFactory{}
)

// RegisterStateStore registers an external SQL/KV backend driver (sqlite/postgres/mysql) cleanly.
func RegisterStateStore(driver string, factory StateStoreFactory) {
	storeFactoriesMu.Lock()
	storeFactories[strings.ToLower(strings.TrimSpace(driver))] = factory
	storeFactoriesMu.Unlock()
}

func resolveStateStore(driver, dsn, dataFile string) (StateStore, error) {
	d := strings.ToLower(strings.TrimSpace(driver))
	if d == "" || d == "json" {
		if dataFile == "" {
			return nil, nil
		}
		return &FileJSONStore{Path: dataFile}, nil
	}
	storeFactoriesMu.RLock()
	fac, ok := storeFactories[d]
	storeFactoriesMu.RUnlock()
	if ok {
		return fac(dsn)
	}
	// Graceful fallback: if SQL driver binary isn't linked in dev build, warn clearly and use JSON snapshot
	if dataFile != "" {
		log.Printf("[huli_lobby] storage driver %q not linked in this binary; falling back to atomic json file %s (see deploy/migrations/ for SQL schema)", d, dataFile)
		return &FileJSONStore{Path: dataFile}, nil
	}
	return nil, fmt.Errorf("storage driver %q requires linking a registered StateStore adapter or setting DataFile fallback", d)
}

type tokenBucket struct {
	tokens   float64
	lastSeen time.Time
}

type rateLimiterAndReplayGuard struct {
	mu          sync.Mutex
	ratePerSec  float64
	burst       float64
	buckets     map[string]*tokenBucket
	seenNonces  map[string]int64
}

func newRateLimiterAndReplayGuard(ratePerSec, burst float64) *rateLimiterAndReplayGuard {
	if ratePerSec <= 0 {
		ratePerSec = 50
	}
	if burst <= 0 {
		burst = 100
	}
	return &rateLimiterAndReplayGuard{
		ratePerSec: ratePerSec,
		burst:      burst,
		buckets:    make(map[string]*tokenBucket),
		seenNonces: make(map[string]int64),
	}
}

func (g *rateLimiterAndReplayGuard) allow(key string) bool {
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
	b, ok := g.buckets[key]
	if !ok {
		b = &tokenBucket{tokens: g.burst, lastSeen: now}
		g.buckets[key] = b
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

// checkAndRecordNonce returns false if the nonce was already seen within the last 5 minutes (replay attack).
func (g *rateLimiterAndReplayGuard) checkAndRecordNonce(scope, nonce string) bool {
	nonce = strings.TrimSpace(nonce)
	if nonce == "" {
		return true
	}
	nowUnix := time.Now().Unix()
	key := scope + "|" + nonce
	g.mu.Lock()
	defer g.mu.Unlock()
	if len(g.seenNonces) > 16384 {
		for k, exp := range g.seenNonces {
			if exp < nowUnix {
				delete(g.seenNonces, k)
			}
		}
	}
	if exp, exists := g.seenNonces[key]; exists && exp >= nowUnix {
		return false
	}
	g.seenNonces[key] = nowUnix + 300
	return true
}

func clientIPFromReq(r *http.Request) string {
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

func auditLobbyLog(event, actor, ip, detail string) {
	b, _ := json.Marshal(map[string]any{
		"ts":      time.Now().UTC().Format(time.RFC3339),
		"service": "huli_lobby",
		"audit":   event,
		"actor":   actor,
		"ip":      ip,
		"detail":  detail,
	})
	log.Println(string(b))
}

func (s *Server) securityMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/health" || strings.HasPrefix(r.URL.Path, "/internal/") {
			next.ServeHTTP(w, r)
			return
		}
		ip := clientIPFromReq(r)
		if !s.guard.allow("ip:" + ip) {
			auditLobbyLog("http_ip_rate_limited", "", ip, r.URL.Path)
			writeErr(w, http.StatusTooManyRequests, "IP rate limit exceeded")
			return
		}
		if auth := strings.TrimSpace(r.Header.Get("Authorization")); auth != "" {
			if !s.guard.allow("acct:" + auth) {
				auditLobbyLog("http_account_rate_limited", "bearer", ip, r.URL.Path)
				writeErr(w, http.StatusTooManyRequests, "account rate limit exceeded")
				return
			}
		}
		// Anti-replay nonce guard on sensitive endpoints (login, payment, topup, ads)
		if r.Method == http.MethodPost {
			if nonce := strings.TrimSpace(r.Header.Get("X-Request-Nonce")); nonce != "" {
				if !s.guard.checkAndRecordNonce(r.URL.Path, nonce) {
					auditLobbyLog("replay_nonce_rejected", "", ip, r.URL.Path+" nonce="+nonce)
					writeErr(w, http.StatusConflict, "replayed request nonce rejected")
					return
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}
