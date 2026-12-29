package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"

	"partybox/server/internal/protocol"
)

func homeDir() string {
	if v := os.Getenv("PARTYBOX_HOME"); v != "" {
		return v
	}
	if dir, err := os.UserCacheDir(); err == nil && dir != "" {
		return filepath.Join(dir, "partybox")
	}
	return filepath.Join(os.TempDir(), "partybox")
}

func sessionsDir() string {
	return filepath.Join(homeDir(), "sessions")
}

func socketPath(name string) string {
	return filepath.Join(sessionsDir(), name+".sock")
}

// Session holds one live WebSocket connection to a PartyBox room (TV or Phone)
// and exposes a line-delimited JSON control protocol over a local Unix socket.
type Session struct {
	Name      string
	ServerURL string
	RoomCode  string
	Role      protocol.ViewerRole
	HostToken string

	ws     *websocket.Conn
	ctx    context.Context
	cancel context.CancelFunc
	closed chan struct{}

	mu           sync.Mutex
	state        *protocol.PartyView
	events       []protocol.SequencedEvent
	playerID     string
	reconnectTok string
	pending      map[string]chan protocol.ServerEnvelope
	waiters      []chan struct{}
	reqSeq       uint64
}

type SessionDialOptions struct {
	Server         string
	Code           string
	Role           protocol.ViewerRole
	HostToken      string
	PlayerName     string
	Avatar         string
	ReconnectToken string
	TakeoverToken  string
}

func Dial(parent context.Context, name string, opts SessionDialOptions) (*Session, error) {
	if opts.Server == "" {
		opts.Server = defaultServerURL()
	}
	if opts.Code == "" {
		return nil, errors.New("room code is required (--code)")
	}
	if opts.Role == "" {
		opts.Role = protocol.ViewerPlayer
	}

	wsURL, err := buildWSURL(opts.Server, opts.Code, opts.Role, opts.HostToken)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(parent)
	dctx, dcancel := context.WithTimeout(ctx, 10*time.Second)
	ws, _, err := websocket.Dial(dctx, wsURL, nil)
	dcancel()
	if err != nil {
		cancel()
		return nil, err
	}
	ws.SetReadLimit(1 << 20)

	s := &Session{
		Name:      name,
		ServerURL: opts.Server,
		RoomCode:  strings.ToUpper(opts.Code),
		Role:      opts.Role,
		HostToken: opts.HostToken,
		ws:        ws,
		ctx:       ctx,
		cancel:    cancel,
		closed:    make(chan struct{}),
		pending:   make(map[string]chan protocol.ServerEnvelope),
	}
	go s.readLoop()

	if err := s.waitForInitialState(5 * time.Second); err != nil {
		s.Close()
		return nil, err
	}

	if opts.Role == protocol.ViewerPlayer && (opts.PlayerName != "" || opts.ReconnectToken != "" || opts.TakeoverToken != "") {
		resp, err := s.SendCommand(ctx, "player.join", protocol.PlayerJoinPayload{
			Name:           opts.PlayerName,
			Avatar:         opts.Avatar,
			ReconnectToken: opts.ReconnectToken,
			TakeoverToken:  opts.TakeoverToken,
		})
		if err != nil {
			s.Close()
			return nil, err
		}
		if resp.Data != nil {
			s.mu.Lock()
			if pid, ok := resp.Data["player_id"].(string); ok {
				s.playerID = pid
			}
			if tok, ok := resp.Data["reconnect_token"].(string); ok {
				s.reconnectTok = tok
			}
			s.mu.Unlock()
		}
	}

	return s, nil
}

func (s *Session) State() *protocol.PartyView {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state == nil {
		return nil
	}
	cp := *s.state
	return &cp
}

func (s *Session) PlayerID() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.playerID
}

func (s *Session) WaitForPhase(target string, timeout time.Duration) (*protocol.PartyView, error) {
	return s.waitForPhase(target, timeout)
}

func currentPhase(st *protocol.PartyView) string {
	if st == nil {
		return ""
	}
	if st.DeadDrop != nil {
		return string(st.DeadDrop.Phase)
	}
	if st.SecretAI != nil {
		return string(st.SecretAI.Phase)
	}
	if st.Spectrum != nil {
		return string(st.Spectrum.Phase)
	}
	if st.CipherGrid != nil {
		return string(st.CipherGrid.Phase)
	}
	if st.Wiretap != nil {
		return string(st.Wiretap.Phase)
	}
	if st.RowSix != nil {
		return string(st.RowSix.Phase)
	}
	if st.XLine != nil {
		return string(st.XLine.Phase)
	}
	if st.CancelHearts != nil {
		return string(st.CancelHearts.Phase)
	}
	if st.LastClue != nil {
		return string(st.LastClue.Phase)
	}
	if st.MidnightSwap != nil {
		return string(st.MidnightSwap.Phase)
	}
	if st.HighStakes != nil {
		return string(st.HighStakes.Phase)
	}
	return "home"
}

func buildWSURL(serverURL, code string, role protocol.ViewerRole, token string) (string, error) {
	u, err := url.Parse(serverURL)
	if err != nil {
		return "", err
	}
	switch u.Scheme {
	case "http":
		u.Scheme = "ws"
	case "https":
		u.Scheme = "wss"
	case "ws", "wss":
	default:
		u.Scheme = "ws"
	}
	u.Path = "/ws"
	q := u.Query()
	q.Set("code", strings.ToUpper(code))
	q.Set("role", string(role))
	if token != "" {
		q.Set("token", token)
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func (s *Session) Close() {
	s.cancel()
	_ = s.ws.Close(websocket.StatusNormalClosure, "bye")
	<-s.closed
}

func (s *Session) waitForInitialState(timeout time.Duration) error {
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()
	for {
		s.mu.Lock()
		ready := s.state != nil
		var ch chan struct{}
		if !ready {
			ch = make(chan struct{}, 1)
			s.waiters = append(s.waiters, ch)
		}
		s.mu.Unlock()
		if ready {
			return nil
		}
		select {
		case <-ch:
		case <-s.closed:
			return errors.New("connection closed before initial state")
		case <-deadline.C:
			return errors.New("timed out waiting for initial state")
		}
	}
}

func (s *Session) notifyWaitersLocked() {
	for _, ch := range s.waiters {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
	s.waiters = s.waiters[:0]
}

func (s *Session) readLoop() {
	defer close(s.closed)
	defer func() {
		s.mu.Lock()
		for id, ch := range s.pending {
			ch <- protocol.ServerEnvelope{Type: "error", ID: id, Error: "connection closed"}
			delete(s.pending, id)
		}
		s.notifyWaitersLocked()
		s.mu.Unlock()
	}()

	for {
		_, raw, err := s.ws.Read(s.ctx)
		if err != nil {
			return
		}
		var env protocol.ServerEnvelope
		if err := json.Unmarshal(raw, &env); err != nil {
			continue
		}
		s.mu.Lock()
		switch env.Type {
		case "state":
			if env.State != nil {
				cp := *env.State
				s.state = &cp
				if cp.SelfPlayerID != "" {
					s.playerID = cp.SelfPlayerID
				}
			}
			s.notifyWaitersLocked()
		case "event":
			if env.Event != nil {
				s.events = append(s.events, *env.Event)
				if len(s.events) > 500 {
					s.events = s.events[len(s.events)-500:]
				}
			}
			s.notifyWaitersLocked()
		case "ack", "error":
			if env.ID != "" {
				if ch, ok := s.pending[env.ID]; ok {
					delete(s.pending, env.ID)
					ch <- env
				}
			}
			if env.Data != nil {
				if pid, ok := env.Data["player_id"].(string); ok && pid != "" {
					s.playerID = pid
				}
				if tok, ok := env.Data["reconnect_token"].(string); ok && tok != "" {
					s.reconnectTok = tok
				}
			}
		}
		s.mu.Unlock()
	}
}

func (s *Session) SendCommand(ctx context.Context, cmdType string, payload any) (protocol.ServerEnvelope, error) {
	var rawPayload json.RawMessage
	if payload != nil {
		b, err := json.Marshal(payload)
		if err != nil {
			return protocol.ServerEnvelope{}, err
		}
		rawPayload = b
	}
	return s.SendRaw(ctx, cmdType, rawPayload)
}

func (s *Session) SendRaw(ctx context.Context, cmdType string, rawPayload json.RawMessage) (protocol.ServerEnvelope, error) {
	s.mu.Lock()
	s.reqSeq++
	id := fmt.Sprintf("cli-%d", s.reqSeq)
	ch := make(chan protocol.ServerEnvelope, 1)
	s.pending[id] = ch
	s.mu.Unlock()

	env := protocol.ClientEnvelope{
		ID:      id,
		Type:    cmdType,
		Payload: rawPayload,
	}
	b, err := json.Marshal(env)
	if err != nil {
		return protocol.ServerEnvelope{}, err
	}
	wctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	err = s.ws.Write(wctx, websocket.MessageText, b)
	cancel()
	if err != nil {
		s.mu.Lock()
		delete(s.pending, id)
		s.mu.Unlock()
		return protocol.ServerEnvelope{}, err
	}

	select {
	case resp := <-ch:
		if resp.Type == "error" {
			return resp, errors.New(resp.Error)
		}
		return resp, nil
	case <-ctx.Done():
		return protocol.ServerEnvelope{}, ctx.Err()
	case <-s.closed:
		return protocol.ServerEnvelope{}, errors.New("session closed")
	}
}

type ipcRequest struct {
	Op        string          `json:"op"`
	CmdType   string          `json:"cmd_type,omitempty"`
	Payload   json.RawMessage `json:"payload,omitempty"`
	Since     uint64          `json:"since,omitempty"`
	WaitPhase string          `json:"wait_phase,omitempty"`
	TimeoutMs int64           `json:"timeout_ms,omitempty"`
}

type ipcResponse struct {
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`
	Data  any    `json:"data,omitempty"`
}

func (s *Session) Serve(ctx context.Context, ln net.Listener) {
	go func() {
		select {
		case <-ctx.Done():
		case <-s.closed:
		}
		_ = ln.Close()
	}()

	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		go s.handleIPC(conn)
	}
}

func (s *Session) handleIPC(conn net.Conn) {
	defer conn.Close()
	sc := bufio.NewScanner(conn)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	if !sc.Scan() {
		return
	}
	var req ipcRequest
	if err := json.Unmarshal(sc.Bytes(), &req); err != nil {
		writeIPC(conn, ipcResponse{OK: false, Error: "invalid IPC JSON"})
		return
	}

	switch req.Op {
	case "info":
		s.mu.Lock()
		ph := currentPhase(s.state)
		activeGame := ""
		isHost := false
		if s.state != nil {
			activeGame = s.state.ActiveGameID
			isHost = s.state.SelfIsHost
		}
		info := map[string]any{
			"session":         s.Name,
			"server":          s.ServerURL,
			"room_code":       s.RoomCode,
			"role":            s.Role,
			"player_id":       s.playerID,
			"is_host":         isHost,
			"active_game_id":  activeGame,
			"reconnect_token": s.reconnectTok,
			"phase":           ph,
		}
		s.mu.Unlock()
		writeIPC(conn, ipcResponse{OK: true, Data: info})

	case "state":
		s.mu.Lock()
		st := s.state
		s.mu.Unlock()
		writeIPC(conn, ipcResponse{OK: true, Data: st})

	case "events":
		s.mu.Lock()
		out := make([]protocol.SequencedEvent, 0, len(s.events))
		for _, ev := range s.events {
			if ev.Seq > req.Since {
				out = append(out, ev)
			}
		}
		s.mu.Unlock()
		writeIPC(conn, ipcResponse{OK: true, Data: out})

	case "wait":
		timeout := time.Duration(req.TimeoutMs) * time.Millisecond
		if timeout <= 0 {
			timeout = 10 * time.Second
		}
		st, err := s.waitForPhase(req.WaitPhase, timeout)
		if err != nil {
			writeIPC(conn, ipcResponse{OK: false, Error: err.Error()})
			return
		}
		writeIPC(conn, ipcResponse{OK: true, Data: st})

	case "cmd":
		ctx, cancel := context.WithTimeout(s.ctx, 10*time.Second)
		resp, err := s.SendRaw(ctx, req.CmdType, req.Payload)
		cancel()
		if err != nil {
			writeIPC(conn, ipcResponse{OK: false, Error: err.Error()})
			return
		}
		s.mu.Lock()
		st := s.state
		s.mu.Unlock()
		writeIPC(conn, ipcResponse{OK: true, Data: map[string]any{
			"ack":   resp.Data,
			"state": st,
		}})

	case "close":
		writeIPC(conn, ipcResponse{OK: true, Data: map[string]any{"closed": true}})
		go s.Close()

	default:
		writeIPC(conn, ipcResponse{OK: false, Error: fmt.Sprintf("unknown op %q", req.Op)})
	}
}

func (s *Session) waitForPhase(target string, timeout time.Duration) (*protocol.PartyView, error) {
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	for {
		s.mu.Lock()
		ph := currentPhase(s.state)
		if s.state != nil && (target == "" || ph == target || ph == "game_over") {
			cp := *s.state
			s.mu.Unlock()
			return &cp, nil
		}
		ch := make(chan struct{}, 1)
		s.waiters = append(s.waiters, ch)
		s.mu.Unlock()

		select {
		case <-ch:
		case <-s.closed:
			return nil, errors.New("session closed while waiting")
		case <-timer.C:
			return nil, fmt.Errorf("timed out waiting for phase %q (currently %q)", target, ph)
		}
	}
}

func writeIPC(conn net.Conn, resp ipcResponse) {
	b, _ := json.Marshal(resp)
	b = append(b, '\n')
	_, _ = conn.Write(b)
}

func callSession(sessionName string, req ipcRequest) (any, error) {
	if sessionName == "" {
		return nil, errors.New("session name is required (--session)")
	}
	conn, err := net.DialTimeout("unix", socketPath(sessionName), 3*time.Second)
	if err != nil {
		return nil, fmt.Errorf("connect session %q: %w", sessionName, err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(max(15*time.Second, time.Duration(req.TimeoutMs)*time.Millisecond+5*time.Second)))

	b, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	b = append(b, '\n')
	if _, err := conn.Write(b); err != nil {
		return nil, err
	}

	sc := bufio.NewScanner(conn)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	if !sc.Scan() {
		if err := sc.Err(); err != nil {
			return nil, err
		}
		return nil, errors.New("empty response from session")
	}
	var resp ipcResponse
	if err := json.Unmarshal(sc.Bytes(), &resp); err != nil {
		return nil, err
	}
	if !resp.OK {
		return nil, errors.New(resp.Error)
	}
	return resp.Data, nil
}
