package settings

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSettingsStorePersistenceAndRedaction(t *testing.T) {
	dir := t.TempDir()
	st, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "settings.yaml")); err != nil {
		t.Fatalf("expected settings.yaml created on Open: %v", err)
	}
	if st.View(true).WiFiConfigured {
		t.Fatal("expected WiFiConfigured=false initially")
	}

	// Reject enabled WPA without password
	if _, err := st.UpdateWiFi(WiFiConfig{Enabled: true, SSID: "PartyWiFi", Security: "WPA"}); err == nil {
		t.Fatal("expected validation error for WPA without password")
	}

	// Save valid WPA credentials
	v, err := st.UpdateWiFi(WiFiConfig{
		Enabled:  true,
		SSID:     "PartyWiFi-5G",
		Password: "secret;pass",
		Security: "WPA",
		Hidden:   true,
	})
	if err != nil {
		t.Fatalf("UpdateWiFi: %v", err)
	}
	if !v.WiFiConfigured || v.WiFi.Password != "secret;pass" {
		t.Fatalf("unexpected host view: %+v", v)
	}

	// Non-host view must redact password & settings path!
	redacted := st.View(false)
	if !redacted.WiFiConfigured || redacted.WiFi.SSID != "PartyWiFi-5G" {
		t.Fatalf("expected SSID & configured visible to players: %+v", redacted)
	}
	if redacted.WiFi.Password != "" || redacted.SettingsPath != "" {
		t.Fatalf("LEAK: non-host view leaked password or disk path: %+v", redacted)
	}

	payload, err := st.WiFiQRPayload()
	if err != nil {
		t.Fatalf("WiFiQRPayload: %v", err)
	}
	if payload != `WIFI:T:WPA;S:PartyWiFi-5G;P:secret\;pass;H:true;;` {
		t.Fatalf("unexpected QR payload: %q", payload)
	}

	// Reload from disk and verify YAML persistence
	reloaded, err := Open(dir)
	if err != nil {
		t.Fatalf("re-Open: %v", err)
	}
	rv := reloaded.View(true)
	if !rv.WiFiConfigured || rv.WiFi.SSID != "PartyWiFi-5G" || rv.WiFi.Password != "secret;pass" || !rv.WiFi.Hidden {
		t.Fatalf("reloaded settings mismatch: %+v", rv)
	}

	raw, _ := os.ReadFile(filepath.Join(dir, "settings.yaml"))
	if !strings.Contains(string(raw), "PartyWiFi-5G") {
		t.Fatalf("expected human-readable YAML file, got: %s", string(raw))
	}
}

func TestGameOptionsPersistence(t *testing.T) {
	dir := t.TempDir()
	st, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	type ddOpts struct {
		ScoringRules string   `json:"scoring_rules"`
		TargetScore  int      `json:"target_score"`
		SkipIntro    bool     `json:"skip_intro"`
		TopicPacks   []string `json:"topic_packs"`
	}
	want := ddOpts{
		ScoringRules: "original",
		TargetScore:  7,
		SkipIntro:    true,
		TopicPacks:   []string{"core_everyday", "cinema_and_media"},
	}
	if err := st.SaveGameOptions("deaddrop", want); err != nil {
		t.Fatalf("SaveGameOptions: %v", err)
	}

	reloaded, err := Open(dir)
	if err != nil {
		t.Fatalf("re-Open: %v", err)
	}
	var got ddOpts
	if !reloaded.LoadGameOptions("deaddrop", &got) {
		t.Fatal("expected saved deaddrop options to load after reopen")
	}
	if got.ScoringRules != want.ScoringRules || got.TargetScore != want.TargetScore || !got.SkipIntro || len(got.TopicPacks) != 2 {
		t.Fatalf("reloaded game options mismatch: got=%+v want=%+v", got, want)
	}
	if reloaded.LoadGameOptions("nonexistent", &got) {
		t.Fatal("expected false for game with no saved options")
	}

	raw, _ := os.ReadFile(filepath.Join(dir, "settings.yaml"))
	if !strings.Contains(string(raw), "game_options:") || !strings.Contains(string(raw), "scoring_rules: original") {
		t.Fatalf("expected readable YAML game_options section, got:\n%s", string(raw))
	}
}
