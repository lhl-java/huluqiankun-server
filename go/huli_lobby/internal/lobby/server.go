package lobby

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	MaxPlayersPerRoom      = 5
	DefaultMatchTargetSize = 4
)

type ServerConfig struct {
	BattleServerURL string
	BattleWsBaseURL string
	SharedSecret    string
	DataFile        string
}

type SpiritProgress struct {
	SpiritID       string `json:"spiritId"`
	Level          int    `json:"level"`
	SigilSlot1     string `json:"sigilSlot1"`
	SigilSlot2     string `json:"sigilSlot2"`
	OpeningSkillID string `json:"openingSkillId"`
	Passive1ID     string `json:"passive1Id"`
	Passive2ID     string `json:"passive2Id"`
}

type CloudSave struct {
	Version              int              `json:"version"`
	UpdatedAtUnix        int64            `json:"updatedAtUnix"`
	SpiritShards         int              `json:"spiritShards"`
	CosmeticCoins        int              `json:"cosmeticCoins"`
	PassOwned            bool             `json:"passOwned"`
	PassXP               int              `json:"passXp"`
	PassClaimedTier      int              `json:"passClaimedTier"`
	PassOverflowClaimed  int              `json:"passOverflowClaimed"`
	AdFreeOwned          bool             `json:"adFreeOwned"`
	EquippedSpiritID     string           `json:"equippedSpiritId"`
	EquippedSkinID       string           `json:"equippedSkinId"`
	EquippedRoomThemeID  string           `json:"equippedRoomThemeId"`
	EquippedEmotePackID  string           `json:"equippedEmotePackId"`
	OwnedCosmetics       []string         `json:"ownedCosmetics"`
	UnlockedAchievements []string         `json:"unlockedAchievements"`
	Spirits              []SpiritProgress `json:"spirits"`
	BattlesCompleted     int              `json:"battlesCompleted"`
}

type PlayerAccount struct {
	PlayerID     string    `json:"playerId"`
	Nickname     string    `json:"nickname"`
	Platform     string    `json:"platform"`
	PlatformTier string    `json:"platformTier"`
	Token        string    `json:"token"`
	Save         CloudSave `json:"save"`
}

type RoomMember struct {
	PlayerID            string `json:"playerId"`
	Nickname            string `json:"nickname"`
	SpiritID            string `json:"spiritId"`
	SpiritLevel         int    `json:"spiritLevel"`
	OpeningSkillID      string `json:"openingSkillId"`
	Passive1ID          string `json:"passive1Id"`
	Passive2ID          string `json:"passive2Id"`
	EquippedSkinID      string `json:"equippedSkinId"`
	EquippedRoomThemeID string `json:"equippedRoomThemeId"`
	EquippedEmotePackID string `json:"equippedEmotePackId"`
	Ready               bool   `json:"ready"`
	IsAI                bool   `json:"isAi"`
}

type CoopRoom struct {
	RoomCode          string       `json:"roomCode"`
	HostPlayerID      string       `json:"hostPlayerId"`
	RegionID          string       `json:"regionId"`
	DurationMinutes   int          `json:"durationMinutes"`
	FormationID       string       `json:"formationId"`
	WeeklyAffixID     string       `json:"weeklyAffixId"`
	WeeklyAffixName   string       `json:"weeklyAffixName"`
	Affixes           []string     `json:"affixes"`
	Status            string       `json:"status"` // waiting, in_battle, finished
	BattleID          string       `json:"battleId"`
	SharedVisualTheme string       `json:"sharedVisualTheme"`
	SharedVisualOwner string       `json:"sharedVisualOwner"`
	VisualCombatBonus int          `json:"visualCombatBonus"` // ALWAYS 0
	Members           []RoomMember `json:"members"`
	tickets           map[string]string
}

type Server struct {
	cfg          ServerConfig
	mu           sync.RWMutex
	players      map[string]*PlayerAccount
	tokens       map[string]string // token -> playerID
	rooms        map[string]*CoopRoom
	settled      map[string]bool
	matchTickets map[string]*MatchTicket
	matchOrder   []string
	httpCli      *http.Client
}

func NewServer(cfg ServerConfig) (*Server, error) {
	if err := ValidateFairCatalog(FairShopCatalog); err != nil {
		return nil, err
	}
	if cfg.SharedSecret == "" {
		cfg.SharedSecret = "huli-dev-shared-secret"
	}
	if cfg.BattleServerURL == "" {
		cfg.BattleServerURL = "http://127.0.0.1:19300"
	}
	if cfg.BattleWsBaseURL == "" {
		wsBase := strings.Replace(cfg.BattleServerURL, "https://", "wss://", 1)
		wsBase = strings.Replace(wsBase, "http://", "ws://", 1)
		cfg.BattleWsBaseURL = wsBase
	}
	s := &Server{
		cfg:          cfg,
		players:      make(map[string]*PlayerAccount),
		tokens:       make(map[string]string),
		rooms:        make(map[string]*CoopRoom),
		settled:      make(map[string]bool),
		matchTickets: make(map[string]*MatchTicket),
		matchOrder:   make([]string, 0),
		httpCli:      &http.Client{Timeout: 6 * time.Second},
	}
	s.loadFromDisk()
	return s, nil
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/api/auth/login", s.handleLogin)
	mux.HandleFunc("/api/cloud-save", s.handleCloudSave)
	mux.HandleFunc("/api/rotation/current", s.handleRotationCurrent)
	mux.HandleFunc("/api/spirits", s.handleSpirits)
	mux.HandleFunc("/api/spirits/upgrade", s.handleSpiritUpgrade)
	mux.HandleFunc("/api/spirits/loadout", s.handleSpiritLoadout)
	mux.HandleFunc("/api/shop/catalog", s.handleShopCatalog)
	mux.HandleFunc("/api/shop/purchase", s.handleShopPurchase)
	mux.HandleFunc("/api/shop/equip", s.handleShopEquip)
	mux.HandleFunc("/api/shop/gift", s.handleShopGift)
	mux.HandleFunc("/api/ads/rewarded", s.handleRewardedAd)
	mux.HandleFunc("/api/pass/status", s.handlePassStatus)
	mux.HandleFunc("/api/pass/claim", s.handlePassClaim)
	mux.HandleFunc("/api/pass/claim-overflow", s.handlePassClaimOverflow)
	mux.HandleFunc("/api/achievements", s.handleAchievements)
	mux.HandleFunc("/api/rooms", s.handleRoomsRoot)
	mux.HandleFunc("/api/rooms/", s.handleRoomAction)
	mux.HandleFunc("/api/match/enqueue", s.handleMatchEnqueue)
	mux.HandleFunc("/api/match/status", s.handleMatchStatus)
	mux.HandleFunc("/api/match/cancel", s.handleMatchCancel)
	mux.HandleFunc("/api/match/fill-ai", s.handleMatchFillAI)
	mux.HandleFunc("/internal/settlement", s.handleSettlementCallback)
	return corsMiddleware(mux)
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Platform, X-Huli-Secret")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"service": "huli_lobby",
		"policy":  DefaultFairPlayPolicy(),
	})
}

type LoginRequest struct {
	PlayerID    string `json:"playerId"`
	Nickname    string `json:"nickname"`
	Platform    string `json:"platform"`
	AuthTicket  string `json:"authTicket"`
}

type LoginResponse struct {
	PlayerID      string            `json:"playerId"`
	Nickname      string            `json:"nickname"`
	Platform      string            `json:"platform"`
	PlatformTier  string            `json:"platformTier"`
	Token         string            `json:"token"`
	Policy        FairPlayPolicy    `json:"policy"`
	Save          CloudSave         `json:"save"`
	Regions       []RegionMeta      `json:"regions"`
	Spirits       []SpiritMeta      `json:"spirits"`
	CurrentWeekly WeeklyWuXingMeta  `json:"currentWeekly"`
	CurrentSeason SeasonalThemeMeta `json:"currentSeason"`
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if strings.TrimSpace(req.PlayerID) == "" {
		req.PlayerID = "dao_" + randomHex(4)
	}
	if strings.TrimSpace(req.Nickname) == "" {
		req.Nickname = "云游道友"
	}
	if strings.TrimSpace(req.Platform) == "" {
		req.Platform = "guest"
	}

	s.mu.Lock()
	acc, exists := s.players[req.PlayerID]
	if !exists {
		acc = &PlayerAccount{
			PlayerID:     req.PlayerID,
			Nickname:     req.Nickname,
			Platform:     req.Platform,
			PlatformTier: ClassifyPlatformTier(req.Platform),
			Save:         defaultCloudSave(),
		}
		s.players[req.PlayerID] = acc
	} else {
		acc.Nickname = req.Nickname
		acc.Platform = req.Platform
		acc.PlatformTier = ClassifyPlatformTier(req.Platform)
	}
	tok := "htok_" + randomHex(16)
	if acc.Token != "" {
		delete(s.tokens, acc.Token)
	}
	acc.Token = tok
	s.tokens[tok] = acc.PlayerID
	resp := LoginResponse{
		PlayerID:      acc.PlayerID,
		Nickname:      acc.Nickname,
		Platform:      acc.Platform,
		PlatformTier:  acc.PlatformTier,
		Token:         tok,
		Policy:        DefaultFairPlayPolicy(),
		Save:          cloneSave(acc.Save),
		Regions:       LaunchRegions,
		Spirits:       LaunchSpirits,
		CurrentWeekly: CurrentWeeklyWuXing(time.Now()),
		CurrentSeason: CurrentSeasonalTheme(time.Now()),
	}
	s.saveToDiskLocked()
	s.mu.Unlock()

	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleCloudSave(w http.ResponseWriter, r *http.Request) {
	acc := s.authPlayer(r)
	if acc == nil {
		writeErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	switch r.Method {
	case http.MethodGet:
		s.mu.RLock()
		save := cloneSave(acc.Save)
		s.mu.RUnlock()
		writeJSON(w, http.StatusOK, save)

	case http.MethodPut:
		var incoming struct {
			ExpectedVersion  int    `json:"expectedVersion"`
			EquippedSpiritID string `json:"equippedSpiritId"`
			EquippedSkinID   string `json:"equippedSkinId"`
		}
		if err := json.NewDecoder(r.Body).Decode(&incoming); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid JSON")
			return
		}
		s.mu.Lock()
		if incoming.ExpectedVersion != acc.Save.Version {
			latest := cloneSave(acc.Save)
			s.mu.Unlock()
			writeJSON(w, http.StatusConflict, map[string]any{
				"error":         "cloud save version conflict",
				"serverVersion": latest.Version,
				"latestSave":    latest,
			})
			return
		}
		if incoming.EquippedSpiritID != "" {
			acc.Save.EquippedSpiritID = incoming.EquippedSpiritID
		}
		if incoming.EquippedSkinID != "" && containsString(acc.Save.OwnedCosmetics, incoming.EquippedSkinID) {
			acc.Save.EquippedSkinID = incoming.EquippedSkinID
		}
		acc.Save.Version++
		acc.Save.UpdatedAtUnix = time.Now().Unix()
		updated := cloneSave(acc.Save)
		s.saveToDiskLocked()
		s.mu.Unlock()
		writeJSON(w, http.StatusOK, updated)

	default:
		writeErr(w, http.StatusMethodNotAllowed, "GET or PUT required")
	}
}

func (s *Server) handleRotationCurrent(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	writeJSON(w, http.StatusOK, map[string]any{
		"zeroPayToWin":   true,
		"currentWeekly":  CurrentWeeklyWuXing(now),
		"currentSeason":  CurrentSeasonalTheme(now),
		"weeklySchedule": WeeklyWuXingSchedule,
		"formations":     FreeFormationCatalog,
		"openings":       FreeOpeningCatalog,
		"passives":       FreePassiveCatalog,
	})
}

func (s *Server) handleSpiritLoadout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	acc := s.authPlayer(r)
	if acc == nil {
		writeErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req struct {
		SpiritID       string `json:"spiritId"`
		OpeningSkillID string `json:"openingSkillId"`
		Passive1ID     string `json:"passive1Id"`
		Passive2ID     string `json:"passive2Id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if err := ValidateLoadout(req.OpeningSkillID, req.Passive1ID, req.Passive2ID); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range acc.Save.Spirits {
		if acc.Save.Spirits[i].SpiritID == req.SpiritID {
			acc.Save.Spirits[i].OpeningSkillID = req.OpeningSkillID
			acc.Save.Spirits[i].Passive1ID = req.Passive1ID
			acc.Save.Spirits[i].Passive2ID = req.Passive2ID
			acc.Save.Version++
			acc.Save.UpdatedAtUnix = time.Now().Unix()
			s.saveToDiskLocked()
			writeJSON(w, http.StatusOK, cloneSave(acc.Save))
			return
		}
	}
	writeErr(w, http.StatusNotFound, "spirit not found")
}

func (s *Server) handleSpirits(w http.ResponseWriter, r *http.Request) {
	acc := s.authPlayer(r)
	if acc == nil {
		writeErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	s.mu.RLock()
	save := cloneSave(acc.Save)
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, map[string]any{
		"catalog":      LaunchSpirits,
		"progress":     save.Spirits,
		"spiritShards": save.SpiritShards,
		"zeroGacha":    true,
	})
}

func (s *Server) handleSpiritUpgrade(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	acc := s.authPlayer(r)
	if acc == nil {
		writeErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req struct {
		SpiritID string `json:"spiritId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range acc.Save.Spirits {
		if acc.Save.Spirits[i].SpiritID == req.SpiritID {
			cost := 40 + acc.Save.Spirits[i].Level*15
			if acc.Save.SpiritShards < cost {
				writeErr(w, http.StatusBadRequest, fmt.Sprintf("not enough spiritShards (need %d, have %d)", cost, acc.Save.SpiritShards))
				return
			}
			acc.Save.SpiritShards -= cost
			acc.Save.Spirits[i].Level++
			acc.Save.Version++
			acc.Save.UpdatedAtUnix = time.Now().Unix()
			s.saveToDiskLocked()
			writeJSON(w, http.StatusOK, cloneSave(acc.Save))
			return
		}
	}
	writeErr(w, http.StatusNotFound, "spirit not found")
}

func (s *Server) handleShopCatalog(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"policy":    DefaultFairPlayPolicy(),
		"items":     FairShopCatalog,
		"passTiers": NeverExpirePassTiers,
	})
}

func (s *Server) handleShopPurchase(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	acc := s.authPlayer(r)
	if acc == nil {
		writeErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req struct {
		ItemID string `json:"itemId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	item, ok := FindShopItem(req.ItemID)
	if !ok {
		writeErr(w, http.StatusNotFound, "shop item not found")
		return
	}
	// Hard runtime guard: zero P2W and zero gacha
	if item.CombatBonus != 0 || item.IsGacha {
		writeErr(w, http.StatusForbidden, "item violates zero Pay-to-Win policy")
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if containsString(acc.Save.OwnedCosmetics, item.ID) {
		writeJSON(w, http.StatusOK, map[string]any{
			"purchased": false,
			"alreadyOwned": true,
			"item":      item,
			"save":      cloneSave(acc.Save),
		})
		return
	}
	if item.PriceCoins > 0 {
		if acc.Save.CosmeticCoins < item.PriceCoins {
			writeErr(w, http.StatusBadRequest, fmt.Sprintf("insufficient cosmeticCoins (need %d, have %d)", item.PriceCoins, acc.Save.CosmeticCoins))
			return
		}
		acc.Save.CosmeticCoins -= item.PriceCoins
	}
	acc.Save.OwnedCosmetics = append(acc.Save.OwnedCosmetics, item.ID)
	switch item.Category {
	case "ad_free_card":
		acc.Save.AdFreeOwned = true
	case "pass":
		acc.Save.PassOwned = true
	case "room_theme":
		acc.Save.EquippedRoomThemeID = item.ID
	case "skin":
		acc.Save.EquippedSkinID = item.ID
	case "emote_pack":
		acc.Save.EquippedEmotePackID = item.ID
	}
	acc.Save.Version++
	acc.Save.UpdatedAtUnix = time.Now().Unix()
	s.saveToDiskLocked()
	writeJSON(w, http.StatusOK, map[string]any{
		"purchased":   true,
		"combatBonus": 0,
		"item":        item,
		"save":        cloneSave(acc.Save),
	})
}

func (s *Server) handleShopEquip(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	acc := s.authPlayer(r)
	if acc == nil {
		writeErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req struct {
		ItemID string `json:"itemId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	item, ok := FindShopItem(req.ItemID)
	if !ok {
		writeErr(w, http.StatusNotFound, "item not found")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !containsString(acc.Save.OwnedCosmetics, item.ID) {
		writeErr(w, http.StatusForbidden, "item not owned")
		return
	}
	switch item.Category {
	case "room_theme":
		acc.Save.EquippedRoomThemeID = item.ID
	case "skin":
		acc.Save.EquippedSkinID = item.ID
	case "emote_pack":
		acc.Save.EquippedEmotePackID = item.ID
	}
	acc.Save.Version++
	acc.Save.UpdatedAtUnix = time.Now().Unix()
	s.saveToDiskLocked()
	writeJSON(w, http.StatusOK, cloneSave(acc.Save))
}

func (s *Server) handleShopGift(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	sender := s.authPlayer(r)
	if sender == nil {
		writeErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req struct {
		TargetPlayerID string `json:"targetPlayerId"`
		ItemID         string `json:"itemId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	item, ok := FindShopItem(req.ItemID)
	if !ok || !item.Giftable || item.CombatBonus != 0 {
		writeErr(w, http.StatusBadRequest, "item is not giftable or violates zero P2W")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	recipient, ok := s.players[req.TargetPlayerID]
	if !ok {
		writeErr(w, http.StatusNotFound, "recipient not found")
		return
	}
	if sender.Save.CosmeticCoins < item.PriceCoins {
		writeErr(w, http.StatusBadRequest, "insufficient cosmeticCoins for gift")
		return
	}
	sender.Save.CosmeticCoins -= item.PriceCoins
	if !containsString(recipient.Save.OwnedCosmetics, item.ID) {
		recipient.Save.OwnedCosmetics = append(recipient.Save.OwnedCosmetics, item.ID)
		recipient.Save.Version++
	}
	sender.Save.Version++
	s.saveToDiskLocked()
	writeJSON(w, http.StatusOK, map[string]any{
		"gifted":         true,
		"itemId":         item.ID,
		"targetPlayerId": recipient.PlayerID,
		"combatBonus":    0,
		"senderCoins":    sender.Save.CosmeticCoins,
	})
}

func (s *Server) handleRewardedAd(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	acc := s.authPlayer(r)
	if acc == nil {
		writeErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req struct {
		VoluntaryOptIn bool `json:"voluntaryOptIn"`
		AdCompleted    bool `json:"adCompleted"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if !req.VoluntaryOptIn {
		writeErr(w, http.StatusBadRequest, "forced ads forbidden: voluntaryOptIn must be true")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	skippedByCard := acc.Save.AdFreeOwned
	if !skippedByCard && !req.AdCompleted {
		writeErr(w, http.StatusBadRequest, "watch voluntary rewarded ad or buy card_permanent_ad_free")
		return
	}
	acc.Save.CosmeticCoins += 30
	acc.Save.SpiritShards += 25
	acc.Save.Version++
	acc.Save.UpdatedAtUnix = time.Now().Unix()
	s.saveToDiskLocked()
	writeJSON(w, http.StatusOK, map[string]any{
		"granted":       true,
		"skippedByCard": skippedByCard,
		"rewardCoins":   30,
		"rewardShards":  25,
		"combatBonus":   0,
		"save":          cloneSave(acc.Save),
	})
}

func (s *Server) handlePassStatus(w http.ResponseWriter, r *http.Request) {
	acc := s.authPlayer(r)
	if acc == nil {
		writeErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	s.mu.RLock()
	save := cloneSave(acc.Save)
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, map[string]any{
		"passId":       "pass_spring_journey",
		"neverExpires": true,
		"seasonReset":  false,
		"owned":        save.PassOwned,
		"xp":           save.PassXP,
		"claimedTier":  save.PassClaimedTier,
		"tiers":        NeverExpirePassTiers,
	})
}

func (s *Server) handlePassClaim(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	acc := s.authPlayer(r)
	if acc == nil {
		writeErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req struct {
		Tier int `json:"tier"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !acc.Save.PassOwned {
		writeErr(w, http.StatusForbidden, "purchase pass_spring_journey first")
		return
	}
	expectedTier := acc.Save.PassClaimedTier + 1
	if req.Tier != expectedTier {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("must claim tiers sequentially: expected tier %d, got %d", expectedTier, req.Tier))
		return
	}
	var tierDef *PassTier
	for i := range NeverExpirePassTiers {
		if NeverExpirePassTiers[i].Tier == req.Tier {
			tierDef = &NeverExpirePassTiers[i]
			break
		}
	}
	if tierDef == nil {
		writeErr(w, http.StatusNotFound, "tier not found")
		return
	}
	if acc.Save.PassXP < tierDef.RequiredXP {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("insufficient pass XP (need %d, have %d)", tierDef.RequiredXP, acc.Save.PassXP))
		return
	}
	acc.Save.PassClaimedTier = tierDef.Tier
	acc.Save.CosmeticCoins += tierDef.RewardCoins
	if tierDef.RewardItemID != "" && !containsString(acc.Save.OwnedCosmetics, tierDef.RewardItemID) {
		acc.Save.OwnedCosmetics = append(acc.Save.OwnedCosmetics, tierDef.RewardItemID)
	}
	acc.Save.Version++
	acc.Save.UpdatedAtUnix = time.Now().Unix()
	s.saveToDiskLocked()
	writeJSON(w, http.StatusOK, map[string]any{
		"claimedTier":  tierDef.Tier,
		"rewardItemId": tierDef.RewardItemID,
		"rewardCoins":  tierDef.RewardCoins,
		"neverExpires": true,
		"combatBonus":  0,
		"save":         cloneSave(acc.Save),
	})
}

// handlePassClaimOverflow awards retroactive cosmetic coins for PassXP earned past max tier (zero FOMO).
func (s *Server) handlePassClaimOverflow(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	acc := s.authPlayer(r)
	if acc == nil {
		writeErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !acc.Save.PassOwned || acc.Save.PassClaimedTier < PassMaxTier {
		writeErr(w, http.StatusBadRequest, "complete tiers 1..4 of the never-expiring pass first")
		return
	}
	availableSteps := (acc.Save.PassXP - PassFinalTierRequiredXP) / PassOverflowStepXP
	if availableSteps <= acc.Save.PassOverflowClaimed {
		writeErr(w, http.StatusBadRequest, "no overflow catch-up steps available yet")
		return
	}
	claimSteps := availableSteps - acc.Save.PassOverflowClaimed
	acc.Save.PassOverflowClaimed = availableSteps
	rewardCoins := claimSteps * PassOverflowRewardCoins
	acc.Save.CosmeticCoins += rewardCoins
	acc.Save.Version++
	acc.Save.UpdatedAtUnix = time.Now().Unix()
	s.saveToDiskLocked()
	writeJSON(w, http.StatusOK, map[string]any{
		"claimedSteps": claimSteps,
		"rewardCoins":  rewardCoins,
		"neverExpires": true,
		"combatBonus":  0,
		"save":         cloneSave(acc.Save),
	})
}

func (s *Server) handleAchievements(w http.ResponseWriter, r *http.Request) {
	acc := s.authPlayer(r)
	if acc == nil {
		writeErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	s.mu.RLock()
	unlocked := append([]string(nil), acc.Save.UnlockedAchievements...)
	s.mu.RUnlock()
	if unlocked == nil {
		unlocked = make([]string, 0)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"catalog":  AchievementCatalog,
		"unlocked": unlocked,
	})
}

func (s *Server) handleRoomsRoot(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.mu.RLock()
		list := make([]CoopRoom, 0, len(s.rooms))
		for _, rm := range s.rooms {
			if rm.Status == "waiting" {
				list = append(list, cloneRoom(rm))
			}
		}
		s.mu.RUnlock()
		writeJSON(w, http.StatusOK, map[string]any{"rooms": list})

	case http.MethodPost:
		acc := s.authPlayer(r)
		if acc == nil {
			writeErr(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		var req struct {
			RegionID        string   `json:"regionId"`
			DurationMinutes int      `json:"durationMinutes"`
			FormationID     string   `json:"formationId"`
			Affixes         []string `json:"affixes"`
			SpiritID        string   `json:"spiritId"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid JSON")
			return
		}
		if req.RegionID == "" {
			req.RegionID = "huliyun"
		}
		if req.DurationMinutes != 3 && req.DurationMinutes != 6 && req.DurationMinutes != 12 {
			req.DurationMinutes = 6
		}
		affixes := make([]string, 0, len(req.Affixes))
		for _, a := range req.Affixes {
			if a == "swift_tide" || a == "twin_boss" || a == "endless" {
				affixes = append(affixes, a)
			}
		}

		s.mu.Lock()
		code := s.nextRoomCodeLocked()
		spiritID := req.SpiritID
		if spiritID == "" {
			spiritID = acc.Save.EquippedSpiritID
		}
		weekly := CurrentWeeklyWuXing(time.Now())
		formation := FindFormationMeta(req.FormationID)
		rm := &CoopRoom{
			RoomCode:        code,
			HostPlayerID:    acc.PlayerID,
			RegionID:        req.RegionID,
			DurationMinutes: req.DurationMinutes,
			FormationID:     formation.ID,
			WeeklyAffixID:   weekly.ID,
			WeeklyAffixName: weekly.Name,
			Affixes:         affixes,
			Status:          "waiting",
			Members:         []RoomMember{memberFromAccount(acc, spiritID, true)},
			tickets:         make(map[string]string),
		}
		recomputeSharedVisualLocked(rm)
		s.rooms[code] = rm
		out := cloneRoom(rm)
		s.mu.Unlock()
		writeJSON(w, http.StatusCreated, out)

	default:
		writeErr(w, http.StatusMethodNotAllowed, "GET or POST required")
	}
}

func (s *Server) handleRoomAction(w http.ResponseWriter, r *http.Request) {
	acc := s.authPlayer(r)
	if acc == nil {
		writeErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	trimmed := strings.TrimPrefix(r.URL.Path, "/api/rooms/")
	parts := strings.Split(trimmed, "/")
	if len(parts) == 1 && r.Method == http.MethodGet {
		s.mu.RLock()
		rm, ok := s.rooms[parts[0]]
		if !ok {
			s.mu.RUnlock()
			writeErr(w, http.StatusNotFound, "room not found")
			return
		}
		out := cloneRoom(rm)
		s.mu.RUnlock()
		writeJSON(w, http.StatusOK, out)
		return
	}
	if len(parts) != 2 || r.Method != http.MethodPost {
		writeErr(w, http.StatusBadRequest, "invalid room route")
		return
	}
	code, action := parts[0], parts[1]

	switch action {
	case "join":
		var req struct {
			SpiritID string `json:"spiritId"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		s.mu.Lock()
		rm, ok := s.rooms[code]
		if !ok {
			s.mu.Unlock()
			writeErr(w, http.StatusNotFound, "room not found")
			return
		}
		if rm.Status != "waiting" {
			s.mu.Unlock()
			writeErr(w, http.StatusConflict, "room already in battle")
			return
		}
		already := false
		for _, m := range rm.Members {
			if m.PlayerID == acc.PlayerID {
				already = true
				break
			}
		}
		if !already {
			if len(rm.Members) >= MaxPlayersPerRoom {
				s.mu.Unlock()
				writeErr(w, http.StatusConflict, fmt.Sprintf("room full (max %d players)", MaxPlayersPerRoom))
				return
			}
			sp := req.SpiritID
			if sp == "" {
				sp = acc.Save.EquippedSpiritID
			}
			rm.Members = append(rm.Members, memberFromAccount(acc, sp, true))
			s.cancelMatchForRoomLocked(code)
		}
		recomputeSharedVisualLocked(rm)
		out := cloneRoom(rm)
		s.mu.Unlock()
		writeJSON(w, http.StatusOK, out)

	case "select-spirit":
		var req struct {
			SpiritID string `json:"spiritId"`
			Ready    bool   `json:"ready"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid JSON")
			return
		}
		s.mu.Lock()
		rm, ok := s.rooms[code]
		if !ok {
			s.mu.Unlock()
			writeErr(w, http.StatusNotFound, "room not found")
			return
		}
		for i := range rm.Members {
			if rm.Members[i].PlayerID == acc.PlayerID {
				if req.SpiritID != "" {
					updated := memberFromAccount(acc, req.SpiritID, req.Ready)
					rm.Members[i] = updated
				} else {
					rm.Members[i].Ready = req.Ready
				}
				s.cancelMatchForRoomLocked(code)
				break
			}
		}
		recomputeSharedVisualLocked(rm)
		out := cloneRoom(rm)
		s.mu.Unlock()
		writeJSON(w, http.StatusOK, out)

	case "start":
		s.handleStartBattle(w, acc, code)

	case "reconnect-ticket":
		s.handleReconnectTicket(w, acc, code)

	default:
		writeErr(w, http.StatusNotFound, "unknown room action")
	}
}

func (s *Server) handleStartBattle(w http.ResponseWriter, acc *PlayerAccount, code string) {
	s.mu.Lock()
	rm, ok := s.rooms[code]
	if !ok {
		s.mu.Unlock()
		writeErr(w, http.StatusNotFound, "room not found")
		return
	}
	if rm.HostPlayerID != acc.PlayerID {
		s.mu.Unlock()
		writeErr(w, http.StatusForbidden, "only host can start battle")
		return
	}
	if rm.Status == "in_battle" {
		ticket := rm.tickets[acc.PlayerID]
		battleID := rm.BattleID
		roomSnap := cloneRoom(rm)
		s.mu.Unlock()
		writeJSON(w, http.StatusOK, map[string]any{
			"battleId":    battleID,
			"battleWsUrl": fmt.Sprintf("%s/ws?battleId=%s&playerId=%s&ticket=%s", s.cfg.BattleWsBaseURL, battleID, acc.PlayerID, ticket),
			"ticket":      ticket,
			"room":        roomSnap,
		})
		return
	}
	recomputeSharedVisualLocked(rm)
	s.cancelMatchForRoomLocked(code)
	s.mu.Unlock()

	battleID, wsPath, granted, err := s.createBattleOnServer(rm)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}

	s.mu.Lock()
	rm.Status = "in_battle"
	rm.BattleID = battleID
	for _, t := range granted {
		rm.tickets[t.PlayerID] = t.Ticket
	}
	callerTicket := rm.tickets[acc.PlayerID]
	roomSnap := cloneRoom(rm)
	s.mu.Unlock()

	writeJSON(w, http.StatusOK, map[string]any{
		"battleId":    battleID,
		"battleWsUrl": fmt.Sprintf("%s%s?battleId=%s&playerId=%s&ticket=%s", s.cfg.BattleWsBaseURL, wsPath, battleID, acc.PlayerID, callerTicket),
		"ticket":      callerTicket,
		"tickets":     granted,
		"room":        roomSnap,
	})
}

type battleTicketGrant struct {
	PlayerID string `json:"playerId"`
	Ticket   string `json:"ticket"`
}

func (s *Server) createBattleOnServer(rm *CoopRoom) (string, string, []battleTicketGrant, error) {
	s.mu.RLock()
	type seed struct {
		PlayerID       string `json:"playerId"`
		Nickname       string `json:"nickname"`
		SpiritID       string `json:"spiritId"`
		SpiritLevel    int    `json:"spiritLevel"`
		OpeningSkillID string `json:"openingSkillId"`
		Passive1ID     string `json:"passive1Id"`
		Passive2ID     string `json:"passive2Id"`
		EquippedSkinID string `json:"equippedSkinId"`
		EmotePackID    string `json:"emotePackId"`
		IsAI           bool   `json:"isAi"`
	}
	seeds := make([]seed, 0, len(rm.Members))
	for _, m := range rm.Members {
		seeds = append(seeds, seed{
			PlayerID:       m.PlayerID,
			Nickname:       m.Nickname,
			SpiritID:       m.SpiritID,
			SpiritLevel:    m.SpiritLevel,
			OpeningSkillID: m.OpeningSkillID,
			Passive1ID:     m.Passive1ID,
			Passive2ID:     m.Passive2ID,
			EquippedSkinID: m.EquippedSkinID,
			EmotePackID:    m.EquippedEmotePackID,
			IsAI:           m.IsAI,
		})
	}
	reqPayload := map[string]any{
		"roomCode":          rm.RoomCode,
		"regionId":          rm.RegionID,
		"durationMinutes":   rm.DurationMinutes,
		"formationId":       rm.FormationID,
		"weeklyAffixId":     rm.WeeklyAffixID,
		"affixes":           rm.Affixes,
		"sharedVisualTheme": rm.SharedVisualTheme,
		"sharedVisualOwner": rm.SharedVisualOwner,
		"players":           seeds,
	}
	s.mu.RUnlock()

	rawBody, _ := json.Marshal(reqPayload)
	httpReq, err := http.NewRequest(http.MethodPost, strings.TrimRight(s.cfg.BattleServerURL, "/")+"/internal/rooms", bytes.NewReader(rawBody))
	if err != nil {
		return "", "", nil, fmt.Errorf("build battle request failed")
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-Huli-Secret", s.cfg.SharedSecret)
	resp, err := s.httpCli.Do(httpReq)
	if err != nil {
		return "", "", nil, fmt.Errorf("battle server unreachable: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", "", nil, fmt.Errorf("battle server returned %d", resp.StatusCode)
	}
	var battleResp struct {
		BattleID string              `json:"battleId"`
		WsPath   string              `json:"wsPath"`
		Tickets  []battleTicketGrant `json:"tickets"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&battleResp); err != nil {
		return "", "", nil, fmt.Errorf("decode battle server response failed")
	}
	return battleResp.BattleID, battleResp.WsPath, battleResp.Tickets, nil
}

func (s *Server) handleReconnectTicket(w http.ResponseWriter, acc *PlayerAccount, code string) {
	s.mu.RLock()
	rm, ok := s.rooms[code]
	if !ok || rm.BattleID == "" {
		s.mu.RUnlock()
		writeErr(w, http.StatusNotFound, "active battle not found for room")
		return
	}
	battleID := rm.BattleID
	inRoom := false
	for _, m := range rm.Members {
		if m.PlayerID == acc.PlayerID {
			inRoom = true
			break
		}
	}
	s.mu.RUnlock()
	if !inRoom {
		writeErr(w, http.StatusForbidden, "player not in room")
		return
	}

	rawBody, _ := json.Marshal(map[string]string{"playerId": acc.PlayerID})
	url := strings.TrimRight(s.cfg.BattleServerURL, "/") + "/internal/rooms/" + battleID + "/ticket"
	httpReq, _ := http.NewRequest(http.MethodPost, url, bytes.NewReader(rawBody))
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-Huli-Secret", s.cfg.SharedSecret)
	resp, err := s.httpCli.Do(httpReq)
	if err != nil {
		writeErr(w, http.StatusBadGateway, "battle server unreachable: "+err.Error())
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		writeErr(w, http.StatusBadGateway, fmt.Sprintf("battle ticket reissue failed: %d", resp.StatusCode))
		return
	}
	var ticketResp struct {
		BattleID string `json:"battleId"`
		PlayerID string `json:"playerId"`
		Ticket   string `json:"ticket"`
		WsPath   string `json:"wsPath"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&ticketResp); err != nil {
		writeErr(w, http.StatusBadGateway, "decode reconnect ticket failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"battleId":    ticketResp.BattleID,
		"playerId":    ticketResp.PlayerID,
		"ticket":      ticketResp.Ticket,
		"battleWsUrl": fmt.Sprintf("%s%s?battleId=%s&playerId=%s&ticket=%s", s.cfg.BattleWsBaseURL, ticketResp.WsPath, ticketResp.BattleID, ticketResp.PlayerID, ticketResp.Ticket),
	})
}

func (s *Server) handleSettlementCallback(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	if !hmac.Equal([]byte(r.Header.Get("X-Huli-Secret")), []byte(s.cfg.SharedSecret)) {
		writeErr(w, http.StatusUnauthorized, "invalid internal secret")
		return
	}
	var payload struct {
		BattleID          string `json:"battleId"`
		RoomCode          string `json:"roomCode"`
		RegionID          string `json:"regionId"`
		Result            string `json:"result"`
		WavesCleared      int    `json:"wavesCleared"`
		EndlessMode       bool   `json:"endlessMode"`
		BossDefeated      bool   `json:"bossDefeated"`
		NoDownClear       bool   `json:"noDownClear"`
		SharedVisualTheme string `json:"sharedVisualTheme"`
		VisualCombatBonus int    `json:"visualCombatBonus"`
		MvpPlayerID       string `json:"mvpPlayerId"`
		SpiritShards      int    `json:"spiritShards"`
		CosmeticCoins     int    `json:"cosmeticCoins"`
		PassXP            int    `json:"passXp"`
		Players           []struct {
			PlayerID string `json:"playerId"`
		} `json:"players"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if payload.VisualCombatBonus != 0 {
		writeErr(w, http.StatusBadRequest, "visualCombatBonus must be 0")
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.settled[payload.BattleID] {
		writeJSON(w, http.StatusOK, map[string]any{"status": "already_settled", "battleId": payload.BattleID})
		return
	}
	s.settled[payload.BattleID] = true

	if rm, ok := s.rooms[payload.RoomCode]; ok {
		rm.Status = "finished"
	}

	updatedPlayers := make([]string, 0, len(payload.Players))
	for _, p := range payload.Players {
		acc, ok := s.players[p.PlayerID]
		if !ok {
			continue
		}
		acc.Save.SpiritShards += payload.SpiritShards
		acc.Save.CosmeticCoins += payload.CosmeticCoins
		acc.Save.PassXP += payload.PassXP
		acc.Save.BattlesCompleted++

		// Auto-unlock fair achievements
		if payload.Result == "victory" || payload.Result == "extracted" {
			unlockAchievement(&acc.Save, "first_coop_win")
		}
		if payload.SharedVisualTheme != "" {
			unlockAchievement(&acc.Save, "spring_shared_party")
		}
		if payload.BossDefeated {
			unlockAchievement(&acc.Save, "boss_mozhao_slayer")
		}
		if payload.EndlessMode && payload.WavesCleared >= 3 {
			unlockAchievement(&acc.Save, "endless_survivor")
		}
		if payload.NoDownClear {
			unlockAchievement(&acc.Save, "no_down_clear")
		}

		acc.Save.Version++
		acc.Save.UpdatedAtUnix = time.Now().Unix()
		updatedPlayers = append(updatedPlayers, acc.PlayerID)
	}
	s.saveToDiskLocked()
	writeJSON(w, http.StatusOK, map[string]any{
		"status":         "settled",
		"battleId":       payload.BattleID,
		"updatedPlayers": updatedPlayers,
	})
}

func unlockAchievement(save *CloudSave, id string) {
	if containsString(save.UnlockedAchievements, id) {
		return
	}
	save.UnlockedAchievements = append(save.UnlockedAchievements, id)
	for _, a := range AchievementCatalog {
		if a.ID == id {
			save.CosmeticCoins += a.RewardCoins
			break
		}
	}
}

func recomputeSharedVisualLocked(rm *CoopRoom) {
	rm.SharedVisualTheme = ""
	rm.SharedVisualOwner = ""
	rm.VisualCombatBonus = 0
	for _, m := range rm.Members {
		if m.EquippedRoomThemeID != "" {
			rm.SharedVisualTheme = m.EquippedRoomThemeID
			rm.SharedVisualOwner = m.PlayerID
			return
		}
	}
}

func memberFromAccount(acc *PlayerAccount, spiritID string, ready bool) RoomMember {
	if spiritID == "" {
		spiritID = "char_001"
	}
	spProg := spiritProgressOf(acc.Save, spiritID)
	return RoomMember{
		PlayerID:            acc.PlayerID,
		Nickname:            acc.Nickname,
		SpiritID:            spiritID,
		SpiritLevel:         spProg.Level,
		OpeningSkillID:      spProg.OpeningSkillID,
		Passive1ID:          spProg.Passive1ID,
		Passive2ID:          spProg.Passive2ID,
		EquippedSkinID:      acc.Save.EquippedSkinID,
		EquippedRoomThemeID: acc.Save.EquippedRoomThemeID,
		EquippedEmotePackID: acc.Save.EquippedEmotePackID,
		Ready:               ready,
	}
}

func spiritProgressOf(save CloudSave, spiritID string) SpiritProgress {
	meta := FindSpiritMeta(spiritID)
	for _, sp := range save.Spirits {
		if sp.SpiritID == spiritID {
			if sp.OpeningSkillID == "" {
				sp.OpeningSkillID = meta.DefaultOpening
			}
			if sp.Passive1ID == "" {
				sp.Passive1ID = meta.DefaultPassive1
			}
			if sp.Passive2ID == "" {
				sp.Passive2ID = meta.DefaultPassive2
			}
			return sp
		}
	}
	return SpiritProgress{
		SpiritID:       meta.ID,
		Level:          1,
		OpeningSkillID: meta.DefaultOpening,
		Passive1ID:     meta.DefaultPassive1,
		Passive2ID:     meta.DefaultPassive2,
	}
}

func defaultCloudSave() CloudSave {
	spirits := make([]SpiritProgress, 0, len(LaunchSpirits))
	for _, s := range LaunchSpirits {
		spirits = append(spirits, SpiritProgress{
			SpiritID:       s.ID,
			Level:          1,
			SigilSlot1:     "sigil_round",
			SigilSlot2:     "sigil_square",
			OpeningSkillID: s.DefaultOpening,
			Passive1ID:     s.DefaultPassive1,
			Passive2ID:     s.DefaultPassive2,
		})
	}
	return CloudSave{
		Version:              1,
		UpdatedAtUnix:        time.Now().Unix(),
		SpiritShards:         120,
		CosmeticCoins:        300, // Starter welcome coins so players can experience pure-cosmetic shop immediately
		EquippedSpiritID:     "char_001",
		OwnedCosmetics:       make([]string, 0),
		UnlockedAchievements: make([]string, 0),
		Spirits:              spirits,
	}
}

func cloneSave(in CloudSave) CloudSave {
	out := in
	out.OwnedCosmetics = append([]string{}, in.OwnedCosmetics...)
	if out.OwnedCosmetics == nil {
		out.OwnedCosmetics = make([]string, 0)
	}
	out.UnlockedAchievements = append([]string{}, in.UnlockedAchievements...)
	if out.UnlockedAchievements == nil {
		out.UnlockedAchievements = make([]string, 0)
	}
	out.Spirits = append([]SpiritProgress{}, in.Spirits...)
	if out.Spirits == nil {
		out.Spirits = make([]SpiritProgress, 0)
	}
	for i := range out.Spirits {
		meta := FindSpiritMeta(out.Spirits[i].SpiritID)
		if out.Spirits[i].OpeningSkillID == "" {
			out.Spirits[i].OpeningSkillID = meta.DefaultOpening
		}
		if out.Spirits[i].Passive1ID == "" {
			out.Spirits[i].Passive1ID = meta.DefaultPassive1
		}
		if out.Spirits[i].Passive2ID == "" {
			out.Spirits[i].Passive2ID = meta.DefaultPassive2
		}
	}
	return out
}

func cloneRoom(in *CoopRoom) CoopRoom {
	out := *in
	out.Affixes = append([]string{}, in.Affixes...)
	if out.Affixes == nil {
		out.Affixes = make([]string, 0)
	}
	out.Members = append([]RoomMember{}, in.Members...)
	if out.Members == nil {
		out.Members = make([]RoomMember, 0)
	}
	out.tickets = nil
	return out
}

func (s *Server) authPlayer(r *http.Request) *PlayerAccount {
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	tok := strings.TrimPrefix(auth, "Bearer ")
	if tok == "" {
		tok = r.URL.Query().Get("token")
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	pid, ok := s.tokens[tok]
	if !ok {
		return nil
	}
	return s.players[pid]
}

func (s *Server) nextRoomCodeLocked() string {
	for i := 0; i < 64; i++ {
		n, _ := rand.Int(rand.Reader, big.NewInt(900000))
		code := fmt.Sprintf("%06d", 100000+n.Int64())
		if _, exists := s.rooms[code]; !exists {
			return code
		}
	}
	return fmt.Sprintf("%06d", time.Now().Unix()%900000+100000)
}

func (s *Server) loadFromDisk() {
	if s.cfg.DataFile == "" {
		return
	}
	raw, err := os.ReadFile(s.cfg.DataFile)
	if err != nil {
		return
	}
	var dump struct {
		Players map[string]*PlayerAccount `json:"players"`
	}
	if json.Unmarshal(raw, &dump) == nil && dump.Players != nil {
		s.players = dump.Players
		for _, p := range s.players {
			if p.Token != "" {
				s.tokens[p.Token] = p.PlayerID
			}
		}
	}
}

func (s *Server) saveToDiskLocked() {
	if s.cfg.DataFile == "" {
		return
	}
	dump := map[string]any{"players": s.players}
	if b, err := json.MarshalIndent(dump, "", "  "); err == nil {
		_ = os.WriteFile(s.cfg.DataFile, b, 0600)
	}
}

func containsString(list []string, target string) bool {
	for _, s := range list {
		if s == target {
			return true
		}
	}
	return false
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// SignPayload creates an HMAC-SHA256 hex signature (helper for cross-service integrity).
func SignPayload(secret string, payload []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil))
}
