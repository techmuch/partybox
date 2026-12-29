.PHONY: test test-go test-client dev server client build build-pi install install-client simulate

PORT ?= 8080
PORT_FILE := $(CURDIR)/.server-port

# Calendar Version (CalVer): YYYY.MM.DD.HHMM (UTC) — override via VERSION=...
VERSION ?= $(shell date -u +%Y.%m.%d.%H%M)
LDFLAGS := -s -w -X partybox/server/internal/protocol.AppVersion=$(VERSION)

# Detect host OS for cross-platform `make install` (macOS, Linux, Windows)
ifeq ($(OS),Windows_NT)
  DETECTED_OS := Windows
  BIN_EXT := .exe
else
  UNAME_S := $(shell uname -s 2>/dev/null || echo Unknown)
  ifneq (,$(findstring MINGW,$(UNAME_S))$(findstring MSYS,$(UNAME_S))$(findstring CYGWIN,$(UNAME_S)))
    DETECTED_OS := Windows
    BIN_EXT := .exe
  else
    DETECTED_OS := $(UNAME_S)
    BIN_EXT :=
  endif
endif

install-client:
	@if [ -f client/package.json ] && [ ! -d client/node_modules ]; then \
		cd client && npm install; \
	fi

test-go:
	cd server && go vet ./... && go test -race ./...

test-client: install-client
	@if [ -f client/package.json ]; then \
		cd client && npx tsc --noEmit && npx vitest run; \
	fi

test: test-go test-client

server:
	cd server && go run -ldflags "-X partybox/server/internal/protocol.AppVersion=$(VERSION)" ./cmd/partybox serve -addr :$(PORT)

client: install-client
	cd client && npx vite

dev: install-client
	@rm -f $(PORT_FILE); \
	trap 'kill 0' INT TERM EXIT; \
	(cd server && go run -ldflags "-X partybox/server/internal/protocol.AppVersion=$(VERSION)" ./cmd/partybox serve -addr :$(PORT) -port-file $(PORT_FILE) -open=false) & \
	for i in $$(seq 1 300); do [ -s $(PORT_FILE) ] && break; sleep 0.1; done; \
	if [ ! -s $(PORT_FILE) ]; then echo "server failed to start"; exit 1; fi; \
	SERVER_PORT=$$(cat $(PORT_FILE)); \
	echo ">> PartyBox Console v$(VERSION) on port $$SERVER_PORT. Starting Vite dev server..."; \
	(cd client && PARTYBOX_PORT=$$SERVER_PORT npx vite) & \
	wait

build: install-client
	@if [ -f client/package.json ]; then \
		cd client && npx vite build --outDir ../server/internal/assets/embed/dist --emptyOutDir; \
	fi
	cd server && CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o ../partybox$(if $(filter windows,$(GOOS)),.exe,$(BIN_EXT)) ./cmd/partybox
	@echo "Built ./partybox$(BIN_EXT) (v$(VERSION)) — run it to launch PartyBox Console; partybox help for CLI"

# Cross-compile self-contained Linux ARM64 binary for Raspberry Pi (Pi 3/4/5 64-bit OS)
build-pi: install-client
	cd client && npx vite build --outDir ../server/internal/assets/embed/dist --emptyOutDir
	cd server && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags "$(LDFLAGS)" -o ../partybox-linux-arm64 ./cmd/partybox
	@echo "Built ./partybox-linux-arm64 (v$(VERSION)) for Raspberry Pi (64-bit)!"

# Install atomically into the OS-appropriate binary location (macOS, Linux, Windows).
# Atomic temp-file + rename ensures a running PartyBox server never hits ETXTBSY
# and immediately detects the upgrade to prompt TV & Phones to restart!
install: build
	@set -eu; \
	DEST_DIR="$(INSTALL_DIR)"; \
	if [ -z "$$DEST_DIR" ]; then \
		if [ "$(DETECTED_OS)" = "Darwin" ]; then \
			if [ -d /opt/homebrew/bin ] && [ -w /opt/homebrew/bin ]; then \
				DEST_DIR="/opt/homebrew/bin"; \
			elif [ -d /usr/local/bin ] && [ -w /usr/local/bin ]; then \
				DEST_DIR="/usr/local/bin"; \
			else \
				DEST_DIR="$$HOME/.local/bin"; \
			fi; \
		elif [ "$(DETECTED_OS)" = "Windows" ]; then \
			BASE="$${LOCALAPPDATA:-$$HOME/AppData/Local}"; \
			DEST_DIR="$$BASE/Programs/PartyBox"; \
		else \
			if [ -d /usr/local/bin ] && [ -w /usr/local/bin ]; then \
				DEST_DIR="/usr/local/bin"; \
			else \
				DEST_DIR="$$HOME/.local/bin"; \
			fi; \
		fi; \
	fi; \
	mkdir -p "$$DEST_DIR"; \
	TARGET="$$DEST_DIR/partybox$(BIN_EXT)"; \
	TMP="$$DEST_DIR/.partybox.install.$$$$$(BIN_EXT)"; \
	cp "./partybox$(BIN_EXT)" "$$TMP"; \
	chmod 0755 "$$TMP" 2>/dev/null || true; \
	mv -f "$$TMP" "$$TARGET"; \
	echo "Installed PartyBox v$(VERSION) -> $$TARGET"; \
	case ":$$PATH:" in \
		*":$$DEST_DIR:"*) echo "Ready! Run 'partybox' from anywhere (version: $$($$TARGET version --local))." ;; \
		*) echo "Note: add $$DEST_DIR to your PATH to run 'partybox' from any terminal." ;; \
	esac

PLAYERS ?= 5
DELAY ?= 0
simulate: build
	node scripts/simulate-match.mjs --players $(PLAYERS) --delay $(DELAY)
