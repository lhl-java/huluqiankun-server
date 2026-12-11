package lobby

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestValidateFairCatalogRejectsP2WAndGacha(t *testing.T) {
	if err := ValidateFairCatalog(FairShopCatalog); err != nil {
		t.Fatalf("official FairShopCatalog must pass validation: %v", err)
	}
	tests := []struct {
		name string
		item ShopItem
	}{
		{"non-zero combat bonus", ShopItem{ID: "bad_sword", CombatBonus: 10}},
		{"gacha item", ShopItem{ID: "bad_box", CombatBonus: 0, IsGacha: true}},
		{"expiring pass", ShopItem{ID: "bad_pass", Category: "pass", Currency: "jades", PriceJades: 180, NeverExpires: false, SeasonReset: true}},
		{"free-coin pass bypass", ShopItem{ID: "bad_free_pass", Category: "pass", Currency: "coins", PriceCoins: 150, NeverExpires: true, SeasonReset: false}},
		{"free-coin ad-free bypass", ShopItem{ID: "bad_free_adfree", Category: "ad_free_card", Currency: "coins", PriceCoins: 180, NeverExpires: true}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidateFairCatalog([]ShopItem{tc.item}); err == nil {
				t.Fatalf("expected validation failure for %s", tc.name)
			}
		})
	}
}

func TestLobbyAuthCloudSaveFairShopRoomSharingAndSettlement(t *testing.T) {
	// Mock battle server
	battleMock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/internal/rooms":
			var req map[string]any
			_ = json.NewDecoder(r.Body).Decode(&req)
			if req["sharedVisualTheme"] != "room_spring_fortune" {
				t.Errorf("expected sharedVisualTheme=room_spring_fortune, got %v", req["sharedVisualTheme"])
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"battleId": "bat_mock_1",
				"wsPath":   "/ws",
				"tickets": []map[string]string{
					{"playerId": "alice", "ticket": "t_alice"},
					{"playerId": "bob", "ticket": "t_bob"},
				},
			})
		case r.URL.Path == "/internal/rooms/bat_mock_1/ticket":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"battleId": "bat_mock_1",
				"playerId": "bob",
				"ticket":   "t_bob_reconnect",
				"wsPath":   "/ws",
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer battleMock.Close()

	srv, err := NewServer(ServerConfig{
		BattleServerURL: battleMock.URL,
		BattleWsBaseURL: "wss://battle.example.com",
		SharedSecret:    "s3cr3t",
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// 1. CORS preflight
	optReq, _ := http.NewRequest(http.MethodOptions, ts.URL+"/api/shop/catalog", nil)
	optResp, err := http.DefaultClient.Do(optReq)
	if err != nil || optResp.StatusCode != http.StatusNoContent {
		t.Fatalf("CORS preflight failed: %v", err)
	}

	// 2. Multi-platform logins (WeChat MiniGame + Steam)
	alice := doLogin(t, ts.URL, "alice", "小满道友", "wechat_minigame")
	bob := doLogin(t, ts.URL, "bob", "砚山道友", "steam")
	if alice.PlatformTier != "minigame_web" || bob.PlatformTier != "pc_console" {
		t.Fatalf("unexpected platform tiers: alice=%s bob=%s", alice.PlatformTier, bob.PlatformTier)
	}
	if !alice.Policy.ZeroPayToWin || !alice.Policy.StaminaUnlimited || !alice.Policy.PassNeverExpires {
		t.Fatalf("fair play policy missing flags: %+v", alice.Policy)
	}

	// 3. Versioned cloud save optimistic locking (stale version -> 409)
	status, _ := doJSON(t, http.MethodPut, ts.URL+"/api/cloud-save", alice.Token, map[string]any{
		"expectedVersion":  alice.Save.Version,
		"equippedSpiritId": "char_002",
	})
	if status != http.StatusOK {
		t.Fatalf("valid cloud save failed: %d", status)
	}
	status, _ = doJSON(t, http.MethodPut, ts.URL+"/api/cloud-save", alice.Token, map[string]any{
		"expectedVersion":  1, // stale!
		"equippedSpiritId": "char_003",
	})
	if status != http.StatusConflict {
		t.Fatalf("expected 409 Conflict for stale save, got %d", status)
	}

	// 4. Dual-currency isolation: Alice cannot buy Permanent Ad-Free Card with free coins until topping up SpiritJades!
	status, _ = doJSON(t, http.MethodPost, ts.URL+"/api/shop/purchase", alice.Token, map[string]string{"itemId": "card_permanent_ad_free"})
	if status != http.StatusBadRequest {
		t.Fatalf("expected 400 when buying jade-only ad_free_card with 0 jades, got %d", status)
	}
	status, _ = doJSON(t, http.MethodPost, ts.URL+"/api/shop/topup", alice.Token, map[string]string{"packId": "topup_12"})
	if status != http.StatusOK {
		t.Fatalf("alice topup_12 failed: %d", status)
	}
	status, _ = doJSON(t, http.MethodPost, ts.URL+"/api/shop/purchase", alice.Token, map[string]string{"itemId": "card_permanent_ad_free"})
	if status != http.StatusOK {
		t.Fatalf("purchase ad_free_card failed: %d", status)
	}
	status, adBody := doJSON(t, http.MethodPost, ts.URL+"/api/ads/rewarded", alice.Token, map[string]any{
		"voluntaryOptIn": true,
		"adCompleted":    false, // Skipped by Permanent Ad-Free Card!
	})
	if status != http.StatusOK || adBody["skippedByCard"] != true {
		t.Fatalf("expected permanent ad-free skip, got status=%d body=%v", status, adBody)
	}

	// Forced ad (voluntaryOptIn=false) MUST be rejected
	status, _ = doJSON(t, http.MethodPost, ts.URL+"/api/ads/rewarded", bob.Token, map[string]any{
		"voluntaryOptIn": false,
		"adCompleted":    true,
	})
	if status != http.StatusBadRequest {
		t.Fatalf("expected forced ad rejection 400, got %d", status)
	}

	// 5. Bob buys room_spring_fortune (free coins) + tops up jades for never-expiring pass_spring_journey (real currency!)
	status, _ = doJSON(t, http.MethodPost, ts.URL+"/api/shop/purchase", bob.Token, map[string]string{"itemId": "room_spring_fortune"})
	if status != http.StatusOK {
		t.Fatalf("bob purchase room_spring_fortune failed: %d", status)
	}
	status, _ = doJSON(t, http.MethodPost, ts.URL+"/api/shop/topup", bob.Token, map[string]string{"packId": "topup_18"})
	if status != http.StatusOK {
		t.Fatalf("bob topup_18 failed: %d", status)
	}
	status, _ = doJSON(t, http.MethodPost, ts.URL+"/api/shop/purchase", bob.Token, map[string]string{"itemId": "pass_spring_journey"})
	if status != http.StatusOK {
		t.Fatalf("bob purchase never-expiring pass failed: %d", status)
	}

	// 6. Alice creates room, Bob joins -> Alice & Bob BOTH get Bob's room_spring_fortune shared theme!
	status, roomBody := doJSON(t, http.MethodPost, ts.URL+"/api/rooms", alice.Token, map[string]any{
		"regionId":        "huliyun",
		"durationMinutes": 3,
		"affixes":         []string{"swift_tide"},
		"spiritId":        "char_001",
	})
	if status != http.StatusCreated {
		t.Fatalf("create room failed: %d", status)
	}
	code := roomBody["roomCode"].(string)
	status, joinBody := doJSON(t, http.MethodPost, ts.URL+"/api/rooms/"+code+"/join", bob.Token, map[string]any{"spiritId": "char_003"})
	if status != http.StatusOK {
		t.Fatalf("join room failed: %d", status)
	}
	if joinBody["sharedVisualTheme"] != "room_spring_fortune" || joinBody["sharedVisualOwner"] != "bob" {
		t.Fatalf("shared room visual theme did not propagate: %v", joinBody)
	}

	// 7. Start battle + Bob reconnect ticket
	status, startBody := doJSON(t, http.MethodPost, ts.URL+"/api/rooms/"+code+"/start", alice.Token, nil)
	if status != http.StatusOK || startBody["battleId"] != "bat_mock_1" {
		t.Fatalf("start battle failed: status=%d body=%v", status, startBody)
	}
	status, reconnBody := doJSON(t, http.MethodPost, ts.URL+"/api/rooms/"+code+"/reconnect-ticket", bob.Token, nil)
	if status != http.StatusOK || reconnBody["ticket"] != "t_bob_reconnect" {
		t.Fatalf("reconnect ticket failed: status=%d body=%v", status, reconnBody)
	}

	// 8. Idempotent settlement callback -> Pass XP -> sequential tier 1 claim + achievements
	settleReqBody, _ := json.Marshal(map[string]any{
		"battleId":          "bat_mock_1",
		"roomCode":          code,
		"regionId":          "huliyun",
		"result":            "victory",
		"wavesCleared":      2,
		"bossDefeated":      true,
		"noDownClear":       true,
		"sharedVisualTheme": "room_spring_fortune",
		"visualCombatBonus": 0,
		"spiritShards":      120,
		"cosmeticCoins":     60,
		"passXp":            180,
		"players":           []map[string]string{{"playerId": "alice"}, {"playerId": "bob"}},
	})
	sReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/internal/settlement", bytes.NewReader(settleReqBody))
	sReq.Header.Set("X-Huli-Secret", "s3cr3t")
	sResp, err := http.DefaultClient.Do(sReq)
	if err != nil || sResp.StatusCode != http.StatusOK {
		t.Fatalf("settlement callback failed: err=%v resp=%v", err, sResp)
	}
	_ = sResp.Body.Close()

	// Duplicate settlement must be idempotent
	sReq2, _ := http.NewRequest(http.MethodPost, ts.URL+"/internal/settlement", bytes.NewReader(settleReqBody))
	sReq2.Header.Set("X-Huli-Secret", "s3cr3t")
	sResp2, _ := http.DefaultClient.Do(sReq2)
	var dupBody map[string]any
	_ = json.NewDecoder(sResp2.Body).Decode(&dupBody)
	_ = sResp2.Body.Close()
	if dupBody["status"] != "already_settled" {
		t.Fatalf("expected already_settled on duplicate callback, got %v", dupBody)
	}

	// Bob claims never-expiring Pass Tier 1 sequentially (tier 2 out-of-order must fail!)
	status, _ = doJSON(t, http.MethodPost, ts.URL+"/api/pass/claim", bob.Token, map[string]int{"tier": 2})
	if status != http.StatusBadRequest {
		t.Fatalf("expected out-of-order pass claim 400, got %d", status)
	}
	status, claimBody := doJSON(t, http.MethodPost, ts.URL+"/api/pass/claim", bob.Token, map[string]int{"tier": 1})
	if status != http.StatusOK || claimBody["neverExpires"] != true {
		t.Fatalf("tier 1 pass claim failed: status=%d body=%v", status, claimBody)
	}
}

func TestFreeLoadoutRotationMatchmakingBackfillAndPassOverflow(t *testing.T) {
	battleMock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/internal/rooms" {
			var req struct {
				FormationID   string `json:"formationId"`
				WeeklyAffixID string `json:"weeklyAffixId"`
				Players       []struct {
					PlayerID       string `json:"playerId"`
					OpeningSkillID string `json:"openingSkillId"`
					Passive1ID     string `json:"passive1Id"`
					Passive2ID     string `json:"passive2Id"`
					IsAI           bool   `json:"isAi"`
				} `json:"players"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			if req.WeeklyAffixID == "" {
				t.Errorf("expected frozen weeklyAffixId in battle create payload")
			}
			tickets := make([]map[string]string, 0, len(req.Players))
			for _, p := range req.Players {
				tickets = append(tickets, map[string]string{"playerId": p.PlayerID, "ticket": "tk_" + p.PlayerID})
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"battleId": "bat_mm_1",
				"wsPath":   "/ws",
				"tickets":  tickets,
			})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer battleMock.Close()

	srv, err := NewServer(ServerConfig{
		BattleServerURL: battleMock.URL,
		BattleWsBaseURL: "wss://battle.example.com",
		SharedSecret:    "s3cr3t",
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// 1. Rotation & catalog endpoint
	status, rotBody := doJSON(t, http.MethodGet, ts.URL+"/api/rotation/current", "", nil)
	if status != http.StatusOK || rotBody["zeroPayToWin"] != true {
		t.Fatalf("rotation endpoint failed: status=%d body=%v", status, rotBody)
	}

	p1 := doLogin(t, ts.URL, "p1", "小满一", "steam")
	p2 := doLogin(t, ts.URL, "p2", "桃枝二", "wechat_minigame")
	p3 := doLogin(t, ts.URL, "p3", "砚山三", "android")

	// 2. Free spirit loadout validation (reject same exclusiveGroup, accept valid distinct groups)
	status, _ = doJSON(t, http.MethodPost, ts.URL+"/api/spirits/loadout", p1.Token, map[string]string{
		"spiritId":       "char_001",
		"openingSkillId": "open_mirror_copy",
		"passive1Id":     "pas_break_edge",
		"passive2Id":     "pas_breaker_wrath", // same offense group!
	})
	if status != http.StatusBadRequest {
		t.Fatalf("expected 400 for colliding passive exclusiveGroup, got %d", status)
	}
	status, _ = doJSON(t, http.MethodPost, ts.URL+"/api/spirits/loadout", p1.Token, map[string]string{
		"spiritId":       "char_001",
		"openingSkillId": "open_mirror_copy",
		"passive1Id":     "pas_break_edge",
		"passive2Id":     "pas_pursuit_vulnerable",
	})
	if status != http.StatusOK {
		t.Fatalf("valid free loadout update failed: %d", status)
	}

	// 3. Premade 2-player indivisible party backfill + solo p3 -> forms 3-player matched battle!
	status, roomBody := doJSON(t, http.MethodPost, ts.URL+"/api/rooms", p1.Token, map[string]any{
		"regionId": "huliyun", "durationMinutes": 3, "formationId": "huyi", "spiritId": "char_001",
	})
	if status != http.StatusCreated {
		t.Fatalf("create premade room failed: %d", status)
	}
	code := roomBody["roomCode"].(string)
	status, _ = doJSON(t, http.MethodPost, ts.URL+"/api/rooms/"+code+"/join", p2.Token, map[string]any{"spiritId": "char_002"})
	if status != http.StatusOK {
		t.Fatalf("p2 join premade failed: %d", status)
	}

	// Enqueue premade (size 2) seeking targetSize=3 with allowAnyRegion=false
	status, mq1 := doJSON(t, http.MethodPost, ts.URL+"/api/match/enqueue", p1.Token, map[string]any{
		"roomCode": code, "targetSize": 3, "allowAnyRegion": false,
	})
	if status != http.StatusOK || mq1["status"] != "searching" || int(mq1["partySize"].(float64)) != 2 {
		t.Fatalf("unexpected premade enqueue response: status=%d body=%v", status, mq1)
	}
	// p3 enqueues in DIFFERENT region with allowAnyRegion=true -> must NOT match because p1 did not consent!
	status, mq3Diff := doJSON(t, http.MethodPost, ts.URL+"/api/match/enqueue", p3.Token, map[string]any{
		"regionId": "taoxi", "durationMinutes": 3, "targetSize": 3, "spiritId": "char_003", "allowAnyRegion": true,
	})
	if status != http.StatusOK || mq3Diff["status"] != "searching" {
		t.Fatalf("two-way consent violated: p3 matched without p1 consent: %v", mq3Diff)
	}
	// p3 switches to matching region "huliyun" -> instant match with indivisible premade (2+1 = 3)!
	status, mq3Same := doJSON(t, http.MethodPost, ts.URL+"/api/match/enqueue", p3.Token, map[string]any{
		"regionId": "huliyun", "durationMinutes": 3, "targetSize": 3, "spiritId": "char_003",
	})
	if status != http.StatusOK || mq3Same["status"] != "matched" || mq3Same["battleId"] != "bat_mm_1" {
		t.Fatalf("expected premade(2)+solo(1)=3 match, got status=%d body=%v", status, mq3Same)
	}

	// 4. Instant AI companion backfill up to 5-player flexible cap (solo p3 -> fills 4 complementary AI spirits)
	status, aiFill := doJSON(t, http.MethodPost, ts.URL+"/api/match/fill-ai", p3.Token, map[string]any{
		"regionId": "huliyun", "durationMinutes": 3, "targetSize": 5, "spiritId": "char_003",
	})
	if status != http.StatusOK || aiFill["aiFilled"] != true || aiFill["battleId"] != "bat_mm_1" {
		t.Fatalf("fill-ai 5p failed: status=%d body=%v", status, aiFill)
	}
	aiRoom := aiFill["room"].(map[string]any)
	if len(aiRoom["members"].([]any)) != 5 {
		t.Fatalf("expected 5 members in 5p AI-filled room, got %d", len(aiRoom["members"].([]any)))
	}

	// 4b. Flexible 1-5 private room: 5 players can join (6th rejected with 409), and 4p premade auto-targets 5!
	p4 := doLogin(t, ts.URL, "p4", "铃溪四", "ios")
	p5 := doLogin(t, ts.URL, "p5", "青葫五", "pc")
	p6 := doLogin(t, ts.URL, "p6", "六号道友", "pc")
	status, r5 := doJSON(t, http.MethodPost, ts.URL+"/api/rooms", p1.Token, map[string]any{"regionId": "taoxi", "durationMinutes": 3, "spiritId": "char_001"})
	if status != http.StatusCreated {
		t.Fatalf("create 5p room failed: %d", status)
	}
	code5 := r5["roomCode"].(string)
	for _, m := range []struct{ tok, sp string }{{p2.Token, "char_002"}, {p3.Token, "char_003"}, {p4.Token, "char_004"}} {
		st, _ := doJSON(t, http.MethodPost, ts.URL+"/api/rooms/"+code5+"/join", m.tok, map[string]any{"spiritId": m.sp})
		if st != http.StatusOK {
			t.Fatalf("join 4p premade failed: %d", st)
		}
	}
	// 4p premade enqueues without explicit targetSize -> automatically seeks 5th player!
	status, mq4 := doJSON(t, http.MethodPost, ts.URL+"/api/match/enqueue", p1.Token, map[string]any{"roomCode": code5})
	if status != http.StatusOK || int(mq4["targetSize"].(float64)) != 5 || int(mq4["partySize"].(float64)) != 4 {
		t.Fatalf("expected 4p premade auto-target 5, got status=%d body=%v", status, mq4)
	}
	// 5th player joins the private room directly -> auto-cancels stale 4p queue & fills room to 5/5!
	status, joined5 := doJSON(t, http.MethodPost, ts.URL+"/api/rooms/"+code5+"/join", p5.Token, map[string]any{"spiritId": "char_001"})
	if status != http.StatusOK || len(joined5["members"].([]any)) != 5 {
		t.Fatalf("5th player join failed: status=%d body=%v", status, joined5)
	}
	// 6th player MUST be rejected with 409 Conflict
	status, _ = doJSON(t, http.MethodPost, ts.URL+"/api/rooms/"+code5+"/join", p6.Token, map[string]any{"spiritId": "char_002"})
	if status != http.StatusConflict {
		t.Fatalf("expected 409 room full for 6th player, got %d", status)
	}

	// 5. Never-expiring Pass overflow retroactive catch-up claim
	srv.mu.Lock()
	srv.players["p1"].Save.PassOwned = true
	srv.players["p1"].Save.PassClaimedTier = PassMaxTier
	srv.players["p1"].Save.PassXP = PassFinalTierRequiredXP + 2*PassOverflowStepXP
	srv.mu.Unlock()
	status, ov := doJSON(t, http.MethodPost, ts.URL+"/api/pass/claim-overflow", p1.Token, nil)
	if status != http.StatusOK || int(ov["claimedSteps"].(float64)) != 2 || int(ov["rewardCoins"].(float64)) != 2*PassOverflowRewardCoins {
		t.Fatalf("pass overflow catch-up failed: status=%d body=%v", status, ov)
	}
}

func TestV3BookshelfTrialsBundlesFireworksAndChallengeCards(t *testing.T) {
	srv, err := NewServer(ServerConfig{
		BattleServerURL: "http://127.0.0.1:19999",
		BattleWsBaseURL: "ws://127.0.0.1:19999",
		SharedSecret:    "s3cr3t",
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	alice := doLogin(t, ts.URL, "v3_alice", "小满V3", "wechat_minigame")
	bob := doLogin(t, ts.URL, "v3_bob", "砚山V3", "steam")
	if bob.Compliance.IaaAllowed || !bob.Compliance.IapAllowed {
		t.Fatalf("Steam PC must be ad-free and IAP-allowed: %+v", bob.Compliance)
	}

	// 1. 1-hour free live cosmetic trial -> propagates into room visual WITHOUT permanent ownership
	status, tr1 := doJSON(t, http.MethodPost, ts.URL+"/api/cosmetics/trial", alice.Token, map[string]any{
		"itemId": "room_spring_fortune",
	})
	if status != http.StatusOK || tr1["trialActive"] != true || tr1["freeTrial"] != true {
		t.Fatalf("first free 1h trial failed: status=%d body=%v", status, tr1)
	}
	// Second trial without voluntary ad must fail
	status, _ = doJSON(t, http.MethodPost, ts.URL+"/api/cosmetics/trial", alice.Token, map[string]any{
		"itemId": "room_spring_fortune",
	})
	if status != http.StatusBadRequest {
		t.Fatalf("expected 400 on second trial without ad, got %d", status)
	}
	// Alice creates a room -> active 1h trial room_spring_fortune visually shares to party!
	status, rmBody := doJSON(t, http.MethodPost, ts.URL+"/api/rooms", alice.Token, map[string]any{
		"regionId": "huliyun", "durationMinutes": 3, "vowMask": 5, "spiritId": "char_001",
	})
	if status != http.StatusCreated || rmBody["sharedVisualTheme"] != "room_spring_fortune" || int(rmBody["vowMask"].(float64)) != 5 {
		t.Fatalf("trial room theme or vowMask missing: status=%d body=%v", status, rmBody)
	}
	code := rmBody["roomCode"].(string)
	status, _ = doJSON(t, http.MethodPost, ts.URL+"/api/rooms/"+code+"/join", bob.Token, map[string]any{"spiritId": "char_003"})
	if status != http.StatusOK {
		t.Fatalf("bob join failed: %d", status)
	}

	// 2. V4 Dual-Zero Room Celebration Firework (topup jades -> cast ¥1 cracker -> 0 coins minted, pure visual buff + auto-unlock bubble!)
	status, _ = doJSON(t, http.MethodPost, ts.URL+"/api/shop/topup", bob.Token, map[string]string{"packId": "topup_30"})
	if status != http.StatusOK {
		t.Fatalf("bob topup_30 failed: %d", status)
	}
	status, celResp := doJSON(t, http.MethodPost, ts.URL+"/api/rooms/"+code+"/celebrate", bob.Token, map[string]any{
		"itemId": "firework_cracker", "blessingTemplateId": 1, "autoBuy": true,
	})
	if status != http.StatusOK || celResp["combatBonus"].(float64) != 0 || int(celResp["totalFortunePoints"].(float64)) != 10 {
		t.Fatalf("room celebrate failed: status=%d body=%v", status, celResp)
	}
	celID := celResp["celebration"].(map[string]any)["celebrationId"].(string)
	status, claimResp := doJSON(t, http.MethodPost, ts.URL+"/api/rooms/"+code+"/celebrate/claim", alice.Token, map[string]any{"celebrationId": celID})
	if status != http.StatusOK || int(claimResp["rewardCoins"].(float64)) != 0 || claimResp["visualBuffId"] != "buff_mini_fu" {
		t.Fatalf("alice cheer celebration failed (expected 0 coins + pure visual buff): status=%d body=%v", status, claimResp)
	}
	status, _ = doJSON(t, http.MethodPost, ts.URL+"/api/rooms/"+code+"/celebrate/claim", alice.Token, map[string]any{"celebrationId": celID})
	if status != http.StatusBadRequest {
		t.Fatalf("duplicate celebration cheer must be rejected, got %d", status)
	}

	// 3. Deterministic CHOOSE_ONE Festival Box + Steam-style 8.5x Complete-the-Set Bundle
	status, fbox := doJSON(t, http.MethodPost, ts.URL+"/api/shop/buy-festival-box", alice.Token, map[string]any{
		"boxId": "fest_spring_choose_one", "chosenItemIndex": 1, // sigil_wuxing_gold (90 coins) for 85 coins!
	})
	if status != http.StatusOK || fbox["combatBonus"].(float64) != 0 {
		t.Fatalf("festival choose-one box failed: status=%d body=%v", status, fbox)
	}
	// Now Alice owns sigil_wuxing_gold -> bundle_battle_showcase missing only sigil_lotus_jade (90) + card_frame_fortune (70) = 160 * 0.85 = 136!
	status, _ = doJSON(t, http.MethodPost, ts.URL+"/api/shop/buy-bundle", alice.Token, map[string]any{
		"bundleId": "bundle_battle_showcase", "expectedPriceCoins": 999, // stale quote -> 409!
	})
	if status != http.StatusConflict {
		t.Fatalf("expected 409 quote drift for stale bundle price, got %d", status)
	}
	status, bResp := doJSON(t, http.MethodPost, ts.URL+"/api/shop/buy-bundle", alice.Token, map[string]any{
		"bundleId": "bundle_battle_showcase", "expectedPriceCoins": 136,
	})
	if status != http.StatusOK || int(bResp["paidCoins"].(float64)) != 136 || int(bResp["combatBonus"].(float64)) != 0 {
		t.Fatalf("complete-the-set 8.5x bundle failed: status=%d body=%v", status, bResp)
	}

	// 4. Never-Expiring Pass Bookshelf: switch to Vol 2 (pass_peach_rain), buy, pour XP via settlement, claim Tier 1!
	status, _ = doJSON(t, http.MethodPost, ts.URL+"/api/pass/select", bob.Token, map[string]string{"passId": "pass_peach_rain"})
	if status != http.StatusOK {
		t.Fatalf("pass select Vol 2 failed: %d", status)
	}
	status, _ = doJSON(t, http.MethodPost, ts.URL+"/api/shop/purchase", bob.Token, map[string]string{"itemId": "pass_peach_rain"})
	if status != http.StatusOK {
		t.Fatalf("buy pass_peach_rain failed: %d", status)
	}

	// 5. Verified settlement records win -> Authoritative Challenge Card -> Bob beats Alice's turns -> vow_record_breaker!
	settle1, _ := json.Marshal(map[string]any{
		"battleId": "bat_v3_1", "roomCode": code, "regionId": "huliyun", "formationId": "huyi",
		"weeklyAffixId": "wuxing_metal", "vowMask": 5, "vowCount": 2, "totalHeroTurns": 8,
		"result": "victory", "wavesCleared": 2, "visualCombatBonus": 0,
		"spiritShards": 100, "cosmeticCoins": 40, "passXp": 150,
		"players": []map[string]string{{"playerId": "v3_alice"}, {"playerId": "v3_bob"}},
	})
	req1, _ := http.NewRequest(http.MethodPost, ts.URL+"/internal/settlement", bytes.NewReader(settle1))
	req1.Header.Set("X-Huli-Secret", "s3cr3t")
	resp1, _ := http.DefaultClient.Do(req1)
	if resp1.StatusCode != http.StatusOK {
		t.Fatalf("settlement 1 failed: %d", resp1.StatusCode)
	}
	_ = resp1.Body.Close()

	// Bob claims Vol 2 Tier 1 (XP poured into active pass_peach_rain!)
	status, vol2Claim := doJSON(t, http.MethodPost, ts.URL+"/api/pass/claim", bob.Token, map[string]any{"passId": "pass_peach_rain", "tier": 1})
	if status != http.StatusOK || vol2Claim["passId"] != "pass_peach_rain" {
		t.Fatalf("Vol 2 pass claim failed: status=%d body=%v", status, vol2Claim)
	}

	// Alice cannot forge a challenge card for nonexistent battleId
	status, _ = doJSON(t, http.MethodPost, ts.URL+"/api/challenges/create", alice.Token, map[string]string{"battleId": "bat_fake"})
	if status != http.StatusNotFound {
		t.Fatalf("forged battleId must be rejected, got %d", status)
	}
	// Alice creates authoritative Challenge Card for bat_v3_1 (with owned card_frame_fortune skin!)
	status, cardResp := doJSON(t, http.MethodPost, ts.URL+"/api/challenges/create", alice.Token, map[string]string{"battleId": "bat_v3_1"})
	if status != http.StatusCreated || int(cardResp["bestTurns"].(float64)) != 8 || cardResp["cardSkinId"] != "card_frame_fortune" {
		t.Fatalf("create challenge card failed: status=%d body=%v", status, cardResp)
	}
	cardID := cardResp["cardId"].(string)

	// Bob accepts Challenge Card -> room auto-configured with vowMask=5 & challengeCardId!
	status, accResp := doJSON(t, http.MethodPost, ts.URL+"/api/challenges/"+cardID+"/accept", bob.Token, map[string]string{"spiritId": "char_003"})
	if status != http.StatusCreated {
		t.Fatalf("accept challenge card failed: status=%d body=%v", status, accResp)
	}
	accRoom := accResp["room"].(map[string]any)
	if int(accRoom["vowMask"].(float64)) != 5 || accRoom["challengeCardId"] != cardID {
		t.Fatalf("accepted room missing vow/card: %v", accRoom)
	}

	// Bob wins in 6 turns (< 8) -> unlocks vow_record_breaker!
	settle2, _ := json.Marshal(map[string]any{
		"battleId": "bat_v3_2", "roomCode": accRoom["roomCode"], "regionId": "huliyun",
		"vowMask": 5, "vowCount": 2, "challengeCardId": cardID, "totalHeroTurns": 6,
		"result": "victory", "wavesCleared": 2, "visualCombatBonus": 0,
		"spiritShards": 100, "cosmeticCoins": 40, "passXp": 120,
		"players": []map[string]string{{"playerId": "v3_bob"}},
	})
	req2, _ := http.NewRequest(http.MethodPost, ts.URL+"/internal/settlement", bytes.NewReader(settle2))
	req2.Header.Set("X-Huli-Secret", "s3cr3t")
	resp2, _ := http.DefaultClient.Do(req2)
	var s2Body map[string]any
	_ = json.NewDecoder(resp2.Body).Decode(&s2Body)
	_ = resp2.Body.Close()
	if s2Body["beatCardRecord"] != true {
		t.Fatalf("expected beatCardRecord=true when beating 8 turns in 6 turns, got %v", s2Body)
	}

	// 6. Domestic unlicensed MiniGame compliance gate (HULI_MINIGAME_IAA_ONLY=1 disables IAP/gifting)
	t.Setenv("HULI_MINIGAME_IAA_ONLY", "1")
	if comp := ChannelComplianceFor("wechat_minigame"); comp.IapAllowed || comp.GiftAllowed || !comp.IaaAllowed {
		t.Fatalf("unlicensed MiniGame IAA-only gate failed: %+v", comp)
	}
	status, _ = doJSON(t, http.MethodPost, ts.URL+"/api/shop/purchase", alice.Token, map[string]string{"itemId": "banner_jade_gourd"})
	if status != http.StatusForbidden {
		t.Fatalf("expected 403 IAP blocked in HULI_MINIGAME_IAA_ONLY mode, got %d", status)
	}
	status, _ = doJSON(t, http.MethodPost, ts.URL+"/api/shop/topup", alice.Token, map[string]string{"packId": "topup_1"})
	if status != http.StatusForbidden {
		t.Fatalf("expected 403 topup blocked in HULI_MINIGAME_IAA_ONLY mode, got %d", status)
	}
}

func TestV4DualCurrencyCelebrationMilestonesPresetsReplaysGiftRevokeAndAIConfig(t *testing.T) {
	srv, err := NewServer(ServerConfig{
		BattleServerURL: "http://127.0.0.1:19999",
		BattleWsBaseURL: "ws://127.0.0.1:19999",
		SharedSecret:    "v4_secret",
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	alice := doLogin(t, ts.URL, "v4_alice", "小满V4", "steam")
	bob := doLogin(t, ts.URL, "v4_bob", "桃枝V4", "wechat_minigame")

	// 1. Spirit Chronicle read-only narrative (0 combat bonus)
	status, chron := doJSON(t, http.MethodGet, ts.URL+"/api/spirits/chronicle", alice.Token, nil)
	if status != http.StatusOK || len(chron["entries"].([]any)) != 4 || int(chron["combatBonus"].(float64)) != 0 {
		t.Fatalf("spirit chronicle failed: status=%d body=%v", status, chron)
	}

	// 2. Permanent buy-once Loadout Presets (2 free slots; slot 3 rejected before unlock; buy +1 permanent for 60 jades)
	status, _ = doJSON(t, http.MethodPost, ts.URL+"/api/loadout/presets/save", alice.Token, map[string]any{
		"slotIndex": 3, "name": "水周破盾", "spiritId": "char_001", "formationId": "huyi",
		"openingSkillId": "open_mirror_copy", "passive1Id": "pas_break_edge", "passive2Id": "pas_pursuit_vulnerable",
	})
	if status != http.StatusBadRequest {
		t.Fatalf("expected 400 saving into locked slot 3 before purchase, got %d", status)
	}
	// Topup jades (480 + 480 + 300 = 1260 jades for V4 tests)
	for _, pk := range []string{"topup_48", "topup_48", "topup_30"} {
		st, _ := doJSON(t, http.MethodPost, ts.URL+"/api/shop/topup", alice.Token, map[string]string{"packId": pk})
		if st != http.StatusOK {
			t.Fatalf("topup %s failed: %d", pk, st)
		}
	}
	status, unlockRes := doJSON(t, http.MethodPost, ts.URL+"/api/loadout/presets/unlock", alice.Token, nil)
	if status != http.StatusOK || int(unlockRes["totalSlots"].(float64)) != 3 || unlockRes["neverExpires"] != true {
		t.Fatalf("loadout slot permanent unlock failed: status=%d body=%v", status, unlockRes)
	}
	status, _ = doJSON(t, http.MethodPost, ts.URL+"/api/loadout/presets/save", alice.Token, map[string]any{
		"slotIndex": 3, "name": "水周破盾", "spiritId": "char_002", "formationId": "huyi",
		"openingSkillId": "open_spring_blossom", "passive1Id": "pas_breaker_wrath", "passive2Id": "pas_pursuit_break",
	})
	if status != http.StatusOK {
		t.Fatalf("save preset slot 3 failed: %d", status)
	}
	status, applyRes := doJSON(t, http.MethodPost, ts.URL+"/api/loadout/presets/apply", alice.Token, map[string]int{"slotIndex": 3})
	if status != http.StatusOK || applyRes["applied"] != true {
		t.Fatalf("apply preset slot 3 failed: status=%d body=%v", status, applyRes)
	}

	// 3. Steam Supporter Pack DLC (480 jades) auto-grants 5 pure cosmetics (0 P2W)
	status, dlcRes := doJSON(t, http.MethodPost, ts.URL+"/api/shop/purchase", alice.Token, map[string]string{"itemId": "dlc_supporter_pack"})
	if status != http.StatusOK || int(dlcRes["combatBonus"].(float64)) != 0 {
		t.Fatalf("purchase dlc_supporter_pack failed: status=%d body=%v", status, dlcRes)
	}

	// 4. Dual-Zero 3-tier celebration fireworks: ¥30 grand sky unlocks ALL 3 FortuneMilestones & rejects bad blessingTemplateId!
	status, rmBody := doJSON(t, http.MethodPost, ts.URL+"/api/rooms", alice.Token, map[string]any{"regionId": "huliyun", "durationMinutes": 3})
	if status != http.StatusCreated {
		t.Fatalf("create room failed: %d", status)
	}
	code := rmBody["roomCode"].(string)
	// Reject invalid blessingTemplateId=99 (UGC whitelist guard)
	status, _ = doJSON(t, http.MethodPost, ts.URL+"/api/rooms/"+code+"/celebrate", alice.Token, map[string]any{
		"itemId": "firework_grand_sky", "blessingTemplateId": 99, "autoBuy": true,
	})
	if status != http.StatusBadRequest {
		t.Fatalf("expected 400 on invalid blessingTemplateId=99, got %d", status)
	}
	status, grandRes := doJSON(t, http.MethodPost, ts.URL+"/api/rooms/"+code+"/celebrate", alice.Token, map[string]any{
		"itemId": "firework_grand_sky", "blessingTemplateId": 3, "autoBuy": true,
	})
	if status != http.StatusOK || int(grandRes["totalFortunePoints"].(float64)) != 300 || len(grandRes["newlyUnlockedShowcaseIds"].([]any)) != 3 {
		t.Fatalf("grand sky celebration milestone unlock failed: status=%d body=%v", status, grandRes)
	}

	// 5. Host customizable AI companion loadout + tactical stance
	status, aiRm := doJSON(t, http.MethodPost, ts.URL+"/api/rooms/"+code+"/ai-config", alice.Token, map[string]any{
		"spiritId": "char_004", "openingSkillId": "open_qingxin_barrier",
		"passive1Id": "pas_healing_shield", "passive2Id": "pas_guard_resonance", "aiStance": "defensive",
	})
	if status != http.StatusOK || len(aiRm["members"].([]any)) != 2 {
		t.Fatalf("room ai-config add failed: status=%d body=%v", status, aiRm)
	}
	aiMember := aiRm["members"].([]any)[1].(map[string]any)
	if aiMember["aiStance"] != "defensive" || aiMember["isAi"] != true {
		t.Fatalf("expected defensive AI companion, got %v", aiMember)
	}

	// 6. Real-jade cosmetic gift + black-card chargeback /internal/gift-revoke precisely removes cosmetic from Bob!
	status, giftRes := doJSON(t, http.MethodPost, ts.URL+"/api/shop/gift", alice.Token, map[string]string{
		"targetPlayerId": "v4_bob", "itemId": "skin_caishen_taozhi",
	})
	if status != http.StatusOK || giftRes["gifted"] != true {
		t.Fatalf("real-jade gift failed: status=%d body=%v", status, giftRes)
	}
	giftID := giftRes["giftId"].(string)
	revBody, _ := json.Marshal(map[string]string{"giftId": giftID})
	revReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/internal/gift-revoke", bytes.NewReader(revBody))
	revReq.Header.Set("X-Huli-Secret", "v4_secret")
	revResp, err := http.DefaultClient.Do(revReq)
	if err != nil || revResp.StatusCode != http.StatusOK {
		t.Fatalf("internal gift-revoke failed: err=%v resp=%v", err, revResp)
	}
	_ = revResp.Body.Close()
	status, bobSave := doJSON(t, http.MethodGet, ts.URL+"/api/cloud-save", bob.Token, nil)
	if status != http.StatusOK {
		t.Fatalf("get bob save failed: %d", status)
	}
	for _, owned := range bobSave["ownedCosmetics"].([]any) {
		if owned.(string) == "skin_caishen_taozhi" {
			t.Fatalf("revoked gift skin_caishen_taozhi still present in bob's ownedCosmetics!")
		}
	}

	// 7. Settlement records RecentReplays -> Alice pins permanent favorite & expands favorite replay slots (+10)!
	settleBody, _ := json.Marshal(map[string]any{
		"battleId": "bat_v4_hl", "roomCode": code, "regionId": "huliyun", "formationId": "huyi",
		"totalHeroTurns": 5, "result": "victory", "wavesCleared": 2, "visualCombatBonus": 0,
		"spiritShards": 80, "cosmeticCoins": 30, "passXp": 100,
		"players": []map[string]string{{"playerId": "v4_alice"}},
	})
	sReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/internal/settlement", bytes.NewReader(settleBody))
	sReq.Header.Set("X-Huli-Secret", "v4_secret")
	sResp, _ := http.DefaultClient.Do(sReq)
	_ = sResp.Body.Close()
	status, pinRes := doJSON(t, http.MethodPost, ts.URL+"/api/replays/favorite", alice.Token, map[string]any{"battleId": "bat_v4_hl"})
	if status != http.StatusOK || pinRes["pinned"] != true {
		t.Fatalf("favorite replay pin failed: status=%d body=%v", status, pinRes)
	}
	status, expRes := doJSON(t, http.MethodPost, ts.URL+"/api/replays/unlock-slots", alice.Token, nil)
	if status != http.StatusOK || int(expRes["capacity"].(float64)) != FreeFavoriteReplays+ReplayExpandStep {
		t.Fatalf("expand favorite replay slots failed: status=%d body=%v", status, expRes)
	}
}

func doLogin(t *testing.T, baseURL, pid, nick, platform string) LoginResponse {
	t.Helper()
	b, _ := json.Marshal(LoginRequest{PlayerID: pid, Nickname: nick, Platform: platform})
	resp, err := http.Post(baseURL+"/api/auth/login", "application/json", bytes.NewReader(b))
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("login failed: err=%v resp=%v", err, resp)
	}
	defer resp.Body.Close()
	var out LoginResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode login: %v", err)
	}
	return out
}

func doJSON(t *testing.T, method, url, token string, body any) (int, map[string]any) {
	t.Helper()
	var rd *bytes.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		rd = bytes.NewReader(raw)
	} else {
		rd = bytes.NewReader(nil)
	}
	req, _ := http.NewRequest(method, url, rd)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s failed: %v", method, url, err)
	}
	defer resp.Body.Close()
	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

func TestProductionTopupReceiptVerificationAndOrderIdempotency(t *testing.T) {
	srv, err := NewServer(ServerConfig{
		BattleServerURL:       "http://127.0.0.1:19999",
		SharedSecret:          "prod-payment-secret",
		RequirePaymentReceipt: true,
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	st, login := doJSON(t, http.MethodPost, ts.URL+"/api/auth/login", "", map[string]any{
		"playerId": "payer_1", "nickname": "充值验证道友", "platform": "steam",
	})
	if st != http.StatusOK {
		t.Fatalf("login failed: %d %v", st, login)
	}
	tok := login["token"].(string)

	// 1. Unsigned direct top-up MUST be rejected with 403 in production receipt mode
	st, _ = doJSON(t, http.MethodPost, ts.URL+"/api/shop/topup", tok, map[string]any{"packId": "topup_6"})
	if st != http.StatusForbidden {
		t.Fatalf("expected 403 for unsigned topup in RequirePaymentReceipt mode, got %d", st)
	}

	// 2. Forged signature MUST be rejected with 403
	st, _ = doJSON(t, http.MethodPost, ts.URL+"/api/shop/topup", tok, map[string]any{
		"packId": "topup_6", "orderId": "ord_001", "receiptSig": "deadbeef",
	})
	if st != http.StatusForbidden {
		t.Fatalf("expected 403 for forged receiptSig, got %d", st)
	}

	// 3. Valid HMAC-signed receipt credits exactly 60 jades
	sig := SignTopupReceipt("prod-payment-secret", "payer_1", "topup_6", "ord_001")
	st, res1 := doJSON(t, http.MethodPost, ts.URL+"/api/shop/topup", tok, map[string]any{
		"packId": "topup_6", "orderId": "ord_001", "receiptSig": sig,
	})
	if st != http.StatusOK || res1["credited"] != true || int(res1["spiritJades"].(float64)) != 60 {
		t.Fatalf("valid signed topup failed: %d %v", st, res1)
	}

	// 4. Replaying the exact same orderId MUST be idempotent (duplicate=true, credited=false, jades stays 60!)
	st, res2 := doJSON(t, http.MethodPost, ts.URL+"/api/shop/topup", tok, map[string]any{
		"packId": "topup_6", "orderId": "ord_001", "receiptSig": sig,
	})
	if st != http.StatusOK || res2["credited"] != false || res2["duplicate"] != true || int(res2["spiritJades"].(float64)) != 60 {
		t.Fatalf("duplicate orderId replay must not double-credit: %d %v", st, res2)
	}
}

func TestV6PuzzlesSpectateDualLockAndLightPrivilege(t *testing.T) {
	// Mock battle server handling /internal/rooms and /internal/rooms/{id}/ticket (spectator role)
	var sawSpectatorRole bool
	var sawAllowSpecChat bool
	mockBattle := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/internal/rooms" {
			var req map[string]any
			_ = json.NewDecoder(r.Body).Decode(&req)
			if v, ok := req["allowSpectateChat"].(bool); ok {
				sawAllowSpecChat = v
			}
			players, _ := req["players"].([]any)
			tickets := make([]map[string]string, 0, len(players))
			for _, p := range players {
				pm := p.(map[string]any)
				tickets = append(tickets, map[string]string{
					"playerId": pm["playerId"].(string),
					"ticket":   "mock_hero_tok",
				})
			}
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"battleId": "bat_v6_mock_" + randomHex(3),
				"wsPath":   "/ws",
				"tickets":  tickets,
			})
			return
		}
		if strings.HasSuffix(r.URL.Path, "/ticket") {
			var req map[string]string
			_ = json.NewDecoder(r.Body).Decode(&req)
			if req["role"] == "spectator" {
				sawSpectatorRole = true
			}
			_ = json.NewEncoder(w).Encode(map[string]any{
				"battleId": "bat_v6_spec",
				"playerId": req["playerId"],
				"ticket":   "mock_spec_tok",
				"wsPath":   "/ws",
			})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer mockBattle.Close()

	srv, err := NewServer(ServerConfig{
		BattleServerURL: mockBattle.URL,
		BattleWsBaseURL: "ws://127.0.0.1:19290",
		SharedSecret:    "v6_secret",
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	alice := doLogin(t, ts.URL, "v6_alice", "弈棋小满", "steam")
	bob := doLogin(t, ts.URL, "v6_bob", "围观砚山", "wechat_minigame")

	// 1. Tactical Puzzle Workshop: official puzzles listed, player draft stays DRAFT until author clears verify!
	st, pList := doJSON(t, http.MethodGet, ts.URL+"/api/puzzles", alice.Token, nil)
	if st != http.StatusOK || len(pList["puzzles"].([]any)) < 3 {
		t.Fatalf("expected >=3 official puzzles, got st=%d body=%v", st, pList)
	}
	st, draft := doJSON(t, http.MethodPost, ts.URL+"/api/puzzles/draft", alice.Token, map[string]any{
		"title": "三步斩墨沼",
		"hint":  "先破盾再补刀",
		"spec": map[string]any{
			"maxHeroTurns": 3, "heroHpPercent": 80, "startingOrbs": 8,
			"spiritId": "char_001", "formationId": "tianfu",
			"enemyKind": "boss", "enemyCount": 1, "enemyHpPercent": 20, "enemyShield": 100,
		},
	})
	if st != http.StatusCreated || draft["status"] != "DRAFT" {
		t.Fatalf("draft create failed: st=%d body=%v", st, draft)
	}
	puzID := draft["puzzleId"].(string)

	// Bob CANNOT start Alice's unpublished DRAFT!
	st, _ = doJSON(t, http.MethodPost, ts.URL+"/api/puzzles/"+puzID+"/start", bob.Token, map[string]any{})
	if st != http.StatusForbidden {
		t.Fatalf("expected 403 for challenging unpublished draft, got %d", st)
	}
	// Alice starts author verify -> mock battle created -> simulate authoritative puzzle settlement callback!
	st, verStart := doJSON(t, http.MethodPost, ts.URL+"/api/puzzles/"+puzID+"/start", alice.Token, map[string]any{"isAuthorVerify": true})
	if st != http.StatusOK || verStart["battleId"] == "" {
		t.Fatalf("author verify start failed: st=%d body=%v", st, verStart)
	}
	settleBody, _ := json.Marshal(map[string]any{
		"battleId": verStart["battleId"], "roomCode": "PUZ_" + puzID,
		"puzzleId": puzID, "puzzleSpecRevision": 1, "puzzleIsVerify": true,
		"totalHeroTurns": 2, "result": "victory", "visualCombatBonus": 0,
		"spiritShards": 0, "cosmeticCoins": 0, "passXp": 0,
		"players": []map[string]string{{"playerId": "v6_alice"}},
	})
	sReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/internal/settlement", bytes.NewReader(settleBody))
	sReq.Header.Set("X-Huli-Secret", "v6_secret")
	sResp, _ := http.DefaultClient.Do(sReq)
	_ = sResp.Body.Close()

	// Now puzzle is PUBLISHED! Editing it would reset to DRAFT, but first Bob challenges, clears, and likes it!
	st, pubPuz := doJSON(t, http.MethodGet, ts.URL+"/api/puzzles/"+puzID, bob.Token, nil)
	if st != http.StatusOK || pubPuz["status"] != "PUBLISHED" || int(pubPuz["bestTurns"].(float64)) != 2 {
		t.Fatalf("expected PUBLISHED puzzle after verify win, got st=%d body=%v", st, pubPuz)
	}
	// Bob cannot like BEFORE clearing
	st, _ = doJSON(t, http.MethodPost, ts.URL+"/api/puzzles/"+puzID+"/like", bob.Token, nil)
	if st != http.StatusBadRequest {
		t.Fatalf("expected 400 for liking before clearing, got %d", st)
	}
	// Alice cannot self-like
	st, _ = doJSON(t, http.MethodPost, ts.URL+"/api/puzzles/"+puzID+"/like", alice.Token, nil)
	if st != http.StatusBadRequest {
		t.Fatalf("expected 400 for self-like, got %d", st)
	}
	// Bob clears in 1 turn (beats bestTurns!) -> can like!
	st, bobStart := doJSON(t, http.MethodPost, ts.URL+"/api/puzzles/"+puzID+"/start", bob.Token, map[string]any{})
	if st != http.StatusOK {
		t.Fatalf("bob puzzle start failed: %d", st)
	}
	bobSettle, _ := json.Marshal(map[string]any{
		"battleId": bobStart["battleId"], "roomCode": "PUZ_" + puzID,
		"puzzleId": puzID, "puzzleSpecRevision": 1, "puzzleIsVerify": false,
		"totalHeroTurns": 1, "result": "victory", "visualCombatBonus": 0,
		"players": []map[string]string{{"playerId": "v6_bob"}},
	})
	sReq2, _ := http.NewRequest(http.MethodPost, ts.URL+"/internal/settlement", bytes.NewReader(bobSettle))
	sReq2.Header.Set("X-Huli-Secret", "v6_secret")
	sResp2, _ := http.DefaultClient.Do(sReq2)
	_ = sResp2.Body.Close()

	st, likeRes := doJSON(t, http.MethodPost, ts.URL+"/api/puzzles/"+puzID+"/like", bob.Token, nil)
	if st != http.StatusOK || int(likeRes["likeCount"].(float64)) != 1 {
		t.Fatalf("bob puzzle like failed: st=%d body=%v", st, likeRes)
	}
	// Anti-bait-and-switch: editing published puzzle reverts to DRAFT with SpecRevision=2!
	st, edited := doJSON(t, http.MethodPost, ts.URL+"/api/puzzles/draft", alice.Token, map[string]any{
		"puzzleId": puzID, "title": "三步斩墨沼改", "spec": map[string]any{
			"maxHeroTurns": 2, "heroHpPercent": 60, "startingOrbs": 6,
			"spiritId": "char_001", "formationId": "tianfu",
			"enemyKind": "boss", "enemyCount": 1, "enemyHpPercent": 30, "enemyShield": 200,
		},
	})
	if st != http.StatusOK || edited["status"] != "DRAFT" || int(edited["specRevision"].(float64)) != 2 {
		t.Fatalf("editing published puzzle must revert to DRAFT rev 2: st=%d body=%v", st, edited)
	}

	// 2. Dual-lock Spectate Pref + Live Spectate List + Spectator Ticket!
	st, pref := doJSON(t, http.MethodPost, ts.URL+"/api/profile/spectate-pref", alice.Token, map[string]any{"allowSpectateChat": false})
	if st != http.StatusOK || pref["allowSpectateChat"] != false {
		t.Fatalf("spectate pref failed: st=%d body=%v", st, pref)
	}
	st, rm := doJSON(t, http.MethodPost, ts.URL+"/api/rooms", alice.Token, map[string]any{"regionId": "huliyun", "durationMinutes": 3})
	if st != http.StatusCreated || rm["allowSpectateChat"] != false {
		t.Fatalf("room should inherit host allowSpectateChat=false: st=%d body=%v", st, rm)
	}
	code := rm["roomCode"].(string)
	st, _ = doJSON(t, http.MethodPost, ts.URL+"/api/rooms/"+code+"/start", alice.Token, map[string]any{})
	if st != http.StatusOK || sawAllowSpecChat {
		t.Fatalf("start battle should forward allowSpectateChat=false: st=%d saw=%v", st, sawAllowSpecChat)
	}
	st, live := doJSON(t, http.MethodGet, ts.URL+"/api/spectate/live", bob.Token, nil)
	if st != http.StatusOK || len(live["battles"].([]any)) != 1 {
		t.Fatalf("expected 1 live spectatable battle, got st=%d body=%v", st, live)
	}
	st, specTkt := doJSON(t, http.MethodPost, ts.URL+"/api/rooms/"+code+"/spectate", bob.Token, nil)
	if st != http.StatusOK || !sawSpectatorRole || !strings.Contains(specTkt["battleWsUrl"].(string), "role=spectator") {
		t.Fatalf("spectator ticket failed: st=%d sawRole=%v body=%v", st, sawSpectatorRole, specTkt)
	}

	// 3. Anti-Chore Light Privilege (30d/90d, Jades only, 0 daily checkin, 180d stack cap, +3 weekly free 1h trials & +1 preset slot!)
	st, _ = doJSON(t, http.MethodPost, ts.URL+"/api/privilege/buy", alice.Token, map[string]any{"planId": "light_30d"})
	if st != http.StatusBadRequest {
		t.Fatalf("expected 400 buying light_30d with 0 jades, got %d", st)
	}
	_, _ = doJSON(t, http.MethodPost, ts.URL+"/api/shop/topup", alice.Token, map[string]any{"packId": "topup_30"})
	_, _ = doJSON(t, http.MethodPost, ts.URL+"/api/shop/topup", alice.Token, map[string]any{"packId": "topup_78"})
	_, _ = doJSON(t, http.MethodPost, ts.URL+"/api/shop/topup", alice.Token, map[string]any{"packId": "topup_78"})
	st, priv := doJSON(t, http.MethodPost, ts.URL+"/api/privilege/buy", alice.Token, map[string]any{"planId": "light_30d"})
	if st != http.StatusOK || priv["dailyCheckin"] != false || int(priv["combatBonus"].(float64)) != 0 || int(priv["paidJades"].(float64)) != 300 {
		t.Fatalf("buy light_30d failed: st=%d body=%v", st, priv)
	}
	// Stack cap > 180 days rejected! (30 + 90 + 90 = 210 > 180)
	st, _ = doJSON(t, http.MethodPost, ts.URL+"/api/privilege/buy", alice.Token, map[string]any{"planId": "light_90d"})
	if st != http.StatusOK {
		t.Fatalf("expected 30+90=120d stack to succeed, got %d", st)
	}
	st, _ = doJSON(t, http.MethodPost, ts.URL+"/api/privilege/buy", alice.Token, map[string]any{"planId": "light_90d"})
	if st != http.StatusBadRequest {
		t.Fatalf("expected 120+90=210d stack cap rejection (400), got %d", st)
	}
	// Weekly bonus 1h cosmetic trial renewal without ad! (1st free, 2nd uses Light Privilege weekly quota!)
	st, tr1 := doJSON(t, http.MethodPost, ts.URL+"/api/cosmetics/trial", alice.Token, map[string]any{"itemId": "skin_caishen_xiaoman"})
	if st != http.StatusOK || tr1["trialActive"] != true {
		t.Fatalf("1st free trial failed: st=%d body=%v", st, tr1)
	}
	st, tr2 := doJSON(t, http.MethodPost, ts.URL+"/api/cosmetics/trial", alice.Token, map[string]any{"itemId": "skin_caishen_xiaoman"})
	if st != http.StatusOK || tr2["privilegeTrial"] != true {
		t.Fatalf("2nd trial should use Light Privilege weekly ad-free quota: st=%d body=%v", st, tr2)
	}
	// Bonus +1 loadout preset slot (slot 3 works while Light Privilege active without buying slot 3!)
	st, pre3 := doJSON(t, http.MethodPost, ts.URL+"/api/loadout/presets/save", alice.Token, map[string]any{
		"slotIndex": 3, "name": "轻享槽位", "spiritId": "char_001", "formationId": "tianfu",
		"openingSkillId": "open_gourd_omen", "passive1Id": "pas_break_edge", "passive2Id": "pas_pursuit_vulnerable",
	})
	if st != http.StatusOK || pre3["saved"] != true {
		t.Fatalf("expected Light Privilege bonus slot 3 to succeed: st=%d body=%v", st, pre3)
	}
}

func TestLobbySpiritLevelCapMaxBodyAndLightPrivilegeValidation(t *testing.T) {
	if err := ValidateLightPrivilegeCatalog([]LightPrivilegePlan{
		{PlanID: "bad_p2w_priv", Days: 30, PriceJades: 300, CombatBonus: 5, DailyCheckin: false},
	}); err == nil {
		t.Fatal("expected ValidateLightPrivilegeCatalog to reject CombatBonus != 0")
	}
	if err := ValidateLightPrivilegeCatalog([]LightPrivilegePlan{
		{PlanID: "bad_checkin_priv", Days: 30, PriceJades: 300, CombatBonus: 0, DailyCheckin: true},
	}); err == nil {
		t.Fatal("expected ValidateLightPrivilegeCatalog to reject DailyCheckin=true")
	}

	srv, err := NewServer(ServerConfig{SharedSecret: "cap_secret"})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	alice := doLogin(t, ts.URL, "cap_alice", "满级测试", "steam")
	srv.mu.Lock()
	acc := srv.players["cap_alice"]
	acc.Save.SpiritShards = 5000
	acc.Save.Spirits[0].Level = MaxSpiritLevel - 1
	targetSpiritID := acc.Save.Spirits[0].SpiritID
	srv.mu.Unlock()

	// Upgrade 19 -> 20 succeeds
	st, body := doJSON(t, http.MethodPost, ts.URL+"/api/spirits/upgrade", alice.Token, map[string]string{"spiritId": targetSpiritID})
	if st != http.StatusOK {
		t.Fatalf("expected upgrade to level %d to succeed, got st=%d body=%v", MaxSpiritLevel, st, body)
	}
	// Upgrade 20 -> 21 rejected without consuming shards
	srv.mu.RLock()
	shardsAfter20 := srv.players["cap_alice"].Save.SpiritShards
	srv.mu.RUnlock()
	st, _ = doJSON(t, http.MethodPost, ts.URL+"/api/spirits/upgrade", alice.Token, map[string]string{"spiritId": targetSpiritID})
	if st != http.StatusBadRequest {
		t.Fatalf("expected 400 when spirit is already at max level %d, got %d", MaxSpiritLevel, st)
	}
	srv.mu.RLock()
	shardsAfterCap := srv.players["cap_alice"].Save.SpiritShards
	srv.mu.RUnlock()
	if shardsAfterCap != shardsAfter20 {
		t.Fatalf("expected shards unchanged on capped rejection: want=%d got=%d", shardsAfter20, shardsAfterCap)
	}

	// Oversized request (> 1 MiB) rejected cleanly by MaxBytesReader
	bigReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/auth/login", strings.NewReader(`{"playerId":"`+strings.Repeat("a", (1<<20)+64)+`"}`))
	bigReq.Header.Set("Content-Type", "application/json")
	bigResp, err := http.DefaultClient.Do(bigReq)
	if err != nil {
		t.Fatalf("oversized request error: %v", err)
	}
	_ = bigResp.Body.Close()
	if bigResp.StatusCode < 400 {
		t.Fatalf("expected >=400 rejection for >1 MiB body, got %d", bigResp.StatusCode)
	}
}

func TestProductionSecurityGuardsAsyncPersistenceAndMemoryPruning(t *testing.T) {
	// 1. ProductionMode MUST reject default secret
	if _, err := NewServer(ServerConfig{ProductionMode: true}); err == nil {
		t.Fatal("expected ProductionMode with default secret to fail")
	}

	dataFile := filepath.Join(t.TempDir(), "lobby_state.json")
	const prodSecret = "super-strong-prod-secret-999"
	srv, err := NewServer(ServerConfig{
		ProductionMode: true,
		SharedSecret:   prodSecret,
		DataFile:       dataFile,
	})
	if err != nil {
		t.Fatalf("NewServer prod failed: %v", err)
	}
	defer srv.Close()

	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// 2. Login without signed authTicket rejected with 401
	st, _ := doJSON(t, http.MethodPost, ts.URL+"/api/auth/login", "", map[string]string{
		"playerId": "prod_u1", "nickname": "玄门正统", "platform": "steam",
	})
	if st != http.StatusUnauthorized {
		t.Fatalf("expected 401 without authTicket in ProductionMode, got %d", st)
	}

	// Valid HMAC authTicket succeeds
	validTicket := SignAuthTicket(prodSecret, "prod_u1", "steam", time.Now().Unix()+120)
	st, loginBody := doJSON(t, http.MethodPost, ts.URL+"/api/auth/login", "", map[string]string{
		"playerId": "prod_u1", "nickname": "玄门正统", "platform": "steam", "authTicket": validTicket,
	})
	if st != http.StatusOK {
		t.Fatalf("expected 200 with valid authTicket, got st=%d body=%v", st, loginBody)
	}
	tok := loginBody["token"].(string)

	// 3. Query-string ?token= MUST be rejected in ProductionMode while Bearer header succeeds
	qResp, err := http.Get(ts.URL + "/api/cloud-save?token=" + tok)
	if err != nil {
		t.Fatalf("query token req failed: %v", err)
	}
	_ = qResp.Body.Close()
	if qResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for ?token= in ProductionMode, got %d", qResp.StatusCode)
	}
	st, _ = doJSON(t, http.MethodGet, ts.URL+"/api/cloud-save", tok, nil)
	if st != http.StatusOK {
		t.Fatalf("expected 200 with Authorization Bearer header, got %d", st)
	}

	// 4. Async atomic persistence writes cleanly & reloads on restart
	srv.FlushPersistence()
	srv2, err := NewServer(ServerConfig{
		ProductionMode: true,
		SharedSecret:   prodSecret,
		DataFile:       dataFile,
	})
	if err != nil {
		t.Fatalf("reload NewServer failed: %v", err)
	}
	defer srv2.Close()
	srv2.mu.RLock()
	_, loaded := srv2.players["prod_u1"]
	srv2.mu.RUnlock()
	if !loaded {
		t.Fatal("expected persisted player prod_u1 to reload from DataFile")
	}

	// 5. Runtime map pruning enforces bounded caps
	srv.mu.Lock()
	for i := 0; i < MaxSettledInMemory+25; i++ {
		id := fmt.Sprintf("bat_prune_%d", i)
		srv.settled[id] = true
		srv.settledOrder = append(srv.settledOrder, id)
	}
	for i := 0; i < MaxRoomsInMemory+10; i++ {
		code := fmt.Sprintf("R%05d", i)
		srv.rooms[code] = &CoopRoom{RoomCode: code, Status: "finished"}
	}
	srv.pruneRuntimeStateLocked()
	settledCount := len(srv.settled)
	roomsCount := len(srv.rooms)
	srv.mu.Unlock()
	if settledCount > MaxSettledInMemory {
		t.Fatalf("expected settled pruned <= %d, got %d", MaxSettledInMemory, settledCount)
	}
	if roomsCount > MaxRoomsInMemory {
		t.Fatalf("expected finished rooms pruned <= %d, got %d", MaxRoomsInMemory, roomsCount)
	}
}
