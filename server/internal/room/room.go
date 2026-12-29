// Package room runs one actor goroutine per PartyBox living-room session.
// It owns the persistent Party Roster, console TV appliance state (navigable
// 100% from the Party Host's phone with zero keyboard/mouse on a Raspberry Pi),
// active game engine (Dead Drop or Secret AI), authoritative timers, and
// automatic Hall of Fame stats recording.
package room

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	mrand "math/rand"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"

	"partybox/server/internal/games"
	"partybox/server/internal/games/cancelhearts"
	"partybox/server/internal/games/ciphergrid"
	"partybox/server/internal/games/deaddrop"
	"partybox/server/internal/games/highstakes"
	"partybox/server/internal/games/lastclue"
	"partybox/server/internal/games/midnightswap"
	"partybox/server/internal/games/rowsix"
	"partybox/server/internal/games/secretai"
	"partybox/server/internal/games/spectrum"
	"partybox/server/internal/games/wiretap"
	"partybox/server/internal/games/xline"
	"partybox/server/internal/protocol"
	"partybox/server/internal/settings"
	"partybox/server/internal/stats"
)

const (
	outboundBuffer  = 64
	maxPartyPlayers = 10 // supports up to Secret AI's 10-player cap
)

type clientConn struct {
	id       uint64
	role     protocol.ViewerRole
	playerID string
	ws       *websocket.Conn
	out      chan []byte
}

type partyPlayer struct {
	ID             string
	Name           string
	Avatar         string
	Seat           int
	Connected      bool
	ReconnectToken string
	TakeoverToken  string
}

type registerReq struct {
	role      protocol.ViewerRole
	hostToken string
	ws        *websocket.Conn
	resp      chan registerResp
}

type registerResp struct {
	client *clientConn
	err    error
}

type unregisterReq struct {
	client *clientConn
}

type commandReq struct {
	client *clientConn
	env    protocol.ClientEnvelope
}

type summaryReq struct {
	resp chan Summary
}

type upgradeReq struct {
	info *protocol.UpgradeInfo
}

type restartNotifyReq struct {
	newVersion string
}

// Summary is a safe public snapshot returned by Room.Summary() for REST queries.
type Summary struct {
	RoomCode     string
	ActiveGameID string
	Phase        string
	PlayerCount  int
	MaxPlayers   int
	Joinable     bool
	LastActive   time.Time
}

// Room owns one persistent PartyBox living-room session and its active game.
type Room struct {
	Code      string
	HostToken string

	statsStore *stats.Store
	settings   *settings.Store
	log        *slog.Logger
	ctx        context.Context
	cancel     context.CancelFunc
	rng        *mrand.Rand

	// Persistent PartyBox console state
	players        []*partyPlayer
	nextPlayerSeq  int
	hostPlayerID   string
	activeGameID   string // "", "deaddrop", "secretai"
	focusedGameID  string
	filter         string
	tvOverlay      string
	leaderboardTab string
	audioMuted     bool
	audioVolume    int
	briefing       *protocol.BriefingState
	briefingSeq    uint64
	activeTakeover *protocol.TakeoverInfo
	upgrade           *protocol.UpgradeInfo
	onRestart         func() error
	onSettingsChanged func()

	// Active game engines (at most one active at a time)
	dd            *deaddrop.Engine
	ddLastMoleID  string
	ddMoleStreak  int
	sa            *secretai.Engine
	sp            *spectrum.Engine
	cg            *ciphergrid.Engine
	wt            *wiretap.Engine
	rs            *rowsix.Engine
	xl            *xline.Engine
	ch            *cancelhearts.Engine
	lc            *lastclue.Engine
	ms            *midnightswap.Engine
	hs            *highstakes.Engine
	matchRecorded bool

	clients    map[uint64]*clientConn
	nextConnID uint64
	eventSeq   uint64
	lastActive time.Time

	regCh        chan registerReq
	unregCh      chan unregisterReq
	cmdCh        chan commandReq
	sumCh        chan summaryReq
	upgCh        chan upgradeReq
	restartNotCh chan restartNotifyReq
	settingsCh   chan struct{}
	done         chan struct{}
	once         sync.Once
}

// New creates and starts a PartyBox Room actor goroutine.
func New(parent context.Context, code, hostToken string, st *stats.Store, rng *mrand.Rand, log *slog.Logger) *Room {
	if rng == nil {
		var b [8]byte
		_, _ = rand.Read(b[:])
		var seed int64
		for _, v := range b {
			seed = (seed << 8) | int64(v)
		}
		rng = mrand.New(mrand.NewSource(seed))
	}
	ctx, cancel := context.WithCancel(parent)
	r := &Room{
		Code:           code,
		HostToken:      hostToken,
		statsStore:     st,
		log:            log,
		ctx:            ctx,
		cancel:         cancel,
		rng:            rng,
		focusedGameID:  games.GameDeadDrop,
		filter:         "all",
		tvOverlay:      "none",
		leaderboardTab: "overall",
		audioVolume:    75,
		clients:        make(map[uint64]*clientConn),
		lastActive:     time.Now(),
		regCh:          make(chan registerReq, 16),
		unregCh:        make(chan unregisterReq, 16),
		cmdCh:          make(chan commandReq, 64),
		sumCh:          make(chan summaryReq, 16),
		upgCh:          make(chan upgradeReq, 4),
		restartNotCh:   make(chan restartNotifyReq, 4),
		settingsCh:     make(chan struct{}, 4),
		done:           make(chan struct{}),
	}
	go r.run()
	return r
}

// SetRestartHandler attaches the server-wide graceful restart callback.
func (r *Room) SetRestartHandler(fn func() error) {
	r.onRestart = fn
}

// SetSettingsStore attaches the persistent console settings store and cross-room broadcast callback.
func (r *Room) SetSettingsStore(st *settings.Store, onChanged func()) {
	r.settings = st
	r.onSettingsChanged = onChanged
}

// NotifySettingsUpdated triggers a fresh state broadcast after console settings change.
func (r *Room) NotifySettingsUpdated() {
	select {
	case r.settingsCh <- struct{}{}:
	case <-r.done:
	default:
	}
}

// SetUpgradeInfo notifies all connected TV & Phone clients that a new binary is ready.
func (r *Room) SetUpgradeInfo(info *protocol.UpgradeInfo) {
	var cp *protocol.UpgradeInfo
	if info != nil {
		v := *info
		cp = &v
	}
	select {
	case r.upgCh <- upgradeReq{info: cp}:
	case <-r.done:
	}
}

// NotifyRestarting emits a server_restarting event to every connected client in the room.
func (r *Room) NotifyRestarting(newVersion string) {
	select {
	case r.restartNotCh <- restartNotifyReq{newVersion: newVersion}:
	case <-r.done:
	}
}

func (r *Room) Close() {
	r.once.Do(func() {
		r.cancel()
		<-r.done
	})
}

func (r *Room) Summary(ctx context.Context) (Summary, error) {
	ch := make(chan Summary, 1)
	select {
	case r.sumCh <- summaryReq{resp: ch}:
	case <-ctx.Done():
		return Summary{}, ctx.Err()
	case <-r.done:
		return Summary{}, errors.New("room closed")
	}
	select {
	case s := <-ch:
		return s, nil
	case <-ctx.Done():
		return Summary{}, ctx.Err()
	case <-r.done:
		return Summary{}, errors.New("room closed")
	}
}

func (r *Room) ServeConn(ctx context.Context, ws *websocket.Conn, role protocol.ViewerRole, hostToken string) error {
	respCh := make(chan registerResp, 1)
	select {
	case r.regCh <- registerReq{role: role, hostToken: hostToken, ws: ws, resp: respCh}:
	case <-ctx.Done():
		return ctx.Err()
	case <-r.done:
		return errors.New("room closed")
	}
	var reg registerResp
	select {
	case reg = <-respCh:
	case <-ctx.Done():
		return ctx.Err()
	case <-r.done:
		return errors.New("room closed")
	}
	if reg.err != nil {
		return reg.err
	}
	c := reg.client

	defer func() {
		select {
		case r.unregCh <- unregisterReq{client: c}:
		case <-r.done:
		}
	}()

	connCtx, connCancel := context.WithCancel(ctx)
	defer connCancel()

	writeDone := make(chan struct{})
	go func() {
		defer close(writeDone)
		for {
			select {
			case msg, ok := <-c.out:
				if !ok {
					return
				}
				wctx, cancel := context.WithTimeout(connCtx, 10*time.Second)
				err := ws.Write(wctx, websocket.MessageText, msg)
				cancel()
				if err != nil {
					connCancel()
					return
				}
			case <-connCtx.Done():
				return
			case <-r.done:
				return
			}
		}
	}()

	for {
		_, data, err := ws.Read(connCtx)
		if err != nil {
			connCancel()
			<-writeDone
			return nil
		}
		var env protocol.ClientEnvelope
		if err := json.Unmarshal(data, &env); err != nil {
			r.sendDirect(c, protocol.ServerEnvelope{
				Type:  "error",
				Error: "invalid JSON envelope",
			})
			continue
		}
		select {
		case r.cmdCh <- commandReq{client: c, env: env}:
		case <-connCtx.Done():
			<-writeDone
			return nil
		case <-r.done:
			<-writeDone
			return nil
		}
	}
}

func (r *Room) run() {
	defer close(r.done)
	defer func() {
		for _, c := range r.clients {
			close(c.out)
			_ = c.ws.Close(websocket.StatusGoingAway, "room closed")
		}
	}()

	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-r.ctx.Done():
			return

		case now := <-ticker.C:
			if r.activeGameID == games.GameDeadDrop && r.dd != nil {
				if evs, changed := r.dd.Tick(now); changed {
					r.lastActive = now
					r.maybeRecordStats()
					r.broadcastState()
					for _, ev := range evs {
						r.emitEvent(ev.Kind, ev.Data)
					}
				}
			} else if r.activeGameID == games.GameMidnightSwap && r.ms != nil {
				if evs, changed := r.ms.Tick(now); changed {
					r.lastActive = now
					r.maybeRecordStats()
					r.broadcastState()
					for _, ev := range evs {
						r.emitEvent(ev.Kind, ev.Data)
					}
				}
			} else if r.activeGameID == games.GameHighStakes && r.hs != nil {
				if r.hs.Tick(now) {
					r.lastActive = now
					r.maybeRecordStats()
					r.broadcastState()
				}
			}

		case req := <-r.sumCh:
			req.resp <- r.buildSummary()

		case req := <-r.regCh:
			if req.role == protocol.ViewerTV && r.HostToken != "" && req.hostToken != r.HostToken {
				req.resp <- registerResp{err: errors.New("invalid host token")}
				continue
			}
			r.nextConnID++
			c := &clientConn{
				id:   r.nextConnID,
				role: req.role,
				ws:   req.ws,
				out:  make(chan []byte, outboundBuffer),
			}
			r.clients[c.id] = c
			r.lastActive = time.Now()
			req.resp <- registerResp{client: c}
			r.sendDirect(c, protocol.ServerEnvelope{
				Type: "welcome",
				Data: map[string]any{
					"room_code": r.Code,
					"role":      c.role,
				},
			})
			r.sendStateTo(c)

		case req := <-r.unregCh:
			c := req.client
			if _, ok := r.clients[c.id]; ok {
				delete(r.clients, c.id)
				close(c.out)
				if c.playerID != "" && !r.hasOtherConnForPlayer(c.playerID) {
					r.setPlayerConnected(c.playerID, false)
					r.broadcastState()
				}
			}

		case req := <-r.cmdCh:
			r.lastActive = time.Now()
			r.handleCommand(req.client, req.env)

		case req := <-r.upgCh:
			r.upgrade = req.info
			r.broadcastState()
			if req.info != nil && req.info.Available {
				r.emitEvent("upgrade_available", map[string]any{
					"current_version": req.info.CurrentVersion,
					"new_version":     req.info.NewVersion,
				})
			}

		case req := <-r.restartNotCh:
			r.emitEvent("server_restarting", map[string]any{
				"new_version": req.newVersion,
			})

		case <-r.settingsCh:
			r.broadcastState()
		}
	}
}

func (r *Room) buildSummary() Summary {
	phase := "home"
	maxP := maxPartyPlayers
	joinable := len(r.players) < maxP
	if r.activeGameID == games.GameDeadDrop && r.dd != nil {
		phase = string(r.dd.Phase)
		maxP = deaddrop.MaxPlayers
		joinable = r.dd.Phase == deaddrop.PhaseLobby && len(r.dd.Players) < maxP
	} else if r.activeGameID == games.GameSecretAI && r.sa != nil {
		phase = string(r.sa.Phase)
		maxP = secretai.MaxPlayers
		joinable = r.sa.Phase == secretai.PhaseLobby && len(r.sa.Players) < maxP
	} else if r.activeGameID == games.GameSpectrum && r.sp != nil {
		phase = string(r.sp.Phase)
		maxP = spectrum.MaxPlayers
		joinable = r.sp.Phase == spectrum.PhaseLobby && len(r.sp.Players) < maxP
	} else if r.activeGameID == games.GameCipherGrid && r.cg != nil {
		phase = string(r.cg.Phase)
		maxP = ciphergrid.MaxPlayers
		joinable = r.cg.Phase == ciphergrid.PhaseLobby && len(r.cg.Players) < maxP
	} else if r.activeGameID == games.GameWiretap && r.wt != nil {
		phase = string(r.wt.Phase)
		maxP = wiretap.MaxPlayers
		joinable = r.wt.Phase == wiretap.PhaseLobby && len(r.wt.Players) < maxP
	} else if r.activeGameID == games.GameRowSix && r.rs != nil {
		phase = string(r.rs.Phase)
		maxP = rowsix.MaxPlayers
		joinable = r.rs.Phase == rowsix.PhaseLobby && len(r.rs.Players) < maxP
	} else if r.activeGameID == games.GameXLine && r.xl != nil {
		phase = string(r.xl.Phase)
		maxP = xline.MaxPlayers
		joinable = r.xl.Phase == xline.PhaseLobby && len(r.xl.Players) < maxP
	} else if r.activeGameID == games.GameCancelHearts && r.ch != nil {
		phase = string(r.ch.Phase)
		maxP = cancelhearts.MaxPlayers
		joinable = r.ch.Phase == cancelhearts.PhaseLobby && len(r.ch.Players) < maxP
	} else if r.activeGameID == games.GameLastClue && r.lc != nil {
		phase = string(r.lc.Phase)
		maxP = lastclue.MaxPlayers
		joinable = r.lc.Phase == lastclue.PhaseLobby && len(r.lc.Players) < maxP
	} else if r.activeGameID == games.GameMidnightSwap && r.ms != nil {
		phase = string(r.ms.Phase)
		maxP = midnightswap.MaxPlayers
		joinable = r.ms.Phase == midnightswap.PhaseLobby && len(r.ms.Players) < maxP
	} else if r.activeGameID == games.GameHighStakes && r.hs != nil {
		phase = string(r.hs.Phase)
		maxP = highstakes.MaxPlayers
		joinable = r.hs.Phase == highstakes.PhaseLobby && len(r.hs.Players) < maxP
	}
	return Summary{
		RoomCode:     r.Code,
		ActiveGameID: r.activeGameID,
		Phase:        phase,
		PlayerCount:  len(r.players),
		MaxPlayers:   maxP,
		Joinable:     joinable,
		LastActive:   r.lastActive,
	}
}

func (r *Room) isAuthorizedHost(c *clientConn) bool {
	if c.role == protocol.ViewerTV {
		return true
	}
	return c.role == protocol.ViewerPlayer && c.playerID != "" && c.playerID == r.hostPlayerID
}

func (r *Room) hasOtherConnForPlayer(playerID string) bool {
	for _, c := range r.clients {
		if c.playerID == playerID {
			return true
		}
	}
	return false
}

func (r *Room) setPlayerConnected(playerID string, connected bool) {
	if p := r.findPartyPlayer(playerID); p != nil {
		p.Connected = connected
	}
	if r.dd != nil {
		r.dd.SetConnected(playerID, connected)
	}
	if r.sa != nil {
		r.sa.SetConnected(playerID, connected)
	}
	if r.sp != nil {
		r.sp.SetConnected(playerID, connected)
	}
	if r.cg != nil {
		r.cg.SetConnected(playerID, connected)
	}
	if r.wt != nil {
		r.wt.SetConnected(playerID, connected)
	}
	if r.rs != nil {
		r.rs.SetConnected(playerID, connected)
	}
	if r.xl != nil {
		r.xl.SetConnected(playerID, connected)
	}
	if r.ch != nil {
		r.ch.SetConnected(playerID, connected)
	}
	if r.lc != nil {
		r.lc.SetConnected(playerID, connected)
	}
	if r.ms != nil {
		r.ms.SetConnected(playerID, connected)
	}
	if r.hs != nil {
		r.syncHSRoster()
	}
}

func (r *Room) findPartyPlayer(id string) *partyPlayer {
	for _, p := range r.players {
		if p.ID == id {
			return p
		}
	}
	return nil
}

func (r *Room) inOpenLobbyOrHome() bool {
	if r.activeGameID == "" {
		return true
	}
	if r.activeGameID == games.GameDeadDrop && r.dd != nil {
		return r.dd.Phase == deaddrop.PhaseLobby
	}
	if r.activeGameID == games.GameSecretAI && r.sa != nil {
		return r.sa.Phase == secretai.PhaseLobby
	}
	if r.activeGameID == games.GameSpectrum && r.sp != nil {
		return r.sp.Phase == spectrum.PhaseLobby
	}
	if r.activeGameID == games.GameCipherGrid && r.cg != nil {
		return r.cg.Phase == ciphergrid.PhaseLobby
	}
	if r.activeGameID == games.GameWiretap && r.wt != nil {
		return r.wt.Phase == wiretap.PhaseLobby
	}
	if r.activeGameID == games.GameRowSix && r.rs != nil {
		return r.rs.Phase == rowsix.PhaseLobby
	}
	if r.activeGameID == games.GameXLine && r.xl != nil {
		return r.xl.Phase == xline.PhaseLobby
	}
	if r.activeGameID == games.GameCancelHearts && r.ch != nil {
		return r.ch.Phase == cancelhearts.PhaseLobby
	}
	if r.activeGameID == games.GameLastClue && r.lc != nil {
		return r.lc.Phase == lastclue.PhaseLobby
	}
	if r.activeGameID == games.GameMidnightSwap && r.ms != nil {
		return r.ms.Phase == midnightswap.PhaseLobby
	}
	if r.activeGameID == games.GameHighStakes && r.hs != nil {
		return r.hs.Phase == highstakes.PhaseLobby
	}
	return false
}

type genericEvent struct {
	Kind string
	Data map[string]any
}

func (r *Room) handleCommand(c *clientConn, env protocol.ClientEnvelope) {
	var (
		events  []genericEvent
		ackData map[string]any
		err     error
	)

	// Enforce authorization boundaries:
	// Both TV AND the Party Host's Phone can execute party.* and host.* commands!
	// Exception: party.restart_server may be accepted from ANY connected screen
	// when an upgrade popup is active ("a single Yes restarts server and all clients").
	switch {
	case env.Type == "party.restart_server":
		if !(r.upgrade != nil && r.upgrade.Available) && !r.isAuthorizedHost(c) {
			r.sendError(c, env.ID, "restart requires an active upgrade or TV/Host privileges")
			return
		}
	case strings.HasPrefix(env.Type, "party.") || strings.HasPrefix(env.Type, "host."):
		if !r.isAuthorizedHost(c) {
			r.sendError(c, env.ID, "command requires TV or Party Host Remote")
			return
		}
	case strings.HasPrefix(env.Type, "player."):
		if c.role != protocol.ViewerPlayer {
			r.sendError(c, env.ID, "player commands require a player phone connection")
			return
		}
		if env.Type != "player.join" && c.playerID == "" {
			r.sendError(c, env.ID, "must join party room first")
			return
		}
	}

	switch env.Type {
	// =========================================================================
	// PARTY CONSOLE REMOTE COMMANDS (Zero-Keyboard Raspberry Pi Appliance!)
	// =========================================================================
	case "party.focus_game":
		var p protocol.PartyFocusGamePayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if _, ok := games.Find(p.GameID); !ok {
				err = fmt.Errorf("unknown game %q", p.GameID)
			} else {
				r.focusedGameID = p.GameID
				events = append(events, genericEvent{Kind: "console_focus", Data: map[string]any{"game_id": p.GameID}})
			}
		}

	case "party.set_filter":
		var p protocol.PartySetFilterPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			switch p.Filter {
			case "all", "fits_group", "quick", "deduction", "word", "card":
				r.filter = p.Filter
				events = append(events, genericEvent{Kind: "console_filter", Data: map[string]any{"filter": p.Filter}})
			default:
				err = fmt.Errorf("invalid filter %q", p.Filter)
			}
		}

	case "party.set_tv_overlay":
		var p protocol.PartySetTVOverlayPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			switch p.Overlay {
			case "", "none", "hall_of_fame", "how_to_play", "history", "takeover", "settings", "wifi", "briefing":
				if p.Overlay == "" {
					p.Overlay = "none"
				}
				if p.Overlay == "briefing" {
					targetGame := r.activeGameID
					if targetGame == "" {
						targetGame = r.focusedGameID
					}
					if !r.startBriefingFor(targetGame) {
						err = fmt.Errorf("game %q does not have a video briefing", targetGame)
					} else {
						r.tvOverlay = "briefing"
						events = append(events, genericEvent{Kind: "console_overlay", Data: map[string]any{"overlay": r.tvOverlay, "game_id": targetGame}})
					}
				} else {
					if r.tvOverlay == "briefing" && !r.inVideoIntroPhase() {
						r.stopBriefing()
					}
					r.tvOverlay = p.Overlay
					if p.LeaderboardTab != "" {
						r.leaderboardTab = p.LeaderboardTab
					}
					events = append(events, genericEvent{Kind: "console_overlay", Data: map[string]any{"overlay": r.tvOverlay, "leaderboard_tab": r.leaderboardTab}})
				}
			default:
				err = fmt.Errorf("invalid overlay %q", p.Overlay)
			}
		}

	case "party.briefing_control":
		var p protocol.PartyBriefingControlPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			events, err = r.handleBriefingControl(c, p)
		}

	case "party.set_audio":
		var p protocol.PartySetAudioPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if p.Muted != nil {
				r.audioMuted = *p.Muted
			}
			if p.Volume != nil {
				v := *p.Volume
				if v < 0 {
					v = 0
				}
				if v > 100 {
					v = 100
				}
				r.audioVolume = v
			}
			events = append(events, genericEvent{Kind: "console_audio", Data: map[string]any{"muted": r.audioMuted, "volume": r.audioVolume}})
		}

	case "party.select_game":
		var p protocol.PartySelectGamePayload
		if err = decodePayload(env.Payload, &p); err == nil {
			events, err = r.selectGame(p.GameID)
		}

	case "party.return_home":
		r.activeGameID = ""
		r.dd = nil
		r.sa = nil
		r.sp = nil
		r.cg = nil
		r.wt = nil
		r.rs = nil
		r.xl = nil
		r.ch = nil
		r.lc = nil
		r.ms = nil
		r.hs = nil
		r.tvOverlay = "none"
		r.stopBriefing()
		r.activeTakeover = nil
		r.matchRecorded = false
		events = append(events, genericEvent{Kind: "returned_home"})

	case "party.transfer_host":
		var p protocol.PartyTransferHostPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if target := r.findPartyPlayer(p.PlayerID); target == nil {
				err = errors.New("player not found in party")
			} else {
				r.hostPlayerID = target.ID
				events = append(events, genericEvent{Kind: "host_transferred", Data: map[string]any{"player_id": target.ID, "name": target.Name}})
			}
		}

	case "party.reset_stats":
		if r.statsStore != nil {
			err = r.statsStore.Reset()
		}
		if err == nil {
			events = append(events, genericEvent{Kind: "stats_reset"})
		}

	case "party.update_settings":
		var p protocol.PartyUpdateSettingsPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.settings == nil {
				err = errors.New("settings store unavailable")
			} else {
				var updated settings.View
				updated, err = r.settings.UpdateWiFi(p.WiFi)
				if err == nil {
					if r.onSettingsChanged != nil {
						r.onSettingsChanged()
					}
					events = append(events, genericEvent{
						Kind: "settings_updated",
						Data: map[string]any{
							"wifi_configured": updated.WiFiConfigured,
							"wifi_ssid":       updated.WiFi.SSID,
						},
					})
				}
			}
		}

	case "party.restart_server":
		if r.onRestart == nil {
			err = errors.New("server restart handler is not configured")
		} else {
			err = r.onRestart()
		}

	// =========================================================================
	// SHARED / ACTIVE-GAME HOST COMMANDS
	// =========================================================================
	case "host.set_seat_order":
		var p protocol.HostSetSeatOrderPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			events, err = r.setSeatOrder(p.PlayerIDs)
		}

	case "host.randomize_seats":
		events, err = r.randomizeSeats()

	case "host.kick_player":
		var p protocol.HostKickPlayerPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			events, err = r.kickPlayer(p.PlayerID)
		}

	case "host.create_takeover":
		var p protocol.HostCreateTakeoverPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			ackData, events, err = r.createTakeover(p.PlayerID)
		}

	case "host.set_options":
		var p protocol.HostSetOptionsPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			events, err = r.handleSetOptions(p)
		}

	case "host.start_game":
		events, err = r.handleStartGame()
	case "host.advance_intro":
		events, err = r.handleAdvanceIntro()
	case "host.skip_intro":
		events, err = r.handleSkipIntro()
	case "host.advance_clue":
		if r.activeGameID == games.GameDeadDrop && r.dd != nil {
			var evs []deaddrop.Event
			evs, err = r.dd.AdvanceClue()
			events = fromDDEvents(evs)
		} else if r.activeGameID == games.GameSpectrum && r.sp != nil {
			var evs []spectrum.Event
			evs, err = r.sp.AdvanceClue()
			events = fromSPEvents(evs)
		} else {
			err = errors.New("advance_clue requires active Dead Drop or Spectrum Dial game")
		}
	case "host.start_vote":
		if r.activeGameID == games.GameDeadDrop && r.dd != nil {
			var evs []deaddrop.Event
			evs, err = r.dd.StartVote()
			events = fromDDEvents(evs)
		} else if r.activeGameID == games.GameMidnightSwap && r.ms != nil {
			var evs []midnightswap.Event
			evs, err = r.ms.StartVote()
			events = fromMSEvents(evs)
		} else {
			err = errors.New("start_vote requires active Dead Drop or Midnight Swap game")
		}
	case "host.lock_vote":
		if r.activeGameID != games.GameDeadDrop || r.dd == nil {
			err = errors.New("lock_vote requires active Dead Drop game")
		} else {
			var evs []deaddrop.Event
			evs, err = r.dd.LockVote()
			events = fromDDEvents(evs)
		}
	case "host.next_round":
		if r.activeGameID == games.GameDeadDrop && r.dd != nil {
			var evs []deaddrop.Event
			evs, err = r.dd.NextRound()
			events = fromDDEvents(evs)
		} else if r.activeGameID == games.GameSpectrum && r.sp != nil {
			var evs []spectrum.Event
			evs, err = r.sp.NextTurn()
			events = fromSPEvents(evs)
		} else if r.activeGameID == games.GameWiretap && r.wt != nil {
			var evs []wiretap.Event
			evs, err = r.wt.NextRound()
			events = fromWTEvents(evs)
		} else if r.activeGameID == games.GameRowSix && r.rs != nil {
			var evs []rowsix.Event
			evs, err = r.rs.NextHand()
			events = fromRSEvents(evs)
		} else if r.activeGameID == games.GameXLine && r.xl != nil {
			var evs []xline.Event
			evs, err = r.xl.NextRound()
			events = fromXLEvents(evs)
		} else if r.activeGameID == games.GameCancelHearts && r.ch != nil {
			var evs []cancelhearts.Event
			evs, err = r.ch.NextRound()
			events = fromCHEvents(evs)
		} else if r.activeGameID == games.GameLastClue && r.lc != nil {
			var evs []lastclue.Event
			evs, err = r.lc.NextRound()
			events = fromLCEvents(evs)
		} else if r.activeGameID == games.GameHighStakes && r.hs != nil {
			err = r.hs.NextRound(time.Now())
		} else {
			err = errors.New("next_round requires an active multi-round game")
		}
	case "host.switch_team":
		var p protocol.HostSwitchTeamPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.activeGameID == games.GameSpectrum && r.sp != nil {
				var evs []spectrum.Event
				evs, err = r.sp.SwitchTeam(p.PlayerID, spectrum.Team(p.Team))
				events = fromSPEvents(evs)
			} else if r.activeGameID == games.GameCipherGrid && r.cg != nil {
				var evs []ciphergrid.Event
				evs, err = r.cg.SwitchTeam(p.PlayerID, ciphergrid.Team(p.Team))
				events = fromCGEvents(evs)
			} else if r.activeGameID == games.GameWiretap && r.wt != nil {
				var evs []wiretap.Event
				evs, err = r.wt.SwitchTeam(p.PlayerID, wiretap.Team(p.Team))
				events = fromWTEvents(evs)
			} else {
				err = errors.New("switch_team requires active Spectrum Dial, Cipher Grid, or Wiretap game")
			}
		}
	case "host.balance_teams":
		if r.activeGameID == games.GameSpectrum && r.sp != nil {
			var evs []spectrum.Event
			evs, err = r.sp.BalanceTeams()
			events = fromSPEvents(evs)
		} else if r.activeGameID == games.GameCipherGrid && r.cg != nil {
			var evs []ciphergrid.Event
			evs, err = r.cg.BalanceTeams()
			events = fromCGEvents(evs)
		} else if r.activeGameID == games.GameWiretap && r.wt != nil {
			var evs []wiretap.Event
			evs, err = r.wt.BalanceTeams()
			events = fromWTEvents(evs)
		} else {
			err = errors.New("balance_teams requires active Spectrum Dial, Cipher Grid, or Wiretap game")
		}
	case "host.set_handler":
		var p protocol.HostSetHandlerPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.activeGameID != games.GameCipherGrid || r.cg == nil {
				err = errors.New("set_handler requires active Cipher Grid game")
			} else {
				var evs []ciphergrid.Event
				evs, err = r.cg.SetHandler(p.PlayerID)
				events = fromCGEvents(evs)
			}
		}
	case "host.reveal_tile":
		var p protocol.PlayerTileIndexPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.activeGameID != games.GameCipherGrid || r.cg == nil {
				err = errors.New("reveal_tile requires active Cipher Grid game")
			} else {
				var evs []ciphergrid.Event
				evs, err = r.cg.RevealTile(c.playerID, p.TileIndex, true)
				events = fromCGEvents(evs)
			}
		}
	case "host.pass_turn":
		if r.activeGameID != games.GameCipherGrid || r.cg == nil {
			err = errors.New("pass_turn requires active Cipher Grid game")
		} else {
			var evs []ciphergrid.Event
			evs, err = r.cg.PassTurn(c.playerID, true)
			events = fromCGEvents(evs)
		}
	case "host.choose_row":
		var p protocol.PlayerChooseRowPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.activeGameID == games.GameRowSix && r.rs != nil {
				var evs []rowsix.Event
				evs, err = r.rs.ChooseRow(c.playerID, p.RowIndex, true)
				events = fromRSEvents(evs)
			} else if r.activeGameID == games.GameXLine && r.xl != nil {
				var evs []xline.Event
				evs, err = r.xl.ChooseRow(c.playerID, p.RowIndex, true)
				events = fromXLEvents(evs)
			} else {
				err = errors.New("choose_row requires active Row Six or X-Line game")
			}
		}
	case "host.feed_xrow":
		var p protocol.PlayerPlayCardPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.activeGameID != games.GameXLine || r.xl == nil {
				err = errors.New("feed_xrow requires active X-Line game")
			} else {
				var evs []xline.Event
				evs, err = r.xl.FeedXRow(c.playerID, p.CardNumber, true)
				events = fromXLEvents(evs)
			}
		}
	case "host.play_card":
		var p protocol.PlayerPlayCardPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.activeGameID != games.GameCancelHearts || r.ch == nil {
				err = errors.New("host.play_card requires active Cancellation Hearts game")
			} else {
				var evs []cancelhearts.Event
				evs, err = r.ch.PlayCard(c.playerID, p.CardNumber, true)
				events = fromCHEvents(evs)
			}
		}
	case "host.lc_approve_review":
		if r.activeGameID != games.GameLastClue || r.lc == nil {
			err = errors.New("host.lc_approve_review requires active Last Clue Standing game")
		} else {
			var evs []lastclue.Event
			evs, err = r.lc.ApproveReview(c.playerID, true)
			events = fromLCEvents(evs)
		}
	case "host.lc_pass_guess":
		if r.activeGameID != games.GameLastClue || r.lc == nil {
			err = errors.New("host.lc_pass_guess requires active Last Clue Standing game")
		} else {
			var evs []lastclue.Event
			evs, err = r.lc.SubmitGuess(c.playerID, "", true, true)
			events = fromLCEvents(evs)
		}
	case "host.ms_advance_night":
		if r.activeGameID != games.GameMidnightSwap || r.ms == nil {
			err = errors.New("host.ms_advance_night requires active Midnight Swap game")
		} else {
			var evs []midnightswap.Event
			evs, err = r.ms.AdvanceNight()
			events = fromMSEvents(evs)
		}
	case "host.hs_lock_guesses":
		if r.activeGameID != games.GameHighStakes || r.hs == nil {
			err = errors.New("host.hs_lock_guesses requires active High Stakes game")
		} else {
			err = r.hs.LockGuesses(time.Now())
		}
	case "host.hs_lock_wagers":
		if r.activeGameID != games.GameHighStakes || r.hs == nil {
			err = errors.New("host.hs_lock_wagers requires active High Stakes game")
		} else {
			err = r.hs.LockWagers()
		}
	case "host.lock_dial":
		if r.activeGameID != games.GameSpectrum || r.sp == nil {
			err = errors.New("lock_dial requires active Spectrum Dial game")
		} else {
			var evs []spectrum.Event
			evs, err = r.sp.LockDial(c.playerID, true)
			events = fromSPEvents(evs)
		}
	case "host.bet_side":
		var p protocol.PlayerBetSidePayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.activeGameID != games.GameSpectrum || r.sp == nil {
				err = errors.New("bet_side requires active Spectrum Dial game")
			} else {
				var evs []spectrum.Event
				evs, err = r.sp.PlaceRivalBet(c.playerID, p.Side, true)
				events = fromSPEvents(evs)
			}
		}
	case "host.pause":
		events, err = r.handlePause(true)
	case "host.resume":
		events, err = r.handlePause(false)
	case "host.play_again":
		var p protocol.HostPlayAgainPayload
		if len(env.Payload) > 0 {
			err = decodePayload(env.Payload, &p)
		}
		if err == nil {
			events, err = r.handlePlayAgain(p.KeepSeats)
		}

	// =========================================================================
	// SHARED PLAYER COMMANDS
	// =========================================================================
	case "player.join":
		var p protocol.PlayerJoinPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			ackData, events, err = r.handlePlayerJoin(c, p)
		}

	case "player.update_profile":
		var p protocol.PlayerUpdateProfilePayload
		if err = decodePayload(env.Payload, &p); err == nil {
			events, err = r.handleUpdateProfile(c.playerID, p)
		}

	// =========================================================================
	// DEAD DROP PLAYER COMMANDS
	// =========================================================================
	case "player.submit_custom_words":
		var p protocol.PlayerSubmitCustomWordsPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.dd == nil {
				err = errors.New("Dead Drop is not active")
			} else {
				var evs []deaddrop.Event
				evs, err = r.dd.SubmitCustomWords(c.playerID, p.Category, p.Words)
				events = fromDDEvents(evs)
			}
		}
	case "player.ready_role":
		if r.dd == nil {
			err = errors.New("Dead Drop is not active")
		} else {
			var evs []deaddrop.Event
			evs, err = r.dd.ReadyRole(c.playerID)
			events = fromDDEvents(evs)
		}
	case "player.submit_clue":
		var p protocol.PlayerSubmitCluePayload
		if len(env.Payload) > 0 {
			err = decodePayload(env.Payload, &p)
		}
		if err == nil {
			if r.activeGameID == games.GameDeadDrop && r.dd != nil {
				var evs []deaddrop.Event
				evs, err = r.dd.SubmitClue(c.playerID, p.Word)
				events = fromDDEvents(evs)
			} else if r.activeGameID == games.GameSpectrum && r.sp != nil {
				var evs []spectrum.Event
				evs, err = r.sp.SubmitClue(c.playerID, p.Word)
				events = fromSPEvents(evs)
			} else {
				err = errors.New("Dead Drop or Spectrum Dial is not active")
			}
		}
	case "player.ready_vote":
		if r.activeGameID == games.GameDeadDrop && r.dd != nil {
			var evs []deaddrop.Event
			evs, err = r.dd.ReadyVote(c.playerID)
			events = fromDDEvents(evs)
		} else if r.activeGameID == games.GameMidnightSwap && r.ms != nil {
			var evs []midnightswap.Event
			evs, err = r.ms.ReadyVote(c.playerID)
			events = fromMSEvents(evs)
		} else {
			err = errors.New("Dead Drop or Midnight Swap is not active")
		}
	case "player.cast_vote":
		var p protocol.PlayerSuspectPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.dd == nil {
				err = errors.New("Dead Drop is not active")
			} else {
				var evs []deaddrop.Event
				evs, err = r.dd.CastVote(c.playerID, p.SuspectID)
				events = fromDDEvents(evs)
			}
		}
	case "player.break_tie":
		var p protocol.PlayerSuspectPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.dd == nil {
				err = errors.New("Dead Drop is not active")
			} else {
				var evs []deaddrop.Event
				evs, err = r.dd.BreakTie(c.playerID, p.SuspectID)
				events = fromDDEvents(evs)
			}
		}
	case "player.guess_word":
		var p protocol.PlayerGuessWordPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.dd == nil {
				err = errors.New("Dead Drop is not active")
			} else {
				var evs []deaddrop.Event
				evs, err = r.dd.GuessWord(c.playerID, p.WordIndex, p.WordText)
				events = fromDDEvents(evs)
			}
		}

	// =========================================================================
	// SECRET AI PLAYER COMMANDS
	// =========================================================================
	case "player.ready_boot":
		if r.sa == nil {
			err = errors.New("Secret AI is not active")
		} else {
			var evs []secretai.Event
			evs, err = r.sa.ReadyBoot(c.playerID)
			events = fromSAEvents(evs)
		}
	case "player.nominate":
		var p protocol.PlayerTargetPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.sa == nil {
				err = errors.New("Secret AI is not active")
			} else {
				var evs []secretai.Event
				evs, err = r.sa.Nominate(c.playerID, p.TargetID)
				events = fromSAEvents(evs)
			}
		}
	case "player.vote":
		var p protocol.PlayerVotePayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.sa == nil {
				err = errors.New("Secret AI is not active")
			} else {
				var evs []secretai.Event
				evs, err = r.sa.Vote(c.playerID, p.Approve)
				events = fromSAEvents(evs)
			}
		}
	case "player.admin_discard":
		var p protocol.PlayerCardIndexPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.sa == nil {
				err = errors.New("Secret AI is not active")
			} else {
				var evs []secretai.Event
				evs, err = r.sa.AdminDiscard(c.playerID, p.CardIndex)
				events = fromSAEvents(evs)
			}
		}
	case "player.architect_enact":
		var p protocol.PlayerCardIndexPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.sa == nil {
				err = errors.New("Secret AI is not active")
			} else {
				var evs []secretai.Event
				evs, err = r.sa.ArchitectEnact(c.playerID, p.CardIndex)
				events = fromSAEvents(evs)
			}
		}
	case "player.propose_rollback":
		if r.sa == nil {
			err = errors.New("Secret AI is not active")
		} else {
			var evs []secretai.Event
			evs, err = r.sa.ProposeRollback(c.playerID)
			events = fromSAEvents(evs)
		}
	case "player.respond_rollback":
		var p protocol.PlayerRespondRollbackPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.sa == nil {
				err = errors.New("Secret AI is not active")
			} else {
				var evs []secretai.Event
				evs, err = r.sa.RespondRollback(c.playerID, p.Approve)
				events = fromSAEvents(evs)
			}
		}
	case "player.turing_test":
		var p protocol.PlayerTargetPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.sa == nil {
				err = errors.New("Secret AI is not active")
			} else {
				var evs []secretai.Event
				evs, err = r.sa.TuringTest(c.playerID, p.TargetID)
				events = fromSAEvents(evs)
			}
		}
	case "player.priority_override":
		var p protocol.PlayerTargetPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.sa == nil {
				err = errors.New("Secret AI is not active")
			} else {
				var evs []secretai.Event
				evs, err = r.sa.PriorityOverride(c.playerID, p.TargetID)
				events = fromSAEvents(evs)
			}
		}
	case "player.ack_code_review":
		if r.sa == nil {
			err = errors.New("Secret AI is not active")
		} else {
			var evs []secretai.Event
			evs, err = r.sa.AckCodeReview(c.playerID)
			events = fromSAEvents(evs)
		}
	case "player.unplug":
		var p protocol.PlayerTargetPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.sa == nil {
				err = errors.New("Secret AI is not active")
			} else {
				var evs []secretai.Event
				evs, err = r.sa.Unplug(c.playerID, p.TargetID)
				events = fromSAEvents(evs)
			}
		}

	// =========================================================================
	// SPECTRUM DIAL PLAYER COMMANDS
	// =========================================================================
	case "player.set_dial":
		var p protocol.PlayerSetDialPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.sp == nil {
				err = errors.New("Spectrum Dial is not active")
			} else {
				var evs []spectrum.Event
				evs, err = r.sp.SetDial(c.playerID, p.Pos)
				events = fromSPEvents(evs)
			}
		}
	case "player.lock_dial":
		if r.sp == nil {
			err = errors.New("Spectrum Dial is not active")
		} else {
			var evs []spectrum.Event
			evs, err = r.sp.LockDial(c.playerID, false)
			events = fromSPEvents(evs)
		}
	case "player.bet_side":
		var p protocol.PlayerBetSidePayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.sp == nil {
				err = errors.New("Spectrum Dial is not active")
			} else {
				var evs []spectrum.Event
				evs, err = r.sp.PlaceRivalBet(c.playerID, p.Side, false)
				events = fromSPEvents(evs)
			}
		}

	// =========================================================================
	// CIPHER GRID PLAYER COMMANDS
	// =========================================================================
	case "player.claim_handler":
		if r.cg == nil {
			err = errors.New("Cipher Grid is not active")
		} else {
			var evs []ciphergrid.Event
			evs, err = r.cg.SetHandler(c.playerID)
			events = fromCGEvents(evs)
		}
	case "player.cipher_clue":
		var p protocol.PlayerCipherCluePayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.cg == nil {
				err = errors.New("Cipher Grid is not active")
			} else {
				var evs []ciphergrid.Event
				evs, err = r.cg.SubmitClue(c.playerID, p.Word, p.Count)
				events = fromCGEvents(evs)
			}
		}
	case "player.mark_tile":
		var p protocol.PlayerTileIndexPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.cg == nil {
				err = errors.New("Cipher Grid is not active")
			} else {
				var evs []ciphergrid.Event
				evs, err = r.cg.MarkTile(c.playerID, p.TileIndex)
				events = fromCGEvents(evs)
			}
		}
	case "player.reveal_tile":
		var p protocol.PlayerTileIndexPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.cg == nil {
				err = errors.New("Cipher Grid is not active")
			} else {
				var evs []ciphergrid.Event
				evs, err = r.cg.RevealTile(c.playerID, p.TileIndex, false)
				events = fromCGEvents(evs)
			}
		}
	case "player.pass_turn":
		if r.cg == nil {
			err = errors.New("Cipher Grid is not active")
		} else {
			var evs []ciphergrid.Event
			evs, err = r.cg.PassTurn(c.playerID, false)
			events = fromCGEvents(evs)
		}

	// =========================================================================
	// WIRETAP PLAYER COMMANDS
	// =========================================================================
	case "player.wiretap_clues":
		var p protocol.PlayerWiretapCluesPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.wt == nil {
				err = errors.New("Wiretap is not active")
			} else {
				var evs []wiretap.Event
				evs, err = r.wt.SubmitClues(c.playerID, p.Clues)
				events = fromWTEvents(evs)
			}
		}
	case "player.wiretap_code":
		var p protocol.PlayerWiretapCodePayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.wt == nil {
				err = errors.New("Wiretap is not active")
			} else {
				var evs []wiretap.Event
				evs, err = r.wt.SubmitCode(c.playerID, p.TargetTeam, p.Code)
				events = fromWTEvents(evs)
			}
		}
	case "player.wiretap_tiebreak":
		var p protocol.PlayerWiretapTiebreakPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.wt == nil {
				err = errors.New("Wiretap is not active")
			} else {
				var evs []wiretap.Event
				evs, err = r.wt.SubmitKeywordTiebreak(c.playerID, p.Guesses)
				events = fromWTEvents(evs)
			}
		}

	// =========================================================================
	// ROW SIX (TAKE 5) & X-LINE (TAKE A NUMBER) PLAYER COMMANDS
	// =========================================================================
	case "player.play_card":
		var p protocol.PlayerPlayCardPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.activeGameID == games.GameRowSix && r.rs != nil {
				var evs []rowsix.Event
				evs, err = r.rs.PlayCard(c.playerID, p.CardNumber)
				events = fromRSEvents(evs)
			} else if r.activeGameID == games.GameXLine && r.xl != nil {
				var evs []xline.Event
				evs, err = r.xl.PlayCard(c.playerID, p.CardNumber)
				events = fromXLEvents(evs)
			} else if r.activeGameID == games.GameCancelHearts && r.ch != nil {
				var evs []cancelhearts.Event
				evs, err = r.ch.PlayCard(c.playerID, p.CardNumber, false)
				events = fromCHEvents(evs)
			} else {
				err = errors.New("Row Six, X-Line, or Cancellation Hearts is not active")
			}
		}
	case "player.pass_cards":
		var p protocol.PlayerPassCardsPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.activeGameID != games.GameCancelHearts || r.ch == nil {
				err = errors.New("Cancellation Hearts is not active")
			} else {
				var evs []cancelhearts.Event
				evs, err = r.ch.PassCards(c.playerID, p.CardIDs)
				events = fromCHEvents(evs)
			}
		}

	// =========================================================================
	// LAST CLUE STANDING (JUST ONE) PLAYER COMMANDS
	// =========================================================================
	case "player.lc_submit_clues":
		var p protocol.PlayerLCCluesPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.activeGameID != games.GameLastClue || r.lc == nil {
				err = errors.New("Last Clue Standing is not active")
			} else {
				var evs []lastclue.Event
				evs, err = r.lc.SubmitClues(c.playerID, p.Clues)
				events = fromLCEvents(evs)
			}
		}
	case "player.lc_toggle_clue":
		var p protocol.PlayerLCToggleCluePayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.activeGameID != games.GameLastClue || r.lc == nil {
				err = errors.New("Last Clue Standing is not active")
			} else {
				var evs []lastclue.Event
				evs, err = r.lc.ToggleClue(c.playerID, p.ClueIndex)
				events = fromLCEvents(evs)
			}
		}
	case "player.lc_approve_review":
		if r.activeGameID != games.GameLastClue || r.lc == nil {
			err = errors.New("Last Clue Standing is not active")
		} else {
			var evs []lastclue.Event
			evs, err = r.lc.ApproveReview(c.playerID, false)
			events = fromLCEvents(evs)
		}
	case "player.lc_guess":
		var p protocol.PlayerLCGuessPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.activeGameID != games.GameLastClue || r.lc == nil {
				err = errors.New("Last Clue Standing is not active")
			} else {
				var evs []lastclue.Event
				evs, err = r.lc.SubmitGuess(c.playerID, p.Guess, p.Pass, false)
				events = fromLCEvents(evs)
			}
		}

	// =========================================================================
	// MIDNIGHT SWAP (ONE NIGHT) PLAYER COMMANDS
	// =========================================================================
	case "player.ms_ready_night":
		if r.activeGameID != games.GameMidnightSwap || r.ms == nil {
			err = errors.New("Midnight Swap is not active")
		} else {
			var evs []midnightswap.Event
			evs, err = r.ms.ReadyNight(c.playerID)
			events = fromMSEvents(evs)
		}
	case "player.ms_night_action":
		var p protocol.PlayerMSNightActionPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.activeGameID != games.GameMidnightSwap || r.ms == nil {
				err = errors.New("Midnight Swap is not active")
			} else {
				var evs []midnightswap.Event
				evs, err = r.ms.SubmitNightAction(c.playerID, p)
				events = fromMSEvents(evs)
			}
		}
	case "player.ms_vote":
		var p protocol.PlayerTargetPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.activeGameID != games.GameMidnightSwap || r.ms == nil {
				err = errors.New("Midnight Swap is not active")
			} else {
				var evs []midnightswap.Event
				evs, err = r.ms.CastVote(c.playerID, p.TargetID)
				events = fromMSEvents(evs)
			}
		}

	// =========================================================================
	// HIGH STAKES (WITS & WAGERS) PLAYER COMMANDS
	// =========================================================================
	case "player.hs_submit_guess":
		var p protocol.PlayerHSGuessPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.activeGameID != games.GameHighStakes || r.hs == nil {
				err = errors.New("High Stakes is not active")
			} else {
				err = r.hs.SubmitGuess(c.playerID, p.Value, time.Now())
			}
		}
	case "player.hs_place_bet":
		var p protocol.PlayerHSBetPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.activeGameID != games.GameHighStakes || r.hs == nil {
				err = errors.New("High Stakes is not active")
			} else {
				err = r.hs.PlaceBet(c.playerID, p.BetIndex, p.SlotIndex, p.ExtraChips)
			}
		}
	case "player.hs_lock_bets":
		if r.activeGameID != games.GameHighStakes || r.hs == nil {
			err = errors.New("High Stakes is not active")
		} else {
			err = r.hs.LockBets(c.playerID, time.Now())
		}
	case "player.choose_row":
		var p protocol.PlayerChooseRowPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.activeGameID == games.GameRowSix && r.rs != nil {
				var evs []rowsix.Event
				evs, err = r.rs.ChooseRow(c.playerID, p.RowIndex, false)
				events = fromRSEvents(evs)
			} else if r.activeGameID == games.GameXLine && r.xl != nil {
				var evs []xline.Event
				evs, err = r.xl.ChooseRow(c.playerID, p.RowIndex, false)
				events = fromXLEvents(evs)
			} else {
				err = errors.New("Row Six or X-Line is not active")
			}
		}
	case "player.feed_xrow":
		var p protocol.PlayerPlayCardPayload
		if err = decodePayload(env.Payload, &p); err == nil {
			if r.xl == nil {
				err = errors.New("X-Line is not active")
			} else {
				var evs []xline.Event
				evs, err = r.xl.FeedXRow(c.playerID, p.CardNumber, false)
				events = fromXLEvents(evs)
			}
		}

	default:
		r.sendError(c, env.ID, fmt.Sprintf("unknown command type %q", env.Type))
		return
	}

	if err != nil {
		r.sendError(c, env.ID, err.Error())
		return
	}

	r.maybeRecordStats()
	r.broadcastState()
	for _, ev := range events {
		r.emitEvent(ev.Kind, ev.Data)
	}
	okTrue := true
	r.sendDirect(c, protocol.ServerEnvelope{
		Type: "ack",
		ID:   env.ID,
		OK:   &okTrue,
		Data: ackData,
	})
}

func (r *Room) selectGame(gameID string) ([]genericEvent, error) {
	meta, ok := games.Find(gameID)
	if !ok {
		return nil, fmt.Errorf("unknown game %q", gameID)
	}
	if len(r.players) > meta.MaxPlayers {
		return nil, fmt.Errorf("%s supports at most %d players (currently %d in party — remove extra seats first)", meta.Title, meta.MaxPlayers, len(r.players))
	}

	r.activeGameID = gameID
	r.focusedGameID = gameID
	r.tvOverlay = "none"
	r.stopBriefing()
	r.activeTakeover = nil
	r.matchRecorded = false

	if r.dd != nil {
		r.ddLastMoleID, r.ddMoleStreak = r.dd.MoleHistory()
	}

	r.dd = nil
	r.sa = nil
	r.sp = nil
	r.cg = nil
	r.wt = nil
	r.rs = nil
	r.xl = nil
	r.ch = nil
	r.lc = nil
	r.ms = nil
	r.hs = nil

	switch gameID {
	case games.GameDeadDrop:
		r.dd = deaddrop.NewEngine(r.Code, mrand.New(mrand.NewSource(r.rng.Int63())))
		r.dd.SetMoleHistory(r.ddLastMoleID, r.ddMoleStreak)
		for _, p := range r.players {
			_ = r.dd.SeedPlayer(p.ID, p.Name, p.Avatar, p.ReconnectToken, p.Connected)
		}
	case games.GameSecretAI:
		r.sa = secretai.NewEngine(r.Code, mrand.New(mrand.NewSource(r.rng.Int63())))
		for i, p := range r.players {
			engAv := fmt.Sprintf("eng-%d", (i%5)+1)
			_ = r.sa.SeedPlayer(p.ID, p.Name, engAv, p.ReconnectToken, p.Connected)
		}
	case games.GameSpectrum:
		r.sp = spectrum.NewEngine(r.Code, mrand.New(mrand.NewSource(r.rng.Int63())))
		for _, p := range r.players {
			_ = r.sp.SeedPlayer(p.ID, p.Name, p.Avatar, p.ReconnectToken, p.Connected)
		}
	case games.GameCipherGrid:
		r.cg = ciphergrid.NewEngine(r.Code, mrand.New(mrand.NewSource(r.rng.Int63())))
		for _, p := range r.players {
			_ = r.cg.SeedPlayer(p.ID, p.Name, p.Avatar, p.ReconnectToken, p.Connected)
		}
	case games.GameWiretap:
		r.wt = wiretap.NewEngine(r.Code, mrand.New(mrand.NewSource(r.rng.Int63())))
		for _, p := range r.players {
			_ = r.wt.SeedPlayer(p.ID, p.Name, p.Avatar, p.ReconnectToken, p.Connected)
		}
	case games.GameRowSix:
		r.rs = rowsix.NewEngine(r.Code, mrand.New(mrand.NewSource(r.rng.Int63())))
		for _, p := range r.players {
			_ = r.rs.SeedPlayer(p.ID, p.Name, p.Avatar, p.ReconnectToken, p.Connected)
		}
	case games.GameXLine:
		r.xl = xline.NewEngine(r.Code, mrand.New(mrand.NewSource(r.rng.Int63())))
		for _, p := range r.players {
			_ = r.xl.SeedPlayer(p.ID, p.Name, p.Avatar, p.ReconnectToken, p.Connected)
		}
	case games.GameCancelHearts:
		r.ch = cancelhearts.NewEngine(r.Code, mrand.New(mrand.NewSource(r.rng.Int63())))
		for _, p := range r.players {
			_ = r.ch.SeedPlayer(p.ID, p.Name, p.Avatar, p.ReconnectToken, p.Connected)
		}
	case games.GameLastClue:
		r.lc = lastclue.NewEngine(r.Code, mrand.New(mrand.NewSource(r.rng.Int63())))
		for _, p := range r.players {
			_ = r.lc.SeedPlayer(p.ID, p.Name, p.Avatar, p.ReconnectToken, p.Connected)
		}
	case games.GameMidnightSwap:
		r.ms = midnightswap.NewEngine(r.Code, mrand.New(mrand.NewSource(r.rng.Int63())))
		for _, p := range r.players {
			_ = r.ms.SeedPlayer(p.ID, p.Name, p.Avatar, p.ReconnectToken, p.Connected)
		}
	case games.GameHighStakes:
		r.hs = highstakes.NewEngine(r.Code, mrand.New(mrand.NewSource(r.rng.Int63())))
		r.syncHSRoster()
	}

	r.applySavedGameOptions(gameID)

	return []genericEvent{{
		Kind: "game_selected",
		Data: map[string]any{"game_id": gameID, "title": meta.Title},
	}}, nil
}

func (r *Room) handlePlayerJoin(c *clientConn, p protocol.PlayerJoinPayload) (map[string]any, []genericEvent, error) {
	// 1. One-time Seat Takeover
	if p.TakeoverToken != "" {
		for _, existing := range r.players {
			if existing.TakeoverToken != "" && existing.TakeoverToken == p.TakeoverToken {
				existing.TakeoverToken = ""
				existing.ReconnectToken = randHex(16)
				existing.Connected = true
				if r.activeTakeover != nil && r.activeTakeover.PlayerID == existing.ID {
					r.activeTakeover = nil
				}
				if r.dd != nil {
					r.dd.SetConnected(existing.ID, true)
				}
				if r.sa != nil {
					r.sa.SetConnected(existing.ID, true)
				}
				if r.sp != nil {
					r.sp.SetConnected(existing.ID, true)
				}
				if r.cg != nil {
					r.cg.SetConnected(existing.ID, true)
				}
				if r.wt != nil {
					r.wt.SetConnected(existing.ID, true)
				}
				if r.rs != nil {
					r.rs.SetConnected(existing.ID, true)
				}
				if r.xl != nil {
					r.xl.SetConnected(existing.ID, true)
				}
				if r.ch != nil {
					r.ch.SetConnected(existing.ID, true)
				}
				if r.lc != nil {
					r.lc.SetConnected(existing.ID, true)
				}
				if r.ms != nil {
					r.ms.SetConnected(existing.ID, true)
				}
				if r.hs != nil {
					r.syncHSRoster()
				}
				r.bindConnToPlayer(c, existing.ID)
				return r.joinAck(existing), []genericEvent{{
					Kind: "player_takeover",
					Data: map[string]any{"player_id": existing.ID, "name": existing.Name},
				}}, nil
			}
		}
		return nil, nil, errors.New("invalid or expired seat takeover token")
	}

	// 2. Reconnect Token
	if p.ReconnectToken != "" {
		for _, existing := range r.players {
			if existing.ReconnectToken == p.ReconnectToken {
				existing.Connected = true
				if r.dd != nil {
					r.dd.SetConnected(existing.ID, true)
				}
				if r.sa != nil {
					r.sa.SetConnected(existing.ID, true)
				}
				if r.sp != nil {
					r.sp.SetConnected(existing.ID, true)
				}
				if r.cg != nil {
					r.cg.SetConnected(existing.ID, true)
				}
				if r.wt != nil {
					r.wt.SetConnected(existing.ID, true)
				}
				if r.rs != nil {
					r.rs.SetConnected(existing.ID, true)
				}
				if r.xl != nil {
					r.xl.SetConnected(existing.ID, true)
				}
				if r.ch != nil {
					r.ch.SetConnected(existing.ID, true)
				}
				if r.lc != nil {
					r.lc.SetConnected(existing.ID, true)
				}
				if r.ms != nil {
					r.ms.SetConnected(existing.ID, true)
				}
				if r.hs != nil {
					r.syncHSRoster()
				}
				r.bindConnToPlayer(c, existing.ID)
				return r.joinAck(existing), []genericEvent{{
					Kind: "player_reconnected",
					Data: map[string]any{"player_id": existing.ID, "name": existing.Name},
				}}, nil
			}
		}
	}

	// 3. Fresh Join
	if !r.inOpenLobbyOrHome() {
		return nil, nil, errors.New("match already in progress — ask the Host for a Seat Takeover QR")
	}
	maxCap := maxPartyPlayers
	if r.activeGameID == games.GameDeadDrop {
		maxCap = deaddrop.MaxPlayers
	}
	if len(r.players) >= maxCap {
		return nil, nil, fmt.Errorf("party is full (%d/%d players)", len(r.players), maxCap)
	}

	cleanName := strings.TrimSpace(p.Name)
	if cleanName == "" {
		return nil, nil, errors.New("player name is required")
	}
	if len([]rune(cleanName)) > 18 {
		cleanName = string([]rune(cleanName)[:18])
	}
	for _, existing := range r.players {
		if strings.EqualFold(existing.Name, cleanName) {
			return nil, nil, fmt.Errorf("name %q is already taken", cleanName)
		}
	}

	r.nextPlayerSeq++
	id := fmt.Sprintf("p%d", r.nextPlayerSeq)
	avatar := p.Avatar
	if avatar == "" {
		avatar = deaddrop.DefaultAvatars[(r.nextPlayerSeq-1)%len(deaddrop.DefaultAvatars)]
	}

	pl := &partyPlayer{
		ID:             id,
		Name:           cleanName,
		Avatar:         avatar,
		Seat:           len(r.players),
		Connected:      true,
		ReconnectToken: randHex(16),
	}
	r.players = append(r.players, pl)

	// First player to scan QR becomes the Party Host (zero-keyboard Pi control!).
	if r.hostPlayerID == "" {
		r.hostPlayerID = pl.ID
	}

	// Mirror into active game's lobby if a game is mounted.
	if r.activeGameID == games.GameDeadDrop && r.dd != nil {
		if err := r.dd.SeedPlayer(pl.ID, pl.Name, pl.Avatar, pl.ReconnectToken, true); err != nil {
			r.players = r.players[:len(r.players)-1]
			return nil, nil, err
		}
	} else if r.activeGameID == games.GameSecretAI && r.sa != nil {
		engAv := fmt.Sprintf("eng-%d", ((r.nextPlayerSeq-1)%5)+1)
		if err := r.sa.SeedPlayer(pl.ID, pl.Name, engAv, pl.ReconnectToken, true); err != nil {
			r.players = r.players[:len(r.players)-1]
			return nil, nil, err
		}
	} else if r.activeGameID == games.GameSpectrum && r.sp != nil {
		if err := r.sp.SeedPlayer(pl.ID, pl.Name, pl.Avatar, pl.ReconnectToken, true); err != nil {
			r.players = r.players[:len(r.players)-1]
			return nil, nil, err
		}
	} else if r.activeGameID == games.GameCipherGrid && r.cg != nil {
		if err := r.cg.SeedPlayer(pl.ID, pl.Name, pl.Avatar, pl.ReconnectToken, true); err != nil {
			r.players = r.players[:len(r.players)-1]
			return nil, nil, err
		}
	} else if r.activeGameID == games.GameWiretap && r.wt != nil {
		if err := r.wt.SeedPlayer(pl.ID, pl.Name, pl.Avatar, pl.ReconnectToken, true); err != nil {
			r.players = r.players[:len(r.players)-1]
			return nil, nil, err
		}
	} else if r.activeGameID == games.GameRowSix && r.rs != nil {
		if err := r.rs.SeedPlayer(pl.ID, pl.Name, pl.Avatar, pl.ReconnectToken, true); err != nil {
			r.players = r.players[:len(r.players)-1]
			return nil, nil, err
		}
	} else if r.activeGameID == games.GameXLine && r.xl != nil {
		if err := r.xl.SeedPlayer(pl.ID, pl.Name, pl.Avatar, pl.ReconnectToken, true); err != nil {
			r.players = r.players[:len(r.players)-1]
			return nil, nil, err
		}
	} else if r.activeGameID == games.GameCancelHearts && r.ch != nil {
		if err := r.ch.SeedPlayer(pl.ID, pl.Name, pl.Avatar, pl.ReconnectToken, true); err != nil {
			r.players = r.players[:len(r.players)-1]
			return nil, nil, err
		}
	} else if r.activeGameID == games.GameLastClue && r.lc != nil {
		if err := r.lc.SeedPlayer(pl.ID, pl.Name, pl.Avatar, pl.ReconnectToken, true); err != nil {
			r.players = r.players[:len(r.players)-1]
			return nil, nil, err
		}
	} else if r.activeGameID == games.GameMidnightSwap && r.ms != nil {
		if err := r.ms.SeedPlayer(pl.ID, pl.Name, pl.Avatar, pl.ReconnectToken, true); err != nil {
			r.players = r.players[:len(r.players)-1]
			return nil, nil, err
		}
	} else if r.activeGameID == games.GameHighStakes && r.hs != nil {
		if r.hs.Phase != highstakes.PhaseLobby || len(r.hs.Players) >= highstakes.MaxPlayers {
			r.players = r.players[:len(r.players)-1]
			return nil, nil, errors.New("High Stakes room is not joinable right now")
		}
		r.syncHSRoster()
	}

	r.bindConnToPlayer(c, pl.ID)
	return r.joinAck(pl), []genericEvent{{
		Kind: "player_joined",
		Data: map[string]any{"player_id": pl.ID, "name": pl.Name, "avatar": pl.Avatar, "is_host": pl.ID == r.hostPlayerID},
	}}, nil
}

func (r *Room) bindConnToPlayer(c *clientConn, playerID string) {
	for _, other := range r.clients {
		if other.id != c.id && other.playerID == playerID {
			other.playerID = ""
		}
	}
	c.playerID = playerID
}

func (r *Room) joinAck(pl *partyPlayer) map[string]any {
	return map[string]any{
		"player_id":       pl.ID,
		"name":            pl.Name,
		"avatar":          pl.Avatar,
		"seat":            pl.Seat,
		"is_host":         pl.ID == r.hostPlayerID,
		"reconnect_token": pl.ReconnectToken,
	}
}

func (r *Room) handleUpdateProfile(playerID string, p protocol.PlayerUpdateProfilePayload) ([]genericEvent, error) {
	if !r.inOpenLobbyOrHome() {
		return nil, errors.New("profile can only be changed at Home or in Lobby")
	}
	pl := r.findPartyPlayer(playerID)
	if pl == nil {
		return nil, errors.New("player not found")
	}
	if strings.TrimSpace(p.Name) != "" {
		clean := strings.TrimSpace(p.Name)
		if len([]rune(clean)) > 18 {
			clean = string([]rune(clean)[:18])
		}
		for _, other := range r.players {
			if other.ID != pl.ID && strings.EqualFold(other.Name, clean) {
				return nil, fmt.Errorf("name %q is already taken", clean)
			}
		}
		pl.Name = clean
	}
	if p.Avatar != "" {
		pl.Avatar = p.Avatar
	}
	if r.dd != nil {
		_, _ = r.dd.UpdateProfile(playerID, pl.Name, pl.Avatar)
	}
	if r.sa != nil {
		_, _ = r.sa.UpdateProfile(playerID, pl.Name, p.Avatar)
	}
	if r.sp != nil {
		_, _ = r.sp.UpdateProfile(playerID, pl.Name, pl.Avatar)
	}
	if r.cg != nil {
		_, _ = r.cg.UpdateProfile(playerID, pl.Name, pl.Avatar)
	}
	if r.wt != nil {
		_, _ = r.wt.UpdateProfile(playerID, pl.Name, pl.Avatar)
	}
	if r.rs != nil {
		_, _ = r.rs.UpdateProfile(playerID, pl.Name, pl.Avatar)
	}
	if r.xl != nil {
		_, _ = r.xl.UpdateProfile(playerID, pl.Name, pl.Avatar)
	}
	if r.ch != nil {
		_, _ = r.ch.UpdateProfile(playerID, pl.Name, pl.Avatar)
	}
	if r.lc != nil {
		_, _ = r.lc.UpdateProfile(playerID, pl.Name, pl.Avatar)
	}
	if r.ms != nil {
		_, _ = r.ms.UpdateProfile(playerID, pl.Name, pl.Avatar)
	}
	if r.hs != nil {
		r.syncHSRoster()
	}
	return []genericEvent{{
		Kind: "profile_updated",
		Data: map[string]any{"player_id": pl.ID, "name": pl.Name, "avatar": pl.Avatar},
	}}, nil
}

func (r *Room) setSeatOrder(ids []string) ([]genericEvent, error) {
	if !r.inOpenLobbyOrHome() {
		return nil, errors.New("seats can only be reordered at Home or in Lobby")
	}
	if len(ids) != len(r.players) {
		return nil, fmt.Errorf("expected %d player IDs, got %d", len(r.players), len(ids))
	}
	byID := make(map[string]*partyPlayer, len(r.players))
	for _, p := range r.players {
		byID[p.ID] = p
	}
	reordered := make([]*partyPlayer, 0, len(r.players))
	seen := make(map[string]bool)
	for i, id := range ids {
		p, ok := byID[id]
		if !ok || seen[id] {
			return nil, fmt.Errorf("invalid or duplicate player ID %q", id)
		}
		seen[id] = true
		p.Seat = i
		reordered = append(reordered, p)
	}
	r.players = reordered
	if r.dd != nil {
		if _, err := r.dd.SetSeatOrder(ids); err != nil {
			return nil, err
		}
	}
	if r.sa != nil {
		if _, err := r.sa.SetSeatOrder(ids); err != nil {
			return nil, err
		}
	}
	if r.sp != nil {
		if _, err := r.sp.SetSeatOrder(ids); err != nil {
			return nil, err
		}
	}
	if r.cg != nil {
		if _, err := r.cg.SetSeatOrder(ids); err != nil {
			return nil, err
		}
	}
	if r.wt != nil {
		if _, err := r.wt.SetSeatOrder(ids); err != nil {
			return nil, err
		}
	}
	if r.rs != nil {
		if _, err := r.rs.SetSeatOrder(ids); err != nil {
			return nil, err
		}
	}
	if r.xl != nil {
		if _, err := r.xl.SetSeatOrder(ids); err != nil {
			return nil, err
		}
	}
	if r.ch != nil {
		if _, err := r.ch.SetSeatOrder(ids); err != nil {
			return nil, err
		}
	}
	if r.lc != nil {
		if _, err := r.lc.SetSeatOrder(ids); err != nil {
			return nil, err
		}
	}
	if r.ms != nil {
		if _, err := r.ms.SetSeatOrder(ids); err != nil {
			return nil, err
		}
	}
	if r.hs != nil {
		r.syncHSRoster()
	}
	return []genericEvent{{Kind: "seats_updated"}}, nil
}

func (r *Room) randomizeSeats() ([]genericEvent, error) {
	if !r.inOpenLobbyOrHome() {
		return nil, errors.New("seats can only be randomized at Home or in Lobby")
	}
	ids := make([]string, len(r.players))
	for i, p := range r.players {
		ids[i] = p.ID
	}
	r.rng.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
	return r.setSeatOrder(ids)
}

func (r *Room) kickPlayer(playerID string) ([]genericEvent, error) {
	if !r.inOpenLobbyOrHome() {
		return nil, errors.New("players can only be kicked at Home or in Lobby")
	}
	idx := -1
	for i, p := range r.players {
		if p.ID == playerID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return nil, errors.New("player not found")
	}
	removed := r.players[idx]
	r.players = append(r.players[:idx], r.players[idx+1:]...)
	for i, p := range r.players {
		p.Seat = i
	}
	if r.hostPlayerID == playerID {
		if len(r.players) > 0 {
			r.hostPlayerID = r.players[0].ID
		} else {
			r.hostPlayerID = ""
		}
	}
	if r.dd != nil {
		_, _ = r.dd.KickPlayer(playerID)
	}
	if r.sa != nil {
		_, _ = r.sa.KickPlayer(playerID)
	}
	if r.sp != nil {
		_, _ = r.sp.KickPlayer(playerID)
	}
	if r.cg != nil {
		_, _ = r.cg.KickPlayer(playerID)
	}
	if r.wt != nil {
		_, _ = r.wt.KickPlayer(playerID)
	}
	if r.rs != nil {
		_, _ = r.rs.KickPlayer(playerID)
	}
	if r.xl != nil {
		_, _ = r.xl.KickPlayer(playerID)
	}
	if r.ch != nil {
		_, _ = r.ch.KickPlayer(playerID)
	}
	if r.lc != nil {
		_, _ = r.lc.KickPlayer(playerID)
	}
	if r.ms != nil {
		_, _ = r.ms.KickPlayer(playerID)
	}
	if r.hs != nil {
		r.syncHSRoster()
	}
	for _, cl := range r.clients {
		if cl.playerID == playerID {
			cl.playerID = ""
		}
	}
	return []genericEvent{{
		Kind: "player_kicked",
		Data: map[string]any{"player_id": removed.ID, "name": removed.Name},
	}}, nil
}

func (r *Room) createTakeover(playerID string) (map[string]any, []genericEvent, error) {
	pl := r.findPartyPlayer(playerID)
	if pl == nil {
		return nil, nil, errors.New("player not found")
	}
	tok := randHex(12)
	pl.TakeoverToken = tok
	r.activeTakeover = &protocol.TakeoverInfo{
		PlayerID:   pl.ID,
		PlayerName: pl.Name,
		Token:      tok,
	}
	r.tvOverlay = "takeover"
	return map[string]any{
		"player_id":   pl.ID,
		"player_name": pl.Name,
		"token":       tok,
	}, []genericEvent{{Kind: "takeover_created", Data: map[string]any{"player_id": pl.ID, "player_name": pl.Name}}}, nil
}

func (r *Room) handleSetOptions(p protocol.HostSetOptionsPayload) ([]genericEvent, error) {
	if r.activeGameID == games.GameDeadDrop && r.dd != nil {
		patch := deaddrop.OptionsPatch{
			ClueMode:          p.ClueMode,
			VoteMode:          p.VoteMode,
			ScoringRules:      p.ScoringRules,
			VoteTimerSec:      p.VoteTimerSec,
			TargetScore:       p.TargetScore,
			CustomRound:       p.CustomRound,
			StrictBlackout78p: p.StrictBlackout78p,
			SuddenDeathTies:   p.SuddenDeathTies,
			DebateTimerSec:    p.DebateTimerSec,
			SkipIntro:         p.SkipIntro,
		}
		if p.TopicPacks != nil {
			patch.HasTopicPacks = true
			patch.TopicPacks = *p.TopicPacks
		}
		evs, err := r.dd.SetOptions(patch)
		if err == nil {
			r.persistActiveGameOptions()
		}
		return fromDDEvents(evs), err
	}
	if r.activeGameID == games.GameSecretAI && r.sa != nil {
		evs, err := r.sa.SetOptions(p.SkipIntro, p.TurnTimerSec, p.AllowVoteChange)
		if err == nil {
			r.persistActiveGameOptions()
		}
		return fromSAEvents(evs), err
	}
	if r.activeGameID == games.GameSpectrum && r.sp != nil {
		patch := spectrum.OptionsPatch{
			Mode:        p.SpectrumMode,
			TargetScore: p.TargetScore,
			SkipIntro:   p.SkipIntro,
			TypedClues:  p.TypedClues,
			CatchUpRule: p.CatchUpRule,
		}
		if p.SpectrumPacks != nil {
			patch.HasPacks = true
			patch.Packs = *p.SpectrumPacks
		}
		evs, err := r.sp.SetOptions(patch)
		if err == nil {
			r.persistActiveGameOptions()
		}
		return fromSPEvents(evs), err
	}
	if r.activeGameID == games.GameCipherGrid && r.cg != nil {
		patch := ciphergrid.OptionsPatch{
			Mode:      p.CipherMode,
			SkipIntro: p.SkipIntro,
		}
		if p.CipherPacks != nil {
			patch.HasPacks = true
			patch.Packs = *p.CipherPacks
		}
		evs, err := r.cg.SetOptions(patch)
		if err == nil {
			r.persistActiveGameOptions()
		}
		return fromCGEvents(evs), err
	}
	if r.activeGameID == games.GameWiretap && r.wt != nil {
		patch := wiretap.OptionsPatch{
			SkipIntro: p.SkipIntro,
		}
		if p.WiretapPacks != nil {
			patch.HasPacks = true
			patch.Packs = *p.WiretapPacks
		}
		evs, err := r.wt.SetOptions(patch)
		if err == nil {
			r.persistActiveGameOptions()
		}
		return fromWTEvents(evs), err
	}
	if r.activeGameID == games.GameRowSix && r.rs != nil {
		patch := rowsix.OptionsPatch{
			TargetBolts:  p.TargetBolts,
			TacticalDeck: p.TacticalDeck,
			SkipIntro:    p.SkipIntro,
		}
		evs, err := r.rs.SetOptions(patch)
		if err == nil {
			r.persistActiveGameOptions()
		}
		return fromRSEvents(evs), err
	}
	if r.activeGameID == games.GameXLine && r.xl != nil {
		patch := xline.OptionsPatch{
			TotalRounds: p.TotalRounds,
			SkipIntro:   p.SkipIntro,
		}
		evs, err := r.xl.SetOptions(patch)
		if err == nil {
			r.persistActiveGameOptions()
		}
		return fromXLEvents(evs), err
	}
	if r.activeGameID == games.GameCancelHearts && r.ch != nil {
		patch := cancelhearts.OptionsPatch{
			TargetScore: p.TargetScore,
			SkipIntro:   p.SkipIntro,
		}
		evs, err := r.ch.SetOptions(patch)
		if err == nil {
			r.persistActiveGameOptions()
		}
		return fromCHEvents(evs), err
	}
	if r.activeGameID == games.GameLastClue && r.lc != nil {
		patch := lastclue.OptionsPatch{
			DeckSize:  p.DeckSize,
			SkipIntro: p.SkipIntro,
		}
		if p.LastCluePacks != nil {
			patch.HasPacks = true
			patch.Packs = *p.LastCluePacks
		}
		evs, err := r.lc.SetOptions(patch)
		if err == nil {
			r.persistActiveGameOptions()
		}
		return fromLCEvents(evs), err
	}
	if r.activeGameID == games.GameMidnightSwap && r.ms != nil {
		patch := midnightswap.OptionsPatch{
			Preset:         p.MSPreset,
			DebateTimerSec: p.DebateTimerSec,
			SkipIntro:      p.SkipIntro,
		}
		evs, err := r.ms.SetOptions(patch)
		if err == nil {
			r.persistActiveGameOptions()
		}
		return fromMSEvents(evs), err
	}
	if r.activeGameID == games.GameHighStakes && r.hs != nil {
		opts := r.hs.Options
		if p.TotalRounds != nil {
			opts.TotalRounds = *p.TotalRounds
		}
		if p.HSGuessTimerSec != nil {
			opts.GuessTimerSec = *p.HSGuessTimerSec
		}
		if p.HSWagerTimerSec != nil {
			opts.WagerTimerSec = *p.HSWagerTimerSec
		}
		if p.HSPacks != nil {
			opts.Packs = *p.HSPacks
		}
		if p.SkipIntro != nil {
			opts.SkipIntro = *p.SkipIntro
		}
		err := r.hs.SetOptions(opts)
		if err == nil {
			r.persistActiveGameOptions()
		}
		return nil, err
	}
	return nil, errors.New("select a game first before setting game options")
}

// persistActiveGameOptions saves the active game's current Options to settings.yaml.
func (r *Room) persistActiveGameOptions() {
	if r.settings == nil || r.activeGameID == "" {
		return
	}
	var opts any
	switch r.activeGameID {
	case games.GameDeadDrop:
		if r.dd != nil {
			opts = r.dd.Options
		}
	case games.GameSecretAI:
		if r.sa != nil {
			opts = r.sa.Options
		}
	case games.GameSpectrum:
		if r.sp != nil {
			opts = r.sp.Options
		}
	case games.GameCipherGrid:
		if r.cg != nil {
			opts = r.cg.Options
		}
	case games.GameWiretap:
		if r.wt != nil {
			opts = r.wt.Options
		}
	case games.GameRowSix:
		if r.rs != nil {
			opts = r.rs.Options
		}
	case games.GameXLine:
		if r.xl != nil {
			opts = r.xl.Options
		}
	case games.GameCancelHearts:
		if r.ch != nil {
			opts = r.ch.Options
		}
	case games.GameLastClue:
		if r.lc != nil {
			opts = r.lc.Options
		}
	case games.GameMidnightSwap:
		if r.ms != nil {
			opts = r.ms.Options
		}
	case games.GameHighStakes:
		if r.hs != nil {
			opts = r.hs.Options
		}
	}
	if opts != nil {
		if err := r.settings.SaveGameOptions(r.activeGameID, opts); err != nil && r.log != nil {
			r.log.Warn("failed to persist game options", "game_id", r.activeGameID, "err", err)
		}
	}
}

// applySavedGameOptions loads previously saved options from settings.yaml into the newly created game engine.
func (r *Room) applySavedGameOptions(gameID string) {
	if r.settings == nil {
		return
	}
	switch gameID {
	case games.GameDeadDrop:
		if r.dd == nil {
			return
		}
		saved := deaddrop.DefaultOptions()
		if r.settings.LoadGameOptions(gameID, &saved) {
			patch := deaddrop.OptionsPatch{
				ClueMode:          &saved.ClueMode,
				VoteMode:          &saved.VoteMode,
				ScoringRules:      &saved.ScoringRules,
				VoteTimerSec:      &saved.VoteTimerSec,
				TargetScore:       &saved.TargetScore,
				TopicPacks:        saved.TopicPacks,
				HasTopicPacks:     len(saved.TopicPacks) > 0,
				CustomRound:       &saved.CustomRound,
				StrictBlackout78p: &saved.StrictBlackout78p,
				SuddenDeathTies:   &saved.SuddenDeathTies,
				DebateTimerSec:    &saved.DebateTimerSec,
				SkipIntro:         &saved.SkipIntro,
			}
			_, _ = r.dd.SetOptions(patch)
		}
	case games.GameSecretAI:
		if r.sa == nil {
			return
		}
		saved := secretai.DefaultOptions()
		if r.settings.LoadGameOptions(gameID, &saved) {
			_, _ = r.sa.SetOptions(&saved.SkipIntro, &saved.TurnTimerSec, &saved.AllowVoteChange)
		}
	case games.GameSpectrum:
		if r.sp == nil {
			return
		}
		saved := spectrum.DefaultOptions()
		if r.settings.LoadGameOptions(gameID, &saved) {
			_, _ = r.sp.SetOptions(spectrum.OptionsPatch{
				Mode:        &saved.Mode,
				TargetScore: &saved.TargetScore,
				Packs:       saved.Packs,
				HasPacks:    len(saved.Packs) > 0,
				SkipIntro:   &saved.SkipIntro,
				TypedClues:  &saved.TypedClues,
				CatchUpRule: &saved.CatchUpRule,
			})
		}
	case games.GameCipherGrid:
		if r.cg == nil {
			return
		}
		saved := ciphergrid.DefaultOptions()
		if r.settings.LoadGameOptions(gameID, &saved) {
			_, _ = r.cg.SetOptions(ciphergrid.OptionsPatch{
				Mode:      &saved.Mode,
				Packs:     saved.Packs,
				HasPacks:  len(saved.Packs) > 0,
				SkipIntro: &saved.SkipIntro,
			})
		}
	case games.GameWiretap:
		if r.wt == nil {
			return
		}
		saved := wiretap.DefaultOptions()
		if r.settings.LoadGameOptions(gameID, &saved) {
			_, _ = r.wt.SetOptions(wiretap.OptionsPatch{
				Packs:     saved.Packs,
				HasPacks:  len(saved.Packs) > 0,
				SkipIntro: &saved.SkipIntro,
			})
		}
	case games.GameRowSix:
		if r.rs == nil {
			return
		}
		saved := rowsix.DefaultOptions()
		if r.settings.LoadGameOptions(gameID, &saved) {
			_, _ = r.rs.SetOptions(rowsix.OptionsPatch{
				TargetBolts:  &saved.TargetBolts,
				TacticalDeck: &saved.TacticalDeck,
				SkipIntro:    &saved.SkipIntro,
			})
		}
	case games.GameXLine:
		if r.xl == nil {
			return
		}
		saved := xline.DefaultOptions()
		if r.settings.LoadGameOptions(gameID, &saved) {
			_, _ = r.xl.SetOptions(xline.OptionsPatch{
				TotalRounds: &saved.TotalRounds,
				SkipIntro:   &saved.SkipIntro,
			})
		}
	case games.GameCancelHearts:
		if r.ch == nil {
			return
		}
		saved := cancelhearts.DefaultOptions()
		if r.settings.LoadGameOptions(gameID, &saved) {
			_, _ = r.ch.SetOptions(cancelhearts.OptionsPatch{
				TargetScore: &saved.TargetScore,
				SkipIntro:   &saved.SkipIntro,
			})
		}
	case games.GameLastClue:
		if r.lc == nil {
			return
		}
		saved := lastclue.DefaultOptions()
		if r.settings.LoadGameOptions(gameID, &saved) {
			_, _ = r.lc.SetOptions(lastclue.OptionsPatch{
				DeckSize:  &saved.DeckSize,
				Packs:     saved.Packs,
				HasPacks:  len(saved.Packs) > 0,
				SkipIntro: &saved.SkipIntro,
			})
		}
	case games.GameMidnightSwap:
		if r.ms == nil {
			return
		}
		saved := midnightswap.DefaultOptions()
		if r.settings.LoadGameOptions(gameID, &saved) {
			_, _ = r.ms.SetOptions(midnightswap.OptionsPatch{
				Preset:         &saved.Preset,
				DebateTimerSec: &saved.DebateTimerSec,
				SkipIntro:      &saved.SkipIntro,
			})
		}
	case games.GameHighStakes:
		if r.hs == nil {
			return
		}
		saved := highstakes.DefaultOptions()
		if r.settings.LoadGameOptions(gameID, &saved) {
			_ = r.hs.SetOptions(saved)
		}
	}
}

func (r *Room) handleStartGame() ([]genericEvent, error) {
	r.tvOverlay = "none"
	r.stopBriefing()
	r.matchRecorded = false
	if r.activeGameID == games.GameDeadDrop && r.dd != nil {
		evs, err := r.dd.StartGame()
		if err == nil && r.dd.Phase == deaddrop.PhaseIntro {
			r.startBriefingFor(games.GameDeadDrop)
		}
		return fromDDEvents(evs), err
	}
	if r.activeGameID == games.GameSecretAI && r.sa != nil {
		evs, err := r.sa.StartGame()
		if err == nil && r.sa.Phase == secretai.PhaseIntro {
			r.startBriefingFor(games.GameSecretAI)
		}
		return fromSAEvents(evs), err
	}
	if r.activeGameID == games.GameSpectrum && r.sp != nil {
		evs, err := r.sp.StartGame()
		if err == nil && r.sp.Phase == spectrum.PhaseIntro {
			r.startBriefingFor(games.GameSpectrum)
		}
		return fromSPEvents(evs), err
	}
	if r.activeGameID == games.GameCipherGrid && r.cg != nil {
		evs, err := r.cg.StartGame()
		if err == nil && r.cg.Phase == ciphergrid.PhaseIntro {
			r.startBriefingFor(games.GameCipherGrid)
		}
		return fromCGEvents(evs), err
	}
	if r.activeGameID == games.GameWiretap && r.wt != nil {
		evs, err := r.wt.StartGame()
		if err == nil && r.wt.Phase == wiretap.PhaseIntro {
			r.startBriefingFor(games.GameWiretap)
		}
		return fromWTEvents(evs), err
	}
	if r.activeGameID == games.GameRowSix && r.rs != nil {
		evs, err := r.rs.StartGame()
		if err == nil && r.rs.Phase == rowsix.PhaseIntro {
			r.startBriefingFor(games.GameRowSix)
		}
		return fromRSEvents(evs), err
	}
	if r.activeGameID == games.GameXLine && r.xl != nil {
		evs, err := r.xl.StartGame()
		if err == nil && r.xl.Phase == xline.PhaseIntro {
			r.startBriefingFor(games.GameXLine)
		}
		return fromXLEvents(evs), err
	}
	if r.activeGameID == games.GameCancelHearts && r.ch != nil {
		evs, err := r.ch.StartGame()
		if err == nil && r.ch.Phase == cancelhearts.PhaseIntro {
			r.startBriefingFor(games.GameCancelHearts)
		}
		return fromCHEvents(evs), err
	}
	if r.activeGameID == games.GameLastClue && r.lc != nil {
		evs, err := r.lc.StartGame()
		if err == nil && r.lc.Phase == lastclue.PhaseIntro {
			r.startBriefingFor(games.GameLastClue)
		}
		return fromLCEvents(evs), err
	}
	if r.activeGameID == games.GameMidnightSwap && r.ms != nil {
		evs, err := r.ms.StartGame()
		if err == nil && r.ms.Phase == midnightswap.PhaseIntro {
			r.startBriefingFor(games.GameMidnightSwap)
		}
		return fromMSEvents(evs), err
	}
	if r.activeGameID == games.GameHighStakes && r.hs != nil {
		err := r.hs.Start(time.Now())
		if err == nil && r.hs.Phase == highstakes.PhaseIntro {
			r.startBriefingFor(games.GameHighStakes)
		}
		return nil, err
	}
	return nil, errors.New("select a game first")
}

func (r *Room) handleAdvanceIntro() ([]genericEvent, error) {
	if r.activeGameID == games.GameDeadDrop && r.dd != nil {
		evs, err := r.dd.AdvanceIntro()
		if err == nil && r.dd.Phase != deaddrop.PhaseIntro {
			r.stopBriefing()
		}
		return fromDDEvents(evs), err
	}
	if r.activeGameID == games.GameSecretAI && r.sa != nil {
		evs, err := r.sa.AdvanceIntro()
		if err == nil && r.sa.Phase != secretai.PhaseIntro {
			r.stopBriefing()
		}
		return fromSAEvents(evs), err
	}
	if r.activeGameID == games.GameSpectrum && r.sp != nil {
		evs, err := r.sp.AdvanceIntro()
		if err == nil && r.sp.Phase != spectrum.PhaseIntro {
			r.stopBriefing()
		}
		return fromSPEvents(evs), err
	}
	if r.activeGameID == games.GameCipherGrid && r.cg != nil {
		evs, err := r.cg.AdvanceIntro()
		if err == nil && r.cg.Phase != ciphergrid.PhaseIntro {
			r.stopBriefing()
		}
		return fromCGEvents(evs), err
	}
	if r.activeGameID == games.GameWiretap && r.wt != nil {
		evs, err := r.wt.AdvanceIntro()
		if err == nil && r.wt.Phase != wiretap.PhaseIntro {
			r.stopBriefing()
		}
		return fromWTEvents(evs), err
	}
	if r.activeGameID == games.GameRowSix && r.rs != nil {
		evs, err := r.rs.AdvanceIntro()
		if err == nil && r.rs.Phase != rowsix.PhaseIntro {
			r.stopBriefing()
		}
		return fromRSEvents(evs), err
	}
	if r.activeGameID == games.GameXLine && r.xl != nil {
		evs, err := r.xl.AdvanceIntro()
		if err == nil && r.xl.Phase != xline.PhaseIntro {
			r.stopBriefing()
		}
		return fromXLEvents(evs), err
	}
	if r.activeGameID == games.GameCancelHearts && r.ch != nil {
		evs, err := r.ch.AdvanceIntro()
		if err == nil && r.ch.Phase != cancelhearts.PhaseIntro {
			r.stopBriefing()
		}
		return fromCHEvents(evs), err
	}
	if r.activeGameID == games.GameLastClue && r.lc != nil {
		evs, err := r.lc.AdvanceIntro()
		if err == nil && r.lc.Phase != lastclue.PhaseIntro {
			r.stopBriefing()
		}
		return fromLCEvents(evs), err
	}
	if r.activeGameID == games.GameMidnightSwap && r.ms != nil {
		evs, err := r.ms.AdvanceIntro()
		if err == nil && r.ms.Phase != midnightswap.PhaseIntro {
			r.stopBriefing()
		}
		return fromMSEvents(evs), err
	}
	if r.activeGameID == games.GameHighStakes && r.hs != nil {
		err := r.hs.AdvanceIntro(time.Now())
		if err == nil && r.hs.Phase != highstakes.PhaseIntro {
			r.stopBriefing()
		}
		return nil, err
	}
	return nil, errors.New("no active game intro")
}

func (r *Room) handleSkipIntro() ([]genericEvent, error) {
	if r.activeGameID == games.GameDeadDrop && r.dd != nil {
		evs, err := r.dd.SkipIntro()
		if err == nil {
			r.stopBriefing()
		}
		return fromDDEvents(evs), err
	}
	if r.activeGameID == games.GameSecretAI && r.sa != nil {
		evs, err := r.sa.SkipIntro()
		if err == nil {
			r.stopBriefing()
		}
		return fromSAEvents(evs), err
	}
	if r.activeGameID == games.GameSpectrum && r.sp != nil {
		evs, err := r.sp.SkipIntro()
		if err == nil {
			r.stopBriefing()
		}
		return fromSPEvents(evs), err
	}
	if r.activeGameID == games.GameCipherGrid && r.cg != nil {
		evs, err := r.cg.SkipIntro()
		if err == nil {
			r.stopBriefing()
		}
		return fromCGEvents(evs), err
	}
	if r.activeGameID == games.GameWiretap && r.wt != nil {
		evs, err := r.wt.SkipIntro()
		if err == nil {
			r.stopBriefing()
		}
		return fromWTEvents(evs), err
	}
	if r.activeGameID == games.GameRowSix && r.rs != nil {
		evs, err := r.rs.SkipIntro()
		if err == nil {
			r.stopBriefing()
		}
		return fromRSEvents(evs), err
	}
	if r.activeGameID == games.GameXLine && r.xl != nil {
		evs, err := r.xl.SkipIntro()
		if err == nil {
			r.stopBriefing()
		}
		return fromXLEvents(evs), err
	}
	if r.activeGameID == games.GameCancelHearts && r.ch != nil {
		evs, err := r.ch.SkipIntro()
		if err == nil {
			r.stopBriefing()
		}
		return fromCHEvents(evs), err
	}
	if r.activeGameID == games.GameLastClue && r.lc != nil {
		evs, err := r.lc.SkipIntro()
		if err == nil {
			r.stopBriefing()
		}
		return fromLCEvents(evs), err
	}
	if r.activeGameID == games.GameMidnightSwap && r.ms != nil {
		evs, err := r.ms.SkipIntro()
		if err == nil {
			r.stopBriefing()
		}
		return fromMSEvents(evs), err
	}
	if r.activeGameID == games.GameHighStakes && r.hs != nil {
		err := r.hs.SkipIntro(time.Now())
		if err == nil {
			r.stopBriefing()
		}
		return nil, err
	}
	return nil, errors.New("no active game intro")
}

func (r *Room) handlePause(paused bool) ([]genericEvent, error) {
	if r.activeGameID == games.GameDeadDrop && r.dd != nil {
		evs, err := r.dd.SetPaused(paused)
		return fromDDEvents(evs), err
	}
	if r.activeGameID == games.GameSecretAI && r.sa != nil {
		evs, err := r.sa.SetPaused(paused)
		return fromSAEvents(evs), err
	}
	if r.activeGameID == games.GameSpectrum && r.sp != nil {
		evs, err := r.sp.SetPaused(paused)
		return fromSPEvents(evs), err
	}
	if r.activeGameID == games.GameCipherGrid && r.cg != nil {
		evs, err := r.cg.SetPaused(paused)
		return fromCGEvents(evs), err
	}
	if r.activeGameID == games.GameWiretap && r.wt != nil {
		evs, err := r.wt.SetPaused(paused)
		return fromWTEvents(evs), err
	}
	if r.activeGameID == games.GameRowSix && r.rs != nil {
		evs, err := r.rs.SetPaused(paused)
		return fromRSEvents(evs), err
	}
	if r.activeGameID == games.GameXLine && r.xl != nil {
		evs, err := r.xl.SetPaused(paused)
		return fromXLEvents(evs), err
	}
	if r.activeGameID == games.GameCancelHearts && r.ch != nil {
		evs, err := r.ch.SetPaused(paused)
		return fromCHEvents(evs), err
	}
	if r.activeGameID == games.GameLastClue && r.lc != nil {
		evs, err := r.lc.SetPaused(paused)
		return fromLCEvents(evs), err
	}
	if r.activeGameID == games.GameMidnightSwap && r.ms != nil {
		evs, err := r.ms.SetPaused(paused)
		return fromMSEvents(evs), err
	}
	if r.activeGameID == games.GameHighStakes && r.hs != nil {
		if paused {
			return nil, r.hs.Pause(time.Now())
		}
		return nil, r.hs.Resume(time.Now())
	}
	return nil, errors.New("no active match to pause")
}

func (r *Room) handlePlayAgain(keepSeats bool) ([]genericEvent, error) {
	r.matchRecorded = false
	r.tvOverlay = "none"
	r.stopBriefing()
	if r.activeGameID == games.GameDeadDrop && r.dd != nil {
		evs, err := r.dd.PlayAgain(keepSeats)
		if err == nil && !keepSeats {
			r.syncPartyOrderFromDD()
		}
		return fromDDEvents(evs), err
	}
	if r.activeGameID == games.GameSecretAI && r.sa != nil {
		evs, err := r.sa.PlayAgain(keepSeats)
		if err == nil && !keepSeats {
			r.syncPartyOrderFromSA()
		}
		return fromSAEvents(evs), err
	}
	if r.activeGameID == games.GameSpectrum && r.sp != nil {
		evs, err := r.sp.PlayAgain(keepSeats)
		return fromSPEvents(evs), err
	}
	if r.activeGameID == games.GameCipherGrid && r.cg != nil {
		evs, err := r.cg.PlayAgain(keepSeats)
		return fromCGEvents(evs), err
	}
	if r.activeGameID == games.GameWiretap && r.wt != nil {
		evs, err := r.wt.PlayAgain(keepSeats)
		return fromWTEvents(evs), err
	}
	if r.activeGameID == games.GameRowSix && r.rs != nil {
		evs, err := r.rs.PlayAgain(keepSeats)
		return fromRSEvents(evs), err
	}
	if r.activeGameID == games.GameXLine && r.xl != nil {
		evs, err := r.xl.PlayAgain(keepSeats)
		return fromXLEvents(evs), err
	}
	if r.activeGameID == games.GameCancelHearts && r.ch != nil {
		evs, err := r.ch.PlayAgain(keepSeats)
		return fromCHEvents(evs), err
	}
	if r.activeGameID == games.GameLastClue && r.lc != nil {
		evs, err := r.lc.PlayAgain(keepSeats)
		return fromLCEvents(evs), err
	}
	if r.activeGameID == games.GameMidnightSwap && r.ms != nil {
		evs, err := r.ms.PlayAgain(keepSeats)
		return fromMSEvents(evs), err
	}
	if r.activeGameID == games.GameHighStakes && r.hs != nil {
		r.hs.ResetToLobby()
		r.syncHSRoster()
		return nil, nil
	}
	return nil, errors.New("no active game")
}

func (r *Room) syncPartyOrderFromDD() {
	if r.dd == nil {
		return
	}
	byID := make(map[string]*partyPlayer, len(r.players))
	for _, p := range r.players {
		byID[p.ID] = p
	}
	out := make([]*partyPlayer, 0, len(r.dd.Players))
	for i, dp := range r.dd.Players {
		if pp, ok := byID[dp.ID]; ok {
			pp.Seat = i
			out = append(out, pp)
		}
	}
	if len(out) == len(r.players) {
		r.players = out
	}
}

func (r *Room) syncPartyOrderFromSA() {
	if r.sa == nil {
		return
	}
	byID := make(map[string]*partyPlayer, len(r.players))
	for _, p := range r.players {
		byID[p.ID] = p
	}
	out := make([]*partyPlayer, 0, len(r.sa.Players))
	for i, sp := range r.sa.Players {
		if pp, ok := byID[sp.ID]; ok {
			pp.Seat = i
			out = append(out, pp)
		}
	}
	if len(out) == len(r.players) {
		r.players = out
	}
}

// maybeRecordStats automatically persists completed Dead Drop and Secret AI
// matches into the Hall of Fame Store exactly once per finished match.
func (r *Room) maybeRecordStats() {
	if r.statsStore == nil || r.matchRecorded {
		return
	}
	if r.activeGameID == games.GameDeadDrop && r.dd != nil && r.dd.Phase == deaddrop.PhaseGameOver {
		r.matchRecorded = true
		winSet := make(map[string]bool)
		var winnerNames []string
		for _, wid := range r.dd.WinnerIDs {
			winSet[wid] = true
		}
		// Count per-player badges from match round history.
		moleEscapes := make(map[string]int)
		targetDecodes := make(map[string]int)
		for _, h := range r.dd.History {
			if h.Outcome == deaddrop.OutcomeMoleEscapedUndetected || h.Outcome == deaddrop.OutcomeMoleEscapedDecoded {
				moleEscapes[h.MoleID]++
			}
			if h.Outcome == deaddrop.OutcomeMoleDecodedTarget || h.Outcome == deaddrop.OutcomeMoleEscapedDecoded {
				targetDecodes[h.MoleID]++
			}
		}
		var results []stats.PlayerResult
		for _, p := range r.dd.Players {
			won := winSet[p.ID]
			if won {
				winnerNames = append(winnerNames, p.Name)
			}
			extras := map[string]int{}
			if moleEscapes[p.ID] > 0 {
				extras["mole_escapes"] = moleEscapes[p.ID]
			}
			if targetDecodes[p.ID] > 0 {
				extras["target_decodes"] = targetDecodes[p.ID]
			}
			results = append(results, stats.PlayerResult{
				Name:   p.Name,
				Won:    won,
				Score:  p.Score,
				Extras: extras,
			})
		}
		_ = r.statsStore.RecordMatch(stats.MatchRecord{
			ID:         fmt.Sprintf("dd-%d", time.Now().UnixNano()),
			GameID:     games.GameDeadDrop,
			GameTitle:  "DEAD DROP",
			FinishedAt: time.Now().UTC(),
			Winners:    winnerNames,
			Summary:    fmt.Sprintf("%s won in %d rounds", strings.Join(winnerNames, " & "), len(r.dd.History)),
			Players:    results,
		})
	}

	if r.activeGameID == games.GameSecretAI && r.sa != nil && r.sa.Phase == secretai.PhaseGameOver {
		r.matchRecorded = true
		var winnerNames []string
		var results []stats.PlayerResult
		for _, p := range r.sa.Players {
			won := (r.sa.Winner == secretai.WinnerHumans && p.Role == secretai.RoleHuman) ||
				(r.sa.Winner == secretai.WinnerSynthetic && p.Role != secretai.RoleHuman)
			if won {
				winnerNames = append(winnerNames, p.Name)
			}
			extras := map[string]int{}
			if won {
				switch p.Role {
				case secretai.RoleHuman:
					extras["human_wins"] = 1
				case secretai.RoleSynthetic:
					extras["synthetic_wins"] = 1
				case secretai.RoleSecretAI:
					extras["secret_ai_wins"] = 1
				}
			}
			results = append(results, stats.PlayerResult{
				Name:   p.Name,
				Won:    won,
				Role:   string(p.Role),
				Extras: extras,
			})
		}
		summary := fmt.Sprintf("%s won (%s)", strings.ToUpper(string(r.sa.Winner)), strings.ReplaceAll(string(r.sa.WinReason), "_", " "))
		_ = r.statsStore.RecordMatch(stats.MatchRecord{
			ID:         fmt.Sprintf("sa-%d", time.Now().UnixNano()),
			GameID:     games.GameSecretAI,
			GameTitle:  "SECRET AI",
			FinishedAt: time.Now().UTC(),
			Winners:    winnerNames,
			Summary:    summary,
			Players:    results,
		})
	}

	if r.activeGameID == games.GameSpectrum && r.sp != nil && r.sp.Phase == spectrum.PhaseGameOver {
		r.matchRecorded = true
		bullseyes := make(map[string]int)
		rivalSnipes := make(map[string]int)
		for _, h := range r.sp.History {
			if h.PointsScored == 4 {
				bullseyes[h.PsychicID]++
			}
			if h.RivalScored > 0 {
				rivalTeam := spectrum.TeamPulse
				if h.ActiveTeam == spectrum.TeamPulse {
					rivalTeam = spectrum.TeamSolar
				}
				for _, pl := range r.sp.Players {
					if pl.Team == rivalTeam {
						rivalSnipes[pl.ID]++
					}
				}
			}
		}
		var winnerNames []string
		var results []stats.PlayerResult
		for _, p := range r.sp.Players {
			won := false
			score := 0
			role := string(p.Team)
			if r.sp.EffectiveMode == spectrum.ModeCoop {
				won = r.sp.CoopWon
				score = r.sp.CoopScore
				role = "coop"
			} else {
				won = p.Team == r.sp.WinnerTeam
				if p.Team == spectrum.TeamSolar {
					score = r.sp.SolarScore
				} else {
					score = r.sp.PulseScore
				}
			}
			if won {
				winnerNames = append(winnerNames, p.Name)
			}
			extras := map[string]int{}
			if bullseyes[p.ID] > 0 {
				extras["bullseyes"] = bullseyes[p.ID]
			}
			if rivalSnipes[p.ID] > 0 {
				extras["rival_snipes"] = rivalSnipes[p.ID]
			}
			results = append(results, stats.PlayerResult{
				Name:   p.Name,
				Won:    won,
				Score:  score,
				Role:   role,
				Extras: extras,
			})
		}
		summary := fmt.Sprintf("Co-op Hive-Mind scored %d pts", r.sp.CoopScore)
		if r.sp.EffectiveMode == spectrum.ModeTeams {
			winLabel := "TEAM SOLAR"
			if r.sp.WinnerTeam == spectrum.TeamPulse {
				winLabel = "TEAM PULSE"
			}
			summary = fmt.Sprintf("%s won %d–%d", winLabel, r.sp.SolarScore, r.sp.PulseScore)
		}
		_ = r.statsStore.RecordMatch(stats.MatchRecord{
			ID:         fmt.Sprintf("sp-%d", time.Now().UnixNano()),
			GameID:     games.GameSpectrum,
			GameTitle:  "SPECTRUM DIAL",
			FinishedAt: time.Now().UTC(),
			Winners:    winnerNames,
			Summary:    summary,
			Players:    results,
		})
	}

	if r.activeGameID == games.GameCipherGrid && r.cg != nil && r.cg.Phase == ciphergrid.PhaseGameOver {
		r.matchRecorded = true
		var winnerNames []string
		var results []stats.PlayerResult
		for _, p := range r.cg.Players {
			won := false
			role := string(p.Role)
			if r.cg.EffectiveMode == ciphergrid.ModeCoop {
				won = r.cg.CoopWon
			} else {
				won = p.Team == r.cg.WinnerTeam
			}
			if won {
				winnerNames = append(winnerNames, p.Name)
			}
			extras := map[string]int{}
			if won && p.Role == ciphergrid.RoleHandler {
				extras["handler_wins"] = 1
			}
			results = append(results, stats.PlayerResult{
				Name:   p.Name,
				Won:    won,
				Role:   role,
				Extras: extras,
			})
		}
		summary := fmt.Sprintf("Co-op Ops (%s)", strings.ReplaceAll(string(r.cg.WinReason), "_", " "))
		if r.cg.EffectiveMode == ciphergrid.ModeTeams {
			winLabel := "CRIMSON CELL"
			if r.cg.WinnerTeam == ciphergrid.TeamCobalt {
				winLabel = "COBALT CELL"
			}
			summary = fmt.Sprintf("%s won (%s)", winLabel, strings.ReplaceAll(string(r.cg.WinReason), "_", " "))
		}
		_ = r.statsStore.RecordMatch(stats.MatchRecord{
			ID:         fmt.Sprintf("cg-%d", time.Now().UnixNano()),
			GameID:     games.GameCipherGrid,
			GameTitle:  "CIPHER GRID",
			FinishedAt: time.Now().UTC(),
			Winners:    winnerNames,
			Summary:    summary,
			Players:    results,
		})
	}

	if r.activeGameID == games.GameWiretap && r.wt != nil && r.wt.Phase == wiretap.PhaseGameOver {
		r.matchRecorded = true
		var winnerNames []string
		var results []stats.PlayerResult
		for _, p := range r.wt.Players {
			won := r.wt.SharedVictory || p.Team == r.wt.WinnerTeam
			if won {
				winnerNames = append(winnerNames, p.Name)
			}
			results = append(results, stats.PlayerResult{
				Name: p.Name,
				Won:  won,
				Role: string(p.Team),
			})
		}
		summary := "Shared Victory"
		if !r.wt.SharedVictory {
			winLabel := "AMBER STATION"
			if r.wt.WinnerTeam == wiretap.TeamEmerald {
				if r.wt.EffectiveMode == wiretap.ModeSolo {
					winLabel = "SOLO WIRETAPPER"
				} else {
					winLabel = "EMERALD STATION"
				}
			}
			summary = fmt.Sprintf("%s won (%s)", winLabel, strings.ReplaceAll(r.wt.WinReason, "_", " "))
		}
		_ = r.statsStore.RecordMatch(stats.MatchRecord{
			ID:         fmt.Sprintf("wt-%d", time.Now().UnixNano()),
			GameID:     games.GameWiretap,
			GameTitle:  "WIRETAP",
			FinishedAt: time.Now().UTC(),
			Winners:    winnerNames,
			Summary:    summary,
			Players:    results,
		})
	}

	if r.activeGameID == games.GameRowSix && r.rs != nil && r.rs.Phase == rowsix.PhaseGameOver {
		r.matchRecorded = true
		winSet := make(map[string]bool)
		for _, id := range r.rs.WinnerIDs {
			winSet[id] = true
		}
		var winnerNames []string
		var results []stats.PlayerResult
		bestBolts := 0
		for _, p := range r.rs.Players {
			won := winSet[p.ID]
			if won {
				winnerNames = append(winnerNames, p.Name)
				bestBolts = p.TotalBolts
			}
			extras := map[string]int{}
			if won && p.TotalBolts == 0 {
				extras["zero_bolt_sweeps"] = 1
			}
			results = append(results, stats.PlayerResult{
				Name:   p.Name,
				Won:    won,
				Score:  p.TotalBolts,
				Extras: extras,
			})
		}
		_ = r.statsStore.RecordMatch(stats.MatchRecord{
			ID:         fmt.Sprintf("rs-%d", time.Now().UnixNano()),
			GameID:     games.GameRowSix,
			GameTitle:  "ROW SIX",
			FinishedAt: time.Now().UTC(),
			Winners:    winnerNames,
			Summary:    fmt.Sprintf("%s won with %d ⚡ across %d hand(s)", strings.Join(winnerNames, " & "), bestBolts, r.rs.HandNumber),
			Players:    results,
		})
	}

	if r.activeGameID == games.GameXLine && r.xl != nil && r.xl.Phase == xline.PhaseGameOver {
		r.matchRecorded = true
		winSet := make(map[string]bool)
		for _, id := range r.xl.WinnerIDs {
			winSet[id] = true
		}
		var winnerNames []string
		var results []stats.PlayerResult
		bestBolts := 0
		for _, p := range r.xl.Players {
			won := winSet[p.ID]
			if won {
				winnerNames = append(winnerNames, p.Name)
				bestBolts = p.TotalBolts
			}
			results = append(results, stats.PlayerResult{
				Name:  p.Name,
				Won:   won,
				Score: p.TotalBolts,
			})
		}
		_ = r.statsStore.RecordMatch(stats.MatchRecord{
			ID:         fmt.Sprintf("xl-%d", time.Now().UnixNano()),
			GameID:     games.GameXLine,
			GameTitle:  "X-LINE",
			FinishedAt: time.Now().UTC(),
			Winners:    winnerNames,
			Summary:    fmt.Sprintf("%s won with %d ⚡ across %d round(s)", strings.Join(winnerNames, " & "), bestBolts, r.xl.RoundNumber),
			Players:    results,
		})
	}

	if r.activeGameID == games.GameCancelHearts && r.ch != nil && r.ch.Phase == cancelhearts.PhaseGameOver {
		r.matchRecorded = true
		winSet := make(map[string]bool)
		for _, id := range r.ch.WinnerIDs {
			winSet[id] = true
		}
		moonsByName := make(map[string]int)
		for _, h := range r.ch.History {
			if h.MoonPlayer != "" {
				moonsByName[h.MoonPlayer]++
			}
		}
		var winnerNames []string
		var results []stats.PlayerResult
		bestScore := 0
		for _, p := range r.ch.Players {
			won := winSet[p.ID]
			if won {
				winnerNames = append(winnerNames, p.Name)
				bestScore = p.TotalScore
			}
			extras := map[string]int{}
			if moonsByName[p.Name] > 0 {
				extras["moons_shot"] = moonsByName[p.Name]
			}
			results = append(results, stats.PlayerResult{
				Name:   p.Name,
				Won:    won,
				Score:  p.TotalScore,
				Extras: extras,
			})
		}
		_ = r.statsStore.RecordMatch(stats.MatchRecord{
			ID:         fmt.Sprintf("ch-%d", time.Now().UnixNano()),
			GameID:     games.GameCancelHearts,
			GameTitle:  "CANCELLATION HEARTS",
			FinishedAt: time.Now().UTC(),
			Winners:    winnerNames,
			Summary:    fmt.Sprintf("%s won with %d pts across %d hand(s)", strings.Join(winnerNames, " & "), bestScore, r.ch.HandNumber),
			Players:    results,
		})
	}

	if r.activeGameID == games.GameLastClue && r.lc != nil && r.lc.Phase == lastclue.PhaseGameOver {
		r.matchRecorded = true
		var winnerNames []string
		var results []stats.PlayerResult
		perfect := len(r.lc.Deck) > 0 && r.lc.Score == len(r.lc.Deck)
		for _, p := range r.lc.Players {
			if r.lc.CoopWon {
				winnerNames = append(winnerNames, p.Name)
			}
			extras := map[string]int{}
			if perfect {
				extras["perfect_games"] = 1
			}
			results = append(results, stats.PlayerResult{
				Name:   p.Name,
				Won:    r.lc.CoopWon,
				Score:  r.lc.Score,
				Role:   "coop",
				Extras: extras,
			})
		}
		_ = r.statsStore.RecordMatch(stats.MatchRecord{
			ID:         fmt.Sprintf("lc-%d", time.Now().UnixNano()),
			GameID:     games.GameLastClue,
			GameTitle:  "LAST CLUE STANDING",
			FinishedAt: time.Now().UTC(),
			Winners:    winnerNames,
			Summary:    fmt.Sprintf("Co-op Team scored %d/%d (%s)", r.lc.Score, len(r.lc.Deck), r.lc.RatingTitle),
			Players:    results,
		})
	}

	if r.activeGameID == games.GameMidnightSwap && r.ms != nil && r.ms.Phase == midnightswap.PhaseReveal {
		r.matchRecorded = true
		winSet := make(map[string]bool, len(r.ms.WinnerIDs))
		for _, id := range r.ms.WinnerIDs {
			winSet[id] = true
		}
		var winnerNames []string
		var results []stats.PlayerResult
		for _, p := range r.ms.Players {
			won := winSet[p.ID]
			if won {
				winnerNames = append(winnerNames, p.Name)
			}
			extras := map[string]int{}
			if won && p.CurrentRole == midnightswap.RoleJester {
				extras["jester_wins"] = 1
			}
			results = append(results, stats.PlayerResult{
				Name:   p.Name,
				Won:    won,
				Role:   string(p.CurrentRole),
				Extras: extras,
			})
		}
		_ = r.statsStore.RecordMatch(stats.MatchRecord{
			ID:         fmt.Sprintf("ms-%d", time.Now().UnixNano()),
			GameID:     games.GameMidnightSwap,
			GameTitle:  "MIDNIGHT SWAP",
			FinishedAt: time.Now().UTC(),
			Winners:    winnerNames,
			Summary:    r.ms.OutcomeTitle,
			Players:    results,
		})
	}

	if r.activeGameID == games.GameHighStakes && r.hs != nil && r.hs.Phase == highstakes.PhaseGameOver {
		r.matchRecorded = true
		winSet := make(map[string]bool, len(r.hs.WinnerIDs))
		for _, id := range r.hs.WinnerIDs {
			winSet[id] = true
		}
		var winnerNames []string
		var results []stats.PlayerResult
		for _, p := range r.hs.Players {
			won := winSet[p.ID]
			if won {
				winnerNames = append(winnerNames, p.Name)
			}
			extras := map[string]int{}
			if p.ClosestGuesses > 0 {
				extras["closest_guesses"] = p.ClosestGuesses
			}
			if p.Bankroll >= 50 {
				extras["high_roller"] = 1
			}
			results = append(results, stats.PlayerResult{
				Name:   p.Name,
				Won:    won,
				Score:  p.Bankroll,
				Extras: extras,
			})
		}
		_ = r.statsStore.RecordMatch(stats.MatchRecord{
			ID:         fmt.Sprintf("hs-%d", time.Now().UnixNano()),
			GameID:     games.GameHighStakes,
			GameTitle:  "HIGH STAKES",
			FinishedAt: time.Now().UTC(),
			Winners:    winnerNames,
			Summary:    r.hs.OutcomeHeadline,
			Players:    results,
		})
	}
}

func (r *Room) buildViewFor(c *clientConn) protocol.PartyView {
	isHost := r.isAuthorizedHost(c)
	pviews := make([]protocol.PartyPlayerView, len(r.players))
	for i, p := range r.players {
		pviews[i] = protocol.PartyPlayerView{
			ID:        p.ID,
			Name:      p.Name,
			Avatar:    p.Avatar,
			Seat:      p.Seat,
			Connected: p.Connected,
			IsHost:    p.ID == r.hostPlayerID,
		}
	}

	view := protocol.PartyView{
		Version:        protocol.AppVersion,
		BootID:         protocol.BootID,
		Upgrade:        r.upgrade,
		RoomCode:       r.Code,
		ActiveGameID:   r.activeGameID,
		FocusedGameID:  r.focusedGameID,
		Filter:         r.filter,
		TVOverlay:      r.tvOverlay,
		LeaderboardTab: r.leaderboardTab,
		AudioMuted:     r.audioMuted,
		AudioVolume:    r.audioVolume,
		HostPlayerID:   r.hostPlayerID,
		Players:        pviews,
		Games:          games.Catalog(),
		SelfPlayerID:   c.playerID,
		SelfIsHost:     c.role == protocol.ViewerPlayer && c.playerID != "" && c.playerID == r.hostPlayerID,
	}

	if r.briefing != nil {
		cp := r.snapshotBriefing(time.Now())
		view.Briefing = &cp
	}

	if isHost && r.activeTakeover != nil {
		cp := *r.activeTakeover
		view.ActiveTakeover = &cp
	}

	// Include live Hall of Fame snapshot on Home screen or when Hall of Fame overlay is open.
	if r.statsStore != nil && (r.activeGameID == "" || r.tvOverlay == "hall_of_fame") {
		lb := r.statsStore.Leaderboard()
		view.Leaderboard = &lb
	}

	// Include console settings (full for TV & Host Phone Remote; redacted for non-host players).
	if r.settings != nil {
		sv := r.settings.View(isHost)
		view.Settings = &sv
	}

	// Viewer-scoped game projections:
	// SECURITY INVARIANT: Even when a player IS the Party Host, c.role == ViewerPlayer
	// so they ONLY receive their own PrivatePlayerView / SelfView!
	if r.activeGameID == games.GameDeadDrop && r.dd != nil {
		ddRole := deaddrop.ViewerPlayer
		if c.role == protocol.ViewerTV {
			ddRole = deaddrop.ViewerTV
		}
		v := r.dd.Projection(ddRole, c.playerID)
		view.DeadDrop = &v
	} else if r.activeGameID == games.GameSecretAI && r.sa != nil {
		saRole := secretai.ViewerPlayer
		if c.role == protocol.ViewerTV {
			saRole = secretai.ViewerTV
		}
		v := r.sa.Projection(saRole, c.playerID)
		view.SecretAI = &v
	} else if r.activeGameID == games.GameSpectrum && r.sp != nil {
		spRole := spectrum.ViewerPlayer
		if c.role == protocol.ViewerTV {
			spRole = spectrum.ViewerTV
		}
		v := r.sp.Projection(spRole, c.playerID)
		view.Spectrum = &v
	} else if r.activeGameID == games.GameCipherGrid && r.cg != nil {
		cgRole := ciphergrid.ViewerPlayer
		if c.role == protocol.ViewerTV {
			cgRole = ciphergrid.ViewerTV
		}
		v := r.cg.Projection(cgRole, c.playerID)
		view.CipherGrid = &v
	} else if r.activeGameID == games.GameWiretap && r.wt != nil {
		wtRole := wiretap.ViewerPlayer
		if c.role == protocol.ViewerTV {
			wtRole = wiretap.ViewerTV
		}
		v := r.wt.Projection(wtRole, c.playerID)
		view.Wiretap = &v
	} else if r.activeGameID == games.GameRowSix && r.rs != nil {
		rsRole := rowsix.ViewerPlayer
		if c.role == protocol.ViewerTV {
			rsRole = rowsix.ViewerTV
		}
		v := r.rs.Projection(rsRole, c.playerID)
		view.RowSix = &v
	} else if r.activeGameID == games.GameXLine && r.xl != nil {
		xlRole := xline.ViewerPlayer
		if c.role == protocol.ViewerTV {
			xlRole = xline.ViewerTV
		}
		v := r.xl.Projection(xlRole, c.playerID)
		view.XLine = &v
	} else if r.activeGameID == games.GameCancelHearts && r.ch != nil {
		chRole := cancelhearts.ViewerPlayer
		if c.role == protocol.ViewerTV {
			chRole = cancelhearts.ViewerTV
		}
		v := r.ch.Projection(chRole, c.playerID)
		view.CancelHearts = &v
	} else if r.activeGameID == games.GameLastClue && r.lc != nil {
		lcRole := lastclue.ViewerPlayer
		if c.role == protocol.ViewerTV {
			lcRole = lastclue.ViewerTV
		}
		v := r.lc.Projection(lcRole, c.playerID)
		view.LastClue = &v
	} else if r.activeGameID == games.GameMidnightSwap && r.ms != nil {
		msRole := midnightswap.ViewerPlayer
		if c.role == protocol.ViewerTV {
			msRole = midnightswap.ViewerTV
		}
		v := r.ms.Projection(msRole, c.playerID)
		view.MidnightSwap = &v
	} else if r.activeGameID == games.GameHighStakes && r.hs != nil {
		hsRole := highstakes.ViewerPlayer
		if c.role == protocol.ViewerTV {
			hsRole = highstakes.ViewerTV
		}
		v := r.hs.Projection(hsRole, c.playerID, time.Now())
		view.HighStakes = &v
	}

	return view
}

func (r *Room) syncHSRoster() {
	if r.hs == nil {
		return
	}
	roster := make([]highstakes.RosterPlayer, len(r.players))
	for i, p := range r.players {
		roster[i] = highstakes.RosterPlayer{
			ID:        p.ID,
			Name:      p.Name,
			Avatar:    p.Avatar,
			Seat:      i,
			Connected: p.Connected,
		}
	}
	r.hs.SyncPlayers(roster)
}

func (r *Room) broadcastState() {
	for _, c := range r.clients {
		r.sendStateTo(c)
	}
}

func (r *Room) sendStateTo(c *clientConn) {
	view := r.buildViewFor(c)
	r.sendDirect(c, protocol.ServerEnvelope{
		Type:  "state",
		State: &view,
	})
}

func (r *Room) emitEvent(kind string, data map[string]any) {
	r.eventSeq++
	ev := protocol.SequencedEvent{
		Seq:  r.eventSeq,
		Kind: kind,
		Data: data,
	}
	msg, err := json.Marshal(protocol.ServerEnvelope{
		Type:  "event",
		Event: &ev,
	})
	if err != nil {
		return
	}
	for _, c := range r.clients {
		select {
		case c.out <- msg:
		default:
			_ = c.ws.Close(websocket.StatusPolicyViolation, "slow consumer")
		}
	}
}

func (r *Room) sendError(c *clientConn, id, msg string) {
	okFalse := false
	r.sendDirect(c, protocol.ServerEnvelope{
		Type:  "error",
		ID:    id,
		OK:    &okFalse,
		Error: msg,
	})
}

func (r *Room) sendDirect(c *clientConn, env protocol.ServerEnvelope) {
	raw, err := json.Marshal(env)
	if err != nil {
		return
	}
	select {
	case c.out <- raw:
	default:
		_ = c.ws.Close(websocket.StatusPolicyViolation, "slow consumer")
	}
}

func decodePayload(raw json.RawMessage, dst any) error {
	if len(raw) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		return fmt.Errorf("invalid payload: %w", err)
	}
	return nil
}

func fromDDEvents(evs []deaddrop.Event) []genericEvent {
	out := make([]genericEvent, len(evs))
	for i, e := range evs {
		out[i] = genericEvent{Kind: e.Kind, Data: e.Data}
	}
	return out
}

func fromSAEvents(evs []secretai.Event) []genericEvent {
	out := make([]genericEvent, len(evs))
	for i, e := range evs {
		out[i] = genericEvent{Kind: e.Kind, Data: e.Data}
	}
	return out
}

func fromSPEvents(evs []spectrum.Event) []genericEvent {
	out := make([]genericEvent, len(evs))
	for i, e := range evs {
		out[i] = genericEvent{Kind: e.Kind, Data: e.Data}
	}
	return out
}

func fromCGEvents(evs []ciphergrid.Event) []genericEvent {
	out := make([]genericEvent, len(evs))
	for i, e := range evs {
		out[i] = genericEvent{Kind: e.Kind, Data: e.Data}
	}
	return out
}

func fromWTEvents(evs []wiretap.Event) []genericEvent {
	out := make([]genericEvent, len(evs))
	for i, e := range evs {
		out[i] = genericEvent{Kind: e.Kind, Data: e.Data}
	}
	return out
}

func fromRSEvents(evs []rowsix.Event) []genericEvent {
	out := make([]genericEvent, len(evs))
	for i, e := range evs {
		out[i] = genericEvent{Kind: e.Kind, Data: e.Data}
	}
	return out
}

func fromXLEvents(evs []xline.Event) []genericEvent {
	out := make([]genericEvent, len(evs))
	for i, e := range evs {
		out[i] = genericEvent{Kind: e.Kind, Data: e.Data}
	}
	return out
}

func fromCHEvents(evs []cancelhearts.Event) []genericEvent {
	out := make([]genericEvent, len(evs))
	for i, e := range evs {
		out[i] = genericEvent{Kind: e.Kind, Data: e.Data}
	}
	return out
}

func fromLCEvents(evs []lastclue.Event) []genericEvent {
	out := make([]genericEvent, len(evs))
	for i, e := range evs {
		out[i] = genericEvent{Kind: e.Kind, Data: e.Data}
	}
	return out
}

func fromMSEvents(evs []midnightswap.Event) []genericEvent {
	out := make([]genericEvent, len(evs))
	for i, e := range evs {
		out[i] = genericEvent{Kind: e.Kind, Data: e.Data}
	}
	return out
}

func (r *Room) inVideoIntroPhase() bool {
	switch r.activeGameID {
	case games.GameSecretAI:
		return r.sa != nil && r.sa.Phase == secretai.PhaseIntro
	case games.GameDeadDrop:
		return r.dd != nil && r.dd.Phase == deaddrop.PhaseIntro
	case games.GameSpectrum:
		return r.sp != nil && r.sp.Phase == spectrum.PhaseIntro
	case games.GameCipherGrid:
		return r.cg != nil && r.cg.Phase == ciphergrid.PhaseIntro
	case games.GameWiretap:
		return r.wt != nil && r.wt.Phase == wiretap.PhaseIntro
	case games.GameRowSix:
		return r.rs != nil && r.rs.Phase == rowsix.PhaseIntro
	case games.GameXLine:
		return r.xl != nil && r.xl.Phase == xline.PhaseIntro
	case games.GameCancelHearts:
		return r.ch != nil && r.ch.Phase == cancelhearts.PhaseIntro
	case games.GameLastClue:
		return r.lc != nil && r.lc.Phase == lastclue.PhaseIntro
	case games.GameMidnightSwap:
		return r.ms != nil && r.ms.Phase == midnightswap.PhaseIntro
	case games.GameHighStakes:
		return r.hs != nil && r.hs.Phase == highstakes.PhaseIntro
	}
	return false
}

func (r *Room) startBriefingFor(gameID string) bool {
	meta, ok := games.Find(gameID)
	if !ok || meta.BriefingVideo == "" {
		return false
	}
	r.briefingSeq++
	r.briefing = &protocol.BriefingState{
		GameID:          meta.ID,
		Playing:         true,
		PositionSec:     0,
		DurationSec:     meta.BriefingDurationSec,
		CommandSeq:      r.briefingSeq,
		UpdatedAtUnixMs: time.Now().UnixMilli(),
	}
	return true
}

func (r *Room) stopBriefing() {
	r.briefing = nil
}

func clampBriefingPos(pos, dur float64) float64 {
	if pos < 0 {
		return 0
	}
	if dur > 0 && pos > dur {
		return dur
	}
	return pos
}

func (r *Room) snapshotBriefing(now time.Time) protocol.BriefingState {
	cp := *r.briefing
	if cp.Playing && cp.UpdatedAtUnixMs > 0 {
		elapsed := float64(now.UnixMilli()-cp.UpdatedAtUnixMs) / 1000.0
		if elapsed > 0 {
			cp.PositionSec = clampBriefingPos(cp.PositionSec+elapsed, cp.DurationSec)
		}
	}
	cp.UpdatedAtUnixMs = now.UnixMilli()
	return cp
}

func (r *Room) handleBriefingControl(c *clientConn, p protocol.PartyBriefingControlPayload) ([]genericEvent, error) {
	now := time.Now()
	action := strings.ToLower(strings.TrimSpace(p.Action))

	switch action {
	case "open":
		target := p.GameID
		if target == "" {
			if r.activeGameID != "" {
				target = r.activeGameID
			} else {
				target = r.focusedGameID
			}
		}
		if !r.startBriefingFor(target) {
			return nil, fmt.Errorf("game %q does not have an embedded video briefing", target)
		}
		if !r.inVideoIntroPhase() {
			r.tvOverlay = "briefing"
		}
		return []genericEvent{{Kind: "briefing_updated", Data: map[string]any{"action": "open", "game_id": target}}}, nil

	case "close":
		if r.tvOverlay == "briefing" {
			r.tvOverlay = "none"
		}
		if r.inVideoIntroPhase() {
			return r.handleSkipIntro()
		}
		r.stopBriefing()
		return []genericEvent{{Kind: "briefing_updated", Data: map[string]any{"action": "close"}}}, nil

	case "sync":
		if c.role != protocol.ViewerTV {
			return nil, errors.New("briefing sync is reserved for the TV player")
		}
		if r.briefing == nil {
			return nil, nil
		}
		if p.DurationSec != nil && *p.DurationSec > 0 {
			r.briefing.DurationSec = *p.DurationSec
		}
		if p.PositionSec != nil && *p.PositionSec >= 0 {
			r.briefing.PositionSec = clampBriefingPos(*p.PositionSec, r.briefing.DurationSec)
		}
		if p.Playing != nil {
			r.briefing.Playing = *p.Playing
		}
		r.briefing.UpdatedAtUnixMs = now.UnixMilli()
		return nil, nil

	case "play", "pause", "toggle", "restart", "seek", "seek_delta":
		if r.briefing == nil {
			if r.inVideoIntroPhase() {
				r.startBriefingFor(r.activeGameID)
			} else {
				return nil, errors.New("no video briefing is currently open on TV")
			}
		}
		cur := r.snapshotBriefing(now)
		switch action {
		case "play":
			if cur.DurationSec > 0 && cur.PositionSec >= cur.DurationSec-0.5 {
				cur.PositionSec = 0
			}
			cur.Playing = true
		case "pause":
			cur.Playing = false
		case "toggle":
			if !cur.Playing && cur.DurationSec > 0 && cur.PositionSec >= cur.DurationSec-0.5 {
				cur.PositionSec = 0
			}
			cur.Playing = !cur.Playing
		case "restart":
			cur.PositionSec = 0
			cur.Playing = true
		case "seek":
			if p.PositionSec == nil {
				return nil, errors.New("seek requires position_sec")
			}
			cur.PositionSec = clampBriefingPos(*p.PositionSec, cur.DurationSec)
		case "seek_delta":
			if p.DeltaSec == nil {
				return nil, errors.New("seek_delta requires delta_sec")
			}
			cur.PositionSec = clampBriefingPos(cur.PositionSec+*p.DeltaSec, cur.DurationSec)
		}
		r.briefingSeq++
		cur.CommandSeq = r.briefingSeq
		cur.UpdatedAtUnixMs = now.UnixMilli()
		r.briefing = &cur
		return []genericEvent{{
			Kind: "briefing_updated",
			Data: map[string]any{
				"action":       action,
				"playing":      cur.Playing,
				"position_sec": cur.PositionSec,
			},
		}}, nil

	default:
		return nil, fmt.Errorf("invalid briefing action %q", p.Action)
	}
}

func randHex(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
