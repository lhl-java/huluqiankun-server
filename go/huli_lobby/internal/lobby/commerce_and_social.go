package lobby

import (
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

// CosmeticTrial tracks a 1-hour live trial window without granting permanent ownership.
type CosmeticTrial struct {
	ItemID        string `json:"itemId"`
	Category      string `json:"category"`
	ExpiresAtUnix int64  `json:"expiresAtUnix"`
}

// BundleQuote is a Steam-style Complete-the-Set real-time quote for only missing items.
type BundleQuote struct {
	ID                   string   `json:"id"`
	Name                 string   `json:"name"`
	Description          string   `json:"description"`
	DiscountBps          int      `json:"discountBps"`
	MissingItemIDs       []string `json:"missingItemIds"`
	MissingCount         int      `json:"missingCount"`
	TotalCount           int      `json:"totalCount"`
	OriginalPriceCoins   int      `json:"originalPriceCoins"`
	DiscountedPriceCoins int      `json:"discountedPriceCoins"`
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

// RoomCelebration tracks an in-room party firework celebration where teammates claim small cosmetic coins.
type RoomCelebration struct {
	CelebrationID string   `json:"celebrationId"`
	CasterID      string   `json:"casterId"`
	CasterName    string   `json:"casterName"`
	Label         string   `json:"label"`
	RewardCoins   int      `json:"rewardCoins"`
	CreatedAtUnix int64    `json:"createdAtUnix"`
	ClaimedBy     []string `json:"claimedBy"`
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
		if tr.ExpiresAtUnix > nowUnix {
			kept = append(kept, tr)
		}
	}
	save.ActiveTrials = kept
}

func hasOwnedOrTrialLocked(save *CloudSave, itemID string, nowUnix int64) bool {
	if containsString(save.OwnedCosmetics, itemID) {
		return true
	}
	for _, tr := range save.ActiveTrials {
		if tr.ItemID == itemID && tr.ExpiresAtUnix > nowUnix {
			return true
		}
	}
	return false
}

// resolveEffectiveVisuals returns active permanent or 1h-trial visuals for room/battle propagation.
func resolveEffectiveVisuals(save CloudSave, nowUnix int64) (skinID, roomThemeID, sigilID, emoteID string) {
	skinID = save.EquippedSkinID
	roomThemeID = save.EquippedRoomThemeID
	sigilID = save.EquippedFormationSigilID
	emoteID = save.EquippedEmotePackID
	for _, tr := range save.ActiveTrials {
		if tr.ExpiresAtUnix <= nowUnix {
			continue
		}
		switch tr.Category {
		case "skin":
			skinID = tr.ItemID
		case "room_theme":
			roomThemeID = tr.ItemID
		case "formation_sigil":
			sigilID = tr.ItemID
		case "emote_pack":
			emoteID = tr.ItemID
		}
	}
	return skinID, roomThemeID, sigilID, emoteID
}

func buildBundleQuotes(owned []string) []BundleQuote {
	quotes := make([]BundleQuote, 0, len(CosmeticBundleCatalog))
	for _, b := range CosmeticBundleCatalog {
		missing := make([]string, 0, len(b.ItemIDs))
		orig := 0
		for _, id := range b.ItemIDs {
			if !containsString(owned, id) {
				missing = append(missing, id)
				if it, ok := FindShopItem(id); ok {
					orig += it.PriceCoins
				}
			}
		}
		disc := 0
		if orig > 0 {
			disc = (orig*b.DiscountBps + 9999) / 10000
		}
		quotes = append(quotes, BundleQuote{
			ID:                   b.ID,
			Name:                 b.Name,
			Description:          b.Description,
			DiscountBps:          b.DiscountBps,
			MissingItemIDs:       missing,
			MissingCount:         len(missing),
			TotalCount:           len(b.ItemIDs),
			OriginalPriceCoins:   orig,
			DiscountedPriceCoins: disc,
			Completed:            len(missing) == 0,
			CombatBonus:          0,
		})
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
	if !usedFree {
		acc.Save.UsedFreeTrials = append(acc.Save.UsedFreeTrials, item.ID)
	} else {
		if !req.UseRewardedAd || !req.VoluntaryOptIn {
			writeErr(w, http.StatusBadRequest, "free 1h trial already used; renew with voluntary rewarded ad or Permanent Ad-Free Card")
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

	expiresAt := nowUnix + TrialDurationSeconds
	replaced := false
	for i := range acc.Save.ActiveTrials {
		if acc.Save.ActiveTrials[i].ItemID == item.ID {
			acc.Save.ActiveTrials[i].ExpiresAtUnix = expiresAt
			replaced = true
			break
		}
	}
	if !replaced {
		acc.Save.ActiveTrials = append(acc.Save.ActiveTrials, CosmeticTrial{
			ItemID:        item.ID,
			Category:      item.Category,
			ExpiresAtUnix: expiresAt,
		})
	}
	acc.Save.Version++
	acc.Save.UpdatedAtUnix = nowUnix
	s.saveToDiskLocked()
	writeJSON(w, http.StatusOK, map[string]any{
		"trialActive":   true,
		"itemId":        item.ID,
		"expiresAtUnix": expiresAt,
		"freeTrial":     !usedAd,
		"skippedByCard": skippedByCard,
		"combatBonus":   0,
		"save":          cloneSave(acc.Save),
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

	s.mu.Lock()
	defer s.mu.Unlock()
	missing := make([]ShopItem, 0, len(bundle.ItemIDs))
	orig := 0
	for _, id := range bundle.ItemIDs {
		if !containsString(acc.Save.OwnedCosmetics, id) {
			if it, ok := FindShopItem(id); ok && it.CombatBonus == 0 {
				missing = append(missing, it)
				orig += it.PriceCoins
			}
		}
	}
	if len(missing) == 0 {
		writeErr(w, http.StatusBadRequest, "bundle already completed")
		return
	}
	price := (orig*bundle.DiscountBps + 9999) / 10000
	if req.ExpectedPriceCoins > 0 && req.ExpectedPriceCoins != price {
		writeJSON(w, http.StatusConflict, map[string]any{
			"error":          "bundle quote changed",
			"currentPrice":   price,
			"expectedPrice":  req.ExpectedPriceCoins,
		})
		return
	}
	if acc.Save.CosmeticCoins < price {
		writeErr(w, http.StatusBadRequest, fmt.Sprintf("insufficient cosmeticCoins (need %d, have %d)", price, acc.Save.CosmeticCoins))
		return
	}
	acc.Save.CosmeticCoins -= price
	granted := make([]string, 0, len(missing))
	for _, it := range missing {
		acc.Save.OwnedCosmetics = append(acc.Save.OwnedCosmetics, it.ID)
		applyOwnedCosmeticAutoEquipLocked(&acc.Save, it)
		granted = append(granted, it.ID)
	}
	acc.Save.Version++
	acc.Save.UpdatedAtUnix = time.Now().Unix()
	s.saveToDiskLocked()
	writeJSON(w, http.StatusOK, map[string]any{
		"purchased":     true,
		"bundleId":      bundle.ID,
		"grantedItems":  granted,
		"paidCoins":     price,
		"originalCoins": orig,
		"combatBonus":   0,
		"save":          cloneSave(acc.Save),
	})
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
	case "emote_pack":
		save.EquippedEmotePackID = item.ID
	case "formation_sigil":
		save.EquippedFormationSigilID = item.ID
	case "share_card_skin":
		save.EquippedShareCardSkinID = item.ID
	}
}

// handleRoomCelebrate lets any party member cast a celebration firework in a co-op room (social emotion repeat buy).
func (s *Server) handleRoomCelebrate(w http.ResponseWriter, r *http.Request, acc *PlayerAccount, code string) {
	var req struct {
		AutoBuy bool `json:"autoBuy"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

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

	if acc.Save.CelebrationFireworks > 0 {
		acc.Save.CelebrationFireworks--
	} else if req.AutoBuy {
		if acc.Save.CosmeticCoins < FireworkPriceCoins {
			writeErr(w, http.StatusBadRequest, fmt.Sprintf("need %d cosmeticCoins or 1 firework", FireworkPriceCoins))
			return
		}
		acc.Save.CosmeticCoins -= FireworkPriceCoins
	} else {
		writeErr(w, http.StatusBadRequest, "no party_firework_pack owned; buy one or pass autoBuy=true")
		return
	}

	cel := RoomCelebration{
		CelebrationID: "cel_" + randomHex(6),
		CasterID:      acc.PlayerID,
		CasterName:    acc.Nickname,
		Label:         fmt.Sprintf("🧧 %s 燃放招财庆功礼炮 · 全队各领 +%d 纯外观币！", acc.Nickname, CelebrationRewardCoins),
		RewardCoins:   CelebrationRewardCoins,
		CreatedAtUnix: time.Now().Unix(),
		ClaimedBy:     make([]string, 0),
	}
	rm.Celebrations = append(rm.Celebrations, cel)
	if len(rm.Celebrations) > 5 {
		rm.Celebrations = rm.Celebrations[len(rm.Celebrations)-5:]
	}
	acc.Save.Version++
	acc.Save.UpdatedAtUnix = time.Now().Unix()
	s.saveToDiskLocked()
	writeJSON(w, http.StatusOK, map[string]any{
		"celebration": cel,
		"combatBonus": 0,
		"room":        cloneRoom(rm),
		"save":        cloneSave(acc.Save),
	})
}

// handleRoomCelebrateClaim lets room teammates claim small cosmetic coins (weekly account cap prevents farming).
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
		writeErr(w, http.StatusBadRequest, "already claimed this celebration")
		return
	}
	ensureWeeklyCountersLocked(&acc.Save, now)
	remaining := WeeklyCelebrationCoinCap - acc.Save.WeeklyCelebrationCoins
	if remaining <= 0 {
		writeErr(w, http.StatusBadRequest, "weekly celebration coin cap reached (resets Monday 05:00 UTC+8)")
		return
	}
	grant := target.RewardCoins
	if grant > remaining {
		grant = remaining
	}
	target.ClaimedBy = append(target.ClaimedBy, acc.PlayerID)
	acc.Save.WeeklyCelebrationCoins += grant
	acc.Save.CosmeticCoins += grant
	acc.Save.Version++
	acc.Save.UpdatedAtUnix = now.Unix()
	s.saveToDiskLocked()
	writeJSON(w, http.StatusOK, map[string]any{
		"claimed":               true,
		"rewardCoins":           grant,
		"weeklyClaimedTotal":    acc.Save.WeeklyCelebrationCoins,
		"weeklyCap":             WeeklyCelebrationCoinCap,
		"combatBonus":           0,
		"save":                  cloneSave(acc.Save),
	})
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
