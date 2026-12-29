package ciphergrid

import (
	"crypto/rand"
	"errors"
	"fmt"
	mrand "math/rand"
	"strings"
	"unicode"
)

// Engine is the pure, deterministic rules engine for Cipher Grid.
type Engine struct {
	RoomCode string
	Phase    Phase
	Paused   bool
	Options  Options

	EffectiveMode Mode
	Players       []*Player

	TurnNumber   int
	IntroStage   int
	StartingTeam Team
	ActiveTeam   Team

	Tiles            []BoardTile
	MarkedTiles      map[string]int // playerID -> tile index (0..24)
	CurrentClueWord  string
	CurrentClueCount int
	GuessesMade      int
	GuessesAllowed   int
	LastReveal       *RevealLog

	WinnerTeam Team
	WinReason  WinReason
	CoopWon    bool

	History []ClueRecord
	rng     *mrand.Rand
}

// NewEngine creates a fresh Cipher Grid lobby engine.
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
		RoomCode:    roomCode,
		Phase:       PhaseLobby,
		Options:     DefaultOptions(),
		MarkedTiles: make(map[string]int),
		rng:         rng,
	}
}

// SeedPlayer seats an existing PartyBox player into the Cipher Grid lobby,
// auto-balancing Crimson Cell vs Cobalt Cell and ensuring 1 Handler per team.
func (e *Engine) SeedPlayer(id, name, avatar, reconnectToken string, connected bool) error {
	if e.Phase != PhaseLobby {
		return errors.New("can only add players in lobby")
	}
	if len(e.Players) >= MaxPlayers {
		return fmt.Errorf("Cipher Grid supports up to %d players", MaxPlayers)
	}
	team := TeamCrimson
	if e.teamCount(TeamCrimson) > e.teamCount(TeamCobalt) {
		team = TeamCobalt
	}
	role := RoleAgent
	if e.teamHandler(team) == nil {
		role = RoleHandler
	}
	e.Players = append(e.Players, &Player{
		ID:             id,
		Name:           name,
		Avatar:         avatar,
		Seat:           len(e.Players),
		Team:           team,
		Role:           role,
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
			e.ensureHandlers()
			return []Event{{Kind: "player_kicked"}}, nil
		}
	}
	return nil, errors.New("player not found")
}

// SwitchTeam moves a player between Crimson Cell and Cobalt Cell in the lobby.
func (e *Engine) SwitchTeam(playerID string, team Team) ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("teams can only be changed in lobby")
	}
	if team != TeamCrimson && team != TeamCobalt {
		return nil, fmt.Errorf("invalid team %q (use crimson or cobalt)", team)
	}
	p := e.playerByID(playerID)
	if p == nil {
		return nil, errors.New("player not found")
	}
	p.Team = team
	p.Role = RoleAgent
	e.ensureHandlers()
	return []Event{{Kind: "cipher_teams_updated", Data: map[string]any{"player_id": playerID, "team": team}}}, nil
}

// SetHandler designates playerID as the Handler (Spymaster) for their team.
func (e *Engine) SetHandler(playerID string) ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("Handler can only be changed in lobby")
	}
	p := e.playerByID(playerID)
	if p == nil {
		return nil, errors.New("player not found")
	}
	for _, pl := range e.Players {
		if pl.Team == p.Team {
			pl.Role = RoleAgent
		}
	}
	p.Role = RoleHandler
	return []Event{{Kind: "cipher_handler_updated", Data: map[string]any{"player_id": playerID, "team": p.Team}}}, nil
}

// BalanceTeams randomly splits players evenly across Crimson & Cobalt and assigns 1 Handler each.
func (e *Engine) BalanceTeams() ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("teams can only be balanced in lobby")
	}
	perm := e.rng.Perm(len(e.Players))
	for i, idx := range perm {
		pl := e.Players[idx]
		if i%2 == 0 {
			pl.Team = TeamCrimson
		} else {
			pl.Team = TeamCobalt
		}
		pl.Role = RoleAgent
	}
	e.ensureHandlers()
	return []Event{{Kind: "cipher_teams_updated"}}, nil
}

// OptionsPatch allows partial option updates from host.set_options.
type OptionsPatch struct {
	Mode      *Mode
	Packs     []string
	HasPacks  bool
	SkipIntro *bool
}

func (e *Engine) SetOptions(patch OptionsPatch) ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("options can only be changed in lobby")
	}
	if patch.Mode != nil {
		if *patch.Mode != ModeTeams && *patch.Mode != ModeCoop {
			return nil, fmt.Errorf("invalid mode %q (use teams or coop)", *patch.Mode)
		}
		e.Options.Mode = *patch.Mode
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
	if len(e.Players) < 4 {
		return ModeCoop
	}
	return e.Options.Mode
}

// StartGame validates seats/teams/handlers, builds the 5x5 Key Matrix, and begins play.
func (e *Engine) StartGame() ([]Event, error) {
	if e.Phase != PhaseLobby {
		return nil, errors.New("game can only be started from lobby")
	}
	if len(e.Players) < MinPlayers || len(e.Players) > MaxPlayers {
		return nil, fmt.Errorf("Cipher Grid requires %d to %d players (currently %d)", MinPlayers, MaxPlayers, len(e.Players))
	}

	e.EffectiveMode = e.effectiveMode()
	if e.EffectiveMode == ModeCoop {
		// In Co-op Black Ops, everyone is Crimson Cell (1 Handler + N-1 Field Agents).
		hasHandler := false
		for _, p := range e.Players {
			p.Team = TeamCrimson
			if p.Role == RoleHandler && !hasHandler {
				hasHandler = true
			} else {
				p.Role = RoleAgent
			}
		}
		if !hasHandler && len(e.Players) > 0 {
			e.Players[0].Role = RoleHandler
		}
	} else {
		// Team Clash requires at least 2 players per team (1 Handler + 1+ Field Agent).
		if e.teamCount(TeamCrimson) < 2 || e.teamCount(TeamCobalt) < 2 {
			_, _ = e.BalanceTeams()
		}
		e.ensureHandlers()
	}

	e.Paused = false
	e.TurnNumber = 0
	e.WinnerTeam = ""
	e.WinReason = WinReasonNone
	e.CoopWon = false
	e.History = nil
	e.LastReveal = nil
	e.CurrentClueWord = ""
	e.CurrentClueCount = 0
	e.GuessesMade = 0
	e.GuessesAllowed = 0
	e.MarkedTiles = make(map[string]int)

	if e.EffectiveMode == ModeCoop {
		e.StartingTeam = TeamCrimson
	} else if e.rng.Intn(2) == 0 {
		e.StartingTeam = TeamCrimson
	} else {
		e.StartingTeam = TeamCobalt
	}
	e.ActiveTeam = e.StartingTeam
	e.dealBoard()

	if !e.Options.SkipIntro {
		e.Phase = PhaseIntro
		e.IntroStage = 0
		return []Event{{Kind: "intro_started", Data: map[string]any{"mode": e.EffectiveMode}}}, nil
	}
	return e.beginClueTurn(), nil
}

func (e *Engine) AdvanceIntro() ([]Event, error) {
	if e.Phase != PhaseIntro {
		return nil, errors.New("not in intro phase")
	}
	e.IntroStage++
	if e.IntroStage >= IntroTotalStages {
		return e.beginClueTurn(), nil
	}
	return []Event{{Kind: "intro_advanced", Data: map[string]any{"stage": e.IntroStage}}}, nil
}

func (e *Engine) SkipIntro() ([]Event, error) {
	if e.Phase != PhaseIntro {
		return nil, errors.New("not in intro phase")
	}
	return e.beginClueTurn(), nil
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
	e.TurnNumber = 0
	e.WinnerTeam = ""
	e.WinReason = WinReasonNone
	e.CoopWon = false
	e.History = nil
	e.Tiles = nil
	e.LastReveal = nil
	e.CurrentClueWord = ""
	e.CurrentClueCount = 0
	e.GuessesMade = 0
	e.GuessesAllowed = 0
	e.MarkedTiles = make(map[string]int)
	if !keepSeats {
		_, _ = e.BalanceTeams()
	} else {
		// Rotate Handlers on each team so fresh players get to be Spymaster next match!
		e.rotateHandlers()
	}
	return []Event{{Kind: "returned_to_lobby"}}, nil
}

func (e *Engine) dealBoard() {
	pool := WordsForPacks(e.Options.Packs)
	e.rng.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })

	colors := make([]TileColor, 0, BoardSize)
	startColor := ColorCrimson
	secondColor := ColorCobalt
	if e.StartingTeam == TeamCobalt {
		startColor = ColorCobalt
		secondColor = ColorCrimson
	}
	for i := 0; i < 9; i++ {
		colors = append(colors, startColor)
	}
	for i := 0; i < 8; i++ {
		colors = append(colors, secondColor)
	}
	for i := 0; i < 7; i++ {
		colors = append(colors, ColorBystander)
	}
	colors = append(colors, ColorBlackout)
	e.rng.Shuffle(len(colors), func(i, j int) { colors[i], colors[j] = colors[j], colors[i] })

	e.Tiles = make([]BoardTile, BoardSize)
	for i := 0; i < BoardSize; i++ {
		e.Tiles[i] = BoardTile{
			Index: i,
			Word:  pool[i],
			Color: colors[i],
		}
	}
}

func (e *Engine) beginClueTurn() []Event {
	e.TurnNumber++
	e.Phase = PhaseClueTurn
	e.CurrentClueWord = ""
	e.CurrentClueCount = 0
	e.GuessesMade = 0
	e.GuessesAllowed = 0
	e.MarkedTiles = make(map[string]int)
	return []Event{{
		Kind: "cipher_clue_turn_started",
		Data: map[string]any{"turn": e.TurnNumber, "team": e.ActiveTeam},
	}}
}

// SubmitClue validates and locks the active Handler's single-word clue + count.
// ANTI-ORACLE INVARIANT: All 25 unrevealed board words are validated identically
// regardless of their hidden tile colors!
func (e *Engine) SubmitClue(playerID, word string, count int) ([]Event, error) {
	if e.Phase != PhaseClueTurn {
		return nil, errors.New("not waiting for a Handler clue")
	}
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	handler := e.teamHandler(e.ActiveTeam)
	if handler == nil || handler.ID != playerID {
		return nil, errors.New("only the active team's Handler may transmit a clue")
	}

	clean := strings.TrimSpace(word)
	if clean == "" {
		return nil, errors.New("clue word is required")
	}
	if strings.ContainsAny(clean, " \t\n\r") {
		return nil, errors.New("clue must be a single word (no spaces)")
	}
	if len([]rune(clean)) > 24 {
		return nil, errors.New("clue word is too long (max 24 chars)")
	}
	normClue := normalizeWord(clean)
	if len(normClue) == 0 {
		return nil, errors.New("clue must contain letters or numbers")
	}

	// Uniform anti-oracle board check across ALL unrevealed tiles:
	for _, t := range e.Tiles {
		if t.Revealed {
			continue
		}
		normTile := normalizeWord(t.Word)
		if normClue == normTile || strings.Contains(normClue, normTile) || strings.Contains(normTile, normClue) {
			return nil, fmt.Errorf("clue %q cannot match or contain an unrevealed board word (%s)", clean, t.Word)
		}
	}

	if count < UnlimitedCount || count > 9 {
		return nil, errors.New("clue number must be 1–9, 0 (Zero), or -1 (Unlimited)")
	}

	upper := strings.ToUpper(clean)
	e.CurrentClueWord = upper
	e.CurrentClueCount = count
	e.GuessesMade = 0
	if count >= 1 {
		e.GuessesAllowed = count + 1 // Official Codenames N+1 bonus guess rule!
	} else {
		e.GuessesAllowed = UnlimitedCount // Official 0 or Unlimited rule!
	}
	e.MarkedTiles = make(map[string]int)
	e.History = append(e.History, ClueRecord{
		TurnNumber:  e.TurnNumber,
		Team:        e.ActiveTeam,
		HandlerID:   handler.ID,
		HandlerName: handler.Name,
		Word:        upper,
		Count:       count,
	})
	e.Phase = PhaseGuessTurn

	return []Event{{
		Kind: "cipher_clue_submitted",
		Data: map[string]any{
			"team":       e.ActiveTeam,
			"handler_id": handler.ID,
			"word":       upper,
			"count":      count,
		},
	}}, nil
}

// MarkTile lets an active Field Agent toggle a live suggestion marker on the TV board.
func (e *Engine) MarkTile(playerID string, tileIndex int) ([]Event, error) {
	if e.Phase != PhaseGuessTurn {
		return nil, errors.New("tiles can only be marked during Field Agent guessing")
	}
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	p := e.playerByID(playerID)
	if !e.canGuess(p) {
		return nil, errors.New("only active Field Agents may mark tiles")
	}
	if tileIndex < 0 {
		delete(e.MarkedTiles, playerID)
		return []Event{{Kind: "cipher_tile_marked", Data: map[string]any{"player_id": playerID, "index": -1}}}, nil
	}
	if tileIndex >= len(e.Tiles) {
		return nil, errors.New("invalid tile index")
	}
	if e.Tiles[tileIndex].Revealed {
		return nil, errors.New("tile is already revealed")
	}
	if cur, ok := e.MarkedTiles[playerID]; ok && cur == tileIndex {
		delete(e.MarkedTiles, playerID)
	} else {
		e.MarkedTiles[playerID] = tileIndex
	}
	return []Event{{Kind: "cipher_tile_marked", Data: map[string]any{"player_id": playerID, "index": tileIndex}}}, nil
}

// RevealTile flips an unrevealed codename tile and resolves hits, misses, Blackout, or wins.
func (e *Engine) RevealTile(playerID string, tileIndex int, isHostOverride bool) ([]Event, error) {
	if e.Phase != PhaseGuessTurn {
		return nil, errors.New("tiles can only be revealed during Field Agent guessing")
	}
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	p := e.playerByID(playerID)
	if !isHostOverride && !e.canGuess(p) {
		return nil, errors.New("only active Field Agents may reveal tiles")
	}
	if tileIndex < 0 || tileIndex >= len(e.Tiles) {
		return nil, errors.New("invalid tile index")
	}
	tile := &e.Tiles[tileIndex]
	if tile.Revealed {
		return nil, errors.New("tile is already revealed")
	}

	byName := "Host"
	if p != nil {
		byName = p.Name
	}
	tile.Revealed = true
	tile.RevealedBy = byName
	// Clear any live markers pointing to this tile.
	for pid, idx := range e.MarkedTiles {
		if idx == tileIndex {
			delete(e.MarkedTiles, pid)
		}
	}

	rec := RevealLog{
		Index:    tile.Index,
		Word:     tile.Word,
		Color:    tile.Color,
		ByPlayer: playerID,
		ByName:   byName,
	}
	e.LastReveal = &rec
	if len(e.History) > 0 {
		last := &e.History[len(e.History)-1]
		last.Reveals = append(last.Reveals, rec)
	}
	e.GuessesMade++

	hitOwn := (e.ActiveTeam == TeamCrimson && tile.Color == ColorCrimson) ||
		(e.ActiveTeam == TeamCobalt && tile.Color == ColorCobalt)

	events := []Event{{
		Kind: "cipher_tile_revealed",
		Data: map[string]any{
			"index":   tile.Index,
			"word":    tile.Word,
			"color":   tile.Color,
			"hit_own": hitOwn,
			"team":    e.ActiveTeam,
		},
	}}

	// 1. Instant Loss on The Blackout (Assassin)
	if tile.Color == ColorBlackout {
		e.Phase = PhaseGameOver
		e.WinnerTeam = otherTeam(e.ActiveTeam)
		e.WinReason = WinReasonBlackoutHit
		e.CoopWon = false
		events = append(events, Event{Kind: "game_over", Data: map[string]any{"winner": e.WinnerTeam, "reason": e.WinReason}})
		return events, nil
	}

	// 2. Check if either team just cleared their final agent!
	crimLeft, cobLeft := e.remainingCounts()
	if crimLeft == 0 {
		e.Phase = PhaseGameOver
		e.WinnerTeam = TeamCrimson
		if e.EffectiveMode == ModeCoop {
			e.WinReason = WinReasonCoopCleared
			e.CoopWon = true
		} else {
			e.WinReason = WinReasonAllCleared
		}
		events = append(events, Event{Kind: "game_over", Data: map[string]any{"winner": e.WinnerTeam, "reason": e.WinReason}})
		return events, nil
	}
	if cobLeft == 0 {
		e.Phase = PhaseGameOver
		e.WinnerTeam = TeamCobalt
		if e.EffectiveMode == ModeCoop {
			e.WinReason = WinReasonCoopTimeout
			e.CoopWon = false
		} else {
			e.WinReason = WinReasonAllCleared
		}
		events = append(events, Event{Kind: "game_over", Data: map[string]any{"winner": e.WinnerTeam, "reason": e.WinReason}})
		return events, nil
	}

	// 3. Wrong guess (Bystander or Opponent Agent) ends turn immediately!
	if !hitOwn {
		skipSimulatedCobalt := e.EffectiveMode == ModeCoop && tile.Color == ColorCobalt
		events = append(events, e.endGuessTurn(skipSimulatedCobalt)...)
		return events, nil
	}

	// 4. Correct guess — if finite guess budget (N+1) exhausted, turn ends!
	if e.GuessesAllowed > 0 && e.GuessesMade >= e.GuessesAllowed {
		events = append(events, e.endGuessTurn(false)...)
		return events, nil
	}

	return events, nil
}

// PassTurn ends the active team's guessing phase voluntarily (requires ≥1 guess unless Host override).
func (e *Engine) PassTurn(playerID string, isHostOverride bool) ([]Event, error) {
	if e.Phase != PhaseGuessTurn {
		return nil, errors.New("can only end turn during Field Agent guessing")
	}
	if e.Paused {
		return nil, errors.New("game is paused")
	}
	p := e.playerByID(playerID)
	if !isHostOverride {
		if !e.canGuess(p) {
			return nil, errors.New("only active Field Agents may end the turn")
		}
		if e.GuessesMade < 1 {
			return nil, errors.New("must make at least 1 guess before ending the turn")
		}
	}
	evs := []Event{{Kind: "cipher_turn_passed", Data: map[string]any{"team": e.ActiveTeam}}}
	evs = append(evs, e.endGuessTurn(false)...)
	return evs, nil
}

func (e *Engine) endGuessTurn(skipSimulatedCobalt bool) []Event {
	if e.EffectiveMode == ModeCoop {
		var evs []Event
		if !skipSimulatedCobalt {
			// Official 2-3p Co-op rule: simulated opposing team uncovers 1 of its agents each turn!
			var unrevealedCobalt []int
			for i, t := range e.Tiles {
				if !t.Revealed && t.Color == ColorCobalt {
					unrevealedCobalt = append(unrevealedCobalt, i)
				}
			}
			if len(unrevealedCobalt) > 0 {
				pick := unrevealedCobalt[e.rng.Intn(len(unrevealedCobalt))]
				e.Tiles[pick].Revealed = true
				e.Tiles[pick].RevealedBy = "Rival AI"
				evs = append(evs, Event{
					Kind: "cipher_rival_auto_reveal",
					Data: map[string]any{"index": pick, "word": e.Tiles[pick].Word},
				})
			}
			_, cobLeft := e.remainingCounts()
			if cobLeft == 0 {
				e.Phase = PhaseGameOver
				e.WinnerTeam = TeamCobalt
				e.WinReason = WinReasonCoopTimeout
				e.CoopWon = false
				evs = append(evs, Event{Kind: "game_over", Data: map[string]any{"winner": TeamCobalt, "reason": WinReasonCoopTimeout}})
				return evs
			}
		}
		evs = append(evs, e.beginClueTurn()...)
		return evs
	}

	// Team Clash: pass control to the opposing cell.
	e.ActiveTeam = otherTeam(e.ActiveTeam)
	return e.beginClueTurn()
}

// --- Helpers ---

func (e *Engine) canGuess(p *Player) bool {
	if p == nil {
		return false
	}
	return p.Team == e.ActiveTeam && p.Role == RoleAgent
}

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

func (e *Engine) teamHandler(team Team) *Player {
	for _, p := range e.Players {
		if p.Team == team && p.Role == RoleHandler {
			return p
		}
	}
	return nil
}

func (e *Engine) ensureHandlers() {
	for _, team := range []Team{TeamCrimson, TeamCobalt} {
		var members []*Player
		var handler *Player
		for _, p := range e.Players {
			if p.Team == team {
				members = append(members, p)
				if p.Role == RoleHandler {
					if handler == nil {
						handler = p
					} else {
						p.Role = RoleAgent
					}
				}
			}
		}
		if handler == nil && len(members) > 0 {
			members[0].Role = RoleHandler
		}
	}
}

func (e *Engine) rotateHandlers() {
	for _, team := range []Team{TeamCrimson, TeamCobalt} {
		var members []*Player
		curIdx := -1
		for _, p := range e.Players {
			if p.Team == team {
				if p.Role == RoleHandler {
					curIdx = len(members)
				}
				p.Role = RoleAgent
				members = append(members, p)
			}
		}
		if len(members) > 0 {
			nextIdx := (curIdx + 1) % len(members)
			members[nextIdx].Role = RoleHandler
		}
	}
}

func (e *Engine) remainingCounts() (crimsonLeft, cobaltLeft int) {
	for _, t := range e.Tiles {
		if t.Revealed {
			continue
		}
		if t.Color == ColorCrimson {
			crimsonLeft++
		} else if t.Color == ColorCobalt {
			cobaltLeft++
		}
	}
	return crimsonLeft, cobaltLeft
}

func (e *Engine) coopRating(cobaltLeft int) string {
	if !e.CoopWon {
		return "COMPROMISED"
	}
	switch {
	case cobaltLeft >= 6:
		return "GHOST LEGEND"
	case cobaltLeft >= 4:
		return "MASTER HANDLERS"
	case cobaltLeft >= 2:
		return "ELITE CELL"
	default:
		return "PHOTO FINISH"
	}
}

func otherTeam(t Team) Team {
	if t == TeamCrimson {
		return TeamCobalt
	}
	return TeamCrimson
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
