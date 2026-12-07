package lobby

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// MatchTicket represents an indivisible solo or premade-party unit waiting for PVE co-op backfill.
// Borrowed from xuanming team-backfill-matching.md, pve-team-size-matching.md & global-match-hierarchical-pools.md:
// - Premade parties enter & cancel atomically (never split).
// - Cross-region widening requires two-way consent (both tickets opted-in or >=10s wait).
// - >=20s wait or explicit /api/match/fill-ai fills remaining seats with smart AI Daoist spirits.
type MatchTicket struct {
	TicketID        string       `json:"ticketId"`
	Status          string       `json:"status"` // searching, matched, cancelled
	OwnerPlayerID   string       `json:"ownerPlayerId"`
	SourceRoomCode  string       `json:"sourceRoomCode"`
	RegionID        string       `json:"regionId"`
	DurationMinutes int          `json:"durationMinutes"`
	FormationID     string       `json:"formationId"`
	TargetSize      int          `json:"targetSize"`
	PartySize       int          `json:"partySize"`
	AllowAnyRegion  bool         `json:"allowAnyRegion"`
	Members         []RoomMember `json:"members"`
	CreatedAtUnix   int64        `json:"createdAtUnix"`
	MatchedRoomCode string       `json:"matchedRoomCode"`
	BattleID        string       `json:"battleId"`
}

type MatchStatusResponse struct {
	TicketID        string    `json:"ticketId"`
	Status          string    `json:"status"`
	RegionID        string    `json:"regionId"`
	DurationMinutes int       `json:"durationMinutes"`
	TargetSize      int       `json:"targetSize"`
	PartySize       int       `json:"partySize"`
	WaitSeconds     int       `json:"waitSeconds"`
	WideningTier    int       `json:"wideningTier"` // 0: exact region, 1: two-way cross-region, 2: AI backfill ready
	CanFillAI       bool      `json:"canFillAi"`
	RoomCode        string    `json:"roomCode"`
	BattleID        string    `json:"battleId"`
	BattleWsUrl     string    `json:"battleWsUrl"`
	Ticket          string    `json:"ticket"`
	Room            *CoopRoom `json:"room,omitempty"`
}

func (s *Server) handleMatchEnqueue(w http.ResponseWriter, r *http.Request) {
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
		RoomCode        string `json:"roomCode"`
		RegionID        string `json:"regionId"`
		DurationMinutes int    `json:"durationMinutes"`
		FormationID     string `json:"formationId"`
		TargetSize      int    `json:"targetSize"`
		SpiritID        string `json:"spiritId"`
		AllowAnyRegion  bool   `json:"allowAnyRegion"`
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
	if req.FormationID == "" {
		req.FormationID = "tianfu"
	}

	s.mu.Lock()
	var members []RoomMember
	regionID := req.RegionID
	duration := req.DurationMinutes
	formationID := FindFormationMeta(req.FormationID).ID

	if req.RoomCode != "" {
		rm, ok := s.rooms[req.RoomCode]
		if !ok || rm.Status != "waiting" {
			s.mu.Unlock()
			writeErr(w, http.StatusNotFound, "waiting room not found for premade backfill")
			return
		}
		if rm.HostPlayerID != acc.PlayerID {
			s.mu.Unlock()
			writeErr(w, http.StatusForbidden, "only room host can enqueue premade party")
			return
		}
		// Keep default target at 4 to avoid raising match friction, but auto-upgrade to 5 for a 4-player premade!
		if req.TargetSize < 2 || req.TargetSize > MaxPlayersPerRoom {
			if len(rm.Members) == 4 {
				req.TargetSize = MaxPlayersPerRoom
			} else {
				req.TargetSize = DefaultMatchTargetSize
			}
		}
		if len(rm.Members) >= req.TargetSize {
			s.mu.Unlock()
			writeErr(w, http.StatusBadRequest, "party already reached targetSize; start battle directly")
			return
		}
		s.cancelMatchForRoomLocked(req.RoomCode)
		members = append([]RoomMember(nil), rm.Members...)
		regionID = rm.RegionID
		duration = rm.DurationMinutes
		formationID = rm.FormationID
	} else {
		if req.TargetSize < 2 || req.TargetSize > MaxPlayersPerRoom {
			req.TargetSize = DefaultMatchTargetSize
		}
		sp := req.SpiritID
		if sp == "" {
			sp = acc.Save.EquippedSpiritID
		}
		members = []RoomMember{memberFromAccount(acc, sp, true)}
	}

	// Cancel any existing searching ticket for any member in this indivisible unit
	for _, m := range members {
		s.cancelMatchForPlayerLocked(m.PlayerID)
	}

	ticketID := "mq_" + randomHex(8)
	t := &MatchTicket{
		TicketID:        ticketID,
		Status:          "searching",
		OwnerPlayerID:   acc.PlayerID,
		SourceRoomCode:  req.RoomCode,
		RegionID:        regionID,
		DurationMinutes: duration,
		FormationID:     formationID,
		TargetSize:      req.TargetSize,
		PartySize:       len(members),
		AllowAnyRegion:  req.AllowAnyRegion,
		Members:         members,
		CreatedAtUnix:   time.Now().Unix(),
	}
	s.matchTickets[ticketID] = t
	s.matchOrder = append(s.matchOrder, ticketID)

	matchedTickets, mergedRoom := s.tryFormMatchLocked(time.Now())
	s.mu.Unlock()

	if mergedRoom != nil {
		if err := s.startBattleForMatchedGroup(mergedRoom, matchedTickets); err != nil {
			writeErr(w, http.StatusBadGateway, "matched battle creation failed: "+err.Error())
			return
		}
	}

	s.mu.RLock()
	resp := s.buildMatchStatusLocked(t, acc.PlayerID, time.Now())
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleMatchStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErr(w, http.StatusMethodNotAllowed, "GET required")
		return
	}
	acc := s.authPlayer(r)
	if acc == nil {
		writeErr(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	ticketID := r.URL.Query().Get("ticketId")

	s.mu.Lock()
	t := s.findTicketForPlayerLocked(ticketID, acc.PlayerID)
	if t == nil {
		s.mu.Unlock()
		writeErr(w, http.StatusNotFound, "match ticket not found")
		return
	}
	var matchedTickets []*MatchTicket
	var mergedRoom *CoopRoom
	if t.Status == "searching" {
		matchedTickets, mergedRoom = s.tryFormMatchLocked(time.Now())
	}
	s.mu.Unlock()

	if mergedRoom != nil {
		if err := s.startBattleForMatchedGroup(mergedRoom, matchedTickets); err != nil {
			writeErr(w, http.StatusBadGateway, "matched battle creation failed: "+err.Error())
			return
		}
	}

	s.mu.RLock()
	resp := s.buildMatchStatusLocked(t, acc.PlayerID, time.Now())
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleMatchCancel(w http.ResponseWriter, r *http.Request) {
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
		TicketID string `json:"ticketId"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	s.mu.Lock()
	t := s.findTicketForPlayerLocked(req.TicketID, acc.PlayerID)
	if t == nil {
		s.mu.Unlock()
		writeErr(w, http.StatusNotFound, "match ticket not found")
		return
	}
	if t.Status == "searching" {
		t.Status = "cancelled"
	}
	resp := s.buildMatchStatusLocked(t, acc.PlayerID, time.Now())
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, resp)
}

// handleMatchFillAI immediately fills remaining seats with complementary smart AI spirits and launches battle.
func (s *Server) handleMatchFillAI(w http.ResponseWriter, r *http.Request) {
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
		TicketID        string `json:"ticketId"`
		RegionID        string `json:"regionId"`
		DurationMinutes int    `json:"durationMinutes"`
		FormationID     string `json:"formationId"`
		TargetSize      int    `json:"targetSize"`
		SpiritID        string `json:"spiritId"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	s.mu.Lock()
	t := s.findTicketForPlayerLocked(req.TicketID, acc.PlayerID)
	var members []RoomMember
	regionID := req.RegionID
	duration := req.DurationMinutes
	formationID := req.FormationID
	targetSize := req.TargetSize
	if targetSize < 2 || targetSize > MaxPlayersPerRoom {
		targetSize = DefaultMatchTargetSize
	}
	var matchedTickets []*MatchTicket

	if t != nil && t.Status == "searching" {
		members = append([]RoomMember(nil), t.Members...)
		regionID = t.RegionID
		duration = t.DurationMinutes
		formationID = t.FormationID
		targetSize = t.TargetSize
		matchedTickets = []*MatchTicket{t}
	} else {
		if regionID == "" {
			regionID = "huliyun"
		}
		if duration != 3 && duration != 6 && duration != 12 {
			duration = 6
		}
		sp := req.SpiritID
		if sp == "" {
			sp = acc.Save.EquippedSpiritID
		}
		members = []RoomMember{memberFromAccount(acc, sp, true)}
	}

	// Pick complementary AI Daoist companions (prioritize missing roles for 三清同心阵!)
	usedSpirits := make(map[string]bool)
	avgLevel := 1
	for _, m := range members {
		usedSpirits[m.SpiritID] = true
		if m.SpiritLevel > avgLevel {
			avgLevel = m.SpiritLevel
		}
	}
	aiOrder := []string{"char_003", "char_004", "char_002", "char_001"}
	aiSeq := 1
	for len(members) < targetSize {
		chosenID := aiOrder[(aiSeq-1)%len(aiOrder)]
		for _, cid := range aiOrder {
			if !usedSpirits[cid] {
				chosenID = cid
				break
			}
		}
		usedSpirits[chosenID] = true
		spMeta := FindSpiritMeta(chosenID)
		members = append(members, RoomMember{
			PlayerID:       fmt.Sprintf("ai_%s_%d", randomHex(3), aiSeq),
			Nickname:       spMeta.Name + "(灵偶)",
			SpiritID:       spMeta.ID,
			SpiritLevel:    avgLevel,
			OpeningSkillID: spMeta.DefaultOpening,
			Passive1ID:     spMeta.DefaultPassive1,
			Passive2ID:     spMeta.DefaultPassive2,
			Ready:          true,
			IsAI:           true,
		})
		aiSeq++
	}

	weekly := CurrentWeeklyWuXing(time.Now())
	code := s.nextRoomCodeLocked()
	rm := &CoopRoom{
		RoomCode:        code,
		HostPlayerID:    members[0].PlayerID,
		RegionID:        regionID,
		DurationMinutes: duration,
		FormationID:     FindFormationMeta(formationID).ID,
		WeeklyAffixID:   weekly.ID,
		WeeklyAffixName: weekly.Name,
		Affixes:         make([]string, 0),
		Status:          "waiting",
		Members:         members,
		tickets:         make(map[string]string),
	}
	recomputeSharedVisualLocked(rm)
	s.rooms[code] = rm
	s.mu.Unlock()

	if err := s.startBattleForMatchedGroup(rm, matchedTickets); err != nil {
		writeErr(w, http.StatusBadGateway, "AI backfill battle launch failed: "+err.Error())
		return
	}

	s.mu.RLock()
	callerTicket := rm.tickets[acc.PlayerID]
	roomSnap := cloneRoom(rm)
	battleID := rm.BattleID
	s.mu.RUnlock()

	writeJSON(w, http.StatusOK, map[string]any{
		"battleId":    battleID,
		"battleWsUrl": fmt.Sprintf("%s/ws?battleId=%s&playerId=%s&ticket=%s", s.cfg.BattleWsBaseURL, battleID, acc.PlayerID, callerTicket),
		"ticket":      callerTicket,
		"room":        roomSnap,
		"aiFilled":    true,
	})
}

// tryFormMatchLocked scans FIFO searching tickets and forms a complete party of TargetSize
// respecting indivisible premade units and two-way cross-region consent.
func (s *Server) tryFormMatchLocked(now time.Time) ([]*MatchTicket, *CoopRoom) {
	searching := make([]*MatchTicket, 0)
	for _, tid := range s.matchOrder {
		t, ok := s.matchTickets[tid]
		if ok && t.Status == "searching" {
			searching = append(searching, t)
		}
	}
	if len(searching) < 2 {
		return nil, nil
	}

	for i, anchor := range searching {
		group := []*MatchTicket{anchor}
		totalSize := anchor.PartySize
		seenPlayers := make(map[string]bool)
		for _, m := range anchor.Members {
			seenPlayers[m.PlayerID] = true
		}

		for j := i + 1; j < len(searching) && totalSize < anchor.TargetSize; j++ {
			cand := searching[j]
			if cand.DurationMinutes != anchor.DurationMinutes || cand.TargetSize != anchor.TargetSize {
				continue
			}
			if totalSize+cand.PartySize > anchor.TargetSize {
				continue
			}
			if !ticketsRegionCompatible(anchor, cand, now) {
				continue
			}
			overlap := false
			for _, m := range cand.Members {
				if seenPlayers[m.PlayerID] {
					overlap = true
					break
				}
			}
			if overlap {
				continue
			}
			group = append(group, cand)
			totalSize += cand.PartySize
			for _, m := range cand.Members {
				seenPlayers[m.PlayerID] = true
			}
		}

		if totalSize == anchor.TargetSize {
			mergedMembers := make([]RoomMember, 0, totalSize)
			for _, gt := range group {
				mergedMembers = append(mergedMembers, gt.Members...)
			}
			weekly := CurrentWeeklyWuXing(now)
			code := s.nextRoomCodeLocked()
			rm := &CoopRoom{
				RoomCode:        code,
				HostPlayerID:    anchor.OwnerPlayerID,
				RegionID:        anchor.RegionID,
				DurationMinutes: anchor.DurationMinutes,
				FormationID:     anchor.FormationID,
				WeeklyAffixID:   weekly.ID,
				WeeklyAffixName: weekly.Name,
				Affixes:         make([]string, 0),
				Status:          "waiting",
				Members:         mergedMembers,
				tickets:         make(map[string]string),
			}
			recomputeSharedVisualLocked(rm)
			s.rooms[code] = rm
			// Mark matched immediately while holding lock so no concurrent enqueue double-matches them
			for _, gt := range group {
				gt.Status = "matched"
				gt.MatchedRoomCode = code
			}
			return group, rm
		}
	}
	return nil, nil
}

// ticketsRegionCompatible enforces two-way consent for cross-region pool widening.
func ticketsRegionCompatible(a, b *MatchTicket, now time.Time) bool {
	if a.RegionID == b.RegionID {
		return true
	}
	aWide := a.AllowAnyRegion || now.Unix()-a.CreatedAtUnix >= 10
	bWide := b.AllowAnyRegion || now.Unix()-b.CreatedAtUnix >= 10
	return aWide && bWide
}

func (s *Server) startBattleForMatchedGroup(rm *CoopRoom, tickets []*MatchTicket) error {
	battleID, wsPath, granted, err := s.createBattleOnServer(rm)
	if err != nil {
		// Roll back ticket status if battle server call failed
		s.mu.Lock()
		for _, t := range tickets {
			if t.Status == "matched" && t.MatchedRoomCode == rm.RoomCode {
				t.Status = "cancelled"
			}
		}
		s.mu.Unlock()
		return err
	}

	s.mu.Lock()
	rm.Status = "in_battle"
	rm.BattleID = battleID
	for _, g := range granted {
		rm.tickets[g.PlayerID] = g.Ticket
	}
	_ = wsPath
	for _, t := range tickets {
		t.Status = "matched"
		t.MatchedRoomCode = rm.RoomCode
		t.BattleID = battleID
	}
	s.mu.Unlock()
	return nil
}

func (s *Server) buildMatchStatusLocked(t *MatchTicket, callerPlayerID string, now time.Time) MatchStatusResponse {
	wait := int(now.Unix() - t.CreatedAtUnix)
	if wait < 0 {
		wait = 0
	}
	tier := 0
	if wait >= 20 {
		tier = 2
	} else if wait >= 10 || t.AllowAnyRegion {
		tier = 1
	}
	resp := MatchStatusResponse{
		TicketID:        t.TicketID,
		Status:          t.Status,
		RegionID:        t.RegionID,
		DurationMinutes: t.DurationMinutes,
		TargetSize:      t.TargetSize,
		PartySize:       t.PartySize,
		WaitSeconds:     wait,
		WideningTier:    tier,
		CanFillAI:       t.Status == "searching",
		RoomCode:        t.MatchedRoomCode,
		BattleID:        t.BattleID,
	}
	if t.Status == "matched" && t.MatchedRoomCode != "" {
		if rm, ok := s.rooms[t.MatchedRoomCode]; ok {
			snap := cloneRoom(rm)
			resp.Room = &snap
			if tok, ok := rm.tickets[callerPlayerID]; ok && rm.BattleID != "" {
				resp.Ticket = tok
				resp.BattleWsUrl = fmt.Sprintf("%s/ws?battleId=%s&playerId=%s&ticket=%s", s.cfg.BattleWsBaseURL, rm.BattleID, callerPlayerID, tok)
			}
		}
	}
	return resp
}

func (s *Server) findTicketForPlayerLocked(ticketID, playerID string) *MatchTicket {
	if ticketID != "" {
		if t, ok := s.matchTickets[ticketID]; ok && ticketContainsPlayer(t, playerID) {
			return t
		}
		return nil
	}
	// Find most recent active ticket for player
	for i := len(s.matchOrder) - 1; i >= 0; i-- {
		if t, ok := s.matchTickets[s.matchOrder[i]]; ok && ticketContainsPlayer(t, playerID) {
			return t
		}
	}
	return nil
}

func (s *Server) cancelMatchForPlayerLocked(playerID string) {
	for _, t := range s.matchTickets {
		if t.Status == "searching" && ticketContainsPlayer(t, playerID) {
			t.Status = "cancelled"
		}
	}
}

func (s *Server) cancelMatchForRoomLocked(roomCode string) {
	if roomCode == "" {
		return
	}
	for _, t := range s.matchTickets {
		if t.Status == "searching" && t.SourceRoomCode == roomCode {
			t.Status = "cancelled"
		}
	}
}

func ticketContainsPlayer(t *MatchTicket, playerID string) bool {
	if t.OwnerPlayerID == playerID {
		return true
	}
	for _, m := range t.Members {
		if m.PlayerID == playerID {
			return true
		}
	}
	return false
}
