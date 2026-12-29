// Package lobby manages active PartyBox living-room sessions by 4-char code.
package lobby

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	mrand "math/rand"
	"strings"
	"sync"
	"time"

	"partybox/server/internal/protocol"
	"partybox/server/internal/room"
	"partybox/server/internal/settings"
	"partybox/server/internal/stats"
)

const codeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

// Manager owns the registry of active PartyBox rooms.
type Manager struct {
	ctx       context.Context
	stats     *stats.Store
	settings  *settings.Store
	log       *slog.Logger
	mu        sync.RWMutex
	rooms     map[string]*room.Room
	rng       func() *mrand.Rand
	upgrade   *protocol.UpgradeInfo
	onRestart func() error
}

// New creates a room Manager and starts background idle room reaping.
func New(ctx context.Context, st *stats.Store, log *slog.Logger) *Manager {
	memSettings, _ := settings.Open("")
	m := &Manager{
		ctx:      ctx,
		stats:    st,
		settings: memSettings,
		log:      log,
		rooms:    make(map[string]*room.Room),
	}
	go m.reapLoop()
	return m
}

// SetSettingsStore replaces the default in-memory settings store with a persistent one.
func (m *Manager) SetSettingsStore(st *settings.Store) {
	if st == nil {
		return
	}
	m.mu.Lock()
	m.settings = st
	all := make([]*room.Room, 0, len(m.rooms))
	for _, r := range m.rooms {
		all = append(all, r)
	}
	m.mu.Unlock()
	for _, r := range all {
		r.SetSettingsStore(st, m.BroadcastSettingsUpdated)
		r.NotifySettingsUpdated()
	}
}

// SettingsStore returns the active console settings store.
func (m *Manager) SettingsStore() *settings.Store {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.settings
}

// BroadcastSettingsUpdated pushes fresh console settings to every active room.
func (m *Manager) BroadcastSettingsUpdated() {
	m.mu.RLock()
	all := make([]*room.Room, 0, len(m.rooms))
	for _, r := range m.rooms {
		all = append(all, r)
	}
	m.mu.RUnlock()
	for _, r := range all {
		r.NotifySettingsUpdated()
	}
}

// Create spawns a new PartyBox room with a unique 4-character room code and host token.
func (m *Manager) Create() *room.Room {
	m.mu.Lock()
	defer m.mu.Unlock()

	var code string
	for {
		code = generateCode(4)
		if _, exists := m.rooms[code]; !exists {
			break
		}
	}
	hostToken := generateHex(16)
	var rng *mrand.Rand
	if m.rng != nil {
		rng = m.rng()
	}
	r := room.New(m.ctx, code, hostToken, m.stats, rng, m.log)
	r.SetRestartHandler(m.TriggerRestart)
	r.SetSettingsStore(m.settings, m.BroadcastSettingsUpdated)
	if m.upgrade != nil {
		r.SetUpgradeInfo(m.upgrade)
	}
	m.rooms[code] = r
	return r
}

// SetRestartHandler registers the server-wide self-restart callback.
func (m *Manager) SetRestartHandler(fn func() error) {
	m.mu.Lock()
	m.onRestart = fn
	m.mu.Unlock()
}

// TriggerRestart invokes the configured graceful server restart callback.
func (m *Manager) TriggerRestart() error {
	m.mu.RLock()
	fn := m.onRestart
	m.mu.RUnlock()
	if fn == nil {
		return nil
	}
	return fn()
}

// SetUpgradeInfo records a detected binary upgrade and notifies ALL active rooms.
func (m *Manager) SetUpgradeInfo(info *protocol.UpgradeInfo) {
	m.mu.Lock()
	var cp *protocol.UpgradeInfo
	if info != nil {
		v := *info
		cp = &v
	}
	m.upgrade = cp
	all := make([]*room.Room, 0, len(m.rooms))
	for _, r := range m.rooms {
		all = append(all, r)
	}
	m.mu.Unlock()

	for _, r := range all {
		r.SetUpgradeInfo(cp)
	}
}

// UpgradeInfo returns the latest detected binary upgrade state, if any.
func (m *Manager) UpgradeInfo() *protocol.UpgradeInfo {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.upgrade == nil {
		return nil
	}
	cp := *m.upgrade
	return &cp
}

// BroadcastRestarting tells every TV and Phone in every active room that the
// server is restarting now so they should display the reconnect screen & reload.
func (m *Manager) BroadcastRestarting(newVersion string) {
	m.mu.RLock()
	all := make([]*room.Room, 0, len(m.rooms))
	for _, r := range m.rooms {
		all = append(all, r)
	}
	m.mu.RUnlock()
	for _, r := range all {
		r.NotifyRestarting(newVersion)
	}
}

// Get finds a room by case-insensitive code.
func (m *Manager) Get(code string) (*room.Room, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	r, ok := m.rooms[strings.ToUpper(strings.TrimSpace(code))]
	return r, ok
}

// CloseAll shuts down all active rooms.
func (m *Manager) CloseAll() {
	m.mu.Lock()
	all := make([]*room.Room, 0, len(m.rooms))
	for k, r := range m.rooms {
		all = append(all, r)
		delete(m.rooms, k)
	}
	m.mu.Unlock()
	for _, r := range all {
		r.Close()
	}
}

func (m *Manager) reapLoop() {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-m.ctx.Done():
			m.CloseAll()
			return
		case <-ticker.C:
			m.reapIdle(4 * time.Hour)
		}
	}
}

func (m *Manager) reapIdle(maxIdle time.Duration) {
	m.mu.RLock()
	candidates := make([]*room.Room, 0, len(m.rooms))
	for _, r := range m.rooms {
		candidates = append(candidates, r)
	}
	m.mu.RUnlock()

	cutoff := time.Now().Add(-maxIdle)
	for _, r := range candidates {
		ctx, cancel := context.WithTimeout(m.ctx, time.Second)
		sum, err := r.Summary(ctx)
		cancel()
		if err == nil && sum.LastActive.Before(cutoff) {
			m.mu.Lock()
			delete(m.rooms, r.Code)
			m.mu.Unlock()
			r.Close()
		}
	}
}

func generateCode(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	out := make([]byte, n)
	for i := range out {
		out[i] = codeAlphabet[int(b[i])%len(codeAlphabet)]
	}
	return string(out)
}

func generateHex(nBytes int) string {
	b := make([]byte, nBytes)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
