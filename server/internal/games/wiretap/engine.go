package wiretap

import (
	"crypto/rand"
	"errors"
	"fmt"
	mrand "math/rand"
	"strings"
	"unicode"
)

// All 24 permutations of 3 distinct digits from {1, 2, 3, 4}.
var allCodePermutations = [][3]int{
	{1, 2, 3}, {1, 2, 4}, {1, 3, 2}, {1, 3, 4}, {1, 4, 2}, {1, 4, 3},
	{2, 1, 3}, {2, 1, 4}, {2, 3, 1}, {2, 3, 4}, {2, 4, 1}, {2, 4, 3},
	{3, 1, 2}, {3, 1, 4}, {3, 2, 1}, {3, 2, 4}, {3, 4, 1}, {3, 4, 2},
	{4, 1, 2}, {4, 1, 3}, {4, 2, 1}, {4, 2, 3}, {4, 3, 1}, {4, 3, 2},
}

// Engine is the pure, deterministic rules engine for Wiretap.
type Engine struct {
	RoomCode string
	Phase    Phase
	Paused   bool
	Options  Options

	EffectiveMode Mode
	Players       []*Player

	RoundNumber int
	MaxRounds   int
	IntroStage  int

	amberEncIx   int
	emeraldEncIx int

	amberKeywords   [4]string
	emeraldKeywords [4]string
	amberDossier    [4][]string
	emeraldDossier  [4][]string

	amberIntercepts   int
	amberFaults       int
	emeraldIntercepts int
	emeraldFaults     int

	amberTx   *Transmission
	emeraldTx *Transmission

	// Official Keyword Tiebreaker submissions (index 0..3 = guesses for opponent's #1..#4)
	amberTiebreakGuess   []string
	emeraldTiebreakGuess []string
	amberTiebreakPts     int
	emeraldTiebreakPts   int

	WinnerTeam    Team
	SharedVictory bool
	WinReason     string

	History []RoundRecord
	rng     *mrand.Rand
}

// NewEngine creates a fresh Wiretap lobby engine.
func NewEngine(roomCode string, rng *mrand.Rand) *Engine {
	if rng == nil {
		var b [8]byte
		_, _ = rand.Read(b[:])
		var seed int64
		for _, v := range b {
			seed = (seed << 8) | int64(v)
		}
		rng = mrand.New(mrand.NewSource(seed))
	}
	return &Engine{
		RoomCode:  roomCode,
		Phase:     PhaseLobby,
		Options:   DefaultOptions(),
		MaxRounds: MaxRoundsTeams,
		rng:       rng,
	}
}

// SeedPlayer seats an existing PartyBox player into the Wiretap lobby,
// auto-balancing Amber Station vs Emerald Station.
func (e *Engine) SeedPlayer(id, name, avatar, reconnectToken string, connected bool) error {
	if e.Phase != PhaseLobby {
		return errors.New("can only add players in lobby")
	}
	if len(e.Players) >= MaxPlayers {
		return fmt.Errorf("Wiretap supports up to %d players", MaxPlayers)
	}
	team := TeamAmber
	if len(e.Players) == 2 && e.teamCount(TeamAmber) == 2 && e.teamCount(TeamEmerald) == 0 {
		team = TeamEmerald
	} else if e.teamCount(TeamAmber) > e.teamCount(TeamEmerald) && len(e.Players) != 1 {
		team = TeamEmerald
	}
	e.Players = append(e.Players, &Player{
		ID:             id,
		Name:           name,
		Avatar:         avatar,
		Seat:           len(e.Players),
		Team:           team,
		Connected:      connected,
		ReconnectToken: reconnectToken,
	})
	return nil
}

func (e *Engine) SetConnected(playerID string, connected bool) {
	if p := e.playerByID(playerID); p != nil {
		p.Connected = connected
	}
}

func (e *Engine) UpdateProfile(playerID, name, avatar string) ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("profile can only be updated in lobby")
	}
	p := e.playerByID(playerID)
	if p == nil {
		return nil, errors.New("player not found")
	}
	if strings.TrimSpace(name) != "" {
		p.Name = strings.TrimSpace(name)
	}
	if avatar != "" {
		p.Avatar = avatar
	}
	return []Event{{Kind: "profile_updated"}}, nil
}

func (e *Engine) SetSeatOrder(playerIDs []string) ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("seats can only be reordered in lobby")
	}
	if len(playerIDs) != len(e.Players) {
		return nil, fmt.Errorf("expected %d player IDs, got %d", len(e.Players), len(playerIDs))
	}
	byID := make(map[string]*Player, len(e.Players))
	for _, p := range e.Players {
		byID[p.ID] = p
	}
	out := make([]*Player, 0, len(e.Players))
	seen := make(map[string]bool)
	for i, id := range playerIDs {
		p, ok := byID[id]
		if !ok || seen[id] {
			return nil, fmt.Errorf("invalid player ID %q", id)
		}
		seen[id] = true
		p.Seat = i
		out = append(out, p)
	}
	e.Players = out
	return []Event{{Kind: "seats_updated"}}, nil
}

func (e *Engine) KickPlayer(playerID string) ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("players can only be kicked in lobby")
	}
	for i, p := range e.Players {
		if p.ID == playerID {
			e.Players = append(e.Players[:i], e.Players[i+1:]...)
			for idx, pl := range e.Players {
				pl.Seat = idx
			}
			return []Event{{Kind: "player_kicked"}}, nil
		}
	}
	return nil, errors.New("player not found")
}

// SwitchTeam moves a player between Amber Station and Emerald Station in the lobby.
func (e *Engine) SwitchTeam(playerID string, team Team) ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("stations can only be changed in lobby")
	}
	if team != TeamAmber && team != TeamEmerald {
		return nil, fmt.Errorf("invalid station %q (use amber or emerald)", team)
	}
	p := e.playerByID(playerID)
	if p == nil {
		return nil, errors.New("player not found")
	}
	p.Team = team
	return []Event{{Kind: "wiretap_teams_updated", Data: map[string]any{"player_id": playerID, "team": team}}}, nil
}

// BalanceTeams randomly splits players cleanly across stations (2v1 for 3p, even split for 4-8p).
func (e *Engine) BalanceTeams() ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("stations can only be balanced in lobby")
	}
	perm := e.rng.Perm(len(e.Players))
	if len(e.Players) == 3 {
		e.Players[perm[0]].Team = TeamAmber
		e.Players[perm[1]].Team = TeamAmber
		e.Players[perm[2]].Team = TeamEmerald
	} else {
		for i, idx := range perm {
			if i%2 == 0 {
				e.Players[idx].Team = TeamAmber
			} else {
				e.Players[idx].Team = TeamEmerald
			}
		}
	}
	return []Event{{Kind: "wiretap_teams_updated"}}, nil
}

// OptionsPatch allows partial option updates from host.set_options.
type OptionsPatch struct {
	Packs     []string
	HasPacks  bool
	SkipIntro *bool
}

func (e *Engine) SetOptions(patch OptionsPatch) ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("options can only be changed in lobby")
	}
	if patch.HasPacks {
		if len(patch.Packs) == 0 {
			e.Options.Packs = DefaultPackIDs()
		} else {
			e.Options.Packs = append([]string(nil), patch.Packs...)
		}
	}
	if patch.SkipIntro != nil {
		e.Options.SkipIntro = *patch.SkipIntro
	}
	return []Event{{Kind: "options_updated"}}, nil
}

func (e *Engine) effectiveMode() Mode {
	if len(e.Players) == 3 {
		return ModeSolo
	}
	return ModeTeams
}

// StartGame validates seats/teams, deals 4 secret keywords per active station, and begins play.
func (e *Engine) StartGame() ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("game can only be started from lobby")
	}
	if len(e.Players) < MinPlayers || len(e.Players) > MaxPlayers {
		return nil, fmt.Errorf("Wiretap requires %d to %d players (currently %d)", MinPlayers, MaxPlayers, len(e.Players))
	}

	e.EffectiveMode = e.effectiveMode()
	if e.EffectiveMode == ModeSolo {
		// Ensure exactly 2 on Amber Station and 1 Solo Wiretapper on Emerald.
		if e.teamCount(TeamAmber) != 2 || e.teamCount(TeamEmerald) != 1 {
			_, _ = e.BalanceTeams()
		}
		e.MaxRounds = MaxRoundsSolo
	} else {
		if e.teamCount(TeamAmber) < 2 || e.teamCount(TeamEmerald) < 2 {
			_, _ = e.BalanceTeams()
		}
		e.MaxRounds = MaxRoundsTeams
	}

	e.Paused = false
	e.RoundNumber = 0
	e.amberEncIx = 0
	e.emeraldEncIx = 0
	e.amberIntercepts = 0
	e.amberFaults = 0
	e.emeraldIntercepts = 0
	e.emeraldFaults = 0
	e.amberDossier = [4][]string{}
	e.emeraldDossier = [4][]string{}
	e.amberTiebreakGuess = nil
	e.emeraldTiebreakGuess = nil
	e.amberTiebreakPts = 0
	e.emeraldTiebreakPts = 0
	e.WinnerTeam = ""
	e.SharedVictory = false
	e.WinReason = ""
	e.History = nil

	// Deal 8 distinct keywords (4 Amber, 4 Emerald).
	pool := WordsForPacks(e.Options.Packs)
	e.rng.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	for i := 0; i < 4; i++ {
		e.amberKeywords[i] = pool[i]
		e.emeraldKeywords[i] = pool[i+4]
	}

	if !e.Options.SkipIntro {
		e.Phase = PhaseIntro
		e.IntroStage = 0
		return []Event{{Kind: "intro_started", Data: map[string]any{"mode": e.EffectiveMode}}}, nil
	}
	return e.beginRound(), nil
}

func (e *Engine) AdvanceIntro() ([]Event, error) {
	if e.Phase != PhaseIntro {
		return nil, errors.New("not in intro phase")
	}
	e.IntroStage++
	if e.IntroStage >= IntroTotalStages {
		return e.beginRound(), nil
	}
	return []Event{{Kind: "intro_advanced", Data: map[string]any{"stage": e.IntroStage}}}, nil
}

func (e *Engine) SkipIntro() ([]Event, error) {
	if e.Phase != PhaseIntro {
		return nil, errors.New("not in intro phase")
	}
	return e.beginRound(), nil
}

func (e *Engine) SetPaused(paused bool) ([]Event, error) {
	if e.Phase == PhaseLobby || e.Phase == PhaseGameOver {
		return nil, errors.New("cannot pause in lobby or game over")
	}
	e.Paused = paused
	if paused {
		return []Event{{Kind: "game_paused"}}, nil
	}
	return []Event{{Kind: "game_resumed"}}, nil
}

func (e *Engine) PlayAgain(keepSeats bool) ([]Event, error) {
	e.Phase = PhaseLobby
	e.Paused = false
	e.RoundNumber = 0
	e.amberIntercepts = 0
	e.amberFaults = 0
	e.emeraldIntercepts = 0
	e.emeraldFaults = 0
	e.amberDossier = [4][]string{}
	e.emeraldDossier = [4][]string{}
	e.amberTx = nil
	e.emeraldTx = nil
	e.WinnerTeam = ""
	e.SharedVictory = false
	e.WinReason = ""
	e.History = nil
	if !keepSeats {
		_, _ = e.BalanceTeams()
	}
	return []Event{{Kind: "returned_to_lobby"}}, nil
}

func (e *Engine) beginRound() []Event {
	e.RoundNumber++
	e.Phase = PhaseEncrypt

	amberMembers := e.teamPlayers(TeamAmber)
	amberEnc := amberMembers[e.amberEncIx%len(amberMembers)]
	e.amberEncIx++
	amberCode := allCodePermutations[e.rng.Intn(len(allCodePermutations))]
	e.amberTx = &Transmission{
		Team:          TeamAmber,
		EncryptorID:   amberEnc.ID,
		EncryptorName: amberEnc.Name,
		Code:          []int{amberCode[0], amberCode[1], amberCode[2]},
	}

	if e.EffectiveMode == ModeTeams {
		emMembers := e.teamPlayers(TeamEmerald)
		emEnc := emMembers[e.emeraldEncIx%len(emMembers)]
		e.emeraldEncIx++
		emCode := allCodePermutations[e.rng.Intn(len(allCodePermutations))]
		e.emeraldTx = &Transmission{
			Team:          TeamEmerald,
			EncryptorID:   emEnc.ID,
			EncryptorName: emEnc.Name,
			Code:          []int{emCode[0], emCode[1], emCode[2]},
		}
	} else {
		e.emeraldTx = nil
	}

	return []Event{{
		Kind: "wiretap_round_started",
		Data: map[string]any{"round": e.RoundNumber},
	}}
}

// SubmitClues records an Encryptor's 3 clues for the active round.
func (e *Engine) SubmitClues(playerID string, clues []string) ([]Event, error) {
	if e.Phase != PhaseEncrypt {
		return nil, errors.New("not in encryption phase")
	}
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	if len(clues) != CodeLength {
		return nil, errors.New("must submit exactly 3 clues")
	}

	var tx *Transmission
	var ownKeywords [4]string
	if e.amberTx != nil && e.amberTx.EncryptorID == playerID {
		tx = e.amberTx
		ownKeywords = e.amberKeywords
	} else if e.emeraldTx != nil && e.emeraldTx.EncryptorID == playerID {
		tx = e.emeraldTx
		ownKeywords = e.emeraldKeywords
	} else {
		return nil, errors.New("only this round's Encryptor may submit clues")
	}
	if tx.Submitted {
		return nil, errors.New("clues already transmitted for this round")
	}

	cleaned := make([]string, CodeLength)
	for i, raw := range clues {
		c := strings.TrimSpace(raw)
		if c == "" {
			return nil, fmt.Errorf("clue #%d cannot be empty", i+1)
		}
		if len([]rune(c)) > 32 {
			c = string([]rune(c)[:32])
		}
		norm := normalizeWord(c)
		if norm == "" {
			return nil, fmt.Errorf("clue #%d must contain letters or numbers", i+1)
		}
		for _, kw := range ownKeywords {
			if norm == normalizeWord(kw) {
				return nil, fmt.Errorf("clue #%d cannot be your own secret keyword (%s)", i+1, kw)
			}
		}
		cleaned[i] = c
	}

	tx.Clues = cleaned
	tx.Submitted = true

	evs := []Event{{
		Kind: "wiretap_clues_submitted",
		Data: map[string]any{"team": tx.Team, "encryptor_id": playerID},
	}}

	allSubmitted := e.amberTx.Submitted && (e.emeraldTx == nil || e.emeraldTx.Submitted)
	if allSubmitted {
		e.Phase = PhaseDecode
		evs = append(evs, Event{Kind: "wiretap_decode_started", Data: map[string]any{"round": e.RoundNumber}})
	}
	return evs, nil
}

// SubmitCode submits a 3-digit Decode (for own station) or Intercept (for rival station, Round 2+).
func (e *Engine) SubmitCode(playerID string, targetTeam Team, code []int) ([]Event, error) {
	if e.Phase != PhaseDecode {
		return nil, errors.New("not in decode & intercept phase")
	}
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	p := e.playerByID(playerID)
	if p == nil {
		return nil, errors.New("player not found")
	}
	if err := validateCode(code); err != nil {
		return nil, err
	}

	var tx *Transmission
	switch targetTeam {
	case TeamAmber:
		tx = e.amberTx
	case TeamEmerald:
		tx = e.emeraldTx
	default:
		return nil, fmt.Errorf("invalid target station %q", targetTeam)
	}
	if tx == nil {
		return nil, errors.New("no active transmission for that station")
	}

	isOwn := p.Team == targetTeam
	if isOwn {
		if tx.EncryptorID == playerID {
			return nil, errors.New("the Encryptor cannot decode their own transmission")
		}
		if tx.DecodeLocked {
			return nil, errors.New("your station already locked its decode guess")
		}
		tx.DecodeGuess = append([]int(nil), code...)
		tx.DecodeLocked = true
	} else {
		if e.RoundNumber == 1 {
			return nil, errors.New("no interception attempts allowed on Round 1 (official rule)")
		}
		if tx.InterceptLocked {
			return nil, errors.New("your station already locked its intercept guess")
		}
		tx.InterceptGuess = append([]int(nil), code...)
		tx.InterceptLocked = true
	}

	evs := []Event{{
		Kind: "wiretap_code_submitted",
		Data: map[string]any{
			"by_team":     p.Team,
			"target_team": targetTeam,
			"is_intercept": !isOwn,
		},
	}}

	if e.allCodesLocked() {
		evs = append(evs, e.resolveRound()...)
	}
	return evs, nil
}

func (e *Engine) allCodesLocked() bool {
	if !e.amberTx.DecodeLocked {
		return false
	}
	if e.RoundNumber >= 2 && !e.amberTx.InterceptLocked {
		return false
	}
	if e.emeraldTx != nil {
		if !e.emeraldTx.DecodeLocked {
			return false
		}
		if e.RoundNumber >= 2 && !e.emeraldTx.InterceptLocked {
			return false
		}
	}
	return true
}

func (e *Engine) resolveRound() []Event {
	// 1. Score Amber transmission & file clues into Amber's 4-column Dossier Wall.
	amberDecOK := codesEqual(e.amberTx.DecodeGuess, e.amberTx.Code)
	e.amberTx.DecodeCorrect = &amberDecOK
	if !amberDecOK {
		if e.EffectiveMode == ModeSolo {
			// Official 3p rule: failed own decode hands +1 Intercept Token to solo Wiretapper!
			e.emeraldIntercepts++
		} else {
			e.amberFaults++
		}
	}
	if e.RoundNumber >= 2 && e.amberTx.InterceptLocked {
		emIntOK := codesEqual(e.amberTx.InterceptGuess, e.amberTx.Code)
		e.amberTx.InterceptRight = &emIntOK
		if emIntOK {
			e.emeraldIntercepts++
		}
	}
	for i, digit := range e.amberTx.Code {
		e.amberDossier[digit-1] = append(e.amberDossier[digit-1], e.amberTx.Clues[i])
	}

	// 2. Score Emerald transmission (4-8p Dual-Station mode) & file into Emerald Dossier Wall.
	if e.emeraldTx != nil {
		emDecOK := codesEqual(e.emeraldTx.DecodeGuess, e.emeraldTx.Code)
		e.emeraldTx.DecodeCorrect = &emDecOK
		if !emDecOK {
			e.emeraldFaults++
		}
		if e.RoundNumber >= 2 && e.emeraldTx.InterceptLocked {
			amIntOK := codesEqual(e.emeraldTx.InterceptGuess, e.emeraldTx.Code)
			e.emeraldTx.InterceptRight = &amIntOK
			if amIntOK {
				e.amberIntercepts++
			}
		}
		for i, digit := range e.emeraldTx.Code {
			e.emeraldDossier[digit-1] = append(e.emeraldDossier[digit-1], e.emeraldTx.Clues[i])
		}
	}

	e.History = append(e.History, RoundRecord{
		RoundNumber: e.RoundNumber,
		Amber:       cloneTx(e.amberTx),
		Emerald:     cloneTx(e.emeraldTx),
	})

	evs := []Event{{
		Kind: "wiretap_round_resolved",
		Data: map[string]any{
			"round":              e.RoundNumber,
			"amber_intercepts":   e.amberIntercepts,
			"amber_faults":       e.amberFaults,
			"emerald_intercepts": e.emeraldIntercepts,
			"emerald_faults":     e.emeraldFaults,
		},
	}}

	// 3. Evaluate Official Win / Loss / Tiebreak Conditions!
	if e.EffectiveMode == ModeSolo {
		if e.emeraldIntercepts >= WinIntercepts {
			e.Phase = PhaseGameOver
			e.WinnerTeam = TeamEmerald
			e.WinReason = "wiretapper_cracked_frequency"
			evs = append(evs, Event{Kind: "game_over", Data: map[string]any{"winner": TeamEmerald}})
			return evs
		}
		if e.RoundNumber >= e.MaxRounds {
			e.Phase = PhaseGameOver
			e.WinnerTeam = TeamAmber
			e.WinReason = "survived_5_rounds"
			evs = append(evs, Event{Kind: "game_over", Data: map[string]any{"winner": TeamAmber}})
			return evs
		}
		e.Phase = PhaseRoundReveal
		return evs
	}

	// Dual-Station 4-8p end check:
	amberWinCond := e.amberIntercepts >= WinIntercepts || e.emeraldFaults >= LoseFaults
	emeraldWinCond := e.emeraldIntercepts >= WinIntercepts || e.amberFaults >= LoseFaults

	if amberWinCond && !emeraldWinCond {
		e.Phase = PhaseGameOver
		e.WinnerTeam = TeamAmber
		if e.amberIntercepts >= WinIntercepts {
			e.WinReason = "two_intercepts"
		} else {
			e.WinReason = "rival_two_faults"
		}
		evs = append(evs, Event{Kind: "game_over", Data: map[string]any{"winner": TeamAmber}})
		return evs
	}
	if emeraldWinCond && !amberWinCond {
		e.Phase = PhaseGameOver
		e.WinnerTeam = TeamEmerald
		if e.emeraldIntercepts >= WinIntercepts {
			e.WinReason = "two_intercepts"
		} else {
			e.WinReason = "rival_two_faults"
		}
		evs = append(evs, Event{Kind: "game_over", Data: map[string]any{"winner": TeamEmerald}})
		return evs
	}
	if (amberWinCond && emeraldWinCond) || e.RoundNumber >= e.MaxRounds {
		// Tiebreaker Step 1: Net Score (Intercepts - Faults)
		amberNet := e.amberIntercepts - e.amberFaults
		emeraldNet := e.emeraldIntercepts - e.emeraldFaults
		if amberNet > emeraldNet {
			e.Phase = PhaseGameOver
			e.WinnerTeam = TeamAmber
			e.WinReason = "net_score_tiebreak"
			evs = append(evs, Event{Kind: "game_over", Data: map[string]any{"winner": TeamAmber}})
			return evs
		}
		if emeraldNet > amberNet {
			e.Phase = PhaseGameOver
			e.WinnerTeam = TeamEmerald
			e.WinReason = "net_score_tiebreak"
			evs = append(evs, Event{Kind: "game_over", Data: map[string]any{"winner": TeamEmerald}})
			return evs
		}
		// Tiebreaker Step 2: Official 4-Keyword Crack Tiebreaker!
		e.Phase = PhaseKeywordTiebreak
		evs = append(evs, Event{Kind: "wiretap_keyword_tiebreak"})
		return evs
	}

	e.Phase = PhaseRoundReveal
	return evs
}

// NextRound advances from PhaseRoundReveal into the next round's encryption phase.
func (e *Engine) NextRound() ([]Event, error) {
	if e.Phase != PhaseRoundReveal {
		return nil, errors.New("not in round reveal phase")
	}
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	return e.beginRound(), nil
}

// SubmitKeywordTiebreak lets each station guess the opponent's 4 secret keywords (#1..#4).
func (e *Engine) SubmitKeywordTiebreak(playerID string, guesses []string) ([]Event, error) {
	if e.Phase != PhaseKeywordTiebreak {
		return nil, errors.New("not in keyword tiebreaker phase")
	}
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	p := e.playerByID(playerID)
	if p == nil {
		return nil, errors.New("player not found")
	}
	if len(guesses) != KeywordsPerTeam {
		return nil, errors.New("must provide 4 keyword guesses (#1..#4)")
	}
	clean := make([]string, KeywordsPerTeam)
	for i, g := range guesses {
		clean[i] = strings.TrimSpace(g)
	}
	if p.Team == TeamAmber {
		if len(e.amberTiebreakGuess) > 0 {
			return nil, errors.New("Amber Station already locked its tiebreaker guesses")
		}
		e.amberTiebreakGuess = clean
	} else {
		if len(e.emeraldTiebreakGuess) > 0 {
			return nil, errors.New("Emerald Station already locked its tiebreaker guesses")
		}
		e.emeraldTiebreakGuess = clean
	}

	evs := []Event{{Kind: "wiretap_tiebreak_submitted", Data: map[string]any{"team": p.Team}}}
	if len(e.amberTiebreakGuess) == KeywordsPerTeam && len(e.emeraldTiebreakGuess) == KeywordsPerTeam {
		e.amberTiebreakPts = countKeywordMatches(e.amberTiebreakGuess, e.emeraldKeywords)
		e.emeraldTiebreakPts = countKeywordMatches(e.emeraldTiebreakGuess, e.amberKeywords)
		e.Phase = PhaseGameOver
		e.WinReason = "keyword_tiebreak"
		switch {
		case e.amberTiebreakPts > e.emeraldTiebreakPts:
			e.WinnerTeam = TeamAmber
		case e.emeraldTiebreakPts > e.amberTiebreakPts:
			e.WinnerTeam = TeamEmerald
		default:
			e.SharedVictory = true
			e.WinReason = "shared_victory"
		}
		evs = append(evs, Event{Kind: "game_over", Data: map[string]any{"winner": e.WinnerTeam, "shared": e.SharedVictory}})
	}
	return evs, nil
}

// --- Helpers ---

func (e *Engine) playerByID(id string) *Player {
	for _, p := range e.Players {
		if p.ID == id {
			return p
		}
	}
	return nil
}

func (e *Engine) teamCount(team Team) int {
	n := 0
	for _, p := range e.Players {
		if p.Team == team {
			n++
		}
	}
	return n
}

func (e *Engine) teamPlayers(team Team) []*Player {
	var out []*Player
	for _, p := range e.Players {
		if p.Team == team {
			out = append(out, p)
		}
	}
	return out
}

func validateCode(code []int) error {
	if len(code) != CodeLength {
		return errors.New("code must have exactly 3 digits")
	}
	seen := make(map[int]bool, 3)
	for _, d := range code {
		if d < 1 || d > 4 {
			return errors.New("code digits must be between 1 and 4")
		}
		if seen[d] {
			return errors.New("code digits must be 3 distinct numbers (1–4)")
		}
		seen[d] = true
	}
	return nil
}

func codesEqual(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func countKeywordMatches(guesses []string, targets [4]string) int {
	hits := 0
	for i := 0; i < KeywordsPerTeam; i++ {
		if normalizeWord(guesses[i]) != "" && normalizeWord(guesses[i]) == normalizeWord(targets[i]) {
			hits++
		}
	}
	return hits
}

func cloneTx(tx *Transmission) *Transmission {
	if tx == nil {
		return nil
	}
	cp := *tx
	if tx.Clues != nil {
		cp.Clues = append([]string(nil), tx.Clues...)
	}
	if tx.Code != nil {
		cp.Code = append([]int(nil), tx.Code...)
	}
	if tx.DecodeGuess != nil {
		cp.DecodeGuess = append([]int(nil), tx.DecodeGuess...)
	}
	if tx.InterceptGuess != nil {
		cp.InterceptGuess = append([]int(nil), tx.InterceptGuess...)
	}
	return &cp
}

func normalizeWord(s string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(s) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}
