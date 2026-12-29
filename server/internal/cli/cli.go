// Package cli implements both the `partybox serve` server command and a
// full-parity CLI client covering 100% of PartyBox's REST & WebSocket API.
package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"partybox/server/internal/games/ciphergrid"
	"partybox/server/internal/games/deaddrop"
	"partybox/server/internal/games/midnightswap"
	"partybox/server/internal/games/spectrum"
	"partybox/server/internal/games/wiretap"
	"partybox/server/internal/protocol"
	"partybox/server/internal/settings"
)

func defaultServerURL() string {
	if v := os.Getenv("PARTYBOX_SERVER"); v != "" {
		return strings.TrimRight(v, "/")
	}
	return "http://127.0.0.1:8080"
}

type commandHandler func(args []string, stdout, stderr io.Writer) int

func registeredHTTPHandlers() map[string]commandHandler {
	return map[string]commandHandler{
		"health":      cmdHealth,
		"version":     cmdVersion,
		"network":     cmdNetwork,
		"games list":  cmdGamesList,
		"leaderboard": cmdLeaderboard,
		"topics list":      cmdTopicsList,
		"spectrum packs":   cmdSpectrumPacks,
		"ciphergrid packs": cmdCipherGridPacks,
		"wiretap packs":    cmdWiretapPacks,
		"lastclue packs":   cmdLastCluePacks,
		"highstakes packs": cmdHighStakesPacks,
		"room create":      cmdRoomCreate,
		"room info":      cmdRoomInfo,
		"room qr":          cmdRoomQR,
		"settings get":     cmdSettingsGet,
		"settings set":     cmdSettingsSet,
		"wifi qr":          cmdWiFiQR,
		"system restart":   cmdSystemRestart,
	}
}

func registeredWSHandlers() map[string]commandHandler {
	return map[string]commandHandler{
		// PartyBox Console Remote commands
		"party focus-game":    cmdPartyFocusGame,
		"party set-filter":    cmdPartySetFilter,
		"party set-overlay":   cmdPartySetOverlay,
		"party set-audio":     cmdPartySetAudio,
		"party select-game":   cmdPartySelectGame,
		"party return-home":   simpleSessionCmd("party.return_home"),
		"party transfer-host":  cmdPartyTransferHost,
		"party reset-stats":    simpleSessionCmd("party.reset_stats"),
		"party set-settings":   cmdPartySetSettings,
		"party briefing":       cmdPartyBriefing,
		"party restart-server": simpleSessionCmd("party.restart_server"),

		// Shared / Active-Game Host commands
		"host set-seat-order":  cmdHostSetSeatOrder,
		"host randomize-seats": simpleSessionCmd("host.randomize_seats"),
		"host set-options":     cmdHostSetOptions,
		"host kick-player":     cmdHostKickPlayer,
		"host create-takeover": cmdHostCreateTakeover,
		"host start-game":      simpleSessionCmd("host.start_game"),
		"host advance-intro":   simpleSessionCmd("host.advance_intro"),
		"host skip-intro":      simpleSessionCmd("host.skip_intro"),
		"host advance-clue":    simpleSessionCmd("host.advance_clue"),
		"host start-vote":      simpleSessionCmd("host.start_vote"),
		"host lock-vote":       simpleSessionCmd("host.lock_vote"),
		"host next-round":      simpleSessionCmd("host.next_round"),
		"host switch-team":     cmdHostSwitchTeam,
		"host balance-teams":   simpleSessionCmd("host.balance_teams"),
		"host lock-dial":       simpleSessionCmd("host.lock_dial"),
		"host bet-side":        betSideSessionCmd("host.bet_side"),
		"host set-handler":     cmdHostSetHandler,
		"host reveal-tile":     tileIndexSessionCmd("host.reveal_tile"),
		"host pass-turn":       simpleSessionCmd("host.pass_turn"),
		"host choose-row":      chooseRowSessionCmd("host.choose_row"),
		"host feed-xrow":       playCardSessionCmd("host.feed_xrow"),
		"host play-card":       playCardSessionCmd("host.play_card"),
		"host lc-approve":      simpleSessionCmd("host.lc_approve_review"),
		"host lc-pass":         simpleSessionCmd("host.lc_pass_guess"),
		"host ms-advance-night": simpleSessionCmd("host.ms_advance_night"),
		"host hs-lock-guesses":  simpleSessionCmd("host.hs_lock_guesses"),
		"host hs-lock-wagers":   simpleSessionCmd("host.hs_lock_wagers"),
		"host pause":            simpleSessionCmd("host.pause"),
		"host resume":          simpleSessionCmd("host.resume"),
		"host play-again":      cmdHostPlayAgain,

		// Shared Player commands
		"player join":           cmdPlayerJoin,
		"player update-profile": cmdPlayerUpdateProfile,

		// Dead Drop Player commands
		"player submit-custom-words": cmdPlayerSubmitCustomWords,
		"player ready-role":          simpleSessionCmd("player.ready_role"),
		"player submit-clue":         cmdPlayerSubmitClue,
		"player ready-vote":          simpleSessionCmd("player.ready_vote"),
		"player cast-vote":           suspectSessionCmd("player.cast_vote"),
		"player break-tie":           suspectSessionCmd("player.break_tie"),
		"player guess-word":          cmdPlayerGuessWord,

		// Secret AI Player commands
		"player ready-boot":        simpleSessionCmd("player.ready_boot"),
		"player nominate":          targetSessionCmd("player.nominate"),
		"player vote":              cmdPlayerVote,
		"player admin-discard":     cardIndexSessionCmd("player.admin_discard"),
		"player architect-enact":   cardIndexSessionCmd("player.architect_enact"),
		"player propose-rollback":  simpleSessionCmd("player.propose_rollback"),
		"player respond-rollback":  cmdPlayerRespondRollback,
		"player turing-test":       targetSessionCmd("player.turing_test"),
		"player priority-override": targetSessionCmd("player.priority_override"),
		"player ack-code-review":   simpleSessionCmd("player.ack_code_review"),
		"player unplug":            targetSessionCmd("player.unplug"),

		// Spectrum Dial Player commands
		"player set-dial":  cmdPlayerSetDial,
		"player lock-dial": simpleSessionCmd("player.lock_dial"),
		"player bet-side":  betSideSessionCmd("player.bet_side"),

		// Cipher Grid Player commands
		"player claim-handler": simpleSessionCmd("player.claim_handler"),
		"player cipher-clue":   cmdPlayerCipherClue,
		"player mark-tile":     tileIndexSessionCmd("player.mark_tile"),
		"player reveal-tile":   tileIndexSessionCmd("player.reveal_tile"),
		"player pass-turn":     simpleSessionCmd("player.pass_turn"),

		// Wiretap Player commands
		"player wiretap-clues":    cmdPlayerWiretapClues,
		"player wiretap-code":     cmdPlayerWiretapCode,
		"player wiretap-tiebreak": cmdPlayerWiretapTiebreak,

		// Row Six (Take 5), X-Line (Take a Number) & Cancellation Hearts Player commands
		"player play-card":  playCardSessionCmd("player.play_card"),
		"player choose-row": chooseRowSessionCmd("player.choose_row"),
		"player feed-xrow":  playCardSessionCmd("player.feed_xrow"),
		"player pass-cards": cmdPlayerPassCards,

		// Last Clue Standing (Just One) Player commands
		"player lc-clues":       cmdPlayerLCClues,
		"player lc-toggle-clue": cmdPlayerLCToggleClue,
		"player lc-approve":     simpleSessionCmd("player.lc_approve_review"),
		"player lc-guess":       cmdPlayerLCGuess,

		// Midnight Swap (One Night) Player commands
		"player ms-ready-night": simpleSessionCmd("player.ms_ready_night"),
		"player ms-night":       cmdPlayerMSNight,
		"player ms-vote":        targetSessionCmd("player.ms_vote"),

		// High Stakes (Wits & Wagers) Player commands
		"player hs-guess":     cmdPlayerHSGuess,
		"player hs-bet":       cmdPlayerHSBet,
		"player hs-lock-bets": simpleSessionCmd("player.hs_lock_bets"),
	}
}

func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		return runServe(nil, stdout, stderr)
	}
	switch args[0] {
	case "help", "-h", "--help":
		printHelp(stdout)
		return 0
	case "--version", "-v":
		fmt.Fprintln(stdout, protocol.AppVersion)
		return 0
	case "serve":
		return runServe(args[1:], stdout, stderr)
	case "session":
		return runSessionSubcmd(args[1:], stdout, stderr)
	case "state":
		return cmdState(args[1:], stdout, stderr)
	case "events":
		return cmdEvents(args[1:], stdout, stderr)
	case "wait":
		return cmdWait(args[1:], stdout, stderr)
	case "send":
		return cmdSend(args[1:], stdout, stderr)
	}

	httpMap := registeredHTTPHandlers()
	wsMap := registeredWSHandlers()

	if len(args) >= 2 {
		key2 := args[0] + " " + args[1]
		if h, ok := httpMap[key2]; ok {
			return h(args[2:], stdout, stderr)
		}
		if h, ok := wsMap[key2]; ok {
			return h(args[2:], stdout, stderr)
		}
	}
	if h, ok := httpMap[args[0]]; ok {
		return h(args[1:], stdout, stderr)
	}
	if h, ok := wsMap[args[0]]; ok {
		return h(args[1:], stdout, stderr)
	}

	fmt.Fprintf(stderr, "unknown command: %s (run `partybox help`)\n", strings.Join(args, " "))
	return 2
}

func printHelp(w io.Writer) {
	fmt.Fprintln(w, "PartyBox — Multi-Game Living-Room Console (11 Bundled Games) & Full-Parity CLI")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  partybox [serve flags]             Start PartyBox server & open TV console")
	fmt.Fprintln(w, "  partybox serve [-addr :8080] [-host-ip IP] [-data DIR] [-open=true]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "REST Commands (set PARTYBOX_SERVER or --server):")
	for _, ep := range protocol.AllHTTPEndpoints() {
		fmt.Fprintf(w, "  partybox %-24s %s (%s %s)\n", strings.Join(ep.CLIPath, " "), ep.Description, ep.Method, ep.Pattern)
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Session Commands:")
	fmt.Fprintln(w, "  partybox session open --name ALIAS --code CODE --role tv|player [--token TOK] [--player NAME]")
	fmt.Fprintln(w, "  partybox session list | info --session ALIAS | close --session ALIAS")
	fmt.Fprintln(w, "  partybox state | events [--since SEQ] | wait [--phase PHASE] | send '<json>' --session ALIAS")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "WebSocket Commands (require --session ALIAS; party.* & host.* work from TV OR Host Phone!):")
	for _, cmd := range protocol.AllCommands() {
		fmt.Fprintf(w, "  partybox %-30s %s (%s)\n", strings.Join(cmd.CLIPath, " "), cmd.Description, cmd.WireType)
	}
}

func writeJSONOut(w io.Writer, v any) int {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
	return 0
}

// --- REST commands ---

func doHTTP(method, fullURL string) ([]byte, int, error) {
	req, err := http.NewRequest(method, fullURL, nil)
	if err != nil {
		return nil, 0, err
	}
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	return body, resp.StatusCode, err
}

func parseServerFlag(name string, args []string, stderr io.Writer) (*flag.FlagSet, *string) {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(stderr)
	srv := fs.String("server", defaultServerURL(), "PartyBox server URL")
	return fs, srv
}

func cmdHealth(args []string, stdout, stderr io.Writer) int {
	fs, srv := parseServerFlag("health", args, stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	return proxyGET(*srv+"/healthz", stdout, stderr)
}

func cmdVersion(args []string, stdout, stderr io.Writer) int {
	fs, srv := parseServerFlag("version", args, stderr)
	local := fs.Bool("local", false, "print this binary's compiled calendar version without querying a server")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *local {
		fmt.Fprintln(stdout, protocol.AppVersion)
		return 0
	}
	return proxyGET(*srv+"/api/version", stdout, stderr)
}

func cmdSystemRestart(args []string, stdout, stderr io.Writer) int {
	fs, srv := parseServerFlag("system restart", args, stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	body, code, err := doHTTP(http.MethodPost, strings.TrimRight(*srv, "/")+"/api/system/restart")
	if err != nil {
		fmt.Fprintf(stderr, "system restart: %v\n", err)
		return 1
	}
	if code >= 400 {
		fmt.Fprintf(stderr, "system restart (%d): %s\n", code, string(body))
		return 1
	}
	_, _ = stdout.Write(body)
	return 0
}

func cmdSettingsGet(args []string, stdout, stderr io.Writer) int {
	fs, srv := parseServerFlag("settings get", args, stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	return proxyGET(strings.TrimRight(*srv, "/")+"/api/settings", stdout, stderr)
}

func cmdSettingsSet(args []string, stdout, stderr io.Writer) int {
	fs, srv := parseServerFlag("settings set", args, stderr)
	enabled := fs.Bool("wifi-enabled", true, "enable Guest Wi-Fi QR code")
	ssid := fs.String("wifi-ssid", "", "Wi-Fi network name (SSID)")
	password := fs.String("wifi-password", "", "Wi-Fi password (empty for nopass)")
	security := fs.String("wifi-security", "WPA", "Wi-Fi security type: WPA, WEP, or nopass")
	hidden := fs.Bool("wifi-hidden", false, "mark Wi-Fi network as hidden SSID")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	payload := protocol.PartyUpdateSettingsPayload{
		WiFi: settings.WiFiConfig{
			Enabled:  *enabled,
			SSID:     *ssid,
			Password: *password,
			Security: *security,
			Hidden:   *hidden,
		},
	}
	raw, _ := json.Marshal(payload)
	req, err := http.NewRequest(http.MethodPut, strings.TrimRight(*srv, "/")+"/api/settings", bytes.NewReader(raw))
	if err != nil {
		fmt.Fprintf(stderr, "settings set: %v\n", err)
		return 1
	}
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Fprintf(stderr, "settings set: %v\n", err)
		return 1
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		fmt.Fprintf(stderr, "settings set (%d): %s\n", resp.StatusCode, string(body))
		return 1
	}
	_, _ = stdout.Write(body)
	return 0
}

func cmdWiFiQR(args []string, stdout, stderr io.Writer) int {
	fs, srv := parseServerFlag("wifi qr", args, stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	return proxyGET(strings.TrimRight(*srv, "/")+"/api/wifi/qr.svg", stdout, stderr)
}

func cmdPartySetSettings(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("party set-settings", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	enabled := fs.Bool("wifi-enabled", true, "enable Guest Wi-Fi QR code")
	ssid := fs.String("wifi-ssid", "", "Wi-Fi network name (SSID)")
	password := fs.String("wifi-password", "", "Wi-Fi password (empty for nopass)")
	security := fs.String("wifi-security", "WPA", "Wi-Fi security type: WPA, WEP, or nopass")
	hidden := fs.Bool("wifi-hidden", false, "mark Wi-Fi network as hidden SSID")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	return execSessionCmd(*sess, "party.update_settings", protocol.PartyUpdateSettingsPayload{
		WiFi: settings.WiFiConfig{
			Enabled:  *enabled,
			SSID:     *ssid,
			Password: *password,
			Security: *security,
			Hidden:   *hidden,
		},
	}, stdout, stderr)
}

func cmdNetwork(args []string, stdout, stderr io.Writer) int {
	fs, srv := parseServerFlag("network", args, stderr)
	ip := fs.String("ip", "", "optional IP override query param")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	target := strings.TrimRight(*srv, "/") + "/api/network"
	if *ip != "" {
		target += "?ip=" + url.QueryEscape(*ip)
	}
	return proxyGET(target, stdout, stderr)
}

func cmdGamesList(args []string, stdout, stderr io.Writer) int {
	fs, srv := parseServerFlag("games list", args, stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	return proxyGET(strings.TrimRight(*srv, "/")+"/api/games", stdout, stderr)
}

func cmdLeaderboard(args []string, stdout, stderr io.Writer) int {
	fs, srv := parseServerFlag("leaderboard", args, stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	return proxyGET(strings.TrimRight(*srv, "/")+"/api/leaderboard", stdout, stderr)
}

func cmdTopicsList(args []string, stdout, stderr io.Writer) int {
	fs, srv := parseServerFlag("topics list", args, stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	return proxyGET(strings.TrimRight(*srv, "/")+"/api/topics", stdout, stderr)
}

func cmdSpectrumPacks(args []string, stdout, stderr io.Writer) int {
	fs, srv := parseServerFlag("spectrum packs", args, stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	return proxyGET(strings.TrimRight(*srv, "/")+"/api/spectrum/packs", stdout, stderr)
}

func cmdCipherGridPacks(args []string, stdout, stderr io.Writer) int {
	fs, srv := parseServerFlag("ciphergrid packs", args, stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	return proxyGET(strings.TrimRight(*srv, "/")+"/api/ciphergrid/packs", stdout, stderr)
}

func cmdWiretapPacks(args []string, stdout, stderr io.Writer) int {
	fs, srv := parseServerFlag("wiretap packs", args, stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	return proxyGET(strings.TrimRight(*srv, "/")+"/api/wiretap/packs", stdout, stderr)
}

func cmdLastCluePacks(args []string, stdout, stderr io.Writer) int {
	fs, srv := parseServerFlag("lastclue packs", args, stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	return proxyGET(strings.TrimRight(*srv, "/")+"/api/lastclue/packs", stdout, stderr)
}

func cmdHighStakesPacks(args []string, stdout, stderr io.Writer) int {
	fs, srv := parseServerFlag("highstakes packs", args, stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	return proxyGET(strings.TrimRight(*srv, "/")+"/api/highstakes/packs", stdout, stderr)
}

func cmdRoomCreate(args []string, stdout, stderr io.Writer) int {
	fs, srv := parseServerFlag("room create", args, stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	body, code, err := doHTTP(http.MethodPost, strings.TrimRight(*srv, "/")+"/api/rooms")
	if err != nil {
		fmt.Fprintf(stderr, "room create: %v\n", err)
		return 1
	}
	if code >= 400 {
		fmt.Fprintf(stderr, "room create (%d): %s\n", code, string(body))
		return 1
	}
	_, _ = stdout.Write(body)
	return 0
}

func cmdRoomInfo(args []string, stdout, stderr io.Writer) int {
	fs, srv := parseServerFlag("room info", args, stderr)
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() < 1 {
		fmt.Fprintln(stderr, "usage: partybox room info <room_code>")
		return 2
	}
	code := strings.ToUpper(fs.Arg(0))
	return proxyGET(strings.TrimRight(*srv, "/")+"/api/rooms/"+url.PathEscape(code), stdout, stderr)
}

func cmdRoomQR(args []string, stdout, stderr io.Writer) int {
	fs, srv := parseServerFlag("room qr", args, stderr)
	takeover := fs.String("takeover", "", "optional seat takeover token")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() < 1 {
		fmt.Fprintln(stderr, "usage: partybox room qr <room_code>")
		return 2
	}
	code := strings.ToUpper(fs.Arg(0))
	target := strings.TrimRight(*srv, "/") + "/api/rooms/" + url.PathEscape(code) + "/qr.svg"
	if *takeover != "" {
		target += "?takeover=" + url.QueryEscape(*takeover)
	}
	return proxyGET(target, stdout, stderr)
}

func proxyGET(fullURL string, stdout, stderr io.Writer) int {
	body, code, err := doHTTP(http.MethodGet, fullURL)
	if err != nil {
		fmt.Fprintf(stderr, "GET %s: %v\n", fullURL, err)
		return 1
	}
	if code >= 400 {
		fmt.Fprintf(stderr, "GET %s (%d): %s\n", fullURL, code, string(body))
		return 1
	}
	_, _ = stdout.Write(body)
	return 0
}

// --- Session management commands ---

func runSessionSubcmd(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: partybox session <open|run|list|info|close>")
		return 2
	}
	switch args[0] {
	case "open":
		return cmdSessionOpen(args[1:], stdout, stderr)
	case "run":
		return cmdSessionRun(args[1:], stdout, stderr)
	case "list":
		return cmdSessionList(stdout, stderr)
	case "info":
		return cmdSessionInfo(args[1:], stdout, stderr)
	case "close":
		return cmdSessionClose(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown session subcommand %q\n", args[0])
		return 2
	}
}

func cmdSessionOpen(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("session open", flag.ContinueOnError)
	fs.SetOutput(stderr)
	name := fs.String("name", "", "local alias")
	server := fs.String("server", defaultServerURL(), "server URL")
	code := fs.String("code", "", "room code")
	role := fs.String("role", "player", "tv or player")
	token := fs.String("token", "", "host token (for role=tv)")
	player := fs.String("player", "", "player display name")
	avatar := fs.String("avatar", "", "avatar ID")
	reconnect := fs.String("reconnect", "", "reconnect token")
	takeover := fs.String("takeover", "", "seat takeover token")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *name == "" || *code == "" {
		fmt.Fprintln(stderr, "usage: partybox session open --name ALIAS --code CODE --role tv|player [--token TOK] [--player NAME]")
		return 2
	}

	if err := os.MkdirAll(sessionsDir(), 0o755); err != nil {
		fmt.Fprintf(stderr, "mkdir sessions: %v\n", err)
		return 1
	}
	sock := socketPath(*name)
	_ = os.Remove(sock)

	exe, err := os.Executable()
	if err != nil {
		fmt.Fprintf(stderr, "resolve executable: %v\n", err)
		return 1
	}
	childArgs := []string{"session", "run", "--name", *name, "--server", *server, "--code", *code, "--role", *role}
	if *token != "" {
		childArgs = append(childArgs, "--token", *token)
	}
	if *player != "" {
		childArgs = append(childArgs, "--player", *player)
	}
	if *avatar != "" {
		childArgs = append(childArgs, "--avatar", *avatar)
	}
	if *reconnect != "" {
		childArgs = append(childArgs, "--reconnect", *reconnect)
	}
	if *takeover != "" {
		childArgs = append(childArgs, "--takeover", *takeover)
	}

	cmd := exec.Command(exe, childArgs...)
	cmd.Stdout = nil
	cmd.Stderr = nil
	detachCmd(cmd)
	if err := cmd.Start(); err != nil {
		fmt.Fprintf(stderr, "start session worker: %v\n", err)
		return 1
	}

	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		if info, err := callSession(*name, ipcRequest{Op: "info"}); err == nil {
			return writeJSONOut(stdout, info)
		}
		time.Sleep(50 * time.Millisecond)
	}
	fmt.Fprintf(stderr, "session %q failed to become ready\n", *name)
	return 1
}

func cmdSessionRun(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("session run", flag.ContinueOnError)
	fs.SetOutput(stderr)
	name := fs.String("name", "", "session alias")
	server := fs.String("server", defaultServerURL(), "server URL")
	code := fs.String("code", "", "room code")
	role := fs.String("role", "player", "tv or player")
	token := fs.String("token", "", "host token")
	player := fs.String("player", "", "player name")
	avatar := fs.String("avatar", "", "avatar ID")
	reconnect := fs.String("reconnect", "", "reconnect token")
	takeover := fs.String("takeover", "", "takeover token")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if err := os.MkdirAll(sessionsDir(), 0o755); err != nil {
		return 1
	}
	sock := socketPath(*name)
	_ = os.Remove(sock)

	ctx := context.Background()
	sess, err := Dial(ctx, *name, SessionDialOptions{
		Server:         *server,
		Code:           *code,
		Role:           protocol.ViewerRole(*role),
		HostToken:      *token,
		PlayerName:     *player,
		Avatar:         *avatar,
		ReconnectToken: *reconnect,
		TakeoverToken:  *takeover,
	})
	if err != nil {
		fmt.Fprintf(stderr, "session dial: %v\n", err)
		return 1
	}
	defer sess.Close()

	ln, err := net.Listen("unix", sock)
	if err != nil {
		fmt.Fprintf(stderr, "listen unix: %v\n", err)
		return 1
	}
	defer os.Remove(sock)
	sess.Serve(ctx, ln)
	return 0
}

func cmdSessionList(stdout, stderr io.Writer) int {
	entries, err := os.ReadDir(sessionsDir())
	if err != nil {
		return writeJSONOut(stdout, []any{})
	}
	var active []any
	for _, e := range entries {
		if !strings.HasSuffix(e.Name(), ".sock") {
			continue
		}
		alias := strings.TrimSuffix(e.Name(), ".sock")
		if info, err := callSession(alias, ipcRequest{Op: "info"}); err == nil {
			active = append(active, info)
		} else {
			_ = os.Remove(filepath.Join(sessionsDir(), e.Name()))
		}
	}
	if active == nil {
		active = []any{}
	}
	return writeJSONOut(stdout, active)
}

func cmdSessionInfo(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("session info", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *sess == "" && fs.NArg() > 0 {
		*sess = fs.Arg(0)
	}
	data, err := callSession(*sess, ipcRequest{Op: "info"})
	if err != nil {
		fmt.Fprintf(stderr, "session info: %v\n", err)
		return 1
	}
	return writeJSONOut(stdout, data)
}

func cmdSessionClose(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("session close", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *sess == "" && fs.NArg() > 0 {
		*sess = fs.Arg(0)
	}
	data, err := callSession(*sess, ipcRequest{Op: "close"})
	if err != nil {
		fmt.Fprintf(stderr, "session close: %v\n", err)
		return 1
	}
	return writeJSONOut(stdout, data)
}

func cmdState(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("state", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	data, err := callSession(*sess, ipcRequest{Op: "state"})
	if err != nil {
		fmt.Fprintf(stderr, "state: %v\n", err)
		return 1
	}
	return writeJSONOut(stdout, data)
}

func cmdEvents(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("events", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	since := fs.Uint64("since", 0, "return events with seq > since")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	data, err := callSession(*sess, ipcRequest{Op: "events", Since: *since})
	if err != nil {
		fmt.Fprintf(stderr, "events: %v\n", err)
		return 1
	}
	return writeJSONOut(stdout, data)
}

func cmdWait(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("wait", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	phase := fs.String("phase", "", "target phase to wait for")
	timeout := fs.Duration("timeout", 10*time.Second, "max wait duration")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	data, err := callSession(*sess, ipcRequest{
		Op:        "wait",
		WaitPhase: *phase,
		TimeoutMs: timeout.Milliseconds(),
	})
	if err != nil {
		fmt.Fprintf(stderr, "wait: %v\n", err)
		return 1
	}
	return writeJSONOut(stdout, data)
}

func cmdSend(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("send", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() < 1 {
		fmt.Fprintln(stderr, "usage: partybox send --session ALIAS '{\"type\":\"...\",\"payload\":{...}}'")
		return 2
	}
	var env protocol.ClientEnvelope
	if err := json.Unmarshal([]byte(fs.Arg(0)), &env); err != nil || env.Type == "" {
		fmt.Fprintf(stderr, "invalid command envelope JSON: %v\n", err)
		return 2
	}
	return execSessionCmd(*sess, env.Type, env.Payload, stdout, stderr)
}

// --- WebSocket Command Helpers ---

func execSessionCmd(sessionName, wireType string, payload any, stdout, stderr io.Writer) int {
	var raw json.RawMessage
	switch v := payload.(type) {
	case nil:
	case json.RawMessage:
		raw = v
	default:
		b, err := json.Marshal(v)
		if err != nil {
			fmt.Fprintf(stderr, "%s: %v\n", wireType, err)
			return 1
		}
		raw = b
	}
	data, err := callSession(sessionName, ipcRequest{
		Op:      "cmd",
		CmdType: wireType,
		Payload: raw,
	})
	if err != nil {
		fmt.Fprintf(stderr, "%s: %v\n", wireType, err)
		return 1
	}
	return writeJSONOut(stdout, data)
}

func simpleSessionCmd(wireType string) commandHandler {
	return func(args []string, stdout, stderr io.Writer) int {
		fs := flag.NewFlagSet(wireType, flag.ContinueOnError)
		fs.SetOutput(stderr)
		sess := fs.String("session", "", "session alias")
		if err := fs.Parse(args); err != nil {
			return 2
		}
		return execSessionCmd(*sess, wireType, nil, stdout, stderr)
	}
}

func suspectSessionCmd(wireType string) commandHandler {
	return func(args []string, stdout, stderr io.Writer) int {
		fs := flag.NewFlagSet(wireType, flag.ContinueOnError)
		fs.SetOutput(stderr)
		sess := fs.String("session", "", "session alias")
		if err := fs.Parse(args); err != nil {
			return 2
		}
		if fs.NArg() < 1 {
			fmt.Fprintf(stderr, "usage: partybox %s --session ALIAS <suspect_id>\n", wireType)
			return 2
		}
		return execSessionCmd(*sess, wireType, protocol.PlayerSuspectPayload{SuspectID: fs.Arg(0)}, stdout, stderr)
	}
}

func targetSessionCmd(wireType string) commandHandler {
	return func(args []string, stdout, stderr io.Writer) int {
		fs := flag.NewFlagSet(wireType, flag.ContinueOnError)
		fs.SetOutput(stderr)
		sess := fs.String("session", "", "session alias")
		if err := fs.Parse(args); err != nil {
			return 2
		}
		if fs.NArg() < 1 {
			fmt.Fprintf(stderr, "usage: partybox %s --session ALIAS <target_id>\n", wireType)
			return 2
		}
		return execSessionCmd(*sess, wireType, protocol.PlayerTargetPayload{TargetID: fs.Arg(0)}, stdout, stderr)
	}
}

func cardIndexSessionCmd(wireType string) commandHandler {
	return func(args []string, stdout, stderr io.Writer) int {
		fs := flag.NewFlagSet(wireType, flag.ContinueOnError)
		fs.SetOutput(stderr)
		sess := fs.String("session", "", "session alias")
		if err := fs.Parse(args); err != nil {
			return 2
		}
		if fs.NArg() < 1 {
			fmt.Fprintf(stderr, "usage: partybox %s --session ALIAS <card_index>\n", wireType)
			return 2
		}
		idx, err := strconv.Atoi(fs.Arg(0))
		if err != nil {
			fmt.Fprintf(stderr, "invalid card_index: %v\n", err)
			return 2
		}
		return execSessionCmd(*sess, wireType, protocol.PlayerCardIndexPayload{CardIndex: idx}, stdout, stderr)
	}
}

// --- Party Console Remote Handlers ---

func cmdPartyFocusGame(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("party focus-game", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() < 1 {
		fmt.Fprintln(stderr, "usage: partybox party focus-game --session ALIAS <game_id>")
		return 2
	}
	return execSessionCmd(*sess, "party.focus_game", protocol.PartyFocusGamePayload{GameID: fs.Arg(0)}, stdout, stderr)
}

func cmdPartySetFilter(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("party set-filter", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() < 1 {
		fmt.Fprintln(stderr, "usage: partybox party set-filter --session ALIAS <all|fits_group|quick|deduction|word>")
		return 2
	}
	return execSessionCmd(*sess, "party.set_filter", protocol.PartySetFilterPayload{Filter: fs.Arg(0)}, stdout, stderr)
}

func cmdPartySetOverlay(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("party set-overlay", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	tab := fs.String("tab", "", "optional leaderboard tab (overall|deaddrop|secretai|recent)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	overlay := "none"
	if fs.NArg() > 0 {
		overlay = fs.Arg(0)
	}
	return execSessionCmd(*sess, "party.set_tv_overlay", protocol.PartySetTVOverlayPayload{
		Overlay:        overlay,
		LeaderboardTab: *tab,
	}, stdout, stderr)
}

func cmdPartySetAudio(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("party set-audio", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	muted := fs.String("muted", "", "true or false")
	volume := fs.Int("volume", -1, "0..100")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	var p protocol.PartySetAudioPayload
	if *muted != "" {
		b := strings.EqualFold(*muted, "true")
		p.Muted = &b
	}
	if *volume >= 0 {
		v := *volume
		p.Volume = &v
	}
	return execSessionCmd(*sess, "party.set_audio", p, stdout, stderr)
}

func cmdPartyBriefing(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("party briefing", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	action := fs.String("action", "toggle", "open|close|play|pause|toggle|restart|seek|seek_delta|sync")
	gameID := fs.String("game", "", "optional game ID (defaults to active/focused game)")
	position := fs.Float64("position", -1, "target timestamp in seconds (for seek/sync)")
	delta := fs.Float64("delta", 0, "relative seek offset in seconds (for seek_delta, e.g. -15 or 15)")
	duration := fs.Float64("duration", -1, "video duration in seconds (for sync)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	p := protocol.PartyBriefingControlPayload{
		Action: *action,
		GameID: *gameID,
	}
	if *position >= 0 {
		v := *position
		p.PositionSec = &v
	}
	if *delta != 0 {
		v := *delta
		p.DeltaSec = &v
	}
	if *duration > 0 {
		v := *duration
		p.DurationSec = &v
	}
	return execSessionCmd(*sess, "party.briefing_control", p, stdout, stderr)
}

func cmdPartySelectGame(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("party select-game", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() < 1 {
		fmt.Fprintln(stderr, "usage: partybox party select-game --session ALIAS <deaddrop|secretai>")
		return 2
	}
	return execSessionCmd(*sess, "party.select_game", protocol.PartySelectGamePayload{GameID: fs.Arg(0)}, stdout, stderr)
}

func cmdPartyTransferHost(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("party transfer-host", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() < 1 {
		fmt.Fprintln(stderr, "usage: partybox party transfer-host --session ALIAS <player_id>")
		return 2
	}
	return execSessionCmd(*sess, "party.transfer_host", protocol.PartyTransferHostPayload{PlayerID: fs.Arg(0)}, stdout, stderr)
}

// --- Active-Game Host Handlers ---

func cmdHostSetSeatOrder(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("host set-seat-order", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() < 1 {
		fmt.Fprintln(stderr, "usage: partybox host set-seat-order --session ALIAS <player_id...>")
		return 2
	}
	return execSessionCmd(*sess, "host.set_seat_order", protocol.HostSetSeatOrderPayload{PlayerIDs: fs.Args()}, stdout, stderr)
}

func cmdHostSetOptions(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("host set-options", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	clueMode := fs.String("clue-mode", "", "voice or typed")
	voteMode := fs.String("vote-mode", "", "live or blind")
	scoringRules := fs.String("scoring-rules", "", "Dead Drop scoring rules: house or original")
	voteTimer := fs.Int("vote-timer", -1, "live vote countdown seconds")
	targetScore := fs.Int("target-score", -1, "Dead Drop target score")
	packs := fs.String("packs", "", "comma-separated topic packs")
	customRound := fs.String("custom-round", "", "true or false")
	strictBlackout := fs.String("strict-blackout", "", "true or false")
	suddenDeath := fs.String("sudden-death", "", "true or false")
	debateTimer := fs.Int("debate-timer", -1, "Dead Drop debate timer seconds")
	skipIntro := fs.String("skip-intro", "", "true or false")
	turnTimer := fs.Int("turn-timer", -1, "Secret AI turn timer seconds")
	allowVoteChange := fs.String("allow-vote-change", "", "Secret AI allow vote change")
	spectrumMode := fs.String("spectrum-mode", "", "Spectrum Dial mode: teams or coop")
	spectrumPacks := fs.String("spectrum-packs", "", "comma-separated Spectrum Dial packs")
	typedClues := fs.String("typed-clues", "", "Spectrum Dial typed clues: true or false")
	catchUpRule := fs.String("catch-up", "", "Spectrum Dial catch-up bonus turn: true or false")
	cipherMode := fs.String("cipher-mode", "", "Cipher Grid mode: teams or coop")
	cipherPacks := fs.String("cipher-packs", "", "comma-separated Cipher Grid word packs")
	wiretapPacks := fs.String("wiretap-packs", "", "comma-separated Wiretap keyword packs")
	targetBolts := fs.Int("target-bolts", -1, "Row Six penalty bolt limit (0=1-hand blitz, 33, 66)")
	tacticalDeck := fs.String("tactical-deck", "", "Row Six tactical deck 1..10N+4 (true or false)")
	totalRounds := fs.Int("total-rounds", -1, "X-Line total rounds (1..4)")
	deckSize := fs.Int("deck-size", -1, "Last Clue Standing deck size (5, 7, 13)")
	lastCluePacks := fs.String("lastclue-packs", "", "comma-separated Last Clue Standing word packs")
	msPreset := fs.String("ms-preset", "", "Midnight Swap role preset (classic, full_moon, twilight)")
	hsPacks := fs.String("hs-packs", "", "comma-separated High Stakes trivia packs (world,science,pop_culture,everyday)")
	hsGuessTimer := fs.Int("hs-guess-timer", -1, "High Stakes guess timer seconds (0, 25, 35, 50)")
	hsWagerTimer := fs.Int("hs-wager-timer", -1, "High Stakes wager timer seconds (0, 30, 45, 60)")
	if err := fs.Parse(args); err != nil {
		return 2
	}

	var p protocol.HostSetOptionsPayload
	if *clueMode != "" {
		cm := deaddrop.ClueMode(*clueMode)
		p.ClueMode = &cm
	}
	if *voteMode != "" {
		vm := deaddrop.VoteMode(*voteMode)
		p.VoteMode = &vm
	}
	if *scoringRules != "" {
		sr := deaddrop.ScoringRules(*scoringRules)
		p.ScoringRules = &sr
	}
	if *voteTimer >= 0 {
		v := *voteTimer
		p.VoteTimerSec = &v
	}
	if *targetScore >= 0 {
		v := *targetScore
		p.TargetScore = &v
	}
	if *packs != "" {
		parts := strings.Split(*packs, ",")
		p.TopicPacks = &parts
	}
	if *customRound != "" {
		b := strings.EqualFold(*customRound, "true")
		p.CustomRound = &b
	}
	if *strictBlackout != "" {
		b := strings.EqualFold(*strictBlackout, "true")
		p.StrictBlackout78p = &b
	}
	if *suddenDeath != "" {
		b := strings.EqualFold(*suddenDeath, "true")
		p.SuddenDeathTies = &b
	}
	if *debateTimer >= 0 {
		v := *debateTimer
		p.DebateTimerSec = &v
	}
	if *skipIntro != "" {
		b := strings.EqualFold(*skipIntro, "true")
		p.SkipIntro = &b
	}
	if *turnTimer >= 0 {
		v := *turnTimer
		p.TurnTimerSec = &v
	}
	if *allowVoteChange != "" {
		b := strings.EqualFold(*allowVoteChange, "true")
		p.AllowVoteChange = &b
	}
	if *spectrumMode != "" {
		m := spectrum.Mode(*spectrumMode)
		p.SpectrumMode = &m
	}
	if *spectrumPacks != "" {
		parts := strings.Split(*spectrumPacks, ",")
		p.SpectrumPacks = &parts
	}
	if *typedClues != "" {
		b := strings.EqualFold(*typedClues, "true")
		p.TypedClues = &b
	}
	if *catchUpRule != "" {
		b := strings.EqualFold(*catchUpRule, "true")
		p.CatchUpRule = &b
	}
	if *cipherMode != "" {
		m := ciphergrid.Mode(*cipherMode)
		p.CipherMode = &m
	}
	if *cipherPacks != "" {
		parts := strings.Split(*cipherPacks, ",")
		p.CipherPacks = &parts
	}
	if *wiretapPacks != "" {
		parts := strings.Split(*wiretapPacks, ",")
		p.WiretapPacks = &parts
	}
	if *targetBolts >= 0 {
		v := *targetBolts
		p.TargetBolts = &v
	}
	if *tacticalDeck != "" {
		b := strings.EqualFold(*tacticalDeck, "true")
		p.TacticalDeck = &b
	}
	if *totalRounds >= 1 {
		v := *totalRounds
		p.TotalRounds = &v
	}
	if *deckSize >= 1 {
		v := *deckSize
		p.DeckSize = &v
	}
	if *lastCluePacks != "" {
		parts := strings.Split(*lastCluePacks, ",")
		p.LastCluePacks = &parts
	}
	if *msPreset != "" {
		pr := midnightswap.Preset(*msPreset)
		p.MSPreset = &pr
	}
	if *hsPacks != "" {
		parts := strings.Split(*hsPacks, ",")
		p.HSPacks = &parts
	}
	if *hsGuessTimer >= 0 {
		v := *hsGuessTimer
		p.HSGuessTimerSec = &v
	}
	if *hsWagerTimer >= 0 {
		v := *hsWagerTimer
		p.HSWagerTimerSec = &v
	}
	return execSessionCmd(*sess, "host.set_options", p, stdout, stderr)
}

func cmdHostSwitchTeam(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("host switch-team", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() < 2 {
		fmt.Fprintln(stderr, "usage: partybox host switch-team --session ALIAS <player_id> <solar|pulse|crimson|cobalt>")
		return 2
	}
	return execSessionCmd(*sess, "host.switch_team", protocol.HostSwitchTeamPayload{
		PlayerID: fs.Arg(0),
		Team:     strings.ToLower(fs.Arg(1)),
	}, stdout, stderr)
}

func cmdHostSetHandler(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("host set-handler", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() < 1 {
		fmt.Fprintln(stderr, "usage: partybox host set-handler --session ALIAS <player_id>")
		return 2
	}
	return execSessionCmd(*sess, "host.set_handler", protocol.HostSetHandlerPayload{PlayerID: fs.Arg(0)}, stdout, stderr)
}

func tileIndexSessionCmd(wireType string) commandHandler {
	return func(args []string, stdout, stderr io.Writer) int {
		fs := flag.NewFlagSet(wireType, flag.ContinueOnError)
		fs.SetOutput(stderr)
		sess := fs.String("session", "", "session alias")
		if err := fs.Parse(args); err != nil {
			return 2
		}
		if fs.NArg() < 1 {
			fmt.Fprintf(stderr, "usage: partybox %s --session ALIAS <tile_index>\n", wireType)
			return 2
		}
		idx, err := strconv.Atoi(fs.Arg(0))
		if err != nil {
			fmt.Fprintf(stderr, "invalid tile_index: %v\n", err)
			return 2
		}
		return execSessionCmd(*sess, wireType, protocol.PlayerTileIndexPayload{TileIndex: idx}, stdout, stderr)
	}
}

func cmdPlayerCipherClue(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("player cipher-clue", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() < 2 {
		fmt.Fprintln(stderr, "usage: partybox player cipher-clue --session ALIAS <word> <1..9|0|-1>")
		return 2
	}
	count, err := strconv.Atoi(fs.Arg(1))
	if err != nil {
		fmt.Fprintf(stderr, "invalid count: %v\n", err)
		return 2
	}
	return execSessionCmd(*sess, "player.cipher_clue", protocol.PlayerCipherCluePayload{
		Word:  fs.Arg(0),
		Count: count,
	}, stdout, stderr)
}

func cmdPlayerWiretapClues(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("player wiretap-clues", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 3 {
		fmt.Fprintln(stderr, "usage: partybox player wiretap-clues --session ALIAS <clue1> <clue2> <clue3>")
		return 2
	}
	return execSessionCmd(*sess, "player.wiretap_clues", protocol.PlayerWiretapCluesPayload{
		Clues: fs.Args(),
	}, stdout, stderr)
}

func cmdPlayerWiretapCode(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("player wiretap-code", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 4 {
		fmt.Fprintln(stderr, "usage: partybox player wiretap-code --session ALIAS <amber|emerald> <d1> <d2> <d3>")
		return 2
	}
	d1, err1 := strconv.Atoi(fs.Arg(1))
	d2, err2 := strconv.Atoi(fs.Arg(2))
	d3, err3 := strconv.Atoi(fs.Arg(3))
	if err1 != nil || err2 != nil || err3 != nil {
		fmt.Fprintln(stderr, "code digits must be integers 1..4")
		return 2
	}
	return execSessionCmd(*sess, "player.wiretap_code", protocol.PlayerWiretapCodePayload{
		TargetTeam: wiretap.Team(strings.ToLower(fs.Arg(0))),
		Code:       []int{d1, d2, d3},
	}, stdout, stderr)
}

func cmdPlayerWiretapTiebreak(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("player wiretap-tiebreak", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 4 {
		fmt.Fprintln(stderr, "usage: partybox player wiretap-tiebreak --session ALIAS <kw1> <kw2> <kw3> <kw4>")
		return 2
	}
	return execSessionCmd(*sess, "player.wiretap_tiebreak", protocol.PlayerWiretapTiebreakPayload{
		Guesses: fs.Args(),
	}, stdout, stderr)
}

func playCardSessionCmd(wireType string) commandHandler {
	return func(args []string, stdout, stderr io.Writer) int {
		fs := flag.NewFlagSet(wireType, flag.ContinueOnError)
		fs.SetOutput(stderr)
		sess := fs.String("session", "", "session alias")
		if err := fs.Parse(args); err != nil {
			return 2
		}
		if fs.NArg() < 1 {
			fmt.Fprintf(stderr, "usage: partybox %s --session ALIAS <card_number>\n", wireType)
			return 2
		}
		num, err := strconv.Atoi(fs.Arg(0))
		if err != nil {
			fmt.Fprintf(stderr, "invalid card_number: %v\n", err)
			return 2
		}
		return execSessionCmd(*sess, wireType, protocol.PlayerPlayCardPayload{CardNumber: num}, stdout, stderr)
	}
}

func chooseRowSessionCmd(wireType string) commandHandler {
	return func(args []string, stdout, stderr io.Writer) int {
		fs := flag.NewFlagSet(wireType, flag.ContinueOnError)
		fs.SetOutput(stderr)
		sess := fs.String("session", "", "session alias")
		if err := fs.Parse(args); err != nil {
			return 2
		}
		if fs.NArg() < 1 {
			fmt.Fprintf(stderr, "usage: partybox %s --session ALIAS <row_index_0_to_3>\n", wireType)
			return 2
		}
		idx, err := strconv.Atoi(fs.Arg(0))
		if err != nil {
			fmt.Fprintf(stderr, "invalid row_index: %v\n", err)
			return 2
		}
		return execSessionCmd(*sess, wireType, protocol.PlayerChooseRowPayload{RowIndex: idx}, stdout, stderr)
	}
}

func betSideSessionCmd(wireType string) commandHandler {
	return func(args []string, stdout, stderr io.Writer) int {
		fs := flag.NewFlagSet(wireType, flag.ContinueOnError)
		fs.SetOutput(stderr)
		sess := fs.String("session", "", "session alias")
		if err := fs.Parse(args); err != nil {
			return 2
		}
		if fs.NArg() < 1 {
			fmt.Fprintf(stderr, "usage: partybox %s --session ALIAS <left|right>\n", wireType)
			return 2
		}
		return execSessionCmd(*sess, wireType, protocol.PlayerBetSidePayload{
			Side: spectrum.BetSide(strings.ToLower(fs.Arg(0))),
		}, stdout, stderr)
	}
}

func cmdPlayerSetDial(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("player set-dial", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() < 1 {
		fmt.Fprintln(stderr, "usage: partybox player set-dial --session ALIAS <0..100>")
		return 2
	}
	pos, err := strconv.ParseFloat(fs.Arg(0), 64)
	if err != nil {
		fmt.Fprintf(stderr, "invalid dial position: %v\n", err)
		return 2
	}
	return execSessionCmd(*sess, "player.set_dial", protocol.PlayerSetDialPayload{Pos: pos}, stdout, stderr)
}

func cmdHostKickPlayer(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("host kick-player", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() < 1 {
		fmt.Fprintln(stderr, "usage: partybox host kick-player --session ALIAS <player_id>")
		return 2
	}
	return execSessionCmd(*sess, "host.kick_player", protocol.HostKickPlayerPayload{PlayerID: fs.Arg(0)}, stdout, stderr)
}

func cmdHostCreateTakeover(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("host create-takeover", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() < 1 {
		fmt.Fprintln(stderr, "usage: partybox host create-takeover --session ALIAS <player_id>")
		return 2
	}
	return execSessionCmd(*sess, "host.create_takeover", protocol.HostCreateTakeoverPayload{PlayerID: fs.Arg(0)}, stdout, stderr)
}

func cmdHostPlayAgain(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("host play-again", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	keepSeats := fs.Bool("keep-seats", true, "keep existing clockwise seating")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	return execSessionCmd(*sess, "host.play_again", protocol.HostPlayAgainPayload{KeepSeats: *keepSeats}, stdout, stderr)
}

// --- Player Handlers ---

func cmdPlayerJoin(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("player join", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	name := fs.String("name", "", "player display name")
	avatar := fs.String("avatar", "", "avatar ID")
	reconnect := fs.String("reconnect", "", "reconnect token")
	takeover := fs.String("takeover", "", "takeover token")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	return execSessionCmd(*sess, "player.join", protocol.PlayerJoinPayload{
		Name:           *name,
		Avatar:         *avatar,
		ReconnectToken: *reconnect,
		TakeoverToken:  *takeover,
	}, stdout, stderr)
}

func cmdPlayerUpdateProfile(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("player update-profile", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	name := fs.String("name", "", "new display name")
	avatar := fs.String("avatar", "", "new avatar ID")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	return execSessionCmd(*sess, "player.update_profile", protocol.PlayerUpdateProfilePayload{
		Name:   *name,
		Avatar: *avatar,
	}, stdout, stderr)
}

func cmdPlayerSubmitCustomWords(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("player submit-custom-words", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	category := fs.String("category", "", "optional custom category title")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	return execSessionCmd(*sess, "player.submit_custom_words", protocol.PlayerSubmitCustomWordsPayload{
		Category: *category,
		Words:    fs.Args(),
	}, stdout, stderr)
}

func cmdPlayerSubmitClue(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("player submit-clue", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	var word string
	if fs.NArg() > 0 {
		word = fs.Arg(0)
	}
	return execSessionCmd(*sess, "player.submit_clue", protocol.PlayerSubmitCluePayload{Word: word}, stdout, stderr)
}

func cmdPlayerGuessWord(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("player guess-word", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	index := fs.Int("index", -1, "grid cell index (0-15)")
	text := fs.String("text", "", "word guess text (7-8p memory recall)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	var p protocol.PlayerGuessWordPayload
	if *index >= 0 {
		v := *index
		p.WordIndex = &v
	}
	if *text != "" {
		p.WordText = *text
	} else if fs.NArg() > 0 {
		p.WordText = strings.Join(fs.Args(), " ")
	}
	return execSessionCmd(*sess, "player.guess_word", p, stdout, stderr)
}

func cmdPlayerVote(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("player vote", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	approve := fs.Bool("approve", false, "vote APPROVE")
	deny := fs.Bool("deny", false, "vote DENY")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *approve == *deny {
		fmt.Fprintln(stderr, "specify exactly one of --approve or --deny")
		return 2
	}
	return execSessionCmd(*sess, "player.vote", protocol.PlayerVotePayload{Approve: *approve}, stdout, stderr)
}

func cmdPlayerRespondRollback(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("player respond-rollback", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	approve := fs.Bool("approve", false, "approve Rollback")
	deny := fs.Bool("deny", false, "refuse Rollback")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *approve == *deny {
		fmt.Fprintln(stderr, "specify exactly one of --approve or --deny")
		return 2
	}
	return execSessionCmd(*sess, "player.respond_rollback", protocol.PlayerRespondRollbackPayload{Approve: *approve}, stdout, stderr)
}

func cmdPlayerPassCards(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("player pass-cards", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 3 {
		fmt.Fprintln(stderr, "usage: partybox player pass-cards --session ALIAS <card_id_1> <card_id_2> <card_id_3>")
		return 2
	}
	ids := make([]int, 3)
	for i := 0; i < 3; i++ {
		v, err := strconv.Atoi(fs.Arg(i))
		if err != nil {
			fmt.Fprintf(stderr, "invalid card_id %q: %v\n", fs.Arg(i), err)
			return 2
		}
		ids[i] = v
	}
	return execSessionCmd(*sess, "player.pass_cards", protocol.PlayerPassCardsPayload{CardIDs: ids}, stdout, stderr)
}

func cmdPlayerLCClues(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("player lc-clues", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() < 1 {
		fmt.Fprintln(stderr, "usage: partybox player lc-clues --session ALIAS <word1> [word2]")
		return 2
	}
	return execSessionCmd(*sess, "player.lc_submit_clues", protocol.PlayerLCCluesPayload{Clues: fs.Args()}, stdout, stderr)
}

func cmdPlayerLCToggleClue(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("player lc-toggle-clue", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() < 1 {
		fmt.Fprintln(stderr, "usage: partybox player lc-toggle-clue --session ALIAS <clue_index>")
		return 2
	}
	idx, err := strconv.Atoi(fs.Arg(0))
	if err != nil {
		fmt.Fprintf(stderr, "invalid clue_index: %v\n", err)
		return 2
	}
	return execSessionCmd(*sess, "player.lc_toggle_clue", protocol.PlayerLCToggleCluePayload{ClueIndex: idx}, stdout, stderr)
}

func cmdPlayerLCGuess(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("player lc-guess", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	pass := fs.Bool("pass", false, "pass safely (0 penalty)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	var guess string
	if fs.NArg() > 0 {
		guess = strings.Join(fs.Args(), " ")
	}
	return execSessionCmd(*sess, "player.lc_guess", protocol.PlayerLCGuessPayload{Guess: guess, Pass: *pass}, stdout, stderr)
}

func cmdPlayerMSNight(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("player ms-night", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	action := fs.String("action", "ack", "ack, peek_player, peek_center, swap_pickpocket, swap_trickster, swap_sleepwalker, skip")
	targets := fs.String("targets", "", "comma-separated target player IDs")
	centers := fs.String("centers", "", "comma-separated center indices (0..2)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	var p protocol.PlayerMSNightActionPayload
	p.Action = *action
	if *targets != "" {
		p.TargetIDs = strings.Split(*targets, ",")
	}
	if *centers != "" {
		for _, tok := range strings.Split(*centers, ",") {
			v, err := strconv.Atoi(strings.TrimSpace(tok))
			if err != nil {
				fmt.Fprintf(stderr, "invalid center index %q: %v\n", tok, err)
				return 2
			}
			p.CenterIndices = append(p.CenterIndices, v)
		}
	}
	return execSessionCmd(*sess, "player.ms_night_action", p, stdout, stderr)
}

func cmdPlayerHSGuess(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("player hs-guess", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	val := fs.Int("value", -1, "non-negative integer guess")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	v := *val
	if v < 0 && fs.NArg() > 0 {
		parsed, err := strconv.Atoi(fs.Arg(0))
		if err != nil {
			fmt.Fprintf(stderr, "invalid guess value %q: %v\n", fs.Arg(0), err)
			return 2
		}
		v = parsed
	}
	if v < 0 {
		fmt.Fprintln(stderr, "usage: partybox player hs-guess --session ALIAS --value <int>")
		return 2
	}
	return execSessionCmd(*sess, "player.hs_submit_guess", protocol.PlayerHSGuessPayload{Value: v}, stdout, stderr)
}

func cmdPlayerHSBet(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("player hs-bet", flag.ContinueOnError)
	fs.SetOutput(stderr)
	sess := fs.String("session", "", "session alias")
	betIdx := fs.Int("bet", 0, "bet token index (0 or 1)")
	slotIdx := fs.Int("slot", 0, "mat slot index (0 = ALL TOO HIGH, 1..K = guess slot, -1 = clear)")
	extra := fs.Int("extra", 0, "optional extra risked bankroll chips")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	return execSessionCmd(*sess, "player.hs_place_bet", protocol.PlayerHSBetPayload{
		BetIndex:   *betIdx,
		SlotIndex:  *slotIdx,
		ExtraChips: *extra,
	}, stdout, stderr)
}
