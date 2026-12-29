// Package netutil provides free-port listening, LAN IPv4 detection, local SVG
// QR code generation, and cross-platform browser launching.
package netutil

import (
	"fmt"
	"net"
	"os/exec"
	"runtime"
	"sort"
	"strconv"
	"strings"

	qrcode "github.com/skip2/go-qrcode"
)

// ListenFree binds addr; if its port is already in use, it tries consecutive
// ports up to +100 and returns the listener and chosen port.
func ListenFree(addr string) (net.Listener, int, error) {
	host, portStr, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, 0, fmt.Errorf("invalid listen addr %q: %w", addr, err)
	}
	startPort, err := strconv.Atoi(portStr)
	if err != nil {
		return nil, 0, fmt.Errorf("invalid port %q: %w", portStr, err)
	}
	if startPort == 0 {
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			return nil, 0, err
		}
		return ln, ln.Addr().(*net.TCPAddr).Port, nil
	}
	var lastErr error
	for offset := 0; offset < 100; offset++ {
		port := startPort + offset
		ln, err := net.Listen("tcp", net.JoinHostPort(host, strconv.Itoa(port)))
		if err == nil {
			return ln, port, nil
		}
		lastErr = err
	}
	return nil, 0, fmt.Errorf("could not bind any port starting at %d: %w", startPort, lastErr)
}

type scoredIP struct {
	ip    string
	score int
}

// DetectLANIPs returns candidate non-loopback IPv4 addresses sorted with the
// best living-room Wi-Fi/Ethernet LAN IP first. Always returns at least one IP.
func DetectLANIPs() []string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return []string{"127.0.0.1"}
	}
	var candidates []scoredIP
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		nameLower := strings.ToLower(iface.Name)
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			ipNet, ok := a.(*net.IPNet)
			if !ok {
				continue
			}
			ip4 := ipNet.IP.To4()
			if ip4 == nil || ip4.IsLoopback() || ip4.IsLinkLocalUnicast() {
				continue
			}
			score := scoreIP(nameLower, ip4)
			candidates = append(candidates, scoredIP{ip: ip4.String(), score: score})
		}
	}
	if len(candidates) == 0 {
		return []string{"127.0.0.1"}
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].score != candidates[j].score {
			return candidates[i].score > candidates[j].score
		}
		return candidates[i].ip < candidates[j].ip
	})
	seen := make(map[string]bool, len(candidates))
	out := make([]string, 0, len(candidates))
	for _, c := range candidates {
		if !seen[c.ip] {
			seen[c.ip] = true
			out = append(out, c.ip)
		}
	}
	return out
}

func scoreIP(ifaceName string, ip4 net.IP) int {
	score := 50
	for _, prefix := range []string{"utun", "tun", "tap", "docker", "br-", "veth", "vmnet", "vbox", "tailscale", "wg", "bridge", "awdl", "llw"} {
		if strings.HasPrefix(ifaceName, prefix) {
			score -= 40
			break
		}
	}
	if ifaceName == "en0" || strings.HasPrefix(ifaceName, "wlan") || strings.HasPrefix(ifaceName, "wl") || strings.HasPrefix(ifaceName, "eth") {
		score += 30
	} else if strings.HasPrefix(ifaceName, "en") {
		score += 15
	}
	switch {
	case ip4[0] == 192 && ip4[1] == 168:
		score += 25
	case ip4[0] == 10:
		score += 20
	case ip4[0] == 172 && ip4[1] >= 16 && ip4[1] <= 31:
		score += 15
	}
	return score
}

// GenerateQRSVG renders a high-contrast crisp SVG QR code locally without any
// external network dependencies.
func GenerateQRSVG(content string) (string, error) {
	q, err := qrcode.New(content, qrcode.Medium)
	if err != nil {
		return "", err
	}
	bitmap := q.Bitmap()
	size := len(bitmap)
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" shape-rendering="crispEdges">`, size, size)
	b.WriteString(`<rect width="100%" height="100%" fill="#ffffff"/>`)
	b.WriteString(`<path fill="#0b1120" d="`)
	for y, row := range bitmap {
		for x, dark := range row {
			if dark {
				fmt.Fprintf(&b, "M%d,%dh1v1h-1z", x, y)
			}
		}
	}
	b.WriteString(`"/></svg>`)
	return b.String(), nil
}

// escapeWiFiField escapes special characters per the standard ZXing Wi-Fi QR
// payload format (\, ;, ,, :, ") so iOS and Android cameras parse credentials accurately.
func escapeWiFiField(s string) string {
	var b strings.Builder
	b.Grow(len(s) + 4)
	for _, r := range s {
		switch r {
		case '\\', ';', ',', ':', '"':
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// NormalizeWiFiSecurity normalizes a Wi-Fi security string to "WPA", "WEP", or "nopass".
func NormalizeWiFiSecurity(sec string) string {
	switch strings.ToUpper(strings.TrimSpace(sec)) {
	case "", "WPA", "WPA2", "WPA3", "WPA/WPA2", "WPA/WPA2/WPA3":
		return "WPA"
	case "WEP":
		return "WEP"
	case "NOPASS", "NONE", "OPEN":
		return "nopass"
	default:
		return ""
	}
}

// FormatWiFiQR builds a standard iOS/Android camera-scannable Wi-Fi QR payload:
// WIFI:T:<WPA|WEP|nopass>;S:<ssid>;P:<password>;[H:true;];
func FormatWiFiQR(ssid, password, security string, hidden bool) (string, error) {
	ssid = strings.TrimSpace(ssid)
	if ssid == "" {
		return "", fmt.Errorf("Wi-Fi network name (SSID) is required")
	}
	sec := NormalizeWiFiSecurity(security)
	if sec == "" {
		return "", fmt.Errorf("unsupported Wi-Fi security %q (use WPA, WEP, or nopass)", security)
	}
	if sec != "nopass" && password == "" {
		return "", fmt.Errorf("Wi-Fi password is required for %s networks", sec)
	}
	var b strings.Builder
	b.WriteString("WIFI:T:")
	b.WriteString(sec)
	b.WriteString(";S:")
	b.WriteString(escapeWiFiField(ssid))
	b.WriteByte(';')
	if sec != "nopass" {
		b.WriteString("P:")
		b.WriteString(escapeWiFiField(password))
		b.WriteByte(';')
	}
	if hidden {
		b.WriteString("H:true;")
	}
	b.WriteByte(';')
	return b.String(), nil
}

// OpenBrowser opens url in the OS default browser asynchronously.
func OpenBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	return cmd.Start()
}
