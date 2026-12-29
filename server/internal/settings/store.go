// Package settings persists PartyBox console owner configuration (such as
// Guest Wi-Fi QR credentials) across restarts in settings.yaml with 0600 permissions.
package settings

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"

	"partybox/server/internal/netutil"
)

const yamlHeader = "# PartyBox Console Settings — managed via PartyBox Settings or CLI.\n"

// WiFiConfig stores the living-room Wi-Fi credentials used to generate a
// camera-scannable Guest Wi-Fi QR code for players arriving on cellular data.
type WiFiConfig struct {
	Enabled  bool   `json:"enabled" yaml:"enabled"`
	SSID     string `json:"ssid" yaml:"ssid"`
	Password string `json:"password,omitempty" yaml:"password,omitempty"`
	Security string `json:"security" yaml:"security"` // "WPA" | "WEP" | "nopass"
	Hidden   bool   `json:"hidden" yaml:"hidden"`
}

// Settings is the persisted console settings payload.
type Settings struct {
	UpdatedAt   time.Time                 `json:"updated_at" yaml:"updated_at"`
	WiFi        WiFiConfig                `json:"wifi" yaml:"wifi"`
	GameOptions map[string]map[string]any `json:"game_options,omitempty" yaml:"game_options,omitempty"`
}

// View is the API/WebSocket projection of console settings.
type View struct {
	UpdatedAt      time.Time  `json:"updated_at"`
	SettingsPath   string     `json:"settings_path,omitempty"`
	WiFiConfigured bool       `json:"wifi_configured"`
	WiFi           WiFiConfig `json:"wifi"`
}

// Store manages thread-safe persistent console settings in settings.yaml.
type Store struct {
	mu   sync.RWMutex
	path string
	data Settings
}

// Open loads or initializes settings.yaml inside dataDir (empty = in-memory).
func Open(dataDir string) (*Store, error) {
	s := &Store{
		data: Settings{
			UpdatedAt: time.Now().UTC(),
			WiFi: WiFiConfig{
				Enabled:  false,
				Security: "WPA",
			},
		},
	}
	if dataDir != "" {
		if err := os.MkdirAll(dataDir, 0o755); err != nil {
			return nil, err
		}
		s.path = filepath.Join(dataDir, "settings.yaml")
		if raw, err := os.ReadFile(s.path); err == nil && len(raw) > 0 {
			var loaded Settings
			if err := yaml.Unmarshal(raw, &loaded); err == nil {
				if loaded.WiFi.Security == "" {
					loaded.WiFi.Security = "WPA"
				}
				if sec := netutil.NormalizeWiFiSecurity(loaded.WiFi.Security); sec != "" {
					loaded.WiFi.Security = sec
				}
				s.data = loaded
			}
		} else if os.IsNotExist(err) {
			if err := s.saveLocked(); err != nil {
				return nil, err
			}
		}
	}
	return s, nil
}

// Path returns the filesystem path to settings.yaml (empty when in-memory).
func (s *Store) Path() string {
	if s == nil {
		return ""
	}
	return s.path
}

// IsWiFiConfigured reports whether a valid Wi-Fi QR code can currently be generated.
func IsWiFiConfigured(w WiFiConfig) bool {
	if !w.Enabled {
		return false
	}
	_, err := netutil.FormatWiFiQR(w.SSID, w.Password, w.Security, w.Hidden)
	return err == nil
}

// View returns a snapshot suitable for TV/Host (includeSecrets=true) or
// non-host players (includeSecrets=false, which redacts WiFi.Password).
func (s *Store) View(includeSecrets bool) View {
	if s == nil {
		return View{WiFi: WiFiConfig{Security: "WPA"}}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	w := s.data.WiFi
	configured := IsWiFiConfigured(w)
	if !includeSecrets {
		w.Password = ""
	}
	out := View{
		UpdatedAt:      s.data.UpdatedAt,
		WiFiConfigured: configured,
		WiFi:           w,
	}
	if includeSecrets {
		out.SettingsPath = s.path
	}
	return out
}

// WiFiQRPayload builds the standard WIFI: QR string if Guest Wi-Fi is enabled & configured.
func (s *Store) WiFiQRPayload() (string, error) {
	if s == nil {
		return "", fmt.Errorf("Wi-Fi QR is not configured")
	}
	s.mu.RLock()
	w := s.data.WiFi
	s.mu.RUnlock()
	if !w.Enabled || strings.TrimSpace(w.SSID) == "" {
		return "", fmt.Errorf("Wi-Fi QR is not configured in Settings")
	}
	return netutil.FormatWiFiQR(w.SSID, w.Password, w.Security, w.Hidden)
}

// UpdateWiFi validates and persists new Wi-Fi QR settings.
func (s *Store) UpdateWiFi(w WiFiConfig) (View, error) {
	if s == nil {
		return View{}, fmt.Errorf("settings store unavailable")
	}
	w.SSID = strings.TrimSpace(w.SSID)
	sec := netutil.NormalizeWiFiSecurity(w.Security)
	if sec == "" {
		return View{}, fmt.Errorf("unsupported Wi-Fi security %q (use WPA, WEP, or nopass)", w.Security)
	}
	w.Security = sec
	if sec == "nopass" {
		w.Password = ""
	}
	if w.Enabled {
		if _, err := netutil.FormatWiFiQR(w.SSID, w.Password, w.Security, w.Hidden); err != nil {
			return View{}, err
		}
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.WiFi = w
	s.data.UpdatedAt = time.Now().UTC()
	if err := s.saveLocked(); err != nil {
		return View{}, err
	}
	return View{
		UpdatedAt:      s.data.UpdatedAt,
		SettingsPath:   s.path,
		WiFiConfigured: IsWiFiConfigured(w),
		WiFi:           w,
	}, nil
}

// SaveGameOptions persists the last-used lobby options for a game module into settings.yaml.
func (s *Store) SaveGameOptions(gameID string, opts any) error {
	if s == nil || strings.TrimSpace(gameID) == "" || opts == nil {
		return nil
	}
	raw, err := json.Marshal(opts)
	if err != nil {
		return err
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.data.GameOptions == nil {
		s.data.GameOptions = make(map[string]map[string]any)
	}
	s.data.GameOptions[gameID] = m
	s.data.UpdatedAt = time.Now().UTC()
	return s.saveLocked()
}

// LoadGameOptions populates dst from the last saved options for gameID, returning
// true if saved options existed and were decoded cleanly.
func (s *Store) LoadGameOptions(gameID string, dst any) bool {
	if s == nil || strings.TrimSpace(gameID) == "" || dst == nil {
		return false
	}
	s.mu.RLock()
	m, ok := s.data.GameOptions[gameID]
	s.mu.RUnlock()
	if !ok || len(m) == 0 {
		return false
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return false
	}
	return json.Unmarshal(raw, dst) == nil
}

func (s *Store) saveLocked() error {
	if s.path == "" {
		return nil
	}
	body, err := yaml.Marshal(s.data)
	if err != nil {
		return err
	}
	content := append([]byte(yamlHeader), body...)
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, content, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
