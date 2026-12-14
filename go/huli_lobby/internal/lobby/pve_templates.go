package lobby

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"net/http"
	"strings"
	"time"
)

const (
	MaxCustomTemplatesPerUser = 12
	MaxCustomTemplatesInStore = 512
	shareCodeAlphabet         = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ" // unambiguous 32-char alphabet (no 0/O/1/I)
)

// CustomPveTemplate mirrors server-battle's player-authored PVE tactical template.
// Strict server-side slider bounds + RewardScale <= 1.0 prevent farming exploits.
type CustomPveTemplate struct {
	TemplateID         string  `json:"templateId"`
	ShareCode          string  `json:"shareCode"` // 6-char shareable code for friends/viewers
	Name               string  `json:"name"`
	AuthorID           string  `json:"authorId"`
	AuthorName         string  `json:"authorName"`
	RegionID           string  `json:"regionId"`
	DurationMinutes    int     `json:"durationMinutes"`
	AIPersonality      string  `json:"aiPersonality"` // balanced, flanker, kiter, disruptor, feinter
	EnemyHPScale       float64 `json:"enemyHpScale"`
	EnemySpeedScale    float64 `json:"enemySpeedScale"`
	SpawnScale         float64 `json:"spawnScale"`
	FeintRatePct       int     `json:"feintRatePct"`
	LLMDirectorEnabled bool    `json:"llmDirectorEnabled"`
	FunEggMode         string  `json:"funEggMode"` // "", golden_toad_rain, reverse_polarity, giant_crit_banter
	RewardScale        float64 `json:"rewardScale"`
	PlayCount          int     `json:"playCount"`
	IsOfficial         bool    `json:"isOfficial"`
	ShareText          string  `json:"shareText"`
	CreatedAtUnix      int64   `json:"createdAtUnix"`
	CombatBonus        int     `json:"combatBonus"` // HARD INVARIANT: ALWAYS 0
}

func validateCustomPveTemplate(in CustomPveTemplate) (CustomPveTemplate, error) {
	out := in
	out.Name = strings.TrimSpace(out.Name)
	runes := []rune(out.Name)
	if len(runes) < 2 || len(runes) > 24 {
		return out, fmt.Errorf("template name must be 2..24 characters")
	}
	if out.RegionID == "" {
		out.RegionID = "huliyun"
	}
	validRegion := false
	for _, rg := range LaunchRegions {
		if rg.ID == out.RegionID {
			validRegion = true
			break
		}
	}
	if !validRegion {
		return out, fmt.Errorf("unknown regionId %q", out.RegionID)
	}
	if out.DurationMinutes != 3 && out.DurationMinutes != 6 && out.DurationMinutes != 12 {
		out.DurationMinutes = 6
	}
	if out.AIPersonality == "" {
		out.AIPersonality = "balanced"
	}
	switch out.AIPersonality {
	case "balanced", "flanker", "kiter", "disruptor", "feinter":
	default:
		return out, fmt.Errorf("invalid aiPersonality %q (must be balanced|flanker|kiter|disruptor|feinter)", out.AIPersonality)
	}
	if out.EnemyHPScale == 0 {
		out.EnemyHPScale = 1.0
	}
	if out.EnemyHPScale < 0.60 || out.EnemyHPScale > 2.20 {
		return out, fmt.Errorf("enemyHpScale must be in [0.60, 2.20]")
	}
	if out.EnemySpeedScale == 0 {
		out.EnemySpeedScale = 1.0
	}
	if out.EnemySpeedScale < 0.75 || out.EnemySpeedScale > 1.50 {
		return out, fmt.Errorf("enemySpeedScale must be in [0.75, 1.50]")
	}
	if out.SpawnScale == 0 {
		out.SpawnScale = 1.0
	}
	if out.SpawnScale < 0.75 || out.SpawnScale > 1.50 {
		return out, fmt.Errorf("spawnScale must be in [0.75, 1.50]")
	}
	if out.FeintRatePct < 0 || out.FeintRatePct > 60 {
		return out, fmt.Errorf("feintRatePct must be in [0, 60]")
	}
	switch out.FunEggMode {
	case "", "golden_toad_rain", "reverse_polarity", "giant_crit_banter":
	default:
		return out, fmt.Errorf("invalid funEggMode %q", out.FunEggMode)
	}
	// Anti-reward-farming clamp: easy custom templates reduce reward; hard ones NEVER exceed 1.0x
	comp := out.EnemyHPScale*0.50 + out.EnemySpeedScale*0.25 + out.SpawnScale*0.25
	if comp >= 1.0 {
		out.RewardScale = 1.0
	} else if comp < 0.40 {
		out.RewardScale = 0.40
	} else {
		out.RewardScale = math.Round(comp*100) / 100
	}
	out.CombatBonus = 0
	return out, nil
}

func (s *Server) seedOfficialPveTemplatesLocked() {
	now := time.Now().Unix()
	seeds := []*CustomPveTemplate{
		{
			TemplateID: "tpl_official_feint", ShareCode: "XM8888", Name: "迎春虚晃演武",
			AuthorID: "official", AuthorName: "葫云观演武堂", RegionID: "huliyun", DurationMinutes: 3,
			AIPersonality: "feinter", EnemyHPScale: 1.10, EnemySpeedScale: 1.05, SpawnScale: 1.00,
			FeintRatePct: 40, LLMDirectorEnabled: true, FunEggMode: "golden_toad_rain",
			RewardScale: 1.0, IsOfficial: true, CreatedAtUnix: now, CombatBonus: 0,
		},
		{
			TemplateID: "tpl_official_disrupt", ShareCode: "BS9966", Name: "墨沼断救极限试炼",
			AuthorID: "official", AuthorName: "葫云观演武堂", RegionID: "mozhao", DurationMinutes: 6,
			AIPersonality: "disruptor", EnemyHPScale: 1.35, EnemySpeedScale: 1.15, SpawnScale: 1.25,
			FeintRatePct: 25, LLMDirectorEnabled: true, FunEggMode: "giant_crit_banter",
			RewardScale: 1.0, IsOfficial: true, CreatedAtUnix: now, CombatBonus: 0,
		},
	}
	for _, tpl := range seeds {
		tpl.ShareText = fmt.Sprintf("【葫里乾坤自定义秘境】%s | 性格:%s | 分享码:%s | #HULI:PVE_%s#", tpl.Name, tpl.AIPersonality, tpl.ShareCode, tpl.ShareCode)
		if _, exists := s.pveTemplates[tpl.ShareCode]; !exists {
			s.pveTemplates[tpl.ShareCode] = tpl
			s.pveTemplateOrder = append(s.pveTemplateOrder, tpl.ShareCode)
		}
	}
}

func (s *Server) nextTemplateShareCodeLocked() string {
	maxIdx := big.NewInt(int64(len(shareCodeAlphabet)))
	for attempt := 0; attempt < 64; attempt++ {
		var sb strings.Builder
		for i := 0; i < 6; i++ {
			n, _ := rand.Int(rand.Reader, maxIdx)
			sb.WriteByte(shareCodeAlphabet[n.Int64()])
		}
		code := sb.String()
		if _, exists := s.pveTemplates[code]; !exists {
			return code
		}
	}
	return strings.ToUpper(randomHex(3))
}

func (s *Server) handlePveTemplatesRoot(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.mu.RLock()
		list := make([]CustomPveTemplate, 0, len(s.pveTemplateOrder))
		for _, code := range s.pveTemplateOrder {
			if tpl, ok := s.pveTemplates[code]; ok {
				list = append(list, *tpl)
			}
		}
		s.mu.RUnlock()
		writeJSON(w, http.StatusOK, map[string]any{
			"templates":   list,
			"combatBonus": 0,
		})

	case http.MethodPost:
		acc := s.authPlayer(r)
		if acc == nil {
			writeErr(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		var req CustomPveTemplate
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid JSON")
			return
		}
		validated, err := validateCustomPveTemplate(req)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}

		s.mu.Lock()
		ownedCount := 0
		for _, tpl := range s.pveTemplates {
			if !tpl.IsOfficial && tpl.AuthorID == acc.PlayerID {
				ownedCount++
			}
		}
		if ownedCount >= MaxCustomTemplatesPerUser {
			s.mu.Unlock()
			writeErr(w, http.StatusBadRequest, fmt.Sprintf("max %d custom PVE templates per player", MaxCustomTemplatesPerUser))
			return
		}
		shareCode := s.nextTemplateShareCodeLocked()
		tpl := &CustomPveTemplate{
			TemplateID:         "tpl_" + randomHex(5),
			ShareCode:          shareCode,
			Name:               validated.Name,
			AuthorID:           acc.PlayerID,
			AuthorName:         acc.Nickname,
			RegionID:           validated.RegionID,
			DurationMinutes:    validated.DurationMinutes,
			AIPersonality:      validated.AIPersonality,
			EnemyHPScale:       validated.EnemyHPScale,
			EnemySpeedScale:    validated.EnemySpeedScale,
			SpawnScale:         validated.SpawnScale,
			FeintRatePct:       validated.FeintRatePct,
			LLMDirectorEnabled: validated.LLMDirectorEnabled,
			FunEggMode:         validated.FunEggMode,
			RewardScale:        validated.RewardScale,
			IsOfficial:         false,
			CreatedAtUnix:      time.Now().Unix(),
			CombatBonus:        0,
		}
		tpl.ShareText = fmt.Sprintf("【葫里乾坤自定义秘境】%s | 性格:%s | 分享码:%s | #HULI:PVE_%s#", tpl.Name, tpl.AIPersonality, tpl.ShareCode, tpl.ShareCode)
		s.pveTemplates[shareCode] = tpl
		s.pveTemplateOrder = append(s.pveTemplateOrder, shareCode)
		if len(s.pveTemplateOrder) > MaxCustomTemplatesInStore {
			for i, oldCode := range s.pveTemplateOrder {
				if old, ok := s.pveTemplates[oldCode]; ok && !old.IsOfficial {
					delete(s.pveTemplates, oldCode)
					s.pveTemplateOrder = append(s.pveTemplateOrder[:i], s.pveTemplateOrder[i+1:]...)
					break
				}
			}
		}
		out := *tpl
		s.saveToDiskLocked()
		s.mu.Unlock()
		writeJSON(w, http.StatusCreated, out)

	default:
		writeErr(w, http.StatusMethodNotAllowed, "GET or POST required")
	}
}

func (s *Server) handlePveTemplateAction(w http.ResponseWriter, r *http.Request) {
	trimmed := strings.TrimPrefix(r.URL.Path, "/api/pve-templates/")
	parts := strings.Split(trimmed, "/")
	code := strings.ToUpper(strings.TrimSpace(parts[0]))
	if code == "" {
		writeErr(w, http.StatusBadRequest, "shareCode required")
		return
	}

	if len(parts) == 1 && r.Method == http.MethodGet {
		s.mu.RLock()
		tpl, ok := s.pveTemplates[code]
		if !ok {
			s.mu.RUnlock()
			writeErr(w, http.StatusNotFound, "PVE template not found")
			return
		}
		out := *tpl
		s.mu.RUnlock()
		writeJSON(w, http.StatusOK, out)
		return
	}

	if len(parts) == 2 && parts[1] == "create-room" && r.Method == http.MethodPost {
		acc := s.authPlayer(r)
		if acc == nil {
			writeErr(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		var req struct {
			SpiritID    string `json:"spiritId"`
			FormationID string `json:"formationId"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)

		s.mu.Lock()
		tpl, ok := s.pveTemplates[code]
		if !ok {
			s.mu.Unlock()
			writeErr(w, http.StatusNotFound, "PVE template share code not found")
			return
		}
		tpl.PlayCount++
		tplCopy := *tpl
		roomCode := s.nextRoomCodeLocked()
		sp := req.SpiritID
		if sp == "" {
			sp = acc.Save.EquippedSpiritID
		}
		formation := FindFormationMeta(req.FormationID)
		weekly := CurrentWeeklyWuXing(time.Now())
		rm := &CoopRoom{
			RoomCode:          roomCode,
			HostPlayerID:      acc.PlayerID,
			RegionID:          tplCopy.RegionID,
			DurationMinutes:   tplCopy.DurationMinutes,
			FormationID:       formation.ID,
			WeeklyAffixID:     weekly.ID,
			WeeklyAffixName:   weekly.Name,
			AllowSpectateChat: !acc.Save.SpectateChatDisabled,
			CustomTemplate:    &tplCopy,
			Affixes:           make([]string, 0),
			Status:            "waiting",
			Members:           []RoomMember{memberFromAccount(acc, sp, true)},
			Celebrations:      make([]RoomCelebration, 0),
			tickets:           make(map[string]string),
		}
		recomputeSharedVisualLocked(rm)
		s.rooms[roomCode] = rm
		roomSnap := cloneRoom(rm)
		s.saveToDiskLocked()
		s.mu.Unlock()

		writeJSON(w, http.StatusCreated, map[string]any{
			"room":     roomSnap,
			"template": tplCopy,
		})
		return
	}

	writeErr(w, http.StatusNotFound, "invalid pve-template route")
}
