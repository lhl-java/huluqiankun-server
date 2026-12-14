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
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	MaxPlayersPerRoom         = 5
	DefaultMatchTargetSize    = 4
	MaxSettledInMemory        = 8192
	MaxBattleRecordsInMemory  = 4096
	MaxRoomsInMemory          = 512
	MaxMatchTicketsInMemory   = 2048
)

type ServerConfig struct {
	BattleServerURL       string
	BattleWsBaseURL       string
	SharedSecret          string
	DataFile              string
	StorageDriver         string // json (default) | sqlite | postgres | mysql
	StorageDSN            string
	ProductionMode        bool
	RequirePaymentReceipt bool
	RequireAuthTicket     bool
	DisallowQueryToken    bool
	HTTPRatePerSec        float64
	HTTPRateBurst         float64
	ChannelSDK            ChannelSDKConfig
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
	Version                  int                  `json:"version"`
	UpdatedAtUnix            int64                `json:"updatedAtUnix"`
	SpiritShards             int                  `json:"spiritShards"`
	CosmeticCoins            int                  `json:"cosmeticCoins"`
	SpiritJades              int                  `json:"spiritJades"` // Official real-currency Spirit Jades (1 CNY = 10 jades, isolated from free coins!)
	PassOwned                bool                 `json:"passOwned"`
	PassXP                   int                  `json:"passXp"`
	PassClaimedTier          int                  `json:"passClaimedTier"`
	PassOverflowClaimed      int                  `json:"passOverflowClaimed"`
	ActivePassID             string               `json:"activePassId"`
	PassVolumes              []PassVolumeProgress `json:"passVolumes"`
	AdFreeOwned              bool                 `json:"adFreeOwned"`
	EquippedSpiritID         string               `json:"equippedSpiritId"`
	EquippedSkinID           string               `json:"equippedSkinId"`
	EquippedCompanionPetID   string               `json:"equippedCompanionPetId"` // 0-value visual companion pet (free default pet_cloud_gourd)
	EquippedDropSkinID       string               `json:"equippedDropSkinId"`
	EquippedRoomThemeID      string               `json:"equippedRoomThemeId"`
	EquippedEmotePackID      string               `json:"equippedEmotePackId"`
	EquippedFormationSigilID string               `json:"equippedFormationSigilId"`
	EquippedShareCardSkinID  string               `json:"equippedShareCardSkinId"`
	EquippedDamageSkinID     string               `json:"equippedDamageSkinId"`
	FortunePoints            int                  `json:"fortunePoints"` // Permanent never-resetting celebration fortune points
	CheerReceived            int                  `json:"cheerReceived"` // Cumulative teammate cheers on celebrations
	CelebrationFireworks     int                  `json:"celebrationFireworks"`
	FireworkStock            map[string]int       `json:"fireworkStock"`
	ExtraLoadoutSlots        int                  `json:"extraLoadoutSlots"` // Buy-once permanent extra loadout slots (0..4; total 2..6)
	LoadoutPresets           []LoadoutPreset      `json:"loadoutPresets"`
	ExtraReplaySlots         int                  `json:"extraReplaySlots"` // Buy-once permanent extra favorite replay slots (0..20; total 5..25)
	RecentReplays            []BattleHighlight    `json:"recentReplays"`
	FavoriteReplays          []BattleHighlight    `json:"favoriteReplays"`
	OwnedCosmetics           []string             `json:"ownedCosmetics"`
	UsedFreeTrials           []string             `json:"usedFreeTrials"`
	ActiveTrials             []CosmeticTrial      `json:"activeTrials"`
	WeeklyKey                 int                  `json:"weeklyKey"`
	WeeklyAdClaims            int                  `json:"weeklyAdClaims"`
	WeeklyTrialAdClaims       int                  `json:"weeklyTrialAdClaims"`
	WeeklyPrivilegeTrialsUsed int                  `json:"weeklyPrivilegeTrialsUsed"`
	WeeklyCelebrationCoins    int                  `json:"weeklyCelebrationCoins"`
	SpectateChatDisabled      bool                 `json:"spectateChatDisabled"`
	LightPrivilegeExpiresAt   int64                `json:"lightPrivilegeExpiresAt"`
	PuzzlesCleared            int                  `json:"puzzlesCleared"`
	PuzzleHonorTitle          string               `json:"puzzleHonorTitle"`
	UnlockedAchievements      []string             `json:"unlockedAchievements"`
	Spirits                  []SpiritProgress     `json:"spirits"`
	BattlesCompleted         int                  `json:"battlesCompleted"`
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
	CompanionPetID      string `json:"companionPetId"`
	EquippedRoomThemeID string `json:"equippedRoomThemeId"`
	EquippedEmotePackID string `json:"equippedEmotePackId"`
	FormationSigilID    string `json:"formationSigilId"`
	DamageSkinID        string `json:"damageSkinId"`
	AIStance            string `json:"aiStance"` // balanced, aggressive, defensive
	AdFreeOwned         bool   `json:"adFreeOwned"`
	Ready               bool   `json:"ready"`
	IsAI                bool   `json:"isAi"`
}

type CoopRoom struct {
	RoomCode          string            `json:"roomCode"`
	HostPlayerID      string            `json:"hostPlayerId"`
	RegionID          string            `json:"regionId"`
	DurationMinutes   int               `json:"durationMinutes"`
	FormationID       string            `json:"formationId"`
	WeeklyAffixID     string            `json:"weeklyAffixId"`
	WeeklyAffixName   string            `json:"weeklyAffixName"`
	VowMask           int               `json:"vowMask"`
	ChallengeCardID   string             `json:"challengeCardId"`
	AllowSpectateChat bool               `json:"allowSpectateChat"`
	CustomTemplate    *CustomPveTemplate `json:"customTemplate,omitempty"`
	Affixes           []string           `json:"affixes"`
	Status            string            `json:"status"` // waiting, in_battle, finished
	BattleID          string            `json:"battleId"`
	SharedVisualTheme string            `json:"sharedVisualTheme"`
	SharedVisualOwner string            `json:"sharedVisualOwner"`
	VisualCombatBonus int               `json:"visualCombatBonus"` // ALWAYS 0
	Members           []RoomMember      `json:"members"`
	Celebrations      []RoomCelebration `json:"celebrations"`
	tickets           map[string]string
}

type Server struct {
	cfg               ServerConfig
	mu                sync.RWMutex
	players           map[string]*PlayerAccount
	tokens            map[string]string // token -> playerID
	rooms             map[string]*CoopRoom
	settled           map[string]bool
	settledOrder      []string
	matchTickets      map[string]*MatchTicket
	matchOrder        []string
	battleRecords     map[string]BattleWinRecord
	battleRecordOrder []string
	challengeCards    map[string]*ChallengeCard
	challengeOrder    []string
	giftLogs          map[string]*GiftRecord
	creditedOrders    map[string]bool
	puzzles           map[string]*TacticalPuzzle
	puzzleOrder       []string
	puzzleClears      map[string]map[string]*PuzzleClearRecord
	pveTemplates      map[string]*CustomPveTemplate
	pveTemplateOrder  []string
	payOrders         map[string]*PaymentOrder
	verifiedAds       map[string]*VerifiedAdReceipt
	store             StateStore
	guard             *rateLimiterAndReplayGuard
	httpCli           *http.Client
	saveCh            chan []byte
	flushCh           chan chan struct{}
	stopSaveCh        chan struct{}
	saveDone          chan struct{}
}

func NewServer(cfg ServerConfig) (*Server, error) {
	if err := ValidateFairCatalog(FairShopCatalog); err != nil {
		return nil, err
	}
	if cfg.ProductionMode {
		cfg.RequirePaymentReceipt = true
		cfg.RequireAuthTicket = true
		cfg.DisallowQueryToken = true
		if strings.TrimSpace(cfg.SharedSecret) == "" || cfg.SharedSecret == "huli-dev-shared-secret" {
			return nil, fmt.Errorf("production mode requires a non-default SharedSecret")
		}
	}
	if cfg.SharedSecret == "" {
		cfg.SharedSecret = "huli-dev-shared-secret"
	}
	if cfg.ChannelSDK.AuthMode == "" || cfg.ChannelSDK.PayMode == "" {
		envSDK := ChannelSDKConfigFromEnv(cfg.SharedSecret, cfg.ProductionMode)
		if cfg.ChannelSDK.AuthMode == "" {
			cfg.ChannelSDK.AuthMode = envSDK.AuthMode
		}
		if cfg.ChannelSDK.PayMode == "" {
			cfg.ChannelSDK.PayMode = envSDK.PayMode
		}
		if cfg.ChannelSDK.WeChatAppID == "" {
			cfg.ChannelSDK.WeChatAppID = envSDK.WeChatAppID
			cfg.ChannelSDK.WeChatSecret = envSDK.WeChatSecret
		}
		if cfg.ChannelSDK.WeChatAuthURL == "" {
			cfg.ChannelSDK.WeChatAuthURL = envSDK.WeChatAuthURL
		}
		if cfg.ChannelSDK.DouyinAppID == "" {
			cfg.ChannelSDK.DouyinAppID = envSDK.DouyinAppID
			cfg.ChannelSDK.DouyinSecret = envSDK.DouyinSecret
		}
		if cfg.ChannelSDK.DouyinAuthURL == "" {
			cfg.ChannelSDK.DouyinAuthURL = envSDK.DouyinAuthURL
		}
		if cfg.ChannelSDK.SteamWebAPIKey == "" {
			cfg.ChannelSDK.SteamWebAPIKey = envSDK.SteamWebAPIKey
			cfg.ChannelSDK.SteamAppID = envSDK.SteamAppID
		}
		if cfg.ChannelSDK.SteamAuthURL == "" {
			cfg.ChannelSDK.SteamAuthURL = envSDK.SteamAuthURL
		}
		if cfg.ChannelSDK.PayWebhookSecret == "" {
			cfg.ChannelSDK.PayWebhookSecret = envSDK.PayWebhookSecret
		}
		if cfg.ChannelSDK.AdCallbackSecret == "" {
			cfg.ChannelSDK.AdCallbackSecret = envSDK.AdCallbackSecret
		}
	}
	if cfg.BattleServerURL == "" {
		cfg.BattleServerURL = "http://127.0.0.1:19300"
	}
	if cfg.BattleWsBaseURL == "" {
		wsBase := strings.Replace(cfg.BattleServerURL, "https://", "wss://", 1)
		wsBase = strings.Replace(wsBase, "http://", "ws://", 1)
		cfg.BattleWsBaseURL = wsBase
	}
	store, err := resolveStateStore(cfg.StorageDriver, cfg.StorageDSN, cfg.DataFile)
	if err != nil {
		return nil, err
	}
	s := &Server{
		cfg:               cfg,
		players:           make(map[string]*PlayerAccount),
		tokens:            make(map[string]string),
		rooms:             make(map[string]*CoopRoom),
		settled:           make(map[string]bool),
		settledOrder:      make([]string, 0),
		matchTickets:      make(map[string]*MatchTicket),
		matchOrder:        make([]string, 0),
		battleRecords:     make(map[string]BattleWinRecord),
		battleRecordOrder: make([]string, 0),
		challengeCards:    make(map[string]*ChallengeCard),
		challengeOrder:    make([]string, 0),
		giftLogs:          make(map[string]*GiftRecord),
		creditedOrders:    make(map[string]bool),
		puzzles:           make(map[string]*TacticalPuzzle),
		puzzleOrder:       make([]string, 0),
		puzzleClears:      make(map[string]map[string]*PuzzleClearRecord),
		pveTemplates:      make(map[string]*CustomPveTemplate),
		pveTemplateOrder:  make([]string, 0),
		payOrders:         make(map[string]*PaymentOrder),
		verifiedAds:       make(map[string]*VerifiedAdReceipt),
		store:             store,
		guard:             newRateLimiterAndReplayGuard(cfg.HTTPRatePerSec, cfg.HTTPRateBurst),
		httpCli:           &http.Client{Timeout: 6 * time.Second},
	}
	s.seedOfficialPuzzlesLocked()
	s.seedOfficialPveTemplatesLocked()
	s.loadFromDisk()
	if s.store != nil {
		s.saveCh = make(chan []byte, 1)
		s.flushCh = make(chan chan struct{})
		s.stopSaveCh = make(chan struct{})
		s.saveDone = make(chan struct{})
		go s.persistenceLoop()
	}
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
	mux.HandleFunc("/api/spirits/chronicle", s.handleSpiritChronicle)
	mux.HandleFunc("/api/loadout/presets/unlock", s.handleLoadoutPresetUnlock)
	mux.HandleFunc("/api/loadout/presets/save", s.handleLoadoutPresetSave)
	mux.HandleFunc("/api/loadout/presets/apply", s.handleLoadoutPresetApply)
	mux.HandleFunc("/api/replays/favorite", s.handleReplayFavorite)
	mux.HandleFunc("/api/replays/unlock-slots", s.handleReplayUnlockSlots)
	mux.HandleFunc("/api/cosmetics/trial", s.handleCosmeticTrial)
	mux.HandleFunc("/api/shop/catalog", s.handleShopCatalog)
	mux.HandleFunc("/api/shop/topup", s.handleShopTopup)
	mux.HandleFunc("/api/shop/purchase", s.handleShopPurchase)
	mux.HandleFunc("/api/shop/buy-bundle", s.handleShopBuyBundle)
	mux.HandleFunc("/api/shop/buy-festival-box", s.handleShopBuyFestivalBox)
	mux.HandleFunc("/api/shop/equip", s.handleShopEquip)
	mux.HandleFunc("/api/shop/gift", s.handleShopGift)
	mux.HandleFunc("/api/ads/rewarded", s.handleRewardedAd)
	mux.HandleFunc("/api/pass/status", s.handlePassStatus)
	mux.HandleFunc("/api/pass/select", s.handlePassSelect)
	mux.HandleFunc("/api/pass/claim", s.handlePassClaim)
	mux.HandleFunc("/api/pass/claim-overflow", s.handlePassClaimOverflow)
	mux.HandleFunc("/api/achievements", s.handleAchievements)
	mux.HandleFunc("/api/rooms", s.handleRoomsRoot)
	mux.HandleFunc("/api/rooms/", s.handleRoomAction)
	mux.HandleFunc("/api/match/enqueue", s.handleMatchEnqueue)
	mux.HandleFunc("/api/match/status", s.handleMatchStatus)
	mux.HandleFunc("/api/match/cancel", s.handleMatchCancel)
	mux.HandleFunc("/api/match/fill-ai", s.handleMatchFillAI)
	mux.HandleFunc("/api/challenges", s.handleChallengesRoot)
	mux.HandleFunc("/api/challenges/", s.handleChallengeAction)
	mux.HandleFunc("/api/puzzles", s.handlePuzzlesRoot)
	mux.HandleFunc("/api/puzzles/", s.handlePuzzleAction)
	mux.HandleFunc("/api/pve-templates", s.handlePveTemplatesRoot)
	mux.HandleFunc("/api/pve-templates/", s.handlePveTemplateAction)
	mux.HandleFunc("/api/pay/orders", s.handlePayOrdersRoot)
	mux.HandleFunc("/api/pay/orders/", s.handlePayOrderQuery)
	mux.HandleFunc("/api/pay/callback/", s.handlePayCallback)
	mux.HandleFunc("/api/pay/refund", s.handlePayRefund)
	mux.HandleFunc("/api/ads/callback/", s.handleAdCallback)
	mux.HandleFunc("/api/profile/spectate-pref", s.handleSpectatePref)
	mux.HandleFunc("/api/spectate/live", s.handleSpectateLive)
	mux.HandleFunc("/api/privilege/plans", s.handlePrivilegePlans)
	mux.HandleFunc("/api/privilege/buy", s.handlePrivilegeBuy)
	mux.HandleFunc("/internal/settlement", s.handleSettlementCallback)
	mux.HandleFunc("/internal/gift-revoke", s.handleInternalGiftRevoke)
	return corsMiddleware(s.securityMiddleware(mux))
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Platform, X-Huli-Secret, X-Request-Nonce, X-Channel-Signature")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	storageDriver := "memory"
	if s.store != nil {
		storageDriver = s.store.Driver()
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":        "ok",
		"service":       "huli_lobby",
		"authMode":      s.cfg.ChannelSDK.AuthMode,
		"payMode":       s.cfg.ChannelSDK.PayMode,
		"storageDriver": storageDriver,
		"policy":        DefaultFairPlayPolicy(),
	})
}

type LoginRequest struct {
	PlayerID   string `json:"playerId"`
	Nickname   string `json:"nickname"`
	Platform   string `json:"platform"`
	AuthTicket string `json:"authTicket"`
	JSCode     string `json:"jsCode,omitempty"` // WeChat / Douyin login code in prod mode
}

type LoginResponse struct {
	PlayerID      string            `json:"playerId"`
	Nickname      string            `json:"nickname"`
	Platform      string            `json:"platform"`
	PlatformTier  string            `json:"platformTier"`
	Token         string            `json:"token"`
	Policy        FairPlayPolicy    `json:"policy"`
	Compliance    ChannelCompliance `json:"compliance"`
	Save          CloudSave         `json:"save"`
	Regions       []RegionMeta      `json:"regions"`
	Spirits       []SpiritMeta      `json:"spirits"`
	Vows          []VowMeta         `json:"vows"`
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
	verifiedPID, authErr := s.VerifyChannelAuth(req.Platform, req.PlayerID, req.AuthTicket, req.JSCode)
	if authErr != nil {
		auditLobbyLog("auth_login_rejected", req.PlayerID, clientIPFromReq(r), authErr.Error())
		writeErr(w, http.StatusUnauthorized, authErr.Error())
		return
	}
	req.PlayerID = verifiedPID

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
		Compliance:    ChannelComplianceFor(acc.Platform),
		Save:          cloneSave(acc.Save),
		Regions:       LaunchRegions,
		Spirits:       LaunchSpirits,
		Vows:          VowCatalog,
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
		"vows":           VowCatalog,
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
			if acc.Save.Spirits[i].Level >= MaxSpiritLevel {
				writeErr(w, http.StatusBadRequest, fmt.Sprintf("spirit already at max level (%d)", MaxSpiritLevel))
				return
			}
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
	var owned []string
	platform := r.Header.Get("X-Platform")
	if acc := s.authPlayer(r); acc != nil {
		s.mu.RLock()
		owned = append([]string(nil), acc.Save.OwnedCosmetics...)
		if platform == "" {
			platform = acc.Platform
		}
		s.mu.RUnlock()
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"policy":            DefaultFairPlayPolicy(),
		"compliance":        ChannelComplianceFor(platform),
		"items":             FairShopCatalog,
		"topupPacks":        JadeTopupCatalog,
		"celebrationTiers":  CelebrationTierCatalog,
		"fortuneMilestones": FortuneMilestones,
		"blessingTemplates": BlessingTemplates,
		"passTiers":         NeverExpirePassTiers,
		"bookshelf":         PassBookshelfCatalog,
		"privilegePlans":    LightPrivilegeCatalog,
		"bundles":           buildBundleQuotes(owned),
		"festivalBoxes":     buildFestivalBoxes(time.Now().Unix()),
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
	if !ChannelComplianceFor(acc.Platform).IapAllowed {
		writeErr(w, http.StatusForbidden, "IAP disabled in current channel compliance mode")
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
	// Hard runtime guard: zero P2W, zero gacha, and milestone-only items cannot be bought directly
	if item.CombatBonus != 0 || item.IsGacha {
		writeErr(w, http.StatusForbidden, "item violates zero Pay-to-Win policy")
		return
	}
	if item.PriceJades >= 9999 {
		writeErr(w, http.StatusForbidden, "fortune milestone cosmetic unlocks automatically via cumulative FortunePoints")
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	// Repeatable Dual-Zero social celebration firework consumable (0 combat power, real jades only!)
	if item.Category == "celebration_firework" {
		if acc.Save.SpiritJades < item.PriceJades {
			writeErr(w, http.StatusBadRequest, fmt.Sprintf("insufficient spiritJades (need %d, have %d)", item.PriceJades, acc.Save.SpiritJades))
			return
		}
		acc.Save.SpiritJades -= item.PriceJades
		if acc.Save.FireworkStock == nil {
			acc.Save.FireworkStock = make(map[string]int)
		}
		acc.Save.FireworkStock[item.ID]++
		acc.Save.CelebrationFireworks++
		acc.Save.Version++
		acc.Save.UpdatedAtUnix = time.Now().Unix()
		s.saveToDiskLocked()
		writeJSON(w, http.StatusOK, map[string]any{
			"purchased":   true,
			"currency":    "jades",
			"paidJades":   item.PriceJades,
			"combatBonus": 0,
			"item":        item,
			"save":        cloneSave(acc.Save),
		})
		return
	}
	// Buy-once permanent convenience slots (delegate cleanly to slot caps)
	if item.Category == "loadout_slot" {
		if acc.Save.ExtraLoadoutSlots >= MaxExtraLoadoutSlots {
			writeErr(w, http.StatusBadRequest, "already reached max permanent loadout slots")
			return
		}
		if acc.Save.SpiritJades < item.PriceJades {
			writeErr(w, http.StatusBadRequest, fmt.Sprintf("insufficient spiritJades (need %d, have %d)", item.PriceJades, acc.Save.SpiritJades))
			return
		}
		acc.Save.SpiritJades -= item.PriceJades
		acc.Save.ExtraLoadoutSlots++
		acc.Save.Version++
		acc.Save.UpdatedAtUnix = time.Now().Unix()
		s.saveToDiskLocked()
		writeJSON(w, http.StatusOK, map[string]any{"purchased": true, "currency": "jades", "paidJades": item.PriceJades, "combatBonus": 0, "item": item, "save": cloneSave(acc.Save)})
		return
	}
	if item.Category == "replay_slot" {
		if acc.Save.ExtraReplaySlots >= MaxReplayExpansions*ReplayExpandStep {
			writeErr(w, http.StatusBadRequest, "already reached max favorite replay capacity")
			return
		}
		if acc.Save.SpiritJades < item.PriceJades {
			writeErr(w, http.StatusBadRequest, fmt.Sprintf("insufficient spiritJades (need %d, have %d)", item.PriceJades, acc.Save.SpiritJades))
			return
		}
		acc.Save.SpiritJades -= item.PriceJades
		acc.Save.ExtraReplaySlots += ReplayExpandStep
		acc.Save.Version++
		acc.Save.UpdatedAtUnix = time.Now().Unix()
		s.saveToDiskLocked()
		writeJSON(w, http.StatusOK, map[string]any{"purchased": true, "currency": "jades", "paidJades": item.PriceJades, "combatBonus": 0, "item": item, "save": cloneSave(acc.Save)})
		return
	}

	if containsString(acc.Save.OwnedCosmetics, item.ID) {
		writeJSON(w, http.StatusOK, map[string]any{
			"purchased":    false,
			"alreadyOwned": true,
			"item":         item,
			"save":         cloneSave(acc.Save),
		})
		return
	}
	// Dual-currency physical isolation: jade-only items strictly charge real SpiritJades (never free coins!)
	paidCurrency := item.Currency
	if paidCurrency == "" {
		paidCurrency = "coins"
	}
	if paidCurrency == "jades" {
		if acc.Save.SpiritJades < item.PriceJades {
			writeErr(w, http.StatusBadRequest, fmt.Sprintf("insufficient spiritJades (need %d, have %d; top up via /api/shop/topup)", item.PriceJades, acc.Save.SpiritJades))
			return
		}
		acc.Save.SpiritJades -= item.PriceJades
	} else if item.PriceCoins > 0 {
		if acc.Save.CosmeticCoins < item.PriceCoins {
			writeErr(w, http.StatusBadRequest, fmt.Sprintf("insufficient cosmeticCoins (need %d, have %d)", item.PriceCoins, acc.Save.CosmeticCoins))
			return
		}
		acc.Save.CosmeticCoins -= item.PriceCoins
	}
	acc.Save.OwnedCosmetics = append(acc.Save.OwnedCosmetics, item.ID)
	applyOwnedCosmeticAutoEquipLocked(&acc.Save, item)
	acc.Save.Version++
	acc.Save.UpdatedAtUnix = time.Now().Unix()
	s.saveToDiskLocked()
	writeJSON(w, http.StatusOK, map[string]any{
		"purchased":   true,
		"currency":    paidCurrency,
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
	applyOwnedCosmeticAutoEquipLocked(&acc.Save, item)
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
	if !ChannelComplianceFor(sender.Platform).GiftAllowed {
		writeErr(w, http.StatusForbidden, "gifting disabled in current channel compliance mode")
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
	if containsString(recipient.Save.OwnedCosmetics, item.ID) {
		writeErr(w, http.StatusBadRequest, "recipient already owns this cosmetic")
		return
	}
	// Anti-alt-farming & anti-black-card rule: gifting requires real SpiritJades and writes an auditable GiftRecord!
	giftCost := item.PriceJades
	if giftCost <= 0 {
		writeErr(w, http.StatusBadRequest, "item is not eligible for real-jade gifting")
		return
	}
	if sender.Save.SpiritJades < giftCost {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("insufficient spiritJades for gift (need %d, have %d)", giftCost, sender.Save.SpiritJades))
		return
	}
	sender.Save.SpiritJades -= giftCost
	recipient.Save.OwnedCosmetics = append(recipient.Save.OwnedCosmetics, item.ID)
	applyOwnedCosmeticAutoEquipLocked(&recipient.Save, item)
	giftID := "gift_" + randomHex(6)
	rec := &GiftRecord{
		GiftID:        giftID,
		SenderID:      sender.PlayerID,
		RecipientID:   recipient.PlayerID,
		ItemID:        item.ID,
		PaidJades:     giftCost,
		CreatedAtUnix: time.Now().Unix(),
	}
	s.giftLogs[giftID] = rec
	recipient.Save.Version++
	sender.Save.Version++
	s.saveToDiskLocked()
	writeJSON(w, http.StatusOK, map[string]any{
		"gifted":         true,
		"giftId":         giftID,
		"itemId":         item.ID,
		"targetPlayerId": recipient.PlayerID,
		"paidJades":      giftCost,
		"combatBonus":    0,
		"senderJades":    sender.Save.SpiritJades,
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
		VoluntaryOptIn  bool   `json:"voluntaryOptIn"`
		AdCompleted     bool   `json:"adCompleted"`
		AdTransactionID string `json:"adTransactionId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if !req.VoluntaryOptIn {
		writeErr(w, http.StatusBadRequest, "forced ads forbidden: voluntaryOptIn must be true")
		return
	}
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	ensureWeeklyCountersLocked(&acc.Save, now)
	if acc.Save.WeeklyAdClaims >= WeeklyRewardedAdCap {
		writeErr(w, http.StatusBadRequest, "weekly voluntary ad quota reached (resets Monday 05:00 UTC+8)")
		return
	}
	skippedByCard := acc.Save.AdFreeOwned
	if !skippedByCard {
		if s.cfg.ChannelSDK.PayMode == "prod" {
			rec, ok := s.verifiedAds[strings.TrimSpace(req.AdTransactionID)]
			if !ok || rec.Consumed || rec.PlayerID != acc.PlayerID {
				writeErr(w, http.StatusForbidden, "prod rewarded ad requires verified S2S adTransactionId (or card_permanent_ad_free)")
				return
			}
			rec.Consumed = true
		} else if !req.AdCompleted {
			writeErr(w, http.StatusBadRequest, "watch voluntary rewarded ad or buy card_permanent_ad_free")
			return
		}
	}
	acc.Save.WeeklyAdClaims++
	acc.Save.CosmeticCoins += 30
	acc.Save.SpiritShards += 25
	acc.Save.Version++
	acc.Save.UpdatedAtUnix = now.Unix()
	s.saveToDiskLocked()
	writeJSON(w, http.StatusOK, map[string]any{
		"granted":         true,
		"skippedByCard":   skippedByCard,
		"rewardCoins":     30,
		"rewardShards":    25,
		"weeklyRemaining": WeeklyRewardedAdCap - acc.Save.WeeklyAdClaims,
		"combatBonus":     0,
		"save":            cloneSave(acc.Save),
	})
}

func (s *Server) handlePassStatus(w http.ResponseWriter, r *http.Request) {
	acc := s.authPlayer(r)
	if acc == nil {
		writeErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	s.mu.Lock()
	payload := buildPassStatusPayload(&acc.Save)
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, payload)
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
		PassID string `json:"passId"`
		Tier   int    `json:"tier"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	prog := findVolumeProgressLocked(&acc.Save, req.PassID)
	volDef, ok := FindPassVolume(prog.PassID)
	if !ok {
		writeErr(w, http.StatusNotFound, "pass volume not found")
		return
	}
	if !prog.Owned {
		writeErr(w, http.StatusForbidden, "purchase "+volDef.ID+" first")
		return
	}
	expectedTier := prog.ClaimedTier + 1
	if req.Tier != expectedTier {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("must claim tiers sequentially: expected tier %d, got %d", expectedTier, req.Tier))
		return
	}
	var tierDef *PassTier
	for i := range volDef.Tiers {
		if volDef.Tiers[i].Tier == req.Tier {
			tierDef = &volDef.Tiers[i]
			break
		}
	}
	if tierDef == nil {
		writeErr(w, http.StatusNotFound, "tier not found")
		return
	}
	if prog.XP < tierDef.RequiredXP {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("insufficient pass XP (need %d, have %d)", tierDef.RequiredXP, prog.XP))
		return
	}
	prog.ClaimedTier = tierDef.Tier
	acc.Save.CosmeticCoins += tierDef.RewardCoins
	if tierDef.RewardItemID != "" && !containsString(acc.Save.OwnedCosmetics, tierDef.RewardItemID) {
		acc.Save.OwnedCosmetics = append(acc.Save.OwnedCosmetics, tierDef.RewardItemID)
		if it, ok := FindShopItem(tierDef.RewardItemID); ok {
			applyOwnedCosmeticAutoEquipLocked(&acc.Save, it)
		}
	}
	syncLegacyPassFieldsLocked(&acc.Save)
	acc.Save.Version++
	acc.Save.UpdatedAtUnix = time.Now().Unix()
	s.saveToDiskLocked()
	writeJSON(w, http.StatusOK, map[string]any{
		"passId":       volDef.ID,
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
	var req struct {
		PassID string `json:"passId"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	s.mu.Lock()
	defer s.mu.Unlock()
	prog := findVolumeProgressLocked(&acc.Save, req.PassID)
	if !prog.Owned || prog.ClaimedTier < PassMaxTier {
		writeErr(w, http.StatusBadRequest, "complete tiers 1..4 of the never-expiring pass first")
		return
	}
	availableSteps := (prog.XP - PassFinalTierRequiredXP) / PassOverflowStepXP
	if availableSteps <= prog.OverflowClaimed {
		writeErr(w, http.StatusBadRequest, "no overflow catch-up steps available yet")
		return
	}
	claimSteps := availableSteps - prog.OverflowClaimed
	prog.OverflowClaimed = availableSteps
	syncLegacyPassFieldsLocked(&acc.Save)
	rewardCoins := claimSteps * PassOverflowRewardCoins
	acc.Save.CosmeticCoins += rewardCoins
	acc.Save.Version++
	acc.Save.UpdatedAtUnix = time.Now().Unix()
	s.saveToDiskLocked()
	writeJSON(w, http.StatusOK, map[string]any{
		"passId":       prog.PassID,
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
			RegionID          string   `json:"regionId"`
			DurationMinutes   int      `json:"durationMinutes"`
			FormationID       string   `json:"formationId"`
			VowMask           int      `json:"vowMask"`
			ChallengeCardID   string   `json:"challengeCardId"`
			AllowSpectateChat *bool    `json:"allowSpectateChat,omitempty"`
			Affixes           []string `json:"affixes"`
			SpiritID          string   `json:"spiritId"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid JSON")
			return
		}
		if req.VowMask < 0 || req.VowMask > 0x0F {
			writeErr(w, http.StatusBadRequest, "invalid vowMask (must be 0..15)")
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
		allowSpecChat := !acc.Save.SpectateChatDisabled
		if req.AllowSpectateChat != nil {
			allowSpecChat = *req.AllowSpectateChat
		}
		rm := &CoopRoom{
			RoomCode:          code,
			HostPlayerID:      acc.PlayerID,
			RegionID:          req.RegionID,
			DurationMinutes:   req.DurationMinutes,
			FormationID:       formation.ID,
			WeeklyAffixID:     weekly.ID,
			WeeklyAffixName:   weekly.Name,
			VowMask:           req.VowMask,
			ChallengeCardID:   req.ChallengeCardID,
			AllowSpectateChat: allowSpecChat,
			Affixes:           affixes,
			Status:          "waiting",
			Members:         []RoomMember{memberFromAccount(acc, spiritID, true)},
			Celebrations:    make([]RoomCelebration, 0),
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
	if len(parts) == 3 && parts[1] == "celebrate" && parts[2] == "claim" && r.Method == http.MethodPost {
		s.handleRoomCelebrateClaim(w, r, acc, parts[0])
		return
	}
	if len(parts) != 2 || r.Method != http.MethodPost {
		writeErr(w, http.StatusBadRequest, "invalid room route")
		return
	}
	code, action := parts[0], parts[1]

	switch action {
	case "celebrate":
		s.handleRoomCelebrate(w, r, acc, code)
		return
	case "ai-config":
		s.handleRoomAIConfig(w, r, acc, code)
		return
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

	case "spectate":
		s.handleRoomSpectate(w, acc, code)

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
		PlayerID         string `json:"playerId"`
		Nickname         string `json:"nickname"`
		SpiritID         string `json:"spiritId"`
		SpiritLevel      int    `json:"spiritLevel"`
		OpeningSkillID   string `json:"openingSkillId"`
		Passive1ID       string `json:"passive1Id"`
		Passive2ID       string `json:"passive2Id"`
		EquippedSkinID   string `json:"equippedSkinId"`
		CompanionPetID   string `json:"companionPetId"`
		FormationSigilID string `json:"formationSigilId"`
		EmotePackID      string `json:"emotePackId"`
		DamageSkinID     string `json:"damageSkinId"`
		AIStance         string `json:"aiStance"`
		AdFreeOwned      bool   `json:"adFreeOwned"`
		IsAI             bool   `json:"isAi"`
	}
	seeds := make([]seed, 0, len(rm.Members))
	for _, m := range rm.Members {
		seeds = append(seeds, seed{
			PlayerID:         m.PlayerID,
			Nickname:         m.Nickname,
			SpiritID:         m.SpiritID,
			SpiritLevel:      m.SpiritLevel,
			OpeningSkillID:   m.OpeningSkillID,
			Passive1ID:       m.Passive1ID,
			Passive2ID:       m.Passive2ID,
			EquippedSkinID:   m.EquippedSkinID,
			CompanionPetID:   m.CompanionPetID,
			FormationSigilID: m.FormationSigilID,
			EmotePackID:      m.EquippedEmotePackID,
			DamageSkinID:     m.DamageSkinID,
			AIStance:         m.AIStance,
			AdFreeOwned:      m.AdFreeOwned,
			IsAI:             m.IsAI,
		})
	}
	reqPayload := map[string]any{
		"roomCode":          rm.RoomCode,
		"regionId":          rm.RegionID,
		"durationMinutes":   rm.DurationMinutes,
		"formationId":       rm.FormationID,
		"weeklyAffixId":     rm.WeeklyAffixID,
		"vowMask":           rm.VowMask,
		"challengeCardId":   rm.ChallengeCardID,
		"allowSpectateChat": rm.AllowSpectateChat,
		"affixes":           rm.Affixes,
		"sharedVisualTheme": rm.SharedVisualTheme,
		"sharedVisualOwner": rm.SharedVisualOwner,
		"players":           seeds,
	}
	if rm.CustomTemplate != nil {
		reqPayload["customTemplate"] = rm.CustomTemplate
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
		WeeklyAffixID     string `json:"weeklyAffixId"`
		FormationID       string `json:"formationId"`
		VowMask            int    `json:"vowMask"`
		VowCount           int    `json:"vowCount"`
		ChallengeCardID    string `json:"challengeCardId"`
		PuzzleID           string `json:"puzzleId"`
		PuzzleSpecRevision int    `json:"puzzleSpecRevision"`
		PuzzleIsVerify     bool   `json:"puzzleIsVerify"`
		TotalHeroTurns     int    `json:"totalHeroTurns"`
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
	s.settledOrder = append(s.settledOrder, payload.BattleID)

	if rm, ok := s.rooms[payload.RoomCode]; ok {
		rm.Status = "finished"
	}
	s.pruneRuntimeStateLocked()

	isWin := payload.Result == "victory" || payload.Result == "extracted"
	// Tactical Puzzle Workshop settlement: strictly 0 shards, 0 coins, 0 XP; auto-publishes verified author drafts!
	if payload.PuzzleID != "" {
		pids := make([]string, 0, len(payload.Players))
		for _, p := range payload.Players {
			pids = append(pids, p.PlayerID)
		}
		publishedNow := s.applyPuzzleSettlementLocked(payload.PuzzleID, payload.PuzzleSpecRevision, payload.PuzzleIsVerify, isWin, payload.TotalHeroTurns, pids)
		writeJSON(w, http.StatusOK, map[string]any{
			"status":          "puzzle_settled",
			"battleId":        payload.BattleID,
			"puzzleId":        payload.PuzzleID,
			"puzzlePublished": publishedNow,
			"zeroRewards":     true,
		})
		return
	}
	beatCardRecord := false
	if isWin && payload.ChallengeCardID != "" {
		if card, ok := s.challengeCards[payload.ChallengeCardID]; ok && payload.TotalHeroTurns > 0 && (card.BestTurns == 0 || payload.TotalHeroTurns < card.BestTurns) {
			card.BeatCount++
			beatCardRecord = true
		}
	}

	updatedPlayers := make([]string, 0, len(payload.Players))
	for _, p := range payload.Players {
		acc, ok := s.players[p.PlayerID]
		if !ok {
			continue
		}
		acc.Save.SpiritShards += payload.SpiritShards
		acc.Save.CosmeticCoins += payload.CosmeticCoins
		// Pour PassXP into the player's currently selected never-expiring bookshelf volume
		activeVol := findVolumeProgressLocked(&acc.Save, acc.Save.ActivePassID)
		activeVol.XP += payload.PassXP
		syncLegacyPassFieldsLocked(&acc.Save)
		acc.Save.BattlesCompleted++

		// Auto-unlock fair achievements
		if isWin {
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
		if isWin && payload.VowCount > 0 {
			unlockAchievement(&acc.Save, "vow_challenger_clear")
		}
		if beatCardRecord {
			unlockAchievement(&acc.Save, "vow_record_breaker")
		}

		// Append recent battle highlight (ring buffer of 10) for permanent favorite pinning
		hl := BattleHighlight{
			BattleID:        payload.BattleID,
			RegionID:        payload.RegionID,
			FormationID:     payload.FormationID,
			WeeklyAffixID:   payload.WeeklyAffixID,
			VowMask:         payload.VowMask,
			VowCount:        payload.VowCount,
			TotalHeroTurns:  payload.TotalHeroTurns,
			WavesCleared:    payload.WavesCleared,
			Result:          payload.Result,
			MvpPlayerID:     payload.MvpPlayerID,
			PartySize:       len(payload.Players),
			ShareSummary:    fmt.Sprintf("【战报】%s · %s · %d波/%d手 · %d人队", payload.RegionID, payload.Result, payload.WavesCleared, payload.TotalHeroTurns, len(payload.Players)),
			CompletedAtUnix: time.Now().Unix(),
		}
		acc.Save.RecentReplays = append(acc.Save.RecentReplays, hl)
		if len(acc.Save.RecentReplays) > 10 {
			acc.Save.RecentReplays = acc.Save.RecentReplays[len(acc.Save.RecentReplays)-10:]
		}

		// Auto-revoke 1-match cosmetic/companion-pet trials on battle settlement (never grants permanent ownership!)
		consumeMatchTrialsLocked(&acc.Save, time.Now().Unix())

		acc.Save.Version++
		acc.Save.UpdatedAtUnix = time.Now().Unix()
		updatedPlayers = append(updatedPlayers, acc.PlayerID)
	}
	if isWin && len(updatedPlayers) > 0 {
		turns := payload.TotalHeroTurns
		if turns <= 0 {
			turns = 1
		}
		s.battleRecords[payload.BattleID] = BattleWinRecord{
			BattleID:        payload.BattleID,
			RegionID:        payload.RegionID,
			FormationID:     payload.FormationID,
			WeeklyAffixID:   payload.WeeklyAffixID,
			VowMask:         payload.VowMask,
			VowCount:        payload.VowCount,
			TotalHeroTurns:  turns,
			PartySize:       len(payload.Players),
			WinnerPlayerIDs: append([]string(nil), updatedPlayers...),
			CompletedAtUnix: time.Now().Unix(),
		}
		s.battleRecordOrder = append(s.battleRecordOrder, payload.BattleID)
		s.pruneRuntimeStateLocked()
	}
	s.saveToDiskLocked()
	writeJSON(w, http.StatusOK, map[string]any{
		"status":         "settled",
		"battleId":       payload.BattleID,
		"updatedPlayers": updatedPlayers,
		"beatCardRecord": beatCardRecord,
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
	skinID, roomThemeID, sigilID, emoteID, damageSkinID, companionPetID := resolveEffectiveVisuals(acc.Save, time.Now().Unix())
	return RoomMember{
		PlayerID:            acc.PlayerID,
		Nickname:            acc.Nickname,
		SpiritID:            spiritID,
		SpiritLevel:         spProg.Level,
		OpeningSkillID:      spProg.OpeningSkillID,
		Passive1ID:          spProg.Passive1ID,
		Passive2ID:          spProg.Passive2ID,
		EquippedSkinID:      skinID,
		CompanionPetID:      companionPetID,
		EquippedRoomThemeID: roomThemeID,
		EquippedEmotePackID: emoteID,
		FormationSigilID:    sigilID,
		DamageSkinID:        damageSkinID,
		AdFreeOwned:         acc.Save.AdFreeOwned,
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
	save := CloudSave{
		Version:              1,
		UpdatedAtUnix:        time.Now().Unix(),
		SpiritShards:         120,
		CosmeticCoins:        300, // Starter welcome coins for basic free cosmetics
		SpiritJades:          0,   // Dual-currency isolation: real jades start at 0 until official top-up!
		ActivePassID:           "pass_spring_journey",
		PassVolumes:            make([]PassVolumeProgress, 0, len(PassBookshelfCatalog)),
		EquippedSpiritID:       "char_001",
		EquippedCompanionPetID: "pet_cloud_gourd", // Free default companion pet for 100% fair play
		FireworkStock:          make(map[string]int),
		LoadoutPresets:         make([]LoadoutPreset, 0),
		RecentReplays:          make([]BattleHighlight, 0),
		FavoriteReplays:        make([]BattleHighlight, 0),
		OwnedCosmetics:         []string{"pet_cloud_gourd"},
		UsedFreeTrials:       make([]string, 0),
		ActiveTrials:         make([]CosmeticTrial, 0),
		WeeklyKey:            CurrentWeekKey(time.Now()),
		UnlockedAchievements: make([]string, 0),
		Spirits:              spirits,
	}
	ensurePassBookshelfLocked(&save)
	return save
}

func cloneSave(in CloudSave) CloudSave {
	out := in
	out.FireworkStock = make(map[string]int, len(in.FireworkStock))
	for k, v := range in.FireworkStock {
		out.FireworkStock[k] = v
	}
	out.LoadoutPresets = append([]LoadoutPreset{}, in.LoadoutPresets...)
	if out.LoadoutPresets == nil {
		out.LoadoutPresets = make([]LoadoutPreset, 0)
	}
	out.RecentReplays = append([]BattleHighlight{}, in.RecentReplays...)
	if out.RecentReplays == nil {
		out.RecentReplays = make([]BattleHighlight, 0)
	}
	out.FavoriteReplays = append([]BattleHighlight{}, in.FavoriteReplays...)
	if out.FavoriteReplays == nil {
		out.FavoriteReplays = make([]BattleHighlight, 0)
	}
	out.OwnedCosmetics = append([]string{}, in.OwnedCosmetics...)
	if out.OwnedCosmetics == nil {
		out.OwnedCosmetics = make([]string, 0)
	}
	out.UsedFreeTrials = append([]string{}, in.UsedFreeTrials...)
	if out.UsedFreeTrials == nil {
		out.UsedFreeTrials = make([]string, 0)
	}
	out.ActiveTrials = append([]CosmeticTrial{}, in.ActiveTrials...)
	if out.ActiveTrials == nil {
		out.ActiveTrials = make([]CosmeticTrial, 0)
	}
	out.PassVolumes = append([]PassVolumeProgress{}, in.PassVolumes...)
	ensurePassBookshelfLocked(&out)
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
	out.Celebrations = append([]RoomCelebration{}, in.Celebrations...)
	if out.Celebrations == nil {
		out.Celebrations = make([]RoomCelebration, 0)
	}
	out.tickets = nil
	return out
}

func (s *Server) authPlayer(r *http.Request) *PlayerAccount {
	auth := strings.TrimSpace(r.Header.Get("Authorization"))
	tok := strings.TrimPrefix(auth, "Bearer ")
	if tok == auth {
		tok = ""
	}
	if tok == "" && !s.cfg.DisallowQueryToken {
		tok = r.URL.Query().Get("token")
	}
	if tok == "" {
		return nil
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	pid, ok := s.tokens[tok]
	if !ok {
		return nil
	}
	return s.players[pid]
}

// pruneRuntimeStateLocked enforces bounded memory on ephemeral runtime maps during long soak runs.
func (s *Server) pruneRuntimeStateLocked() {
	for len(s.settledOrder) > MaxSettledInMemory {
		oldest := s.settledOrder[0]
		s.settledOrder = s.settledOrder[1:]
		delete(s.settled, oldest)
	}
	for len(s.battleRecordOrder) > MaxBattleRecordsInMemory {
		oldest := s.battleRecordOrder[0]
		s.battleRecordOrder = s.battleRecordOrder[1:]
		delete(s.battleRecords, oldest)
	}
	if len(s.rooms) > MaxRoomsInMemory {
		for code, rm := range s.rooms {
			if rm.Status == "finished" {
				delete(s.rooms, code)
				if len(s.rooms) <= MaxRoomsInMemory {
					break
				}
			}
		}
	}
	if len(s.matchTickets) > MaxMatchTicketsInMemory {
		kept := s.matchOrder[:0]
		for _, tid := range s.matchOrder {
			t, ok := s.matchTickets[tid]
			if !ok {
				continue
			}
			if t.Status != "waiting" && len(s.matchTickets) > MaxMatchTicketsInMemory {
				delete(s.matchTickets, tid)
				continue
			}
			kept = append(kept, tid)
		}
		s.matchOrder = kept
	}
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
	if s.store == nil {
		return
	}
	raw, err := s.store.Load()
	if err != nil {
		return
	}
	var dump struct {
		Players        map[string]*PlayerAccount     `json:"players"`
		GiftLogs       map[string]*GiftRecord        `json:"giftLogs"`
		CreditedOrders map[string]bool               `json:"creditedOrders"`
		PayOrders      map[string]*PaymentOrder      `json:"payOrders"`
		PveTemplates   map[string]*CustomPveTemplate `json:"pveTemplates"`
	}
	if json.Unmarshal(raw, &dump) == nil {
		if dump.Players != nil {
			s.players = dump.Players
			for _, p := range s.players {
				if p.Token != "" {
					s.tokens[p.Token] = p.PlayerID
				}
			}
		}
		if dump.GiftLogs != nil {
			s.giftLogs = dump.GiftLogs
		}
		if dump.CreditedOrders != nil {
			s.creditedOrders = dump.CreditedOrders
		}
		if dump.PayOrders != nil {
			s.payOrders = dump.PayOrders
		}
		for code, tpl := range dump.PveTemplates {
			if _, exists := s.pveTemplates[code]; !exists && tpl != nil {
				s.pveTemplates[code] = tpl
				s.pveTemplateOrder = append(s.pveTemplateOrder, code)
			}
		}
	}
}

func (s *Server) persistenceLoop() {
	defer close(s.saveDone)
	var latest []byte
	drainLatest := func() {
		for {
			select {
			case newer := <-s.saveCh:
				latest = newer
			default:
				return
			}
		}
	}
	flush := func() {
		drainLatest()
		if len(latest) == 0 || s.store == nil {
			return
		}
		_ = s.store.Save(latest)
		latest = nil
	}
	for {
		select {
		case data := <-s.saveCh:
			latest = data
			flush()
		case ack := <-s.flushCh:
			flush()
			close(ack)
		case <-s.stopSaveCh:
			flush()
			return
		}
	}
}

// FlushPersistence waits until all queued snapshots have been atomically written to disk.
func (s *Server) FlushPersistence() {
	if s.flushCh == nil {
		return
	}
	ack := make(chan struct{})
	select {
	case s.flushCh <- ack:
		<-ack
	case <-s.saveDone:
	}
}

// Close flushes and stops the background persistence worker cleanly.
func (s *Server) Close() {
	if s.stopSaveCh == nil {
		return
	}
	select {
	case <-s.saveDone:
		return
	default:
		close(s.stopSaveCh)
		<-s.saveDone
	}
}

func (s *Server) saveToDiskLocked() {
	if s.store == nil {
		return
	}
	dump := map[string]any{
		"players":        s.players,
		"giftLogs":       s.giftLogs,
		"creditedOrders": s.creditedOrders,
		"payOrders":      s.payOrders,
		"pveTemplates":   s.pveTemplates,
	}
	b, err := json.Marshal(dump)
	if err != nil {
		return
	}
	if s.saveCh == nil {
		_ = s.store.Save(b)
		return
	}
	// Coalesce: keep only the newest serialized state in the non-blocking channel.
	select {
	case s.saveCh <- b:
	default:
		select {
		case <-s.saveCh:
		default:
		}
		select {
		case s.saveCh <- b:
		default:
		}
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

// SignTopupReceipt creates an HMAC-SHA256 signature binding a verified platform
// payment order to (playerID, packID, orderID) for production /api/shop/topup gating.
func SignTopupReceipt(secret, playerID, packID, orderID string) string {
	return SignPayload(secret, []byte(playerID+"|"+packID+"|"+orderID))
}

// SignAuthTicket signs a short-lived platform login ticket "<expUnix>.<hmacHex>" for production login verification.
func SignAuthTicket(secret, playerID, platform string, expUnix int64) string {
	payload := fmt.Sprintf("%s|%s|%d", playerID, platform, expUnix)
	return fmt.Sprintf("%d.%s", expUnix, SignPayload(secret, []byte(payload)))
}

// VerifyAuthTicket validates a platform login ticket's expiry and HMAC signature in constant time.
func VerifyAuthTicket(secret, playerID, platform, ticket string, nowUnix int64) bool {
	parts := strings.Split(strings.TrimSpace(ticket), ".")
	if len(parts) != 2 {
		return false
	}
	expUnix, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || expUnix < nowUnix {
		return false
	}
	expected := SignPayload(secret, []byte(fmt.Sprintf("%s|%s|%d", playerID, platform, expUnix)))
	return hmac.Equal([]byte(expected), []byte(parts[1]))
}
