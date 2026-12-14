package lobby

import (
	"crypto/hmac"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

// PassVolumeProgress stores per-volume progress inside the never-expiring Pass Bookshelf.
type PassVolumeProgress struct {
	PassID          string `json:"passId"`
	Owned           bool   `json:"owned"`
	XP              int    `json:"xp"`
	ClaimedTier     int    `json:"claimedTier"`
	OverflowClaimed int    `json:"overflowClaimed"`
}

// PassVolumeStatus is the flat JsonUtility-safe view returned for each bookshelf volume.
type PassVolumeStatus struct {
	PassID          string     `json:"passId"`
	Name            string     `json:"name"`
	Description     string     `json:"description"`
	PriceJades      int        `json:"priceJades"`
	PriceCoins      int        `json:"priceCoins"`
	NeverExpires    bool       `json:"neverExpires"`
	SeasonReset     bool       `json:"seasonReset"`
	Owned           bool       `json:"owned"`
	XP              int        `json:"xp"`
	ClaimedTier     int        `json:"claimedTier"`
	OverflowClaimed int        `json:"overflowClaimed"`
	IsActive        bool       `json:"isActive"`
	Tiers           []PassTier `json:"tiers"`
}

// LoadoutPreset stores a permanent saved spirit+formation+opening+passive configuration.
type LoadoutPreset struct {
	SlotIndex      int    `json:"slotIndex"`
	Name           string `json:"name"`
	SpiritID       string `json:"spiritId"`
	FormationID    string `json:"formationId"`
	OpeningSkillID string `json:"openingSkillId"`
	Passive1ID     string `json:"passive1Id"`
	Passive2ID     string `json:"passive2Id"`
}

// BattleHighlight stores a compact verifiable battle summary for recent/favorite replay pinning.
type BattleHighlight struct {
	BattleID        string `json:"battleId"`
	RegionID        string `json:"regionId"`
	FormationID     string `json:"formationId"`
	WeeklyAffixID   string `json:"weeklyAffixId"`
	VowMask         int    `json:"vowMask"`
	VowCount        int    `json:"vowCount"`
	TotalHeroTurns  int    `json:"totalHeroTurns"`
	WavesCleared    int    `json:"wavesCleared"`
	Result          string `json:"result"`
	MvpPlayerID     string `json:"mvpPlayerId"`
	PartySize       int    `json:"partySize"`
	ShareSummary    string `json:"shareSummary"`
	CompletedAtUnix int64  `json:"completedAtUnix"`
}

// GiftRecord tracks every real-currency cosmetic gift for black-card chargeback revocation (xuanming B2-3).
type GiftRecord struct {
	GiftID        string `json:"giftId"`
	SenderID      string `json:"senderId"`
	RecipientID   string `json:"recipientId"`
	ItemID        string `json:"itemId"`
	PaidJades     int    `json:"paidJades"`
	CreatedAtUnix int64  `json:"createdAtUnix"`
	Revoked       bool   `json:"revoked"`
	RevokedAtUnix int64  `json:"revokedAtUnix"`
}

// CosmeticTrial tracks a 1-hour or 1-match live trial window without granting permanent ownership.
type CosmeticTrial struct {
	ItemID           string `json:"itemId"`
	Category         string `json:"category"`
	TrialMode        string `json:"trialMode,omitempty"`        // "hour" (default) | "match"
	RemainingMatches int    `json:"remainingMatches,omitempty"` // >0 for 1-match trials; auto-revoked on settlement
	ExpiresAtUnix    int64  `json:"expiresAtUnix"`
}

// BundleQuote is a Steam-style Complete-the-Set real-time quote for only missing items.
type BundleQuote struct {
	ID                   string   `json:"id"`
	Name                 string   `json:"name"`
	Description          string   `json:"description"`
	Currency             string   `json:"currency"` // "coins" or "jades"
	DiscountBps          int      `json:"discountBps"`
	MissingItemIDs       []string `json:"missingItemIds"`
	MissingCount         int      `json:"missingCount"`
	TotalCount           int      `json:"totalCount"`
	OriginalPriceCoins   int      `json:"originalPriceCoins"`
	DiscountedPriceCoins int      `json:"discountedPriceCoins"`
	OriginalPriceJades   int      `json:"originalPriceJades"`
	DiscountedPriceJades int      `json:"discountedPriceJades"`
	Completed            bool     `json:"completed"`
	CombatBonus          int      `json:"combatBonus"`
}

// FestivalBoxView is a deterministic CHOOSE_ONE box view filtered by server time window.
type FestivalBoxView struct {
	ID                 string   `json:"id"`
	Name               string   `json:"name"`
	Description        string   `json:"description"`
	GrantMode          string   `json:"grantMode"`
	PriceCoins         int      `json:"priceCoins"`
	OriginalPriceCoins int      `json:"originalPriceCoins"`
	OptionItemIDs      []string `json:"optionItemIds"`
	OptionItemNames    []string `json:"optionItemNames"`
	CombatBonus        int      `json:"combatBonus"`
}

// ChannelCompliance encodes strict channel store compliance (e.g. unlicensed domestic MiniGame IAA-only).
type ChannelCompliance struct {
	PlatformTier string `json:"platformTier"`
	IapAllowed   bool   `json:"iapAllowed"`
	GiftAllowed  bool   `json:"giftAllowed"`
	IaaAllowed   bool   `json:"iaaAllowed"`
	Note         string `json:"note"`
}

// RoomCelebration tracks a Dual-Zero (0 probability, 0 coin minting) festive celebration in a co-op room.
type RoomCelebration struct {
	CelebrationID      string   `json:"celebrationId"`
	ItemID             string   `json:"itemId"`
	Kind               string   `json:"kind"` // cracker, lion_dance, grand_sky
	CasterID           string   `json:"casterId"`
	CasterName         string   `json:"casterName"`
	BlessingTemplateID int      `json:"blessingTemplateId"`
	BlessingText       string   `json:"blessingText"`
	Label              string   `json:"label"`
	FortuneAwarded     int      `json:"fortuneAwarded"`
	RewardCoins        int      `json:"rewardCoins"` // HARD INVARIANT: ALWAYS 0 (Dual-Zero rule!)
	VisualBuffID       string   `json:"visualBuffId"`
	VisualBuffName     string   `json:"visualBuffName"`
	VisualBuffSecs     int      `json:"visualBuffSecs"`
	CheerCount         int      `json:"cheerCount"`
	CreatedAtUnix      int64    `json:"createdAtUnix"`
	ClaimedBy          []string `json:"claimedBy"`
}

// BattleWinRecord stores authoritative win facts from settlement callback so Challenge Cards can never be forged.
type BattleWinRecord struct {
	BattleID        string   `json:"battleId"`
	RegionID        string   `json:"regionId"`
	FormationID     string   `json:"formationId"`
	WeeklyAffixID   string   `json:"weeklyAffixId"`
	VowMask         int      `json:"vowMask"`
	VowCount        int      `json:"vowCount"`
	TotalHeroTurns  int      `json:"totalHeroTurns"`
	PartySize       int      `json:"partySize"`
	WinnerPlayerIDs []string `json:"winnerPlayerIds"`
	CompletedAtUnix int64    `json:"completedAtUnix"`
}

// ChallengeCard represents an authoritative verifiable Trial Vow Challenge Share Card (#HULI:<cardId>#).
type ChallengeCard struct {
	CardID          string `json:"cardId"`
	BattleID        string `json:"battleId"`
	OwnerPlayerID   string `json:"ownerPlayerId"`
	OwnerNickname   string `json:"ownerNickname"`
	RegionID        string `json:"regionId"`
	FormationID     string `json:"formationId"`
	WeeklyAffixID   string `json:"weeklyAffixId"`
	VowMask         int    `json:"vowMask"`
	VowCount        int    `json:"vowCount"`
	BestTurns       int    `json:"bestTurns"`
	PartySize       int    `json:"partySize"`
	CardSkinID      string `json:"cardSkinId"`
	ShareText       string `json:"shareText"`
	AcceptCount     int    `json:"acceptCount"`
	BeatCount       int    `json:"beatCount"`
	CreatedAtUnix   int64  `json:"createdAtUnix"`
	ExpiresAtUnix   int64  `json:"expiresAtUnix"`
	CombatBonus     int    `json:"combatBonus"`
}

func ChannelComplianceFor(platform string) ChannelCompliance {
	tier := ClassifyPlatformTier(platform)
	if tier == "pc_console" {
		return ChannelCompliance{
			PlatformTier: tier,
			IapAllowed:   true,
			GiftAllowed:  true,
			IaaAllowed:   false, // Steam/PC/Console stay 100% ad-free
			Note:         "PC/主机纯净无广告：支持买断/DLC/0数值外观直购与好友赠礼",
		}
	}
	if tier == "minigame_web" && os.Getenv("HULI_MINIGAME_IAA_ONLY") == "1" {
		return ChannelCompliance{
			PlatformTier: tier,
			IapAllowed:   false,
			GiftAllowed:  false,
			IaaAllowed:   true,
			Note:         "国内无版号小游戏合规模式：隐藏全部内购与赠礼，仅开放自愿激励视频",
		}
	}
	return ChannelCompliance{
		PlatformTier: tier,
		IapAllowed:   true,
		GiftAllowed:  true,
		IaaAllowed:   true,
		Note:         "全合规双轨：0数值直购 + 纯自愿周上限激励视频（可买断永久免广告卡）",
	}
}

func ensureWeeklyCountersLocked(save *CloudSave, now time.Time) {
	wk := CurrentWeekKey(now)
	if save.WeeklyKey != wk {
		save.WeeklyKey = wk
		save.WeeklyAdClaims = 0
		save.WeeklyTrialAdClaims = 0
		save.WeeklyPrivilegeTrialsUsed = 0
		save.WeeklyCelebrationCoins = 0
	}
}

func ensurePassBookshelfLocked(save *CloudSave) {
	if save.ActivePassID == "" {
		save.ActivePassID = "pass_spring_journey"
	}
	byID := make(map[string]*PassVolumeProgress, len(save.PassVolumes))
	for i := range save.PassVolumes {
		byID[save.PassVolumes[i].PassID] = &save.PassVolumes[i]
	}
	for _, def := range PassBookshelfCatalog {
		if _, ok := byID[def.ID]; !ok {
			p := PassVolumeProgress{PassID: def.ID}
			if def.ID == "pass_spring_journey" {
				p.Owned = save.PassOwned
				p.XP = save.PassXP
				p.ClaimedTier = save.PassClaimedTier
				p.OverflowClaimed = save.PassOverflowClaimed
			}
			save.PassVolumes = append(save.PassVolumes, p)
		}
	}
	// Keep legacy flat fields in sync with vol 1
	syncLegacyPassFieldsLocked(save)
}

func syncLegacyPassFieldsLocked(save *CloudSave) {
	for i := range save.PassVolumes {
		if save.PassVolumes[i].PassID == "pass_spring_journey" {
			// Merge in case a test wrote legacy fields directly
			if save.PassOwned && !save.PassVolumes[i].Owned {
				save.PassVolumes[i].Owned = true
			}
			if save.PassXP > save.PassVolumes[i].XP {
				save.PassVolumes[i].XP = save.PassXP
			}
			if save.PassClaimedTier > save.PassVolumes[i].ClaimedTier {
				save.PassVolumes[i].ClaimedTier = save.PassClaimedTier
			}
			if save.PassOverflowClaimed > save.PassVolumes[i].OverflowClaimed {
				save.PassVolumes[i].OverflowClaimed = save.PassOverflowClaimed
			}
			save.PassOwned = save.PassVolumes[i].Owned
			save.PassXP = save.PassVolumes[i].XP
			save.PassClaimedTier = save.PassVolumes[i].ClaimedTier
			save.PassOverflowClaimed = save.PassVolumes[i].OverflowClaimed
			return
		}
	}
}

func findVolumeProgressLocked(save *CloudSave, passID string) *PassVolumeProgress {
	ensurePassBookshelfLocked(save)
	if passID == "" {
		passID = save.ActivePassID
	}
	for i := range save.PassVolumes {
		if save.PassVolumes[i].PassID == passID {
			return &save.PassVolumes[i]
		}
	}
	return &save.PassVolumes[0]
}

func pruneExpiredTrialsLocked(save *CloudSave, nowUnix int64) {
	if len(save.ActiveTrials) == 0 {
		return
	}
	kept := save.ActiveTrials[:0]
	for _, tr := range save.ActiveTrials {
		if tr.TrialMode == "match" && tr.RemainingMatches <= 0 {
			continue
		}
		if tr.ExpiresAtUnix > nowUnix {
			kept = append(kept, tr)
		}
	}
	save.ActiveTrials = kept
}

// consumeMatchTrialsLocked decrements 1-match trial counters on battle settlement and auto-revokes expired ones
// (never grants permanent ownership; returns revoked item IDs so UI can prompt wishlist/purchase).
func consumeMatchTrialsLocked(save *CloudSave, nowUnix int64) []string {
	if len(save.ActiveTrials) == 0 {
		return nil
	}
	var revoked []string
	kept := save.ActiveTrials[:0]
	for _, tr := range save.ActiveTrials {
		if tr.TrialMode == "match" {
			tr.RemainingMatches--
			if tr.RemainingMatches <= 0 {
				revoked = append(revoked, tr.ItemID)
				continue
			}
		}
		if tr.ExpiresAtUnix > nowUnix {
			kept = append(kept, tr)
		}
	}
	save.ActiveTrials = kept
	return revoked
}

func hasOwnedOrTrialLocked(save *CloudSave, itemID string, nowUnix int64) bool {
	if containsString(save.OwnedCosmetics, itemID) {
		return true
	}
	for _, tr := range save.ActiveTrials {
		if tr.ItemID == itemID && tr.ExpiresAtUnix > nowUnix && (tr.TrialMode != "match" || tr.RemainingMatches > 0) {
			return true
		}
	}
	return false
}

// resolveEffectiveVisuals returns active permanent or trial visuals for room/battle propagation.
func resolveEffectiveVisuals(save CloudSave, nowUnix int64) (skinID, roomThemeID, sigilID, emoteID, damageSkinID, companionPetID string) {
	skinID = save.EquippedSkinID
	roomThemeID = save.EquippedRoomThemeID
	sigilID = save.EquippedFormationSigilID
	emoteID = save.EquippedEmotePackID
	damageSkinID = save.EquippedDamageSkinID
	companionPetID = save.EquippedCompanionPetID
	if companionPetID == "" {
		companionPetID = "pet_cloud_gourd"
	}
	for _, tr := range save.ActiveTrials {
		if tr.ExpiresAtUnix <= nowUnix || (tr.TrialMode == "match" && tr.RemainingMatches <= 0) {
			continue
		}
		switch tr.Category {
		case "skin":
			skinID = tr.ItemID
		case "companion_pet":
			companionPetID = tr.ItemID
		case "room_theme":
			roomThemeID = tr.ItemID
		case "formation_sigil":
			sigilID = tr.ItemID
		case "emote_pack":
			emoteID = tr.ItemID
		case "damage_skin":
			damageSkinID = tr.ItemID
		}
	}
	return skinID, roomThemeID, sigilID, emoteID, damageSkinID, companionPetID
}

func buildBundleQuotes(owned []string) []BundleQuote {
	quotes := make([]BundleQuote, 0, len(CosmeticBundleCatalog))
	for _, b := range CosmeticBundleCatalog {
		missing := make([]string, 0, len(b.ItemIDs))
		orig := 0
		curr := b.Currency
		if curr == "" {
			curr = "coins"
		}
		for _, id := range b.ItemIDs {
			if !containsString(owned, id) {
				missing = append(missing, id)
				if it, ok := FindShopItem(id); ok {
					if curr == "jades" {
						orig += it.PriceJades
					} else {
						orig += it.PriceCoins
					}
				}
			}
		}
		disc := 0
		if orig > 0 {
			disc = (orig*b.DiscountBps + 9999) / 10000
		}
		q := BundleQuote{
			ID:             b.ID,
			Name:           b.Name,
			Description:    b.Description,
			Currency:       curr,
			DiscountBps:    b.DiscountBps,
			MissingItemIDs: missing,
			MissingCount:   len(missing),
			TotalCount:     len(b.ItemIDs),
			Completed:      len(missing) == 0,
			CombatBonus:    0,
		}
		if curr == "jades" {
			q.OriginalPriceJades = orig
			q.DiscountedPriceJades = disc
		} else {
			q.OriginalPriceCoins = orig
			q.DiscountedPriceCoins = disc
		}
		quotes = append(quotes, q)
	}
	return quotes
}

func buildFestivalBoxes(nowUnix int64) []FestivalBoxView {
	out := make([]FestivalBoxView, 0, len(FestivalBoxCatalog))
	for _, f := range FestivalBoxCatalog {
		if f.StartUnix > 0 && nowUnix < f.StartUnix {
			continue
		}
		if f.EndUnix > 0 && nowUnix >= f.EndUnix {
			continue
		}
		names := make([]string, 0, len(f.OptionItemIDs))
		for _, id := range f.OptionItemIDs {
			if it, ok := FindShopItem(id); ok {
				names = append(names, it.Name)
			} else {
				names = append(names, id)
			}
		}
		out = append(out, FestivalBoxView{
			ID:                 f.ID,
			Name:               f.Name,
			Description:        f.Description,
			GrantMode:          f.GrantMode,
			PriceCoins:         f.PriceCoins,
			OriginalPriceCoins: f.OriginalPriceCoins,
			OptionItemIDs:      append([]string(nil), f.OptionItemIDs...),
			OptionItemNames:    names,
			CombatBonus:        0,
		})
	}
	return out
}

func (s *Server) handlePassSelect(w http.ResponseWriter, r *http.Request) {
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
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if _, ok := FindPassVolume(req.PassID); !ok {
		writeErr(w, http.StatusNotFound, "pass volume not found")
		return
	}
	s.mu.Lock()
	ensurePassBookshelfLocked(&acc.Save)
	acc.Save.ActivePassID = req.PassID
	acc.Save.Version++
	acc.Save.UpdatedAtUnix = time.Now().Unix()
	s.saveToDiskLocked()
	statusResp := buildPassStatusPayload(&acc.Save)
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, statusResp)
}

func buildPassStatusPayload(save *CloudSave) map[string]any {
	ensurePassBookshelfLocked(save)
	shelf := make([]PassVolumeStatus, 0, len(PassBookshelfCatalog))
	activeProg := findVolumeProgressLocked(save, save.ActivePassID)
	for _, def := range PassBookshelfCatalog {
		prog := findVolumeProgressLocked(save, def.ID)
		shelf = append(shelf, PassVolumeStatus{
			PassID:          def.ID,
			Name:            def.Name,
			Description:     def.Description,
			PriceJades:      def.PriceJades,
			PriceCoins:      def.PriceCoins,
			NeverExpires:    true,
			SeasonReset:     false,
			Owned:           prog.Owned,
			XP:              prog.XP,
			ClaimedTier:     prog.ClaimedTier,
			OverflowClaimed: prog.OverflowClaimed,
			IsActive:        def.ID == save.ActivePassID,
			Tiers:           def.Tiers,
		})
	}
	return map[string]any{
		"passId":       save.ActivePassID,
		"activePassId": save.ActivePassID,
		"neverExpires": true,
		"seasonReset":  false,
		"owned":        activeProg.Owned,
		"xp":           activeProg.XP,
		"claimedTier":  activeProg.ClaimedTier,
		"tiers":        NeverExpirePassTiers,
		"bookshelf":    shelf,
	}
}

// handleCosmeticTrial grants a 1-hour live trial (1st time 100% free; renewals via voluntary weekly-capped ad or Ad-Free Card).
func (s *Server) handleCosmeticTrial(w http.ResponseWriter, r *http.Request) {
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
		ItemID         string `json:"itemId"`
		TrialMode      string `json:"trialMode"` // "match" (1-match trial, auto-revoked on settlement) or "hour" (1h default)
		UseRewardedAd  bool   `json:"useRewardedAd"`
		VoluntaryOptIn bool   `json:"voluntaryOptIn"`
		AdCompleted    bool   `json:"adCompleted"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	item, ok := FindShopItem(req.ItemID)
	if !ok || item.CombatBonus != 0 || !IsTrialEligibleCategory(item.Category) {
		writeErr(w, http.StatusBadRequest, "item is not eligible for cosmetic trial")
		return
	}

	now := time.Now()
	nowUnix := now.Unix()
	s.mu.Lock()
	defer s.mu.Unlock()
	ensureWeeklyCountersLocked(&acc.Save, now)
	pruneExpiredTrialsLocked(&acc.Save, nowUnix)

	if containsString(acc.Save.OwnedCosmetics, item.ID) {
		writeJSON(w, http.StatusOK, map[string]any{
			"alreadyOwned": true,
			"trialActive":  false,
			"combatBonus":  0,
			"save":         cloneSave(acc.Save),
		})
		return
	}

	usedFree := containsString(acc.Save.UsedFreeTrials, item.ID)
	skippedByCard := false
	usedAd := false
	privilegeTrial := false
	if !usedFree {
		acc.Save.UsedFreeTrials = append(acc.Save.UsedFreeTrials, item.ID)
	} else if !req.UseRewardedAd && acc.Save.LightPrivilegeExpiresAt > nowUnix && acc.Save.WeeklyPrivilegeTrialsUsed < WeeklyPrivilegeTrialCap {
		// Active Light Privilege grants +3 ad-free weekly 1h cosmetic trial renewals (anti-chore, zero daily login!)
		acc.Save.WeeklyPrivilegeTrialsUsed++
		privilegeTrial = true
	} else {
		if !req.UseRewardedAd || !req.VoluntaryOptIn {
			writeErr(w, http.StatusBadRequest, "free 1h trial already used; renew with voluntary rewarded ad, Permanent Ad-Free Card, or Light Privilege weekly quota")
			return
		}
		if acc.Save.WeeklyTrialAdClaims >= WeeklyTrialAdCap {
			writeErr(w, http.StatusBadRequest, "weekly trial renewal quota reached (resets Monday 05:00 UTC+8)")
			return
		}
		if acc.Save.AdFreeOwned {
			skippedByCard = true
		} else if !req.AdCompleted {
			writeErr(w, http.StatusBadRequest, "complete voluntary rewarded ad or buy card_permanent_ad_free")
			return
		}
		acc.Save.WeeklyTrialAdClaims++
		usedAd = true
	}

	trialMode := "hour"
	remMatches := 0
	if strings.EqualFold(strings.TrimSpace(req.TrialMode), "match") {
		trialMode = "match"
		remMatches = 1
	}
	expiresAt := nowUnix + TrialDurationSeconds
	replaced := false
	for i := range acc.Save.ActiveTrials {
		if acc.Save.ActiveTrials[i].ItemID == item.ID {
			acc.Save.ActiveTrials[i].TrialMode = trialMode
			acc.Save.ActiveTrials[i].RemainingMatches = remMatches
			acc.Save.ActiveTrials[i].ExpiresAtUnix = expiresAt
			replaced = true
			break
		}
	}
	if !replaced {
		acc.Save.ActiveTrials = append(acc.Save.ActiveTrials, CosmeticTrial{
			ItemID:           item.ID,
			Category:         item.Category,
			TrialMode:        trialMode,
			RemainingMatches: remMatches,
			ExpiresAtUnix:    expiresAt,
		})
	}
	acc.Save.Version++
	acc.Save.UpdatedAtUnix = nowUnix
	s.saveToDiskLocked()
	writeJSON(w, http.StatusOK, map[string]any{
		"trialActive":      true,
		"trialMode":        trialMode,
		"remainingMatches": remMatches,
		"itemId":           item.ID,
		"expiresAtUnix":    expiresAt,
		"freeTrial":        !usedAd,
		"privilegeTrial":   privilegeTrial,
		"skippedByCard":    skippedByCard,
		"combatBonus":      0,
		"save":             cloneSave(acc.Save),
	})
}

// handleShopBuyBundle implements Steam-style Complete-the-Set 8.5x missing-item bundles with price quote guard.
func (s *Server) handleShopBuyBundle(w http.ResponseWriter, r *http.Request) {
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
		BundleID           string `json:"bundleId"`
		ExpectedPriceCoins int    `json:"expectedPriceCoins"`
		ExpectedPriceJades int    `json:"expectedPriceJades"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	bundle, ok := FindCosmeticBundle(req.BundleID)
	if !ok || bundle.CombatBonus != 0 {
		writeErr(w, http.StatusNotFound, "bundle not found")
		return
	}
	curr := bundle.Currency
	if curr == "" {
		curr = "coins"
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	missing := make([]ShopItem, 0, len(bundle.ItemIDs))
	orig := 0
	for _, id := range bundle.ItemIDs {
		if !containsString(acc.Save.OwnedCosmetics, id) {
			if it, ok := FindShopItem(id); ok && it.CombatBonus == 0 {
				missing = append(missing, it)
				if curr == "jades" {
					orig += it.PriceJades
				} else {
					orig += it.PriceCoins
				}
			}
		}
	}
	if len(missing) == 0 {
		writeErr(w, http.StatusBadRequest, "bundle already completed")
		return
	}
	price := (orig*bundle.DiscountBps + 9999) / 10000
	expected := req.ExpectedPriceCoins
	if curr == "jades" {
		expected = req.ExpectedPriceJades
	}
	if expected > 0 && expected != price {
		writeJSON(w, http.StatusConflict, map[string]any{
			"error":         "bundle quote changed",
			"currency":      curr,
			"currentPrice":  price,
			"expectedPrice": expected,
		})
		return
	}
	if curr == "jades" {
		if acc.Save.SpiritJades < price {
			writeErr(w, http.StatusBadRequest, fmt.Sprintf("insufficient spiritJades (need %d, have %d)", price, acc.Save.SpiritJades))
			return
		}
		acc.Save.SpiritJades -= price
	} else {
		if acc.Save.CosmeticCoins < price {
			writeErr(w, http.StatusBadRequest, fmt.Sprintf("insufficient cosmeticCoins (need %d, have %d)", price, acc.Save.CosmeticCoins))
			return
		}
		acc.Save.CosmeticCoins -= price
	}
	granted := make([]string, 0, len(missing))
	for _, it := range missing {
		acc.Save.OwnedCosmetics = append(acc.Save.OwnedCosmetics, it.ID)
		applyOwnedCosmeticAutoEquipLocked(&acc.Save, it)
		granted = append(granted, it.ID)
	}
	acc.Save.Version++
	acc.Save.UpdatedAtUnix = time.Now().Unix()
	s.saveToDiskLocked()
	resp := map[string]any{
		"purchased":    true,
		"bundleId":     bundle.ID,
		"currency":     curr,
		"grantedItems": granted,
		"combatBonus":  0,
		"save":         cloneSave(acc.Save),
	}
	if curr == "jades" {
		resp["paidJades"] = price
		resp["originalJades"] = orig
	} else {
		resp["paidCoins"] = price
		resp["originalCoins"] = orig
	}
	writeJSON(w, http.StatusOK, resp)
}

// handleShopBuyFestivalBox grants the player's explicitly chosen cosmetic from a deterministic CHOOSE_ONE box.
func (s *Server) handleShopBuyFestivalBox(w http.ResponseWriter, r *http.Request) {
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
		BoxID           string `json:"boxId"`
		ChosenItemIndex int    `json:"chosenItemIndex"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	box, ok := FindFestivalBox(req.BoxID)
	if !ok || box.CombatBonus != 0 {
		writeErr(w, http.StatusNotFound, "festival box not found")
		return
	}
	nowUnix := time.Now().Unix()
	if (box.StartUnix > 0 && nowUnix < box.StartUnix) || (box.EndUnix > 0 && nowUnix >= box.EndUnix) {
		writeErr(w, http.StatusBadRequest, "festival box not in active sale window")
		return
	}
	if req.ChosenItemIndex < 0 || req.ChosenItemIndex >= len(box.OptionItemIDs) {
		writeErr(w, http.StatusBadRequest, "invalid chosenItemIndex")
		return
	}
	chosenID := box.OptionItemIDs[req.ChosenItemIndex]
	chosenItem, ok := FindShopItem(chosenID)
	if !ok || chosenItem.CombatBonus != 0 {
		writeErr(w, http.StatusBadRequest, "invalid chosen item")
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if containsString(acc.Save.OwnedCosmetics, chosenItem.ID) {
		writeErr(w, http.StatusBadRequest, "chosen cosmetic already owned; pick another option")
		return
	}
	if acc.Save.CosmeticCoins < box.PriceCoins {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("insufficient cosmeticCoins (need %d, have %d)", box.PriceCoins, acc.Save.CosmeticCoins))
		return
	}
	acc.Save.CosmeticCoins -= box.PriceCoins
	acc.Save.OwnedCosmetics = append(acc.Save.OwnedCosmetics, chosenItem.ID)
	applyOwnedCosmeticAutoEquipLocked(&acc.Save, chosenItem)
	acc.Save.Version++
	acc.Save.UpdatedAtUnix = nowUnix
	s.saveToDiskLocked()
	writeJSON(w, http.StatusOK, map[string]any{
		"purchased":   true,
		"boxId":       box.ID,
		"chosenItem":  chosenItem,
		"paidCoins":   box.PriceCoins,
		"combatBonus": 0,
		"save":        cloneSave(acc.Save),
	})
}

func applyOwnedCosmeticAutoEquipLocked(save *CloudSave, item ShopItem) {
	switch item.Category {
	case "ad_free_card":
		save.AdFreeOwned = true
	case "pass":
		ensurePassBookshelfLocked(save)
		for i := range save.PassVolumes {
			if save.PassVolumes[i].PassID == item.ID {
				save.PassVolumes[i].Owned = true
				break
			}
		}
		syncLegacyPassFieldsLocked(save)
	case "room_theme":
		save.EquippedRoomThemeID = item.ID
	case "skin":
		save.EquippedSkinID = item.ID
	case "companion_pet":
		save.EquippedCompanionPetID = item.ID
	case "drop_skin":
		save.EquippedDropSkinID = item.ID
	case "emote_pack":
		save.EquippedEmotePackID = item.ID
	case "formation_sigil":
		save.EquippedFormationSigilID = item.ID
	case "share_card_skin":
		save.EquippedShareCardSkinID = item.ID
	case "damage_skin":
		save.EquippedDamageSkinID = item.ID
	case "dlc":
		if item.ID == "dlc_supporter_pack" {
			// Steam / Overseas Supporter Pack deterministically grants 5 pure cosmetics (0 combat bonus)
			for _, cid := range []string{"room_lantern_fest", "sigil_wuxing_gold", "card_frame_fortune", "vfx_dmg_gold_jade", "emote_coop_banter"} {
				if !containsString(save.OwnedCosmetics, cid) {
					save.OwnedCosmetics = append(save.OwnedCosmetics, cid)
				}
				if sub, ok := FindShopItem(cid); ok {
					applyOwnedCosmeticAutoEquipLocked(save, sub)
				}
			}
		}
	}
}

// handleRoomCelebrate lets any party member cast a Dual-Zero (0 probability, 0 coin minting) celebration in a co-op room.
func (s *Server) handleRoomCelebrate(w http.ResponseWriter, r *http.Request, acc *PlayerAccount, code string) {
	var req struct {
		ItemID             string `json:"itemId"`
		BlessingTemplateID int    `json:"blessingTemplateId"`
		AutoBuy            bool   `json:"autoBuy"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	tier, ok := FindCelebrationTier(req.ItemID)
	if !ok {
		writeErr(w, http.StatusBadRequest, "unknown celebration firework tier")
		return
	}
	if req.BlessingTemplateID < 0 || req.BlessingTemplateID >= len(BlessingTemplates) {
		writeErr(w, http.StatusBadRequest, "invalid blessingTemplateId (must be 0..8)")
		return
	}
	tplID := req.BlessingTemplateID
	if tplID == 0 {
		switch tier.Kind {
		case "lion_dance":
			tplID = 2
		case "grand_sky":
			tplID = 3
		default:
			tplID = 1
		}
	}
	blessingText := BlessingTemplates[tplID]

	s.mu.Lock()
	defer s.mu.Unlock()
	rm, ok := s.rooms[code]
	if !ok {
		writeErr(w, http.StatusNotFound, "room not found")
		return
	}
	inRoom := false
	for _, m := range rm.Members {
		if m.PlayerID == acc.PlayerID {
			inRoom = true
			break
		}
	}
	if !inRoom {
		writeErr(w, http.StatusForbidden, "player not in room")
		return
	}

	if acc.Save.FireworkStock == nil {
		acc.Save.FireworkStock = make(map[string]int)
	}
	if acc.Save.FireworkStock[tier.ItemID] > 0 {
		acc.Save.FireworkStock[tier.ItemID]--
	} else if req.AutoBuy {
		if !ChannelComplianceFor(acc.Platform).IapAllowed {
			writeErr(w, http.StatusForbidden, "IAP disabled in current channel compliance mode")
			return
		}
		if acc.Save.SpiritJades < tier.PriceJades {
			writeErr(w, http.StatusBadRequest, fmt.Sprintf("need %d spiritJades for %s (have %d)", tier.PriceJades, tier.Name, acc.Save.SpiritJades))
			return
		}
		acc.Save.SpiritJades -= tier.PriceJades
	} else {
		writeErr(w, http.StatusBadRequest, "no "+tier.ItemID+" owned; buy one or pass autoBuy=true")
		return
	}

	// Deterministic permanent FortunePoints accumulation -> auto-unlocks milestone pure cosmetics (0 RNG!)
	acc.Save.FortunePoints += tier.FortunePoints
	newlyUnlocked := make([]string, 0)
	for _, ms := range FortuneMilestones {
		if acc.Save.FortunePoints >= ms.Points && !containsString(acc.Save.OwnedCosmetics, ms.RewardItemID) {
			acc.Save.OwnedCosmetics = append(acc.Save.OwnedCosmetics, ms.RewardItemID)
			if it, ok := FindShopItem(ms.RewardItemID); ok {
				applyOwnedCosmeticAutoEquipLocked(&acc.Save, it)
			}
			newlyUnlocked = append(newlyUnlocked, ms.RewardItemID)
		}
	}

	cel := RoomCelebration{
		CelebrationID:      "cel_" + randomHex(6),
		ItemID:             tier.ItemID,
		Kind:               tier.Kind,
		CasterID:           acc.PlayerID,
		CasterName:         acc.Nickname,
		BlessingTemplateID: tplID,
		BlessingText:       blessingText,
		Label:              fmt.Sprintf("🧧 %s 施放【%s】·「%s」点击抱拳得%s！", acc.Nickname, tier.Name, blessingText, tier.VisualBuffName),
		FortuneAwarded:     tier.FortunePoints,
		RewardCoins:        0, // HARD DUAL-ZERO INVARIANT: 0 economic coin minting!
		VisualBuffID:       tier.VisualBuffID,
		VisualBuffName:     tier.VisualBuffName,
		VisualBuffSecs:     tier.VisualBuffSecs,
		CheerCount:         0,
		CreatedAtUnix:      time.Now().Unix(),
		ClaimedBy:          make([]string, 0),
	}
	rm.Celebrations = append(rm.Celebrations, cel)
	if len(rm.Celebrations) > 5 {
		rm.Celebrations = rm.Celebrations[len(rm.Celebrations)-5:]
	}
	acc.Save.Version++
	acc.Save.UpdatedAtUnix = time.Now().Unix()
	s.saveToDiskLocked()
	writeJSON(w, http.StatusOK, map[string]any{
		"celebration":              cel,
		"totalFortunePoints":       acc.Save.FortunePoints,
		"newlyUnlockedShowcaseIds": newlyUnlocked,
		"combatBonus":              0,
		"room":                     cloneRoom(rm),
		"save":                     cloneSave(acc.Save),
	})
}

// handleRoomCelebrateClaim lets teammates cheer/touch lion head for a pure visual headdress buff (0 coins, 0 stats!).
func (s *Server) handleRoomCelebrateClaim(w http.ResponseWriter, r *http.Request, acc *PlayerAccount, code string) {
	var req struct {
		CelebrationID string `json:"celebrationId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	rm, ok := s.rooms[code]
	if !ok {
		writeErr(w, http.StatusNotFound, "room not found")
		return
	}
	inRoom := false
	for _, m := range rm.Members {
		if m.PlayerID == acc.PlayerID {
			inRoom = true
			break
		}
	}
	if !inRoom {
		writeErr(w, http.StatusForbidden, "player not in room")
		return
	}
	var target *RoomCelebration
	for i := range rm.Celebrations {
		if rm.Celebrations[i].CelebrationID == req.CelebrationID {
			target = &rm.Celebrations[i]
			break
		}
	}
	if target == nil {
		writeErr(w, http.StatusNotFound, "celebration not found")
		return
	}
	if containsString(target.ClaimedBy, acc.PlayerID) {
		writeErr(w, http.StatusBadRequest, "already cheered this celebration")
		return
	}
	target.ClaimedBy = append(target.ClaimedBy, acc.PlayerID)
	target.CheerCount++
	if caster, ok := s.players[target.CasterID]; ok {
		caster.Save.CheerReceived++
	}
	expiresAt := now.Unix() + int64(target.VisualBuffSecs)
	acc.Save.Version++
	acc.Save.UpdatedAtUnix = now.Unix()
	s.saveToDiskLocked()
	writeJSON(w, http.StatusOK, map[string]any{
		"claimed":                 true,
		"rewardCoins":             0, // HARD DUAL-ZERO INVARIANT: 0 economic farming!
		"visualBuffId":            target.VisualBuffID,
		"visualBuffName":          target.VisualBuffName,
		"visualBuffExpiresAtUnix": expiresAt,
		"cheerCount":              target.CheerCount,
		"combatBonus":             0,
		"save":                    cloneSave(acc.Save),
	})
}

// handleShopTopup credits official fixed-price Spirit Jades (strictly gated by ChannelCompliance.IapAllowed).
func (s *Server) handleShopTopup(w http.ResponseWriter, r *http.Request) {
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
		writeErr(w, http.StatusForbidden, "IAP top-up disabled in current channel compliance mode")
		return
	}
	var req struct {
		PackID     string `json:"packId"`
		OrderID    string `json:"orderId"`
		ReceiptSig string `json:"receiptSig"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	pack, ok := FindJadeTopupPack(req.PackID)
	if !ok || pack.CombatBonus != 0 {
		writeErr(w, http.StatusNotFound, "topup pack not found")
		return
	}
	orderID := strings.TrimSpace(req.OrderID)
	if s.cfg.RequirePaymentReceipt {
		if orderID == "" || strings.TrimSpace(req.ReceiptSig) == "" {
			writeErr(w, http.StatusForbidden, "verified platform payment receipt (orderId + receiptSig) required")
			return
		}
		expected := SignTopupReceipt(s.cfg.SharedSecret, acc.PlayerID, pack.ID, orderID)
		if !hmac.Equal([]byte(strings.TrimSpace(req.ReceiptSig)), []byte(expected)) {
			writeErr(w, http.StatusForbidden, "invalid payment receipt signature")
			return
		}
	}
	s.mu.Lock()
	if orderID != "" && s.creditedOrders[orderID] {
		snap := cloneSave(acc.Save)
		s.mu.Unlock()
		writeJSON(w, http.StatusOK, map[string]any{
			"credited":    false,
			"duplicate":   true,
			"orderId":     orderID,
			"pack":        pack,
			"spiritJades": snap.SpiritJades,
			"combatBonus": 0,
			"save":        snap,
		})
		return
	}
	if orderID != "" {
		s.creditedOrders[orderID] = true
	}
	acc.Save.SpiritJades += pack.Jades
	acc.Save.Version++
	acc.Save.UpdatedAtUnix = time.Now().Unix()
	s.saveToDiskLocked()
	snap := cloneSave(acc.Save)
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{
		"credited":    true,
		"duplicate":   false,
		"orderId":     orderID,
		"pack":        pack,
		"spiritJades": snap.SpiritJades,
		"combatBonus": 0,
		"save":        snap,
	})
}

// handleInternalGiftRevoke revokes a gifted cosmetic from recipient on black-card payment chargeback (xuanming B2-3).
func (s *Server) handleInternalGiftRevoke(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	if !hmac.Equal([]byte(r.Header.Get("X-Huli-Secret")), []byte(s.cfg.SharedSecret)) {
		writeErr(w, http.StatusUnauthorized, "invalid internal secret")
		return
	}
	var req struct {
		GiftID string `json:"giftId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.giftLogs[req.GiftID]
	if !ok {
		writeErr(w, http.StatusNotFound, "gift record not found")
		return
	}
	if rec.Revoked {
		writeJSON(w, http.StatusOK, map[string]any{"status": "already_revoked", "gift": rec})
		return
	}
	rec.Revoked = true
	rec.RevokedAtUnix = time.Now().Unix()
	if recipient, ok := s.players[rec.RecipientID]; ok {
		kept := make([]string, 0, len(recipient.Save.OwnedCosmetics))
		for _, id := range recipient.Save.OwnedCosmetics {
			if id != rec.ItemID {
				kept = append(kept, id)
			}
		}
		recipient.Save.OwnedCosmetics = kept
		if recipient.Save.EquippedSkinID == rec.ItemID {
			recipient.Save.EquippedSkinID = ""
		}
		if recipient.Save.EquippedRoomThemeID == rec.ItemID {
			recipient.Save.EquippedRoomThemeID = ""
		}
		if recipient.Save.EquippedFormationSigilID == rec.ItemID {
			recipient.Save.EquippedFormationSigilID = ""
		}
		if recipient.Save.EquippedShareCardSkinID == rec.ItemID {
			recipient.Save.EquippedShareCardSkinID = ""
		}
		if recipient.Save.EquippedEmotePackID == rec.ItemID {
			recipient.Save.EquippedEmotePackID = ""
		}
		if recipient.Save.EquippedDamageSkinID == rec.ItemID {
			recipient.Save.EquippedDamageSkinID = ""
		}
		for i := range recipient.Save.PassVolumes {
			if recipient.Save.PassVolumes[i].PassID == rec.ItemID {
				recipient.Save.PassVolumes[i].Owned = false
			}
		}
		syncLegacyPassFieldsLocked(&recipient.Save)
		recipient.Save.Version++
		recipient.Save.UpdatedAtUnix = time.Now().Unix()
	}
	s.saveToDiskLocked()
	writeJSON(w, http.StatusOK, map[string]any{"status": "revoked", "gift": rec})
}

// handleLoadoutPresetUnlock permanently buys +1 loadout preset slot (60 jades, never monthly rent, never locks).
func (s *Server) handleLoadoutPresetUnlock(w http.ResponseWriter, r *http.Request) {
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
	s.mu.Lock()
	defer s.mu.Unlock()
	if acc.Save.ExtraLoadoutSlots >= MaxExtraLoadoutSlots {
		writeErr(w, http.StatusBadRequest, "already reached max permanent loadout preset slots (6)")
		return
	}
	if acc.Save.SpiritJades < LoadoutSlotPriceJades {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("need %d spiritJades to unlock permanent slot (have %d)", LoadoutSlotPriceJades, acc.Save.SpiritJades))
		return
	}
	acc.Save.SpiritJades -= LoadoutSlotPriceJades
	acc.Save.ExtraLoadoutSlots++
	acc.Save.Version++
	acc.Save.UpdatedAtUnix = time.Now().Unix()
	s.saveToDiskLocked()
	writeJSON(w, http.StatusOK, map[string]any{
		"unlocked":       true,
		"totalSlots":     FreeLoadoutSlots + acc.Save.ExtraLoadoutSlots,
		"neverExpires":   true,
		"combatBonus":    0,
		"save":           cloneSave(acc.Save),
	})
}

func (s *Server) handleLoadoutPresetSave(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	acc := s.authPlayer(r)
	if acc == nil {
		writeErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	var req LoadoutPreset
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if err := ValidateLoadout(req.OpeningSkillID, req.Passive1ID, req.Passive2ID); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.SpiritID == "" {
		req.SpiritID = acc.Save.EquippedSpiritID
	}
	req.FormationID = FindFormationMeta(req.FormationID).ID
	if strings.TrimSpace(req.Name) == "" {
		req.Name = fmt.Sprintf("方案 %d", req.SlotIndex)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	maxSlots := FreeLoadoutSlots + acc.Save.ExtraLoadoutSlots
	if acc.Save.LightPrivilegeExpiresAt > time.Now().Unix() {
		maxSlots++
	}
	if req.SlotIndex < 1 || req.SlotIndex > maxSlots {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("slotIndex must be 1..%d", maxSlots))
		return
	}
	replaced := false
	for i := range acc.Save.LoadoutPresets {
		if acc.Save.LoadoutPresets[i].SlotIndex == req.SlotIndex {
			acc.Save.LoadoutPresets[i] = req
			replaced = true
			break
		}
	}
	if !replaced {
		acc.Save.LoadoutPresets = append(acc.Save.LoadoutPresets, req)
	}
	acc.Save.Version++
	acc.Save.UpdatedAtUnix = time.Now().Unix()
	s.saveToDiskLocked()
	writeJSON(w, http.StatusOK, map[string]any{
		"saved":      true,
		"preset":     req,
		"totalSlots": maxSlots,
		"save":       cloneSave(acc.Save),
	})
}

func (s *Server) handleLoadoutPresetApply(w http.ResponseWriter, r *http.Request) {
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
		SlotIndex int `json:"slotIndex"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var found *LoadoutPreset
	for i := range acc.Save.LoadoutPresets {
		if acc.Save.LoadoutPresets[i].SlotIndex == req.SlotIndex {
			found = &acc.Save.LoadoutPresets[i]
			break
		}
	}
	if found == nil {
		writeErr(w, http.StatusNotFound, "loadout preset slot empty")
		return
	}
	acc.Save.EquippedSpiritID = found.SpiritID
	for i := range acc.Save.Spirits {
		if acc.Save.Spirits[i].SpiritID == found.SpiritID {
			acc.Save.Spirits[i].OpeningSkillID = found.OpeningSkillID
			acc.Save.Spirits[i].Passive1ID = found.Passive1ID
			acc.Save.Spirits[i].Passive2ID = found.Passive2ID
			break
		}
	}
	acc.Save.Version++
	acc.Save.UpdatedAtUnix = time.Now().Unix()
	s.saveToDiskLocked()
	writeJSON(w, http.StatusOK, map[string]any{
		"applied": true,
		"preset":  *found,
		"save":    cloneSave(acc.Save),
	})
}

// handleReplayFavorite pins or unpins a battle highlight permanently in the player's FavoriteReplays shelf.
func (s *Server) handleReplayFavorite(w http.ResponseWriter, r *http.Request) {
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
		BattleID string `json:"battleId"`
		Unpin    bool   `json:"unpin"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if req.Unpin {
		kept := make([]BattleHighlight, 0, len(acc.Save.FavoriteReplays))
		for _, h := range acc.Save.FavoriteReplays {
			if h.BattleID != req.BattleID {
				kept = append(kept, h)
			}
		}
		acc.Save.FavoriteReplays = kept
		acc.Save.Version++
		s.saveToDiskLocked()
		writeJSON(w, http.StatusOK, map[string]any{"pinned": false, "save": cloneSave(acc.Save)})
		return
	}
	for _, h := range acc.Save.FavoriteReplays {
		if h.BattleID == req.BattleID {
			writeJSON(w, http.StatusOK, map[string]any{"pinned": true, "alreadyPinned": true, "save": cloneSave(acc.Save)})
			return
		}
	}
	maxFav := FreeFavoriteReplays + acc.Save.ExtraReplaySlots
	if len(acc.Save.FavoriteReplays) >= maxFav {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("favorite replay capacity reached (%d); unpin one or expand slots", maxFav))
		return
	}
	var target *BattleHighlight
	for i := range acc.Save.RecentReplays {
		if acc.Save.RecentReplays[i].BattleID == req.BattleID {
			target = &acc.Save.RecentReplays[i]
			break
		}
	}
	if target == nil {
		writeErr(w, http.StatusNotFound, "battle highlight not found in recent battles")
		return
	}
	acc.Save.FavoriteReplays = append(acc.Save.FavoriteReplays, *target)
	acc.Save.Version++
	acc.Save.UpdatedAtUnix = time.Now().Unix()
	s.saveToDiskLocked()
	writeJSON(w, http.StatusOK, map[string]any{
		"pinned":      true,
		"highlight":   *target,
		"capacity":    maxFav,
		"combatBonus": 0,
		"save":        cloneSave(acc.Save),
	})
}

func (s *Server) handleReplayUnlockSlots(w http.ResponseWriter, r *http.Request) {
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
	s.mu.Lock()
	defer s.mu.Unlock()
	if acc.Save.ExtraReplaySlots >= MaxReplayExpansions*ReplayExpandStep {
		writeErr(w, http.StatusBadRequest, "already reached max favorite replay capacity (25)")
		return
	}
	if acc.Save.SpiritJades < ReplaySlotPriceJades {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("need %d spiritJades (have %d)", ReplaySlotPriceJades, acc.Save.SpiritJades))
		return
	}
	acc.Save.SpiritJades -= ReplaySlotPriceJades
	acc.Save.ExtraReplaySlots += ReplayExpandStep
	acc.Save.Version++
	acc.Save.UpdatedAtUnix = time.Now().Unix()
	s.saveToDiskLocked()
	writeJSON(w, http.StatusOK, map[string]any{
		"expanded":    true,
		"capacity":    FreeFavoriteReplays + acc.Save.ExtraReplaySlots,
		"combatBonus": 0,
		"save":        cloneSave(acc.Save),
	})
}

func (s *Server) handleSpiritChronicle(w http.ResponseWriter, r *http.Request) {
	var owned []string
	if acc := s.authPlayer(r); acc != nil {
		s.mu.RLock()
		owned = append([]string(nil), acc.Save.OwnedCosmetics...)
		s.mu.RUnlock()
	}
	collectedSkins := 0
	for _, entry := range SpiritChronicleCatalog {
		if containsString(owned, entry.SkinID) {
			collectedSkins++
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"entries":         SpiritChronicleCatalog,
		"collectedSkins":  collectedSkins,
		"totalSkins":      len(SpiritChronicleCatalog),
		"seriesCompleted": collectedSkins == len(SpiritChronicleCatalog),
		"combatBonus":     0,
	})
}

// handleRoomAIConfig lets room host add or customize AI companions' spirit, loadout & tactical stance (solo commander mode!).
func (s *Server) handleRoomAIConfig(w http.ResponseWriter, r *http.Request, acc *PlayerAccount, code string) {
	var req struct {
		AIPlayerID     string `json:"aiPlayerId"` // empty = add new AI companion up to MaxPlayersPerRoom
		SpiritID       string `json:"spiritId"`
		OpeningSkillID string `json:"openingSkillId"`
		Passive1ID     string `json:"passive1Id"`
		Passive2ID     string `json:"passive2Id"`
		AIStance       string `json:"aiStance"` // balanced, aggressive, defensive
		Remove         bool   `json:"remove"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	rm, ok := s.rooms[code]
	if !ok {
		writeErr(w, http.StatusNotFound, "room not found")
		return
	}
	if rm.Status != "waiting" {
		writeErr(w, http.StatusConflict, "cannot configure AI after battle started")
		return
	}
	if rm.HostPlayerID != acc.PlayerID {
		writeErr(w, http.StatusForbidden, "only room host can configure AI companions")
		return
	}
	if req.Remove && req.AIPlayerID != "" {
		kept := make([]RoomMember, 0, len(rm.Members))
		for _, m := range rm.Members {
			if m.IsAI && m.PlayerID == req.AIPlayerID {
				continue
			}
			kept = append(kept, m)
		}
		rm.Members = kept
		writeJSON(w, http.StatusOK, cloneRoom(rm))
		return
	}
	stance := req.AIStance
	if stance != "aggressive" && stance != "defensive" {
		stance = "balanced"
	}
	meta := FindSpiritMeta(req.SpiritID)
	openID := req.OpeningSkillID
	if openID == "" {
		openID = meta.DefaultOpening
	}
	p1 := req.Passive1ID
	if p1 == "" {
		p1 = meta.DefaultPassive1
	}
	p2 := req.Passive2ID
	if p2 == "" {
		p2 = meta.DefaultPassive2
	}
	if err := ValidateLoadout(openID, p1, p2); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.AIPlayerID != "" {
		for i := range rm.Members {
			if rm.Members[i].IsAI && rm.Members[i].PlayerID == req.AIPlayerID {
				rm.Members[i].SpiritID = meta.ID
				rm.Members[i].Nickname = meta.Name + "(灵偶)"
				rm.Members[i].OpeningSkillID = openID
				rm.Members[i].Passive1ID = p1
				rm.Members[i].Passive2ID = p2
				rm.Members[i].AIStance = stance
				writeJSON(w, http.StatusOK, cloneRoom(rm))
				return
			}
		}
		writeErr(w, http.StatusNotFound, "AI companion not found in room")
		return
	}
	if len(rm.Members) >= MaxPlayersPerRoom {
		writeErr(w, http.StatusConflict, fmt.Sprintf("room full (max %d)", MaxPlayersPerRoom))
		return
	}
	hostLvl := 1
	if len(rm.Members) > 0 && rm.Members[0].SpiritLevel > 0 {
		hostLvl = rm.Members[0].SpiritLevel
	}
	rm.Members = append(rm.Members, RoomMember{
		PlayerID:       "ai_cfg_" + randomHex(4),
		Nickname:       meta.Name + "(灵偶)",
		SpiritID:       meta.ID,
		SpiritLevel:    hostLvl,
		OpeningSkillID: openID,
		Passive1ID:     p1,
		Passive2ID:     p2,
		AIStance:       stance,
		Ready:          true,
		IsAI:           true,
	})
	writeJSON(w, http.StatusOK, cloneRoom(rm))
}

// handleChallengesRoot handles GET /api/challenges (list recent cards) and POST /api/challenges/create.
func (s *Server) handleChallengesRoot(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		s.mu.RLock()
		list := make([]ChallengeCard, 0, len(s.challengeOrder))
		nowUnix := time.Now().Unix()
		for i := len(s.challengeOrder) - 1; i >= 0 && len(list) < 20; i-- {
			if c, ok := s.challengeCards[s.challengeOrder[i]]; ok && c.ExpiresAtUnix > nowUnix {
				list = append(list, *c)
			}
		}
		s.mu.RUnlock()
		writeJSON(w, http.StatusOK, map[string]any{"cards": list})
		return
	}
	writeErr(w, http.StatusMethodNotAllowed, "GET required")
}

func (s *Server) handleChallengeCreate(w http.ResponseWriter, r *http.Request) {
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
		BattleID   string `json:"battleId"`
		CardSkinID string `json:"cardSkinId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	nowUnix := time.Now().Unix()

	s.mu.Lock()
	defer s.mu.Unlock()
	rec, ok := s.battleRecords[req.BattleID]
	if !ok || !containsString(rec.WinnerPlayerIDs, acc.PlayerID) {
		writeErr(w, http.StatusNotFound, "verified winning battle record not found for player")
		return
	}

	// Idempotent reuse if caller already shared this battleId
	for _, cid := range s.challengeOrder {
		if existing, ok := s.challengeCards[cid]; ok && existing.OwnerPlayerID == acc.PlayerID && existing.BattleID == req.BattleID && existing.ExpiresAtUnix > nowUnix {
			writeJSON(w, http.StatusOK, existing)
			return
		}
	}

	skinID := req.CardSkinID
	if skinID == "" {
		skinID = acc.Save.EquippedShareCardSkinID
	}
	if skinID != "" && !hasOwnedOrTrialLocked(&acc.Save, skinID, nowUnix) {
		skinID = ""
	}

	cardID := "TJC_" + randomHex(5)
	vowText := "常规挑战"
	if rec.VowCount > 0 {
		vowText = fmt.Sprintf("誓约x%d", rec.VowCount)
	}
	shareText := fmt.Sprintf("【葫里乾坤约战】%s | %s | %d手破阵 | #HULI:%s#", rec.RegionID, vowText, rec.TotalHeroTurns, cardID)
	card := &ChallengeCard{
		CardID:        cardID,
		BattleID:      rec.BattleID,
		OwnerPlayerID: acc.PlayerID,
		OwnerNickname: acc.Nickname,
		RegionID:      rec.RegionID,
		FormationID:   rec.FormationID,
		WeeklyAffixID: rec.WeeklyAffixID,
		VowMask:       rec.VowMask,
		VowCount:      rec.VowCount,
		BestTurns:     rec.TotalHeroTurns,
		PartySize:     rec.PartySize,
		CardSkinID:    skinID,
		ShareText:     shareText,
		CreatedAtUnix: nowUnix,
		ExpiresAtUnix: nowUnix + 14*24*3600,
		CombatBonus:   0,
	}
	s.challengeCards[cardID] = card
	s.challengeOrder = append(s.challengeOrder, cardID)

	// Cap 10 active cards per player (FIFO prune)
	ownedIDs := make([]string, 0)
	for _, cid := range s.challengeOrder {
		if c, ok := s.challengeCards[cid]; ok && c.OwnerPlayerID == acc.PlayerID {
			ownedIDs = append(ownedIDs, cid)
		}
	}
	for len(ownedIDs) > MaxChallengeCardsPerUser {
		delete(s.challengeCards, ownedIDs[0])
		ownedIDs = ownedIDs[1:]
	}
	writeJSON(w, http.StatusCreated, card)
}

func (s *Server) handleChallengeAction(w http.ResponseWriter, r *http.Request) {
	trimmed := strings.TrimPrefix(r.URL.Path, "/api/challenges/")
	if trimmed == "create" {
		s.handleChallengeCreate(w, r)
		return
	}
	parts := strings.Split(trimmed, "/")
	cardID := parts[0]

	if len(parts) == 1 && r.Method == http.MethodGet {
		s.mu.RLock()
		c, ok := s.challengeCards[cardID]
		if !ok || c.ExpiresAtUnix <= time.Now().Unix() {
			s.mu.RUnlock()
			writeErr(w, http.StatusNotFound, "challenge card not found or expired")
			return
		}
		out := *c
		s.mu.RUnlock()
		writeJSON(w, http.StatusOK, out)
		return
	}

	if len(parts) == 2 && parts[1] == "accept" && r.Method == http.MethodPost {
		acc := s.authPlayer(r)
		if acc == nil {
			writeErr(w, http.StatusUnauthorized, "unauthorized")
			return
		}
		var req struct {
			SpiritID string `json:"spiritId"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)

		s.mu.Lock()
		c, ok := s.challengeCards[cardID]
		if !ok || c.ExpiresAtUnix <= time.Now().Unix() {
			s.mu.Unlock()
			writeErr(w, http.StatusNotFound, "challenge card not found or expired")
			return
		}
		c.AcceptCount++
		code := s.nextRoomCodeLocked()
		sp := req.SpiritID
		if sp == "" {
			sp = acc.Save.EquippedSpiritID
		}
		weekly := CurrentWeeklyWuXing(time.Now())
		rm := &CoopRoom{
			RoomCode:        code,
			HostPlayerID:    acc.PlayerID,
			RegionID:        c.RegionID,
			DurationMinutes: 3,
			FormationID:     c.FormationID,
			WeeklyAffixID:   weekly.ID,
			WeeklyAffixName: weekly.Name,
			VowMask:         c.VowMask,
			ChallengeCardID: c.CardID,
			Affixes:         make([]string, 0),
			Status:          "waiting",
			Members:         []RoomMember{memberFromAccount(acc, sp, true)},
			Celebrations:    make([]RoomCelebration, 0),
			tickets:         make(map[string]string),
		}
		recomputeSharedVisualLocked(rm)
		s.rooms[code] = rm
		roomSnap := cloneRoom(rm)
		cardSnap := *c
		s.mu.Unlock()

		writeJSON(w, http.StatusCreated, map[string]any{
			"room": roomSnap,
			"card": cardSnap,
		})
		return
	}

	writeErr(w, http.StatusNotFound, "invalid challenge route")
}
