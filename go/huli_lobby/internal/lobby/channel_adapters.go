package lobby

import (
	"crypto/hmac"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// ChannelSDKConfig controls sandbox vs prod real channel SDK verification.
// Driven by DAO_AUTH_MODE=sandbox|prod & DAO_PAY_MODE=sandbox|prod (plus HULI_ENV=production).
type ChannelSDKConfig struct {
	AuthMode             string // "sandbox" (default) | "prod"
	PayMode              string // "sandbox" (default) | "prod"
	WeChatAppID          string
	WeChatSecret         string
	WeChatAuthURL        string
	DouyinAppID          string
	DouyinSecret         string
	DouyinAuthURL        string
	SteamWebAPIKey       string
	SteamAppID           string
	SteamAuthURL         string
	PayWebhookSecret     string
	AdCallbackSecret     string
}

func ChannelSDKConfigFromEnv(sharedSecret string, prodMode bool) ChannelSDKConfig {
	authMode := strings.ToLower(strings.TrimSpace(os.Getenv("DAO_AUTH_MODE")))
	payMode := strings.ToLower(strings.TrimSpace(os.Getenv("DAO_PAY_MODE")))
	if authMode == "" {
		if prodMode {
			authMode = "prod"
		} else {
			authMode = "sandbox"
		}
	}
	if payMode == "" {
		if prodMode {
			payMode = "prod"
		} else {
			payMode = "sandbox"
		}
	}
	paySecret := strings.TrimSpace(os.Getenv("DAO_PAY_WEBHOOK_SECRET"))
	if paySecret == "" {
		paySecret = sharedSecret
	}
	adSecret := strings.TrimSpace(os.Getenv("DAO_AD_CALLBACK_SECRET"))
	if adSecret == "" {
		adSecret = sharedSecret
	}
	return ChannelSDKConfig{
		AuthMode:         authMode,
		PayMode:          payMode,
		WeChatAppID:      strings.TrimSpace(os.Getenv("DAO_WECHAT_APPID")),
		WeChatSecret:     strings.TrimSpace(os.Getenv("DAO_WECHAT_SECRET")),
		WeChatAuthURL:    envStringOr("DAO_WECHAT_AUTH_URL", "https://api.weixin.qq.com/sns/jscode2session"),
		DouyinAppID:      strings.TrimSpace(os.Getenv("DAO_DOUYIN_APPID")),
		DouyinSecret:     strings.TrimSpace(os.Getenv("DAO_DOUYIN_SECRET")),
		DouyinAuthURL:    envStringOr("DAO_DOUYIN_AUTH_URL", "https://developer.toutiao.com/api/apps/v2/jscode2session"),
		SteamWebAPIKey:   strings.TrimSpace(os.Getenv("DAO_STEAM_WEB_API_KEY")),
		SteamAppID:       strings.TrimSpace(os.Getenv("DAO_STEAM_APPID")),
		SteamAuthURL:     envStringOr("DAO_STEAM_AUTH_URL", "https://api.steampowered.com/ISteamUserAuth/AuthenticateUserTicket/v1/"),
		PayWebhookSecret: paySecret,
		AdCallbackSecret: adSecret,
	}
}

func envStringOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

// PaymentOrder tracks a server-authoritative order from creation through webhook verification and refund rollback.
type PaymentOrder struct {
	OrderID         string `json:"orderId"`
	ChannelOrderID  string `json:"channelOrderId,omitempty"`
	PlayerID        string `json:"playerId"`
	Channel         string `json:"channel"` // wechat, douyin, steam, apple, google, sandbox
	PackID          string `json:"packId"`
	Jades           int    `json:"jades"`
	AmountFen       int    `json:"amountFen"`
	Status          string `json:"status"` // PENDING, PAID, REFUNDED
	Nonce           string `json:"nonce"`
	CreatedAtUnix   int64  `json:"createdAtUnix"`
	PaidAtUnix      int64  `json:"paidAtUnix,omitempty"`
	RefundedAtUnix  int64  `json:"refundedAtUnix,omitempty"`
	RefundReason    string `json:"refundReason,omitempty"`
	CombatBonus     int    `json:"combatBonus"` // ALWAYS 0
}

// VerifiedAdReceipt records a server-to-server verified rewarded video ad callback.
type VerifiedAdReceipt struct {
	TransactionID string `json:"transactionId"`
	PlayerID      string `json:"playerId"`
	Channel       string `json:"channel"`
	VerifiedAt    int64  `json:"verifiedAt"`
	Consumed      bool   `json:"consumed"`
}

// VerifyChannelAuth validates real platform login codes/tickets when DAO_AUTH_MODE=prod.
// Returns resolved authoritative playerID (e.g. wx_<openid>, dy_<openid>, steam_<steamid>) or error.
func (s *Server) VerifyChannelAuth(platform, requestedPlayerID, authTicket, jsCode string) (string, error) {
	sdk := s.cfg.ChannelSDK
	if sdk.AuthMode != "prod" {
		if s.cfg.RequireAuthTicket {
			if !VerifyAuthTicket(s.cfg.SharedSecret, requestedPlayerID, platform, authTicket, time.Now().Unix()) {
				return "", fmt.Errorf("valid signed authTicket required")
			}
		}
		return requestedPlayerID, nil
	}

	switch platform {
	case "wechat_minigame":
		if strings.TrimSpace(jsCode) == "" {
			if authTicket != "" && VerifyAuthTicket(s.cfg.SharedSecret, requestedPlayerID, platform, authTicket, time.Now().Unix()) {
				return requestedPlayerID, nil
			}
			return "", fmt.Errorf("wechat prod login requires jsCode or signed authTicket")
		}
		if sdk.WeChatAppID == "" || sdk.WeChatSecret == "" {
			return "", fmt.Errorf("wechat channel credentials missing (DAO_WECHAT_APPID / DAO_WECHAT_SECRET)")
		}
		u := fmt.Sprintf("%s?appid=%s&secret=%s&js_code=%s&grant_type=authorization_code",
			sdk.WeChatAuthURL, url.QueryEscape(sdk.WeChatAppID), url.QueryEscape(sdk.WeChatSecret), url.QueryEscape(jsCode))
		resp, err := s.httpCli.Get(u)
		if err != nil {
			return "", fmt.Errorf("wechat jscode2session error: %w", err)
		}
		defer resp.Body.Close()
		var body struct {
			OpenID  string `json:"openid"`
			ErrCode int    `json:"errcode"`
			ErrMsg  string `json:"errmsg"`
		}
		if err := json.NewDecoder(io.LimitReader(resp.Body, 16*1024)).Decode(&body); err != nil {
			return "", fmt.Errorf("wechat response decode error: %w", err)
		}
		if body.ErrCode != 0 || body.OpenID == "" {
			return "", fmt.Errorf("wechat auth failed (%d): %s", body.ErrCode, body.ErrMsg)
		}
		return "wx_" + body.OpenID, nil

	case "douyin_minigame":
		if strings.TrimSpace(jsCode) == "" {
			if authTicket != "" && VerifyAuthTicket(s.cfg.SharedSecret, requestedPlayerID, platform, authTicket, time.Now().Unix()) {
				return requestedPlayerID, nil
			}
			return "", fmt.Errorf("douyin prod login requires jsCode or signed authTicket")
		}
		if sdk.DouyinAppID == "" || sdk.DouyinSecret == "" {
			return "", fmt.Errorf("douyin channel credentials missing (DAO_DOUYIN_APPID / DAO_DOUYIN_SECRET)")
		}
		reqBody, _ := json.Marshal(map[string]string{
			"appid":  sdk.DouyinAppID,
			"secret": sdk.DouyinSecret,
			"code":   jsCode,
		})
		resp, err := s.httpCli.Post(sdk.DouyinAuthURL, "application/json", strings.NewReader(string(reqBody)))
		if err != nil {
			return "", fmt.Errorf("douyin code2Session error: %w", err)
		}
		defer resp.Body.Close()
		var body struct {
			ErrNo  int    `json:"err_no"`
			ErrTip string `json:"err_tips"`
			Data   struct {
				OpenID string `json:"openid"`
			} `json:"data"`
			OpenID string `json:"openid"`
		}
		if err := json.NewDecoder(io.LimitReader(resp.Body, 16*1024)).Decode(&body); err != nil {
			return "", fmt.Errorf("douyin decode error: %w", err)
		}
		openID := body.Data.OpenID
		if openID == "" {
			openID = body.OpenID
		}
		if body.ErrNo != 0 || openID == "" {
			return "", fmt.Errorf("douyin auth failed (%d): %s", body.ErrNo, body.ErrTip)
		}
		return "dy_" + openID, nil

	case "steam", "steam_deck":
		if strings.TrimSpace(authTicket) == "" {
			return "", fmt.Errorf("steam prod login requires authTicket")
		}
		// Allow server-signed HMAC authTicket when Steam Web API credentials are not configured
		if sdk.SteamWebAPIKey == "" || sdk.SteamAppID == "" {
			if VerifyAuthTicket(s.cfg.SharedSecret, requestedPlayerID, platform, authTicket, time.Now().Unix()) {
				return requestedPlayerID, nil
			}
			return "", fmt.Errorf("steam channel credentials missing (DAO_STEAM_WEB_API_KEY / DAO_STEAM_APPID) and invalid signed authTicket")
		}
		u := fmt.Sprintf("%s?key=%s&appid=%s&ticket=%s",
			sdk.SteamAuthURL, url.QueryEscape(sdk.SteamWebAPIKey), url.QueryEscape(sdk.SteamAppID), url.QueryEscape(authTicket))
		resp, err := s.httpCli.Get(u)
		if err != nil {
			return "", fmt.Errorf("steam AuthenticateUserTicket error: %w", err)
		}
		defer resp.Body.Close()
		var body struct {
			Response struct {
				Params struct {
					Result  string `json:"result"`
					SteamID string `json:"steamid"`
				} `json:"params"`
				Error struct {
					ErrorDesc string `json:"errordesc"`
				} `json:"error"`
			} `json:"response"`
		}
		if err := json.NewDecoder(io.LimitReader(resp.Body, 16*1024)).Decode(&body); err != nil {
			return "", fmt.Errorf("steam decode error: %w", err)
		}
		if !strings.EqualFold(body.Response.Params.Result, "OK") || body.Response.Params.SteamID == "" {
			return "", fmt.Errorf("steam auth failed: %s", body.Response.Error.ErrorDesc)
		}
		return "steam_" + body.Response.Params.SteamID, nil

	default:
		// App Store / Google Play / WeGame / Epic / HarmonyOS: verify server-signed platform authTicket
		if !VerifyAuthTicket(s.cfg.SharedSecret, requestedPlayerID, platform, authTicket, time.Now().Unix()) {
			return "", fmt.Errorf("prod auth requires valid channel ticket for platform %s", platform)
		}
		return requestedPlayerID, nil
	}
}

func (s *Server) channelPaySecret(channel string) string {
	envKey := "DAO_PAY_WEBHOOK_SECRET_" + strings.ToUpper(strings.TrimSpace(channel))
	if v := strings.TrimSpace(os.Getenv(envKey)); v != "" {
		return v
	}
	if s.cfg.ChannelSDK.PayWebhookSecret != "" {
		return s.cfg.ChannelSDK.PayWebhookSecret
	}
	return s.cfg.SharedSecret
}

// SignChannelCallback computes HMAC-SHA256 hex for payment/ad webhooks.
func SignChannelCallback(secret string, payload []byte) string {
	return SignPayload(secret, payload)
}

func (s *Server) handlePayOrdersRoot(w http.ResponseWriter, r *http.Request) {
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
		PackID  string `json:"packId"`
		Channel string `json:"channel"`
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
	ch := strings.ToLower(strings.TrimSpace(req.Channel))
	if ch == "" {
		ch = acc.Platform
	}
	orderID := "ord_" + randomHex(8)
	order := &PaymentOrder{
		OrderID:       orderID,
		PlayerID:      acc.PlayerID,
		Channel:       ch,
		PackID:        pack.ID,
		Jades:         pack.Jades,
		AmountFen:     pack.PriceCNY,
		Status:        "PENDING",
		Nonce:         randomHex(8),
		CreatedAtUnix: time.Now().Unix(),
		CombatBonus:   0,
	}
	s.mu.Lock()
	s.payOrders[orderID] = order
	s.saveToDiskLocked()
	s.mu.Unlock()

	auditLobbyLog("pay_order_created", acc.PlayerID, clientIPFromReq(r), fmt.Sprintf("order=%s pack=%s ch=%s fen=%d mode=%s", orderID, pack.ID, ch, pack.PriceCNY, s.cfg.ChannelSDK.PayMode))
	writeJSON(w, http.StatusCreated, map[string]any{
		"order":   order,
		"payMode": s.cfg.ChannelSDK.PayMode,
	})
}

func (s *Server) handlePayOrderQuery(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "GET required")
		return
	}
	acc := s.authPlayer(r)
	if acc == nil {
		writeErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	orderID := strings.TrimPrefix(r.URL.Path, "/api/pay/orders/")
	s.mu.RLock()
	ord, ok := s.payOrders[orderID]
	if !ok || ord.PlayerID != acc.PlayerID {
		s.mu.RUnlock()
		writeErr(w, http.StatusNotFound, "order not found")
		return
	}
	out := *ord
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handlePayCallback(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	channel := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(r.URL.Path, "/api/pay/callback/")))
	if channel == "" {
		writeErr(w, http.StatusBadRequest, "channel required")
		return
	}
	rawBody, err := io.ReadAll(io.LimitReader(r.Body, 64*1024))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "read body failed")
		return
	}
	sig := strings.TrimSpace(r.Header.Get("X-Channel-Signature"))
	secret := s.channelPaySecret(channel)
	if s.cfg.ChannelSDK.PayMode == "prod" || sig != "" {
		expected := SignChannelCallback(secret, rawBody)
		if !hmac.Equal([]byte(sig), []byte(expected)) {
			auditLobbyLog("pay_callback_bad_sig", channel, clientIPFromReq(r), "invalid webhook signature")
			writeErr(w, http.StatusUnauthorized, "invalid channel webhook signature")
			return
		}
	}

	var req struct {
		OrderID        string `json:"orderId"`
		ChannelOrderID string `json:"channelOrderId"`
		AmountFen      int    `json:"amountFen"`
	}
	if err := json.Unmarshal(rawBody, &req); err != nil || req.OrderID == "" {
		writeErr(w, http.StatusBadRequest, "invalid callback payload")
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	ord, ok := s.payOrders[req.OrderID]
	if !ok {
		writeErr(w, http.StatusNotFound, "order not found")
		return
	}
	if ord.Status == "PAID" || s.creditedOrders[ord.OrderID] {
		writeJSON(w, http.StatusOK, map[string]any{"status": "idempotent_already_paid", "orderId": ord.OrderID})
		return
	}
	if ord.Status == "REFUNDED" {
		writeErr(w, http.StatusConflict, "order already refunded")
		return
	}
	if req.AmountFen > 0 && req.AmountFen != ord.AmountFen {
		auditLobbyLog("pay_callback_amount_mismatch", ord.PlayerID, clientIPFromReq(r), fmt.Sprintf("order=%s got=%d want=%d", ord.OrderID, req.AmountFen, ord.AmountFen))
		writeErr(w, http.StatusBadRequest, "amountFen mismatch")
		return
	}
	acc, ok := s.players[ord.PlayerID]
	if !ok {
		writeErr(w, http.StatusNotFound, "player not found")
		return
	}
	s.creditedOrders[ord.OrderID] = true
	ord.Status = "PAID"
	ord.ChannelOrderID = req.ChannelOrderID
	ord.PaidAtUnix = time.Now().Unix()
	acc.Save.SpiritJades += ord.Jades
	acc.Save.Version++
	acc.Save.UpdatedAtUnix = ord.PaidAtUnix
	s.saveToDiskLocked()

	auditLobbyLog("pay_callback_credited", acc.PlayerID, clientIPFromReq(r), fmt.Sprintf("order=%s ch=%s jades=%d", ord.OrderID, channel, ord.Jades))
	writeJSON(w, http.StatusOK, map[string]any{
		"status":      "credited",
		"orderId":     ord.OrderID,
		"jades":       ord.Jades,
		"combatBonus": 0,
		"save":        cloneSave(acc.Save),
	})
}

func (s *Server) handlePayRefund(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	rawBody, err := io.ReadAll(io.LimitReader(r.Body, 64*1024))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "read body failed")
		return
	}
	sig := strings.TrimSpace(r.Header.Get("X-Channel-Signature"))
	isInternal := hmac.Equal([]byte(r.Header.Get("X-Huli-Secret")), []byte(s.cfg.SharedSecret))
	if !isInternal {
		expected := SignChannelCallback(s.cfg.ChannelSDK.PayWebhookSecret, rawBody)
		if !hmac.Equal([]byte(sig), []byte(expected)) {
			writeErr(w, http.StatusUnauthorized, "valid internal secret or signed webhook required")
			return
		}
	}
	var req struct {
		OrderID string `json:"orderId"`
		Reason  string `json:"reason"`
	}
	if err := json.Unmarshal(rawBody, &req); err != nil || req.OrderID == "" {
		writeErr(w, http.StatusBadRequest, "orderId required")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	ord, ok := s.payOrders[req.OrderID]
	if !ok {
		writeErr(w, http.StatusNotFound, "order not found")
		return
	}
	if ord.Status == "REFUNDED" {
		writeJSON(w, http.StatusOK, map[string]any{"status": "already_refunded", "orderId": ord.OrderID})
		return
	}
	if ord.Status != "PAID" {
		writeErr(w, http.StatusBadRequest, "only PAID orders can be refunded")
		return
	}
	acc := s.players[ord.PlayerID]
	deducted := 0
	if acc != nil {
		if acc.Save.SpiritJades >= ord.Jades {
			acc.Save.SpiritJades -= ord.Jades
			deducted = ord.Jades
		} else {
			deducted = acc.Save.SpiritJades
			acc.Save.SpiritJades = 0
		}
		acc.Save.Version++
		acc.Save.UpdatedAtUnix = time.Now().Unix()
	}
	ord.Status = "REFUNDED"
	ord.RefundedAtUnix = time.Now().Unix()
	ord.RefundReason = req.Reason
	s.saveToDiskLocked()

	auditLobbyLog("pay_order_refunded", ord.PlayerID, clientIPFromReq(r), fmt.Sprintf("order=%s deductedJades=%d reason=%s", ord.OrderID, deducted, req.Reason))
	writeJSON(w, http.StatusOK, map[string]any{
		"status":        "refunded",
		"orderId":       ord.OrderID,
		"deductedJades": deducted,
	})
}

func (s *Server) handleAdCallback(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErr(w, http.StatusMethodNotAllowed, "POST required")
		return
	}
	channel := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(r.URL.Path, "/api/ads/callback/")))
	rawBody, err := io.ReadAll(io.LimitReader(r.Body, 32*1024))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "read body failed")
		return
	}
	sig := strings.TrimSpace(r.Header.Get("X-Channel-Signature"))
	if s.cfg.ChannelSDK.PayMode == "prod" || sig != "" {
		expected := SignChannelCallback(s.cfg.ChannelSDK.AdCallbackSecret, rawBody)
		if !hmac.Equal([]byte(sig), []byte(expected)) {
			auditLobbyLog("ad_callback_bad_sig", channel, clientIPFromReq(r), "invalid ad signature")
			writeErr(w, http.StatusUnauthorized, "invalid ad callback signature")
			return
		}
	}
	var req struct {
		TransactionID string `json:"transactionId"`
		PlayerID      string `json:"playerId"`
	}
	if err := json.Unmarshal(rawBody, &req); err != nil || req.TransactionID == "" || req.PlayerID == "" {
		writeErr(w, http.StatusBadRequest, "transactionId and playerId required")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, dup := s.verifiedAds[req.TransactionID]; dup {
		writeJSON(w, http.StatusOK, map[string]any{"status": "idempotent_already_verified", "transactionId": req.TransactionID})
		return
	}
	s.verifiedAds[req.TransactionID] = &VerifiedAdReceipt{
		TransactionID: req.TransactionID,
		PlayerID:      req.PlayerID,
		Channel:       channel,
		VerifiedAt:    time.Now().Unix(),
	}
	auditLobbyLog("ad_s2s_verified", req.PlayerID, clientIPFromReq(r), fmt.Sprintf("tx=%s ch=%s", req.TransactionID, channel))
	writeJSON(w, http.StatusOK, map[string]any{
		"verified":      true,
		"transactionId": req.TransactionID,
	})
}
