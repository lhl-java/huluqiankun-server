package lobby

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	MaxPuzzlesPerAuthor      = 10
	LightPrivilegeMaxDays    = 180
	WeeklyPrivilegeTrialCap  = 3
	LightPrivilegeFrameID    = "frame_light_privilege"
)

// TacticalPuzzleSpec mirrors server-battle's fair, deterministic 1..6-turn puzzle setup.
type TacticalPuzzleSpec struct {
	MaxHeroTurns   int    `json:"maxHeroTurns"`
	HeroHPPercent  int    `json:"heroHpPercent"`
	StartingOrbs   int    `json:"startingOrbs"`
	SpiritID       string `json:"spiritId"`
	FormationID    string `json:"formationId"`
	EnemyKind      string `json:"enemyKind"` // mob, boss
	EnemyCount     int    `json:"enemyCount"`
	EnemyHPPercent int    `json:"enemyHpPercent"`
	EnemyShield    int    `json:"enemyShield"`
	EnemyCharging  bool   `json:"enemyCharging"`
	BannedAction   string `json:"bannedAction"` // "", skill1, skill2, skill3
}

// TacticalPuzzle represents an official or player-authored puzzle in the Tactical Puzzle Workshop.
// Anti-spam law: drafts cannot be published until the author beats them at the current SpecRevision!
type TacticalPuzzle struct {
	PuzzleID       string             `json:"puzzleId"`
	Title          string             `json:"title"`
	Hint           string             `json:"hint"`
	AuthorID       string             `json:"authorId"`
	AuthorName     string             `json:"authorName"`
	CardSkinID     string             `json:"cardSkinId"`
	Status         string             `json:"status"` // DRAFT, PUBLISHED
	IsOfficial     bool               `json:"isOfficial"`
	SpecRevision   int                `json:"specRevision"`
	Spec           TacticalPuzzleSpec `json:"spec"`
	AttemptCount   int                `json:"attemptCount"`
	ClearCount     int                `json:"clearCount"`
	LikeCount      int                `json:"likeCount"`
	BestTurns      int                `json:"bestTurns"`
	BestPlayerName string             `json:"bestPlayerName"`
	ShareText      string             `json:"shareText"`
	CreatedAtUnix  int64              `json:"createdAtUnix"`
	CombatBonus    int                `json:"combatBonus"` // ALWAYS 0
}

type PuzzleClearRecord struct {
	Cleared   bool
	BestTurns int
	Liked     bool
}

// LiveSpectateEntry summarizes an in-progress battle open for read-only spectating.
type LiveSpectateEntry struct {
	RoomCode          string `json:"roomCode"`
	BattleID          string `json:"battleId"`
	RegionID          string `json:"regionId"`
	FormationID       string `json:"formationId"`
	HostNickname      string `json:"hostNickname"`
	PartySize         int    `json:"partySize"`
	VowMask           int    `json:"vowMask"`
	AllowSpectateChat bool   `json:"allowSpectateChat"`
	SharedVisualTheme string `json:"sharedVisualTheme"`
}

// LightPrivilegePlan defines a zero-daily-checkin, real-Jade convenience & trial privilege plan.
type LightPrivilegePlan struct {
	PlanID            string `json:"planId"`
	Name              string `json:"name"`
	Days              int    `json:"days"`
	PriceJades        int    `json:"priceJades"`
	PriceCNY          int    `json:"priceCny"`
	WelcomeCrackers   int    `json:"welcomeCrackers"`
	WeeklyBonusTrials int    `json:"weeklyBonusTrials"`
	DailyCheckin      bool   `json:"dailyCheckin"` // ALWAYS false
	CombatBonus       int    `json:"combatBonus"`  // ALWAYS 0
	Description       string `json:"description"`
}

var LightPrivilegeCatalog = []LightPrivilegePlan{
	{
		PlanID: "light_30d", Name: "仙途轻享礼遇 · 30天（零打卡）", Days: 30, PriceJades: 300, PriceCNY: 3000,
		WelcomeCrackers: 2, WeeklyBonusTrials: WeeklyPrivilegeTrialCap, DailyCheckin: false, CombatBonus: 0,
		Description: "绝不拆分每日登录领奖！开通即赠 2 发开黑爆竹与永久纪念框，每周额外 3 次任意未拥有外观 1h 随心试穿 + 额外 1 套构筑槽位（叠加上限 180 天，0 战力）。",
	},
	{
		PlanID: "light_90d", Name: "仙途季享礼遇 · 90天（省¥12·零打卡）", Days: 90, PriceJades: 780, PriceCNY: 7800,
		WelcomeCrackers: 5, WeeklyBonusTrials: WeeklyPrivilegeTrialCap, DailyCheckin: false, CombatBonus: 0,
		Description: "90 天高性价比轻享礼遇：开通即赠 5 发开黑爆竹与永久纪念框，享每周 3 次 1h 随心试穿 + 额外 1 套构筑槽位（0 打卡、0 战力）。",
	},
}

func FindLightPrivilegePlan(planID string) (LightPrivilegePlan, bool) {
	for _, p := range LightPrivilegeCatalog {
		if p.PlanID == planID {
			return p, true
		}
	}
	return LightPrivilegePlan{}, false
}

func puzzleHonorTitleForClears(clears int) string {
	switch {
	case clears >= 6:
		return "破局国手"
	case clears >= 3:
		return "弈棋能手"
	case clears >= 1:
		return "初窥门径"
	default:
		return "未入棋局"
	}
}

func (s *Server) seedOfficialPuzzlesLocked() {
	now := time.Now().Unix()
	seeds := []*TacticalPuzzle{
		{
			PuzzleID: "PUZ_official_01", Title: "玄镜破盾 · 截断墨海", Hint: "使用葫小满绝技三【玄镜破甲斩】打断首领蓄力并在 3 步内斩杀",
			AuthorID: "official", AuthorName: "葫云观演武堂", Status: "PUBLISHED", IsOfficial: true, SpecRevision: 1,
			Spec: TacticalPuzzleSpec{
				MaxHeroTurns: 3, HeroHPPercent: 75, StartingOrbs: 8, SpiritID: "char_001", FormationID: "tianfu",
				EnemyKind: "boss", EnemyCount: 1, EnemyHPPercent: 25, EnemyShield: 180, EnemyCharging: true,
			},
			BestTurns: 2, BestPlayerName: "葫云观演武堂", CreatedAtUnix: now, CombatBonus: 0,
		},
		{
			PuzzleID: "PUZ_official_02", Title: "桃华惊风 · 二步清场", Hint: "利用桃枝群攻快速清剿 2 只残血苔团",
			AuthorID: "official", AuthorName: "葫云观演武堂", Status: "PUBLISHED", IsOfficial: true, SpecRevision: 1,
			Spec: TacticalPuzzleSpec{
				MaxHeroTurns: 2, HeroHPPercent: 80, StartingOrbs: 8, SpiritID: "char_002", FormationID: "fengyang",
				EnemyKind: "mob", EnemyCount: 2, EnemyHPPercent: 20, EnemyShield: 0,
			},
			BestTurns: 1, BestPlayerName: "葫云观演武堂", CreatedAtUnix: now, CombatBonus: 0,
		},
		{
			PuzzleID: "PUZ_official_03", Title: "禁招演武 · 绝技二破阵", Hint: "已禁用绝技三！用绝技一/绝技二在 2 步内取胜",
			AuthorID: "official", AuthorName: "葫云观演武堂", Status: "PUBLISHED", IsOfficial: true, SpecRevision: 1,
			Spec: TacticalPuzzleSpec{
				MaxHeroTurns: 2, HeroHPPercent: 90, StartingOrbs: 8, SpiritID: "char_001", FormationID: "huyi",
				EnemyKind: "mob", EnemyCount: 1, EnemyHPPercent: 25, EnemyShield: 60, BannedAction: "skill3",
			},
			BestTurns: 1, BestPlayerName: "葫云观演武堂", CreatedAtUnix: now, CombatBonus: 0,
		},
	}
	for _, p := range seeds {
		p.ShareText = fmt.Sprintf("【葫里乾坤残局】%s | 限%d步 | 最快%d手 | #HULI:%s#", p.Title, p.Spec.MaxHeroTurns, p.BestTurns, p.PuzzleID)
		s.puzzles[p.PuzzleID] = p
		s.puzzleOrder = append(s.puzzleOrder, p.PuzzleID)
	}
}

func validatePuzzleDraft(title string, spec TacticalPuzzleSpec) (TacticalPuzzleSpec, error) {
	trimmed := strings.TrimSpace(title)
	if len([]rune(trimmed)) < 2 || len([]rune(trimmed)) > 24 {
		return spec, fmt.Errorf("puzzle title must be 2..24 chars")
	}
	if spec.MaxHeroTurns < 1 || spec.MaxHeroTurns > 6 {
		return spec, fmt.Errorf("maxHeroTurns must be 1..6")
	}
	if spec.HeroHPPercent == 0 {
		spec.HeroHPPercent = 100
	}
	if spec.HeroHPPercent < 15 || spec.HeroHPPercent > 100 {
		return spec, fmt.Errorf("heroHpPercent must be 15..100")
	}
	if spec.StartingOrbs < 0 || spec.StartingOrbs > 8 {
		return spec, fmt.Errorf("startingOrbs must be 0..8")
	}
	if spec.SpiritID == "" {
		spec.SpiritID = "char_001"
	}
	if spec.FormationID == "" {
		spec.FormationID = "tianfu"
	}
	if spec.EnemyKind == "" {
		spec.EnemyKind = "mob"
	}
	if spec.EnemyKind != "mob" && spec.EnemyKind != "boss" {
		return spec, fmt.Errorf("enemyKind must be mob or boss")
	}
	if spec.EnemyCount == 0 {
		spec.EnemyCount = 1
	}
	if spec.EnemyCount < 1 || spec.EnemyCount > 3 {
		return spec, fmt.Errorf("enemyCount must be 1..3")
	}
	if spec.EnemyHPPercent == 0 {
		spec.EnemyHPPercent = 30
	}
	if spec.EnemyHPPercent < 10 || spec.EnemyHPPercent > 100 {
		return spec, fmt.Errorf("enemyHpPercent must be 10..100")
	}
	if spec.EnemyShield < 0 || spec.EnemyShield > 1200 {
		return spec, fmt.Errorf("enemyShield must be 0..1200")
	}
	switch spec.BannedAction {
	case "", "skill1", "skill2", "skill3":
	default:
		return spec, fmt.Errorf("invalid bannedAction %q", spec.BannedAction)
	}
	return spec, nil
}

// handlePuzzlesRoot serves GET /api/puzzles (list published puzzles + caller's own drafts).
func (s *Server) handlePuzzlesRoot(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "GET required")
		return
	}
	var callerID, honor string
	var cleared int
	if acc := s.authPlayer(r); acc != nil {
		s.mu.RLock()
		callerID = acc.PlayerID
		cleared = acc.Save.PuzzlesCleared
		honor = puzzleHonorTitleForClears(cleared)
		s.mu.RUnlock()
	}

	s.mu.RLock()
	out := make([]TacticalPuzzle, 0, len(s.puzzleOrder))
	for _, pid := range s.puzzleOrder {
		p, ok := s.puzzles[pid]
		if !ok {
			continue
		}
		if p.Status == "PUBLISHED" || (callerID != "" && p.AuthorID == callerID) {
			out = append(out, *p)
		}
	}
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, map[string]any{
		"puzzles":        out,
		"puzzlesCleared": cleared,
		"honorTitle":     honor,
		"zeroRewards":    true,
		"combatBonus":    0,
	})
}

// handlePuzzleAction routes /api/puzzles/draft, /api/puzzles/{id}, /api/puzzles/{id}/start, /api/puzzles/{id}/like.
func (s *Server) handlePuzzleAction(w http.ResponseWriter, r *http.Request) {
	trimmed := strings.TrimPrefix(r.URL.Path, "/api/puzzles/")
	if trimmed == "draft" {
		s.handlePuzzleDraft(w, r)
		return
	}
	parts := strings.Split(trimmed, "/")
	puzzleID := parts[0]

	if len(parts) == 1 && r.Method == http.MethodGet {
		acc := s.authPlayer(r)
		s.mu.RLock()
		p, ok := s.puzzles[puzzleID]
		if !ok || (p.Status != "PUBLISHED" && (acc == nil || p.AuthorID != acc.PlayerID)) {
			s.mu.RUnlock()
			writeErr(w, http.StatusNotFound, "puzzle not found")
			return
		}
		copyP := *p
		s.mu.RUnlock()
		writeJSON(w, http.StatusOK, copyP)
		return
	}

	acc := s.authPlayer(r)
	if acc == nil {
		writeErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	if len(parts) == 2 && r.Method == http.MethodPost {
		switch parts[1] {
		case "start":
			s.handlePuzzleStart(w, r, acc, puzzleID)
			return
		case "like":
			s.handlePuzzleLike(w, acc, puzzleID)
			return
		}
	}
	writeErr(w, http.StatusNotFound, "invalid puzzle route")
}

func (s *Server) handlePuzzleDraft(w http.ResponseWriter, r *http.Request) {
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
		PuzzleID string             `json:"puzzleId"`
		Title    string             `json:"title"`
		Hint     string             `json:"hint"`
		Spec     TacticalPuzzleSpec `json:"spec"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	normSpec, err := validatePuzzleDraft(req.Title, req.Spec)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().Unix()
	if req.PuzzleID != "" {
		p, ok := s.puzzles[req.PuzzleID]
		if !ok || p.AuthorID != acc.PlayerID {
			writeErr(w, http.StatusNotFound, "editable puzzle not found")
			return
		}
		p.Title = strings.TrimSpace(req.Title)
		p.Hint = strings.TrimSpace(req.Hint)
		p.Spec = normSpec
		// Anti-bait-and-switch law: any edit bumps revision & reverts to DRAFT until author re-verifies!
		p.SpecRevision++
		p.Status = "DRAFT"
		p.BestTurns = 0
		p.BestPlayerName = ""
		p.ShareText = fmt.Sprintf("【葫里乾坤残局(待验题)】%s | #HULI:%s#", p.Title, p.PuzzleID)
		writeJSON(w, http.StatusOK, *p)
		return
	}

	// Enforce max 10 authored puzzles per player
	authored := 0
	for _, p := range s.puzzles {
		if p.AuthorID == acc.PlayerID {
			authored++
		}
	}
	if authored >= MaxPuzzlesPerAuthor {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("max %d authored puzzles per player reached", MaxPuzzlesPerAuthor))
		return
	}

	pid := "PUZ_" + randomHex(5)
	skinID := acc.Save.EquippedShareCardSkinID
	if skinID != "" && !hasOwnedOrTrialLocked(&acc.Save, skinID, now) {
		skinID = ""
	}
	p := &TacticalPuzzle{
		PuzzleID:      pid,
		Title:         strings.TrimSpace(req.Title),
		Hint:          strings.TrimSpace(req.Hint),
		AuthorID:      acc.PlayerID,
		AuthorName:    acc.Nickname,
		CardSkinID:    skinID,
		Status:        "DRAFT",
		SpecRevision:  1,
		Spec:          normSpec,
		ShareText:     fmt.Sprintf("【葫里乾坤残局(待验题)】%s | #HULI:%s#", strings.TrimSpace(req.Title), pid),
		CreatedAtUnix: now,
		CombatBonus:   0,
	}
	s.puzzles[pid] = p
	s.puzzleOrder = append(s.puzzleOrder, pid)
	writeJSON(w, http.StatusCreated, *p)
}

func (s *Server) handlePuzzleStart(w http.ResponseWriter, r *http.Request, acc *PlayerAccount, puzzleID string) {
	var req struct {
		IsAuthorVerify bool `json:"isAuthorVerify"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	s.mu.Lock()
	p, ok := s.puzzles[puzzleID]
	if !ok {
		s.mu.Unlock()
		writeErr(w, http.StatusNotFound, "puzzle not found")
		return
	}
	if req.IsAuthorVerify {
		if p.AuthorID != acc.PlayerID {
			s.mu.Unlock()
			writeErr(w, http.StatusForbidden, "only puzzle author can verify draft")
			return
		}
	} else if p.Status != "PUBLISHED" {
		s.mu.Unlock()
		writeErr(w, http.StatusForbidden, "puzzle is not published yet (author must clear verify run first)")
		return
	}
	p.AttemptCount++
	puzCopy := *p
	skinID, roomThemeID, sigilID, emoteID, dmgSkinID, companionPetID := resolveEffectiveVisuals(acc.Save, time.Now().Unix())
	_ = companionPetID
	s.mu.Unlock()

	battleReq := map[string]any{
		"roomCode":          "PUZ_" + puzzleID,
		"regionId":          "huliyun",
		"durationMinutes":   3,
		"formationId":       puzCopy.Spec.FormationID,
		"allowSpectateChat": !acc.Save.SpectateChatDisabled,
		"sharedVisualTheme": roomThemeID,
		"sharedVisualOwner": acc.PlayerID,
		"puzzle": map[string]any{
			"puzzleId":       puzCopy.PuzzleID,
			"title":          puzCopy.Title,
			"specRevision":   puzCopy.SpecRevision,
			"isAuthorVerify": req.IsAuthorVerify,
			"maxHeroTurns":   puzCopy.Spec.MaxHeroTurns,
			"heroHpPercent":  puzCopy.Spec.HeroHPPercent,
			"startingOrbs":   puzCopy.Spec.StartingOrbs,
			"enemyKind":      puzCopy.Spec.EnemyKind,
			"enemyCount":     puzCopy.Spec.EnemyCount,
			"enemyHpPercent": puzCopy.Spec.EnemyHPPercent,
			"enemyShield":    puzCopy.Spec.EnemyShield,
			"enemyCharging":  puzCopy.Spec.EnemyCharging,
			"bannedAction":   puzCopy.Spec.BannedAction,
		},
		"players": []map[string]any{
			{
				"playerId":         acc.PlayerID,
				"nickname":         acc.Nickname,
				"spiritId":         puzCopy.Spec.SpiritID,
				"spiritLevel":      5,
				"equippedSkinId":   skinID,
				"formationSigilId": sigilID,
				"emotePackId":      emoteID,
				"damageSkinId":     dmgSkinID,
				"adFreeOwned":      acc.Save.AdFreeOwned,
			},
		},
	}

	rawBody, _ := json.Marshal(battleReq)
	httpReq, _ := http.NewRequest(http.MethodPost, strings.TrimRight(s.cfg.BattleServerURL, "/")+"/internal/rooms", bytes.NewReader(rawBody))
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-Huli-Secret", s.cfg.SharedSecret)
	resp, err := s.httpCli.Do(httpReq)
	if err != nil {
		writeErr(w, http.StatusBadGateway, "battle server unreachable: "+err.Error())
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		writeErr(w, http.StatusBadGateway, fmt.Sprintf("battle server returned %d", resp.StatusCode))
		return
	}
	var bResp struct {
		BattleID string              `json:"battleId"`
		WsPath   string              `json:"wsPath"`
		Tickets  []battleTicketGrant `json:"tickets"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&bResp); err != nil || len(bResp.Tickets) == 0 {
		writeErr(w, http.StatusBadGateway, "invalid battle response")
		return
	}
	tok := bResp.Tickets[0].Ticket
	writeJSON(w, http.StatusOK, map[string]any{
		"battleId":    bResp.BattleID,
		"battleWsUrl": fmt.Sprintf("%s%s?battleId=%s&playerId=%s&ticket=%s", s.cfg.BattleWsBaseURL, bResp.WsPath, bResp.BattleID, acc.PlayerID, tok),
		"ticket":      tok,
		"puzzle":      puzCopy,
	})
}

func (s *Server) handlePuzzleLike(w http.ResponseWriter, acc *PlayerAccount, puzzleID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.puzzles[puzzleID]
	if !ok || p.Status != "PUBLISHED" {
		writeErr(w, http.StatusNotFound, "published puzzle not found")
		return
	}
	if p.AuthorID == acc.PlayerID {
		writeErr(w, http.StatusBadRequest, "cannot like your own puzzle")
		return
	}
	pm := s.puzzleClears[puzzleID]
	rec := pm[acc.PlayerID]
	if rec == nil || !rec.Cleared {
		writeErr(w, http.StatusBadRequest, "clear this puzzle before liking it")
		return
	}
	if !rec.Liked {
		rec.Liked = true
		p.LikeCount++
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"liked":     true,
		"likeCount": p.LikeCount,
		"puzzle":    *p,
	})
}

// applyPuzzleSettlementLocked records authoritative puzzle clears & auto-publishes author-verified drafts.
func (s *Server) applyPuzzleSettlementLocked(puzzleID string, specRev int, isVerify bool, isWin bool, totalTurns int, playerIDs []string) bool {
	p, ok := s.puzzles[puzzleID]
	if !ok || !isWin {
		return false
	}
	if totalTurns <= 0 {
		totalTurns = 1
	}
	publishedNow := false
	if isVerify && p.SpecRevision == specRev {
		p.Status = "PUBLISHED"
		publishedNow = true
	}
	if s.puzzleClears[puzzleID] == nil {
		s.puzzleClears[puzzleID] = make(map[string]*PuzzleClearRecord)
	}
	for _, pid := range playerIDs {
		acc, ok := s.players[pid]
		if !ok {
			continue
		}
		rec := s.puzzleClears[puzzleID][pid]
		if rec == nil {
			rec = &PuzzleClearRecord{}
			s.puzzleClears[puzzleID][pid] = rec
		}
		if !rec.Cleared {
			rec.Cleared = true
			rec.BestTurns = totalTurns
			p.ClearCount++
			acc.Save.PuzzlesCleared++
			acc.Save.PuzzleHonorTitle = puzzleHonorTitleForClears(acc.Save.PuzzlesCleared)
			acc.Save.Version++
			acc.Save.UpdatedAtUnix = time.Now().Unix()
		} else if totalTurns < rec.BestTurns {
			rec.BestTurns = totalTurns
		}
		if p.BestTurns == 0 || totalTurns < p.BestTurns {
			p.BestTurns = totalTurns
			p.BestPlayerName = acc.Nickname
		}
	}
	if p.Status == "PUBLISHED" {
		p.ShareText = fmt.Sprintf("【葫里乾坤残局】%s | 限%d步 | 最快%d手(%s) | #HULI:%s#",
			p.Title, p.Spec.MaxHeroTurns, p.BestTurns, p.BestPlayerName, p.PuzzleID)
	}
	s.saveToDiskLocked()
	return publishedNow
}

// handleSpectatePref toggles the player's dual-lock spectate chat preference (never blocks spectating itself).
func (s *Server) handleSpectatePref(w http.ResponseWriter, r *http.Request) {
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
		AllowSpectateChat bool `json:"allowSpectateChat"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	s.mu.Lock()
	acc.Save.SpectateChatDisabled = !req.AllowSpectateChat
	acc.Save.Version++
	acc.Save.UpdatedAtUnix = time.Now().Unix()
	s.saveToDiskLocked()
	saveCopy := cloneSave(acc.Save)
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{
		"allowSpectateChat": req.AllowSpectateChat,
		"save":              saveCopy,
	})
}

// handleSpectateLive lists currently active co-op battles open for read-only spectating.
func (s *Server) handleSpectateLive(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "GET required")
		return
	}
	s.mu.RLock()
	list := make([]LiveSpectateEntry, 0)
	for _, rm := range s.rooms {
		if rm.Status != "in_battle" || rm.BattleID == "" {
			continue
		}
		hostName := rm.HostPlayerID
		for _, m := range rm.Members {
			if m.PlayerID == rm.HostPlayerID {
				hostName = m.Nickname
				break
			}
		}
		list = append(list, LiveSpectateEntry{
			RoomCode:          rm.RoomCode,
			BattleID:          rm.BattleID,
			RegionID:          rm.RegionID,
			FormationID:       rm.FormationID,
			HostNickname:      hostName,
			PartySize:         len(rm.Members),
			VowMask:           rm.VowMask,
			AllowSpectateChat: rm.AllowSpectateChat,
			SharedVisualTheme: rm.SharedVisualTheme,
		})
	}
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, map[string]any{"battles": list})
}

// handleRoomSpectate issues a cryptographically role-isolated spectator WS ticket for an active room battle.
func (s *Server) handleRoomSpectate(w http.ResponseWriter, acc *PlayerAccount, code string) {
	s.mu.RLock()
	rm, ok := s.rooms[code]
	if !ok || rm.Status != "in_battle" || rm.BattleID == "" {
		s.mu.RUnlock()
		writeErr(w, http.StatusNotFound, "active battle not found for room")
		return
	}
	battleID := rm.BattleID
	allowChat := rm.AllowSpectateChat
	s.mu.RUnlock()

	rawBody, _ := json.Marshal(map[string]string{
		"playerId": acc.PlayerID,
		"role":     "spectator",
	})
	endpoint := strings.TrimRight(s.cfg.BattleServerURL, "/") + "/internal/rooms/" + battleID + "/ticket"
	httpReq, _ := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(rawBody))
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("X-Huli-Secret", s.cfg.SharedSecret)
	resp, err := s.httpCli.Do(httpReq)
	if err != nil {
		writeErr(w, http.StatusBadGateway, "battle server unreachable: "+err.Error())
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		writeErr(w, http.StatusBadGateway, fmt.Sprintf("spectator ticket failed: %d", resp.StatusCode))
		return
	}
	var tResp struct {
		BattleID string `json:"battleId"`
		PlayerID string `json:"playerId"`
		Ticket   string `json:"ticket"`
		WsPath   string `json:"wsPath"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tResp); err != nil {
		writeErr(w, http.StatusBadGateway, "decode spectator ticket failed")
		return
	}
	wsURL := fmt.Sprintf("%s%s?battleId=%s&playerId=%s&ticket=%s&role=spectator&nickname=%s",
		s.cfg.BattleWsBaseURL, tResp.WsPath, tResp.BattleID, tResp.PlayerID, tResp.Ticket, url.QueryEscape(acc.Nickname))
	writeJSON(w, http.StatusOK, map[string]any{
		"battleId":          tResp.BattleID,
		"roomCode":          code,
		"role":              "spectator",
		"allowSpectateChat": allowChat,
		"ticket":            tResp.Ticket,
		"battleWsUrl":       wsURL,
	})
}

// handlePrivilegePlans returns zero-daily-checkin 30d/90d Light Privilege plans.
func (s *Server) handlePrivilegePlans(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "GET required")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"plans":        LightPrivilegeCatalog,
		"maxStackDays": LightPrivilegeMaxDays,
		"dailyCheckin": false,
		"combatBonus":  0,
	})
}

// handlePrivilegeBuy purchases a 30d/90d anti-chore Light Privilege pass using real SpiritJades ONLY.
func (s *Server) handlePrivilegeBuy(w http.ResponseWriter, r *http.Request) {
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
		PlanID string `json:"planId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	plan, ok := FindLightPrivilegePlan(req.PlanID)
	if !ok || plan.CombatBonus != 0 || plan.DailyCheckin {
		writeErr(w, http.StatusNotFound, "privilege plan not found")
		return
	}

	now := time.Now()
	nowUnix := now.Unix()
	s.mu.Lock()
	defer s.mu.Unlock()
	base := nowUnix
	if acc.Save.LightPrivilegeExpiresAt > base {
		base = acc.Save.LightPrivilegeExpiresAt
	}
	newExp := base + int64(plan.Days)*86400
	maxExp := nowUnix + int64(LightPrivilegeMaxDays)*86400
	if newExp > maxExp {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("light privilege cannot exceed %d stacked days", LightPrivilegeMaxDays))
		return
	}
	if acc.Save.SpiritJades < plan.PriceJades {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("insufficient spiritJades (need %d, have %d)", plan.PriceJades, acc.Save.SpiritJades))
		return
	}
	acc.Save.SpiritJades -= plan.PriceJades
	acc.Save.LightPrivilegeExpiresAt = newExp
	if acc.Save.FireworkStock == nil {
		acc.Save.FireworkStock = make(map[string]int)
	}
	acc.Save.FireworkStock["firework_cracker"] += plan.WelcomeCrackers
	acc.Save.CelebrationFireworks += plan.WelcomeCrackers
	if !containsString(acc.Save.OwnedCosmetics, LightPrivilegeFrameID) {
		acc.Save.OwnedCosmetics = append(acc.Save.OwnedCosmetics, LightPrivilegeFrameID)
	}
	acc.Save.Version++
	acc.Save.UpdatedAtUnix = nowUnix
	s.saveToDiskLocked()

	writeJSON(w, http.StatusOK, map[string]any{
		"purchased":           true,
		"planId":              plan.PlanID,
		"paidJades":           plan.PriceJades,
		"expiresAtUnix":       newExp,
		"welcomeCrackers":     plan.WelcomeCrackers,
		"weeklyBonusTrials":   plan.WeeklyBonusTrials,
		"dailyCheckin":        false,
		"combatBonus":         0,
		"save":                cloneSave(acc.Save),
	})
}
