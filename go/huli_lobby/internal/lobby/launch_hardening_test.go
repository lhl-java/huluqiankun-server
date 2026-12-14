package lobby

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
)

func TestCustomPveTemplatesCompanionPetsAndOneMatchTrial(t *testing.T) {
	dataFile := filepath.Join(t.TempDir(), "lobby.json")
	srv, err := NewServer(ServerConfig{
		SharedSecret: "test-secret-01",
		DataFile:     dataFile,
	})
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	defer srv.Close()
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// 1. Login -> verify free default companion pet pet_cloud_gourd granted (0 P2W!)
	loginBody := `{"playerId":"p_pet_1","nickname":"小满道友","platform":"steam"}`
	resp, err := http.Post(ts.URL+"/api/auth/login", "application/json", bytes.NewBufferString(loginBody))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("login failed: err=%v status=%d", err, resp.StatusCode)
	}
	var login LoginResponse
	_ = json.NewDecoder(resp.Body).Decode(&login)
	_ = resp.Body.Close()
	if login.Save.EquippedCompanionPetID != "pet_cloud_gourd" {
		t.Fatalf("expected free default pet_cloud_gourd, got %q", login.Save.EquippedCompanionPetID)
	}

	authedPost := func(path, body string) *http.Response {
		req, _ := http.NewRequest(http.MethodPost, ts.URL+path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+login.Token)
		r, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("POST %s: %v", path, err)
		}
		return r
	}

	// 2. 1-Match free trial on paid companion pet (pet_golden_toad) -> does NOT grant permanent ownership!
	trResp := authedPost("/api/cosmetics/trial", `{"itemId":"pet_golden_toad","trialMode":"match"}`)
	if trResp.StatusCode != 200 {
		t.Fatalf("1-match trial failed: status=%d", trResp.StatusCode)
	}
	var trData struct {
		TrialActive      bool      `json:"trialActive"`
		TrialMode        string    `json:"trialMode"`
		RemainingMatches int       `json:"remainingMatches"`
		Save             CloudSave `json:"save"`
	}
	_ = json.NewDecoder(trResp.Body).Decode(&trData)
	_ = trResp.Body.Close()
	if !trData.TrialActive || trData.TrialMode != "match" || trData.RemainingMatches != 1 {
		t.Fatalf("unexpected 1-match trial response: %+v", trData)
	}
	if containsString(trData.Save.OwnedCosmetics, "pet_golden_toad") {
		t.Fatalf("1-match trial must NEVER grant permanent ownership")
	}

	// 3. Battle settlement auto-revokes the 1-match trial cleanly
	settleReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/internal/settlement", bytes.NewBufferString(`{
		"battleId":"bat_trial_01","roomCode":"100001","regionId":"huliyun","result":"victory",
		"wavesCleared":2,"visualCombatBonus":0,"spiritShards":50,"cosmeticCoins":30,"passXp":80,
		"players":[{"playerId":"p_pet_1"}]
	}`))
	settleReq.Header.Set("Content-Type", "application/json")
	settleReq.Header.Set("X-Huli-Secret", "test-secret-01")
	sResp, err := http.DefaultClient.Do(settleReq)
	if err != nil || sResp.StatusCode != 200 {
		t.Fatalf("settlement failed: %v %d", err, sResp.StatusCode)
	}
	_ = sResp.Body.Close()

	saveReq, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/cloud-save", nil)
	saveReq.Header.Set("Authorization", "Bearer "+login.Token)
	svResp, _ := http.DefaultClient.Do(saveReq)
	var afterSave CloudSave
	_ = json.NewDecoder(svResp.Body).Decode(&afterSave)
	_ = svResp.Body.Close()
	if len(afterSave.ActiveTrials) != 0 {
		t.Fatalf("expected 1-match trial auto-revoked after settlement, still active: %+v", afterSave.ActiveTrials)
	}

	// 4. Custom PVE Template bounds validation + 6-char share code + one-click room creation
	badTpl := authedPost("/api/pve-templates", `{"name":"超标作弊","enemyHpScale":0.10}`)
	if badTpl.StatusCode != 400 {
		t.Fatalf("out-of-bounds enemyHpScale=0.10 must return 400, got %d", badTpl.StatusCode)
	}
	_ = badTpl.Body.Close()

	okTpl := authedPost("/api/pve-templates", `{
		"name":"主播虚晃极限局","regionId":"mozhao","durationMinutes":6,
		"aiPersonality":"feinter","enemyHpScale":1.40,"enemySpeedScale":1.20,
		"spawnScale":1.25,"feintRatePct":45,"llmDirectorEnabled":true,"funEggMode":"golden_toad_rain"
	}`)
	if okTpl.StatusCode != 201 {
		t.Fatalf("create custom PVE template failed: %d", okTpl.StatusCode)
	}
	var tpl CustomPveTemplate
	_ = json.NewDecoder(okTpl.Body).Decode(&tpl)
	_ = okTpl.Body.Close()
	if len(tpl.ShareCode) != 6 || tpl.RewardScale != 1.0 || tpl.CombatBonus != 0 {
		t.Fatalf("unexpected custom template: %+v", tpl)
	}

	// One-click create co-op room from 6-char share code
	rmResp := authedPost("/api/pve-templates/"+tpl.ShareCode+"/create-room", `{"spiritId":"char_001","formationId":"tianfu"}`)
	if rmResp.StatusCode != 201 {
		t.Fatalf("create-room by share code failed: %d", rmResp.StatusCode)
	}
	var rmOut struct {
		Room     CoopRoom          `json:"room"`
		Template CustomPveTemplate `json:"template"`
	}
	_ = json.NewDecoder(rmResp.Body).Decode(&rmOut)
	_ = rmResp.Body.Close()
	if rmOut.Room.CustomTemplate == nil || rmOut.Room.CustomTemplate.ShareCode != tpl.ShareCode || rmOut.Template.PlayCount != 1 {
		t.Fatalf("room missing custom template attachment: %+v", rmOut)
	}
}

func TestChannelSDKAuthPaymentWebhookRefundAdCallbackAndAntiReplay(t *testing.T) {
	// Mock real WeChat jscode2session & Steam ISteamUserAuth endpoints
	wxMock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("js_code") == "good_wx_code" {
			_ = json.NewEncoder(w).Encode(map[string]any{"openid": "oWx998877"})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"errcode": 40029, "errmsg": "invalid code"})
	}))
	defer wxMock.Close()

	steamMock := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("ticket") == "good_steam_ticket" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"response": map[string]any{
					"params": map[string]any{"result": "OK", "steamid": "76561198000001234"},
				},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"response": map[string]any{"error": map[string]any{"errordesc": "bad ticket"}},
		})
	}))
	defer steamMock.Close()

	srv, err := NewServer(ServerConfig{
		SharedSecret: "prod-strong-secret-999",
		ChannelSDK: ChannelSDKConfig{
			AuthMode:         "prod",
			PayMode:          "prod",
			WeChatAppID:      "wx_app_1",
			WeChatSecret:     "wx_sec_1",
			WeChatAuthURL:    wxMock.URL,
			SteamWebAPIKey:   "steam_key_1",
			SteamAppID:       "1234560",
			SteamAuthURL:     steamMock.URL,
			PayWebhookSecret: "pay-webhook-sec-999",
			AdCallbackSecret: "ad-callback-sec-999",
		},
	})
	if err != nil {
		t.Fatalf("NewServer prod channel sdk: %v", err)
	}
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// 1. WeChat prod login rejects bad code and resolves authoritative wx_<openid> on valid code
	badWx, _ := http.Post(ts.URL+"/api/auth/login", "application/json", bytes.NewBufferString(`{"platform":"wechat_minigame","jsCode":"bad"}`))
	if badWx.StatusCode != 401 {
		t.Fatalf("expected 401 on bad WeChat jsCode, got %d", badWx.StatusCode)
	}
	_ = badWx.Body.Close()

	okWx, _ := http.Post(ts.URL+"/api/auth/login", "application/json", bytes.NewBufferString(`{"platform":"wechat_minigame","jsCode":"good_wx_code","nickname":"微信道友"}`))
	if okWx.StatusCode != 200 {
		t.Fatalf("expected 200 on valid WeChat jsCode, got %d", okWx.StatusCode)
	}
	var wxLogin LoginResponse
	_ = json.NewDecoder(okWx.Body).Decode(&wxLogin)
	_ = okWx.Body.Close()
	if wxLogin.PlayerID != "wx_oWx998877" {
		t.Fatalf("expected wx_oWx998877, got %q", wxLogin.PlayerID)
	}

	// 2. Steam prod login resolves steam_<steamid>
	okSteam, _ := http.Post(ts.URL+"/api/auth/login", "application/json", bytes.NewBufferString(`{"platform":"steam","authTicket":"good_steam_ticket","nickname":"Steam道友"}`))
	if okSteam.StatusCode != 200 {
		t.Fatalf("expected 200 on valid Steam ticket, got %d", okSteam.StatusCode)
	}
	var steamLogin LoginResponse
	_ = json.NewDecoder(okSteam.Body).Decode(&steamLogin)
	_ = okSteam.Body.Close()
	if steamLogin.PlayerID != "steam_76561198000001234" {
		t.Fatalf("expected steam_76561198000001234, got %q", steamLogin.PlayerID)
	}

	// 3. Payment order -> unsigned webhook rejected -> signed webhook credits jades -> duplicate is idempotent -> refund rolls back
	ordReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/pay/orders", bytes.NewBufferString(`{"packId":"topup_12","channel":"steam"}`))
	ordReq.Header.Set("Content-Type", "application/json")
	ordReq.Header.Set("Authorization", "Bearer "+steamLogin.Token)
	ordReq.Header.Set("X-Request-Nonce", "nonce-ord-001")
	ordResp, _ := http.DefaultClient.Do(ordReq)
	if ordResp.StatusCode != 201 {
		t.Fatalf("create pay order failed: %d", ordResp.StatusCode)
	}
	var ordOut struct {
		Order PaymentOrder `json:"order"`
	}
	_ = json.NewDecoder(ordResp.Body).Decode(&ordOut)
	_ = ordResp.Body.Close()

	// Anti-replay nonce check: reusing X-Request-Nonce MUST return 409!
	replayReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/pay/orders", bytes.NewBufferString(`{"packId":"topup_12","channel":"steam"}`))
	replayReq.Header.Set("Content-Type", "application/json")
	replayReq.Header.Set("Authorization", "Bearer "+steamLogin.Token)
	replayReq.Header.Set("X-Request-Nonce", "nonce-ord-001")
	replayResp, _ := http.DefaultClient.Do(replayReq)
	if replayResp.StatusCode != 409 {
		t.Fatalf("replayed X-Request-Nonce must be rejected with 409, got %d", replayResp.StatusCode)
	}
	_ = replayResp.Body.Close()

	cbBody, _ := json.Marshal(map[string]any{
		"orderId":        ordOut.Order.OrderID,
		"channelOrderId": "stm_tx_001",
		"amountFen":      1200,
	})
	// Bad signature rejected
	badCb, _ := http.Post(ts.URL+"/api/pay/callback/steam", "application/json", bytes.NewReader(cbBody))
	if badCb.StatusCode != 401 {
		t.Fatalf("unsigned prod pay callback must return 401, got %d", badCb.StatusCode)
	}
	_ = badCb.Body.Close()

	// Valid HMAC-SHA256 webhook signature credits 120 jades
	sig := SignChannelCallback("pay-webhook-sec-999", cbBody)
	goodCbReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/pay/callback/steam", bytes.NewReader(cbBody))
	goodCbReq.Header.Set("Content-Type", "application/json")
	goodCbReq.Header.Set("X-Channel-Signature", sig)
	goodCb, _ := http.DefaultClient.Do(goodCbReq)
	if goodCb.StatusCode != 200 {
		t.Fatalf("signed pay callback failed: %d", goodCb.StatusCode)
	}
	_ = goodCb.Body.Close()

	// Duplicate webhook is idempotent (does not double-credit!)
	dupCbReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/pay/callback/steam", bytes.NewReader(cbBody))
	dupCbReq.Header.Set("Content-Type", "application/json")
	dupCbReq.Header.Set("X-Channel-Signature", sig)
	dupCb, _ := http.DefaultClient.Do(dupCbReq)
	var dupOut map[string]any
	_ = json.NewDecoder(dupCb.Body).Decode(&dupOut)
	_ = dupCb.Body.Close()
	if dupOut["status"] != "idempotent_already_paid" {
		t.Fatalf("expected idempotent_already_paid, got %+v", dupOut)
	}

	// Refund rollback deducts credited 120 jades
	refBody, _ := json.Marshal(map[string]any{"orderId": ordOut.Order.OrderID, "reason": "chargeback"})
	refReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/pay/refund", bytes.NewReader(refBody))
	refReq.Header.Set("Content-Type", "application/json")
	refReq.Header.Set("X-Channel-Signature", SignChannelCallback("pay-webhook-sec-999", refBody))
	refResp, _ := http.DefaultClient.Do(refReq)
	var refOut map[string]any
	_ = json.NewDecoder(refResp.Body).Decode(&refOut)
	_ = refResp.Body.Close()
	if refResp.StatusCode != 200 || refOut["deductedJades"] != float64(120) {
		t.Fatalf("refund rollback failed: status=%d body=%+v", refResp.StatusCode, refOut)
	}

	// 4. Prod rewarded ad requires S2S verified transactionId (unless player owns Ad-Free Card)
	unverAdReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/ads/rewarded", bytes.NewBufferString(`{"voluntaryOptIn":true,"adCompleted":true}`))
	unverAdReq.Header.Set("Content-Type", "application/json")
	unverAdReq.Header.Set("Authorization", "Bearer "+wxLogin.Token)
	unverAd, _ := http.DefaultClient.Do(unverAdReq)
	if unverAd.StatusCode != 403 {
		t.Fatalf("prod rewarded ad without S2S transactionId must fail with 403, got %d", unverAd.StatusCode)
	}
	_ = unverAd.Body.Close()

	adCbBody, _ := json.Marshal(map[string]any{"transactionId": "wx_ad_tx_77", "playerId": wxLogin.PlayerID})
	adCbReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/ads/callback/wechat", bytes.NewReader(adCbBody))
	adCbReq.Header.Set("Content-Type", "application/json")
	adCbReq.Header.Set("X-Channel-Signature", SignChannelCallback("ad-callback-sec-999", adCbBody))
	adCb, _ := http.DefaultClient.Do(adCbReq)
	if adCb.StatusCode != 200 {
		t.Fatalf("S2S ad callback failed: %d", adCb.StatusCode)
	}
	_ = adCb.Body.Close()

	verAdReq, _ := http.NewRequest(http.MethodPost, ts.URL+"/api/ads/rewarded", bytes.NewBufferString(`{"voluntaryOptIn":true,"adCompleted":true,"adTransactionId":"wx_ad_tx_77"}`))
	verAdReq.Header.Set("Content-Type", "application/json")
	verAdReq.Header.Set("Authorization", "Bearer "+wxLogin.Token)
	verAd, _ := http.DefaultClient.Do(verAdReq)
	if verAd.StatusCode != 200 {
		t.Fatalf("verified S2S rewarded ad failed: %d", verAd.StatusCode)
	}
	_ = verAd.Body.Close()
}
