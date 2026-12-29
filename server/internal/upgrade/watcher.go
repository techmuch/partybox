// Package upgrade monitors the running PartyBox binary on disk for atomic
// replacement (e.g. via `make install`) and performs cross-OS self-restarts.
package upgrade

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Info describes a detected binary upgrade on disk.
type Info struct {
	Available      bool
	CurrentVersion string
	NewVersion     string
	BinaryPath     string
	DetectedAt     time.Time
}

// Watcher periodically checks whether the executable file on disk has been
// replaced with a different binary (by SHA-256 fingerprint).
type Watcher struct {
	exePath        string
	currentVersion string
	interval       time.Duration
	probeVersion   bool
	onUpgrade      func(Info)

	mu          sync.RWMutex
	initialHash string
	lastHash    string
	info        *Info
}

// ResolveExecutable resolves the canonical on-disk path of the current binary.
func ResolveExecutable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil && resolved != "" {
		return resolved, nil
	}
	return exe, nil
}

// NewWatcher creates a binary-replacement watcher for exePath.
func NewWatcher(exePath, currentVersion string, interval time.Duration, probeVersion bool, onUpgrade func(Info)) (*Watcher, error) {
	if interval <= 0 {
		interval = 2 * time.Second
	}
	h, err := fileSHA256(exePath)
	if err != nil {
		return nil, err
	}
	return &Watcher{
		exePath:        exePath,
		currentVersion: currentVersion,
		interval:       interval,
		probeVersion:   probeVersion,
		onUpgrade:      onUpgrade,
		initialHash:    h,
		lastHash:       h,
	}, nil
}

// Run polls exePath until ctx is cancelled.
func (w *Watcher) Run(ctx context.Context) {
	var lastSize int64
	var lastMod time.Time
	if st, err := os.Stat(w.exePath); err == nil {
		lastSize = st.Size()
		lastMod = st.ModTime()
	}

	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			st, err := os.Stat(w.exePath)
			if err != nil || st.IsDir() || st.Size() == 0 {
				continue
			}
			// Fast path: skip hashing if neither size nor modtime changed.
			if st.Size() == lastSize && st.ModTime().Equal(lastMod) {
				continue
			}

			// Brief settle check so an in-progress non-atomic copy finishes writing.
			h1, err := fileSHA256(w.exePath)
			if err != nil {
				continue
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(150 * time.Millisecond):
			}
			h2, err := fileSHA256(w.exePath)
			if err != nil || h1 != h2 {
				continue
			}

			lastSize = st.Size()
			lastMod = st.ModTime()

			w.mu.Lock()
			changed := h2 != w.initialHash && h2 != w.lastHash
			if changed {
				w.lastHash = h2
			}
			w.mu.Unlock()

			if !changed {
				continue
			}

			newVer := ""
			if w.probeVersion {
				newVer = probeBinaryVersion(ctx, w.exePath)
			}
			info := Info{
				Available:      true,
				CurrentVersion: w.currentVersion,
				NewVersion:     newVer,
				BinaryPath:     w.exePath,
				DetectedAt:     time.Now().UTC(),
			}
			w.mu.Lock()
			w.info = &info
			w.mu.Unlock()

			if w.onUpgrade != nil {
				w.onUpgrade(info)
			}
		}
	}
}

// Current returns the latest detected upgrade info, if any.
func (w *Watcher) Current() *Info {
	w.mu.RLock()
	defer w.mu.RUnlock()
	if w.info == nil {
		return nil
	}
	cp := *w.info
	return &cp
}

func probeBinaryVersion(parent context.Context, exePath string) string {
	ctx, cancel := context.WithTimeout(parent, 3*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, exePath, "version", "--local").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
