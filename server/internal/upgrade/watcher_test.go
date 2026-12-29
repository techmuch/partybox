package upgrade

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWatcherDetectsAtomicBinaryReplacement(t *testing.T) {
	dir := t.TempDir()
	binPath := filepath.Join(dir, "partybox")
	if err := os.WriteFile(binPath, []byte("binary-v1-content"), 0o755); err != nil {
		t.Fatalf("write v1: %v", err)
	}

	gotCh := make(chan Info, 2)
	w, err := NewWatcher(binPath, "2026.12.23.0900", 30*time.Millisecond, false, func(info Info) {
		gotCh <- info
	})
	if err != nil {
		t.Fatalf("NewWatcher: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go w.Run(ctx)

	// Atomically replace binary on disk (just like `make install`)!
	tmpPath := binPath + ".new"
	if err := os.WriteFile(tmpPath, []byte("binary-v2-upgraded-content-longer"), 0o755); err != nil {
		t.Fatalf("write v2: %v", err)
	}
	if err := os.Rename(tmpPath, binPath); err != nil {
		t.Fatalf("atomic rename: %v", err)
	}

	select {
	case info := <-gotCh:
		if !info.Available || info.CurrentVersion != "2026.12.23.0900" {
			t.Fatalf("unexpected upgrade info: %+v", info)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for binary upgrade detection")
	}
}
