package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"time"

	"partybox/server/internal/assets"
	"partybox/server/internal/lobby"
	"partybox/server/internal/netutil"
	"partybox/server/internal/protocol"
	"partybox/server/internal/settings"
	"partybox/server/internal/stats"
	"partybox/server/internal/transport"
	"partybox/server/internal/upgrade"
)

func runServe(args []string, stdout, stderr io.Writer) int {
	fsFlags := flag.NewFlagSet("serve", flag.ContinueOnError)
	fsFlags.SetOutput(stderr)
	addr := fsFlags.String("addr", ":8080", "listen address (auto-increments if port is busy)")
	hostIP := fsFlags.String("host-ip", "", "override detected LAN IPv4 address used in QR codes")
	dataDir := fsFlags.String("data", stats.DefaultDataDir(), "directory for persistent leaderboard.yaml (empty = in-memory)")
	staticDir := fsFlags.String("static", "", "serve web UI from disk directory instead of embedded build")
	portFile := fsFlags.String("port-file", "", "write chosen TCP port to this file once listening")
	openBrowser := fsFlags.Bool("open", true, "automatically open the TV console in the default browser")

	if err := fsFlags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	var clientFS fs.FS
	if *staticDir != "" {
		clientFS = os.DirFS(*staticDir)
	} else if embedded, ok := assets.Client(); ok {
		clientFS = embedded
	}

	st, err := stats.Open(*dataDir)
	if err != nil {
		fmt.Fprintf(stderr, "serve: open stats store: %v\n", err)
		return 1
	}
	cfgStore, err := settings.Open(*dataDir)
	if err != nil {
		fmt.Fprintf(stderr, "serve: open settings store: %v\n", err)
		return 1
	}

	ln, port, err := netutil.ListenFree(*addr)
	if err != nil {
		fmt.Fprintf(stderr, "serve: %v\n", err)
		return 1
	}

	if *portFile != "" {
		if err := os.WriteFile(*portFile, []byte(strconv.Itoa(port)), 0o644); err != nil {
			_ = ln.Close()
			fmt.Fprintf(stderr, "serve: write port-file: %v\n", err)
			return 1
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	log := slog.New(slog.NewTextHandler(stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	mgr := lobby.New(ctx, st, log)
	mgr.SetSettingsStore(cfgStore)

	// Monitor the running binary on disk for upgrades (e.g., `make install`).
	exePath, exeErr := upgrade.ResolveExecutable()
	restartCh := make(chan struct{}, 1)
	var restartOnce sync.Once
	mgr.SetRestartHandler(func() error {
		if exeErr != nil || exePath == "" {
			return errors.New("cannot resolve executable path for restart")
		}
		restartOnce.Do(func() {
			close(restartCh)
		})
		return nil
	})

	if exeErr == nil && exePath != "" {
		if w, werr := upgrade.NewWatcher(exePath, protocol.AppVersion, 2*time.Second, true, func(info upgrade.Info) {
			log.Info("new PartyBox binary detected on disk — notifying TV and all connected clients",
				"current_version", info.CurrentVersion,
				"new_version", info.NewVersion,
				"binary", info.BinaryPath,
			)
			mgr.SetUpgradeInfo(&protocol.UpgradeInfo{
				Available:      true,
				CurrentVersion: info.CurrentVersion,
				NewVersion:     info.NewVersion,
				DetectedAt:     info.DetectedAt,
			})
		}); werr == nil {
			go w.Run(ctx)
		}
	}

	mux := transport.NewMux(mgr, st, transport.ServerConfig{
		Port:       port,
		OverrideIP: *hostIP,
		ClientFS:   clientFS,
		Log:        log,
	})

	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	ips := netutil.DetectLANIPs()
	lanIP := ips[0]
	if *hostIP != "" {
		lanIP = *hostIP
	}
	localURL := fmt.Sprintf("http://127.0.0.1:%d", port)
	lanURL := fmt.Sprintf("http://%s:%d", lanIP, port)

	fmt.Fprintf(stdout, "PartyBox Console v%s listening on :%d\n", protocol.AppVersion, port)
	fmt.Fprintf(stdout, "  TV (local):  %s\n", localURL)
	fmt.Fprintf(stdout, "  LAN URL:     %s\n", lanURL)
	if st.Path() != "" {
		fmt.Fprintf(stdout, "  Leaderboard: %s\n", st.Path())
	}
	if cfgStore.Path() != "" {
		fmt.Fprintf(stdout, "  Settings:    %s\n", cfgStore.Path())
	}
	if clientFS == nil {
		fmt.Fprintf(stdout, "  Note: no embedded web UI found (run `make build` or `make dev`)\n")
	}

	if *openBrowser {
		_ = netutil.OpenBrowser(localURL)
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Serve(ln)
	}()

	select {
	case <-restartCh:
		var newVer string
		if up := mgr.UpgradeInfo(); up != nil {
			newVer = up.NewVersion
		}
		log.Info("restarting PartyBox server and notifying all clients to reload", "new_version", newVer)
		mgr.BroadcastRestarting(newVer)
		// Allow WebSocket frames to flush cleanly to every TV & Phone over Wi-Fi.
		time.Sleep(300 * time.Millisecond)

		shutCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		_ = srv.Shutdown(shutCtx)
		cancel()
		_ = ln.Close()
		mgr.CloseAll()

		// Re-exec the upgraded binary on the exact same port without popping a duplicate browser tab!
		reexecArgs := []string{exePath, "serve", "-addr", fmt.Sprintf(":%d", port), "-open=false"}
		if *hostIP != "" {
			reexecArgs = append(reexecArgs, "-host-ip", *hostIP)
		}
		if *dataDir != stats.DefaultDataDir() {
			reexecArgs = append(reexecArgs, "-data", *dataDir)
		}
		if *staticDir != "" {
			reexecArgs = append(reexecArgs, "-static", *staticDir)
		}
		if *portFile != "" {
			reexecArgs = append(reexecArgs, "-port-file", *portFile)
		}

		if err := upgrade.Reexec(exePath, reexecArgs); err != nil {
			fmt.Fprintf(stderr, "serve: re-exec failed: %v\n", err)
			return 1
		}
		return 0

	case <-ctx.Done():
		shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutCtx)
		_ = ln.Close()
		mgr.CloseAll()
		return 0

	case err := <-errCh:
		_ = ln.Close()
		mgr.CloseAll()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Fprintf(stderr, "serve: %v\n", err)
			return 1
		}
		return 0
	}
}
