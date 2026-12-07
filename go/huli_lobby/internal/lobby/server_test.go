package lobby

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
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
		{"expiring pass", ShopItem{ID: "bad_pass", Category: "pass", NeverExpires: false, SeasonReset: true}},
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

	// 4. Buy Permanent Ad-Free Card -> skip ad watch immediately & earn coins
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

	// 5. Bob buys room_spring_fortune + pass_spring_journey (has 300 starter coins -> top up via voluntary ad)
	status, _ = doJSON(t, http.MethodPost, ts.URL+"/api/ads/rewarded", bob.Token, map[string]any{"voluntaryOptIn": true, "adCompleted": true})
	if status != http.StatusOK {
		t.Fatalf("bob voluntary ad failed: %d", status)
	}
	status, _ = doJSON(t, http.MethodPost, ts.URL+"/api/shop/purchase", bob.Token, map[string]string{"itemId": "room_spring_fortune"})
	if status != http.StatusOK {
		t.Fatalf("bob purchase room_spring_fortune failed: %d", status)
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
