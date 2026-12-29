// Package transport wires the PartyBox HTTP REST API, WebSocket upgrades,
// QR SVG rendering, Hall of Fame leaderboard, and embedded/static SPA serving.
package transport

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/url"
	"path"
	"strings"

	"github.com/coder/websocket"

	"partybox/server/internal/games"
	"partybox/server/internal/games/ciphergrid"
	"partybox/server/internal/games/highstakes"
	"partybox/server/internal/games/lastclue"
	"partybox/server/internal/games/spectrum"
	"partybox/server/internal/games/wiretap"
	"partybox/server/internal/lobby"
	"partybox/server/internal/netutil"
	"partybox/server/internal/protocol"
	"partybox/server/internal/stats"
	"partybox/server/internal/topics"
)

// ServerConfig supplies runtime network details for QR/URL generation.
type ServerConfig struct {
	Port       int
	OverrideIP string
	ClientFS   fs.FS
	Log        *slog.Logger
}

// NewMux builds the full PartyBox HTTP + WebSocket handler.
func NewMux(mgr *lobby.Manager, st *stats.Store, cfg ServerConfig) http.Handler {
	mux := http.NewServeMux()

	networkInfo := func(r *http.Request, preferredIP string) protocol.NetworkResponse {
		ips := netutil.DetectLANIPs()
		primary := ips[0]
		if cfg.OverrideIP != "" {
			primary = cfg.OverrideIP
		}
		if preferredIP != "" {
			primary = preferredIP
		}
		port := cfg.Port
		baseURL := fmt.Sprintf("http://%s:%d", primary, port)
		if port == 0 && r != nil && r.Host != "" {
			baseURL = "http://" + r.Host
		}
		return protocol.NetworkResponse{
			PrimaryIP:  primary,
			IPs:        ips,
			Port:       port,
			BaseURL:    baseURL,
			OverrideIP: cfg.OverrideIP,
		}
	}

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, protocol.HealthResponse{OK: true})
	})

	mux.HandleFunc("GET /api/version", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, protocol.VersionResponse{
			Version:         protocol.AppVersion,
			ProtocolVersion: protocol.ProtocolVersion,
			BootID:          protocol.BootID,
			Upgrade:         mgr.UpgradeInfo(),
		})
	})

	mux.HandleFunc("POST /api/system/restart", func(w http.ResponseWriter, r *http.Request) {
		if err := mgr.TriggerRestart(); err != nil {
			writeError(w, http.StatusServiceUnavailable, err.Error())
			return
		}
		var newVer string
		if up := mgr.UpgradeInfo(); up != nil {
			newVer = up.NewVersion
		}
		writeJSON(w, http.StatusAccepted, protocol.RestartResponse{
			OK:         true,
			Restarting: true,
			NewVersion: newVer,
		})
	})

	mux.HandleFunc("GET /api/network", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, networkInfo(r, r.URL.Query().Get("ip")))
	})

	mux.HandleFunc("GET /api/games", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, protocol.GamesListResponse{
			Games: games.Catalog(),
		})
	})

	mux.HandleFunc("GET /api/leaderboard", func(w http.ResponseWriter, r *http.Request) {
		if st == nil {
			writeJSON(w, http.StatusOK, stats.LeaderboardResponse{
				Overall:       []stats.LeaderboardEntry{},
				ByGame:        map[string][]stats.LeaderboardEntry{},
				RecentMatches: []stats.MatchRecord{},
			})
			return
		}
		writeJSON(w, http.StatusOK, st.Leaderboard())
	})

	mux.HandleFunc("GET /api/topics", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, protocol.TopicsResponse{
			Packs:      topics.Packs(),
			TotalGrids: len(topics.Catalog()),
		})
	})

	mux.HandleFunc("GET /api/spectrum/packs", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, protocol.SpectrumPacksResponse{
			Packs:      spectrum.Packs(),
			TotalCards: len(spectrum.Catalog()),
		})
	})

	mux.HandleFunc("GET /api/ciphergrid/packs", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, protocol.CipherPacksResponse{
			Packs:      ciphergrid.Packs(),
			TotalWords: ciphergrid.TotalWords(),
		})
	})

	mux.HandleFunc("GET /api/wiretap/packs", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, protocol.WiretapPacksResponse{
			Packs:      wiretap.Packs(),
			TotalWords: wiretap.TotalWords(),
		})
	})

	mux.HandleFunc("GET /api/lastclue/packs", func(w http.ResponseWriter, r *http.Request) {
		packs, total := lastclue.PacksInfo()
		writeJSON(w, http.StatusOK, protocol.LastCluePacksResponse{
			Packs:      packs,
			TotalWords: total,
		})
	})

	mux.HandleFunc("GET /api/highstakes/packs", func(w http.ResponseWriter, r *http.Request) {
		packs := highstakes.AvailablePacks()
		total := len(highstakes.QuestionsForPacks(nil))
		writeJSON(w, http.StatusOK, protocol.HighStakesPacksResponse{
			Packs:          packs,
			TotalQuestions: total,
		})
	})

	mux.HandleFunc("POST /api/rooms", func(w http.ResponseWriter, r *http.Request) {
		rm := mgr.Create()
		netInfo := networkInfo(r, r.URL.Query().Get("ip"))
		writeJSON(w, http.StatusCreated, protocol.CreateRoomResponse{
			RoomCode:  rm.Code,
			HostToken: rm.HostToken,
			JoinURL:   fmt.Sprintf("%s/join/%s", netInfo.BaseURL, rm.Code),
			TVURL:     fmt.Sprintf("%s/tv/%s?token=%s", netInfo.BaseURL, rm.Code, url.QueryEscape(rm.HostToken)),
		})
	})

	mux.HandleFunc("GET /api/rooms/{code}", func(w http.ResponseWriter, r *http.Request) {
		code := strings.ToUpper(r.PathValue("code"))
		rm, ok := mgr.Get(code)
		if !ok {
			writeError(w, http.StatusNotFound, "room not found")
			return
		}
		sum, err := rm.Summary(r.Context())
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		netInfo := networkInfo(r, r.URL.Query().Get("ip"))
		writeJSON(w, http.StatusOK, protocol.RoomInfoResponse{
			RoomCode:     sum.RoomCode,
			ActiveGameID: sum.ActiveGameID,
			Phase:        sum.Phase,
			PlayerCount:  sum.PlayerCount,
			MaxPlayers:   sum.MaxPlayers,
			Joinable:     sum.Joinable,
			JoinURL:      fmt.Sprintf("%s/join/%s", netInfo.BaseURL, sum.RoomCode),
		})
	})

	mux.HandleFunc("GET /api/rooms/{code}/qr.svg", func(w http.ResponseWriter, r *http.Request) {
		code := strings.ToUpper(r.PathValue("code"))
		if _, ok := mgr.Get(code); !ok {
			writeError(w, http.StatusNotFound, "room not found")
			return
		}
		netInfo := networkInfo(r, r.URL.Query().Get("ip"))
		target := fmt.Sprintf("%s/join/%s", netInfo.BaseURL, code)
		if takeover := r.URL.Query().Get("takeover"); takeover != "" {
			target += "?takeover=" + url.QueryEscape(takeover)
		}
		svg, err := netutil.GenerateQRSVG(target)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = io.WriteString(w, svg)
	})

	mux.HandleFunc("GET /api/settings", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, mgr.SettingsStore().View(true))
	})

	mux.HandleFunc("PUT /api/settings", func(w http.ResponseWriter, r *http.Request) {
		var payload protocol.PartyUpdateSettingsPayload
		if err := json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&payload); err != nil {
			writeError(w, http.StatusBadRequest, "invalid settings JSON: "+err.Error())
			return
		}
		updated, err := mgr.SettingsStore().UpdateWiFi(payload.WiFi)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		mgr.BroadcastSettingsUpdated()
		writeJSON(w, http.StatusOK, updated)
	})

	mux.HandleFunc("GET /api/wifi/qr.svg", func(w http.ResponseWriter, r *http.Request) {
		qrPayload, err := mgr.SettingsStore().WiFiQRPayload()
		if err != nil {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		svg, err := netutil.GenerateQRSVG(qrPayload)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		w.Header().Set("Content-Type", "image/svg+xml; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = io.WriteString(w, svg)
	})

	mux.HandleFunc("GET /ws", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		code := strings.ToUpper(q.Get("code"))
		role := protocol.ViewerRole(q.Get("role"))
		if role == "" {
			role = protocol.ViewerPlayer
		}
		if role != protocol.ViewerTV && role != protocol.ViewerPlayer {
			writeError(w, http.StatusBadRequest, "role must be tv or player")
			return
		}
		rm, ok := mgr.Get(code)
		if !ok {
			writeError(w, http.StatusNotFound, "room not found")
			return
		}
		ws, err := websocket.Accept(w, r, &websocket.AcceptOptions{
			InsecureSkipVerify: true,
		})
		if err != nil {
			return
		}
		ws.SetReadLimit(1 << 20)
		if err := rm.ServeConn(r.Context(), ws, role, q.Get("token")); err != nil {
			_ = ws.Close(websocket.StatusPolicyViolation, err.Error())
		}
	})

	if cfg.ClientFS != nil {
		fileServer := http.FileServer(http.FS(cfg.ClientFS))
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			clean := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
			if clean == "" {
				clean = "index.html"
			}
			if f, err := cfg.ClientFS.Open(clean); err == nil {
				_ = f.Close()
				fileServer.ServeHTTP(w, r)
				return
			}
			indexBytes, err := fs.ReadFile(cfg.ClientFS, "index.html")
			if err != nil {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(indexBytes)
		})
	}

	return mux
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
