package netutil

import (
	"net"
	"strings"
	"testing"
)

func TestListenFreeAutoIncrements(t *testing.T) {
	ln1, p1, err := ListenFree("127.0.0.1:0")
	if err != nil {
		t.Fatalf("ListenFree(:0): %v", err)
	}
	defer ln1.Close()

	ln2, p2, err := ListenFree(ln1.Addr().String())
	if err != nil {
		t.Fatalf("ListenFree(occupied): %v", err)
	}
	defer ln2.Close()

	if p2 <= p1 {
		t.Fatalf("expected p2 > p1, got p1=%d p2=%d", p1, p2)
	}
}

func TestDetectLANIPsReturnsNonEmpty(t *testing.T) {
	ips := DetectLANIPs()
	if len(ips) == 0 {
		t.Fatal("expected at least one IP")
	}
	if net.ParseIP(ips[0]) == nil {
		t.Fatalf("invalid IP: %q", ips[0])
	}
}

func TestGenerateQRSVG(t *testing.T) {
	svg, err := GenerateQRSVG("http://192.168.1.42:8080/join/ABCD")
	if err != nil {
		t.Fatalf("GenerateQRSVG: %v", err)
	}
	if !strings.HasPrefix(svg, "<svg ") || !strings.HasSuffix(svg, "</svg>") {
		t.Fatalf("unexpected SVG output: %q", svg[:min(40, len(svg))])
	}
}

func TestFormatWiFiQR(t *testing.T) {
	got, err := FormatWiFiQR("LivingRoom;5G", `pass:word\,1"2`, "WPA", true)
	if err != nil {
		t.Fatalf("FormatWiFiQR: %v", err)
	}
	want := `WIFI:T:WPA;S:LivingRoom\;5G;P:pass\:word\\\,1\"2;H:true;;`
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}

	open, err := FormatWiFiQR("GuestNet", "", "nopass", false)
	if err != nil {
		t.Fatalf("FormatWiFiQR open: %v", err)
	}
	if open != "WIFI:T:nopass;S:GuestNet;;" {
		t.Fatalf("got %q", open)
	}

	if _, err := FormatWiFiQR("", "secret", "WPA", false); err == nil {
		t.Fatal("expected error for empty SSID")
	}
	if _, err := FormatWiFiQR("HomeNet", "", "WPA", false); err == nil {
		t.Fatal("expected error for WPA with empty password")
	}
	if _, err := FormatWiFiQR("HomeNet", "secret", "UNKNOWN", false); err == nil {
		t.Fatal("expected error for unsupported security")
	}

	svg, err := GenerateQRSVG(got)
	if err != nil || !strings.HasPrefix(svg, "<svg ") {
		t.Fatalf("GenerateQRSVG(wifi): err=%v", err)
	}
}
