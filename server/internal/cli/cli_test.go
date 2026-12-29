package cli

import (
	"strings"
	"testing"

	"partybox/server/internal/protocol"
)

func TestEveryCommandHasCLI(t *testing.T) {
	handlers := registeredWSHandlers()
	seen := make(map[string]bool)
	for _, spec := range protocol.AllCommands() {
		key := strings.Join(spec.CLIPath, " ")
		if _, ok := handlers[key]; !ok {
			t.Errorf("WebSocket command %q declares CLI path %q which has no handler in registeredWSHandlers()", spec.WireType, key)
		}
		seen[key] = true
	}
	for key := range handlers {
		if !seen[key] {
			t.Errorf("CLI handler %q is registered in registeredWSHandlers() but missing from protocol.AllCommands()", key)
		}
	}
}

func TestEveryHTTPEndpointHasCLI(t *testing.T) {
	handlers := registeredHTTPHandlers()
	seen := make(map[string]bool)
	for _, ep := range protocol.AllHTTPEndpoints() {
		key := strings.Join(ep.CLIPath, " ")
		if _, ok := handlers[key]; !ok {
			t.Errorf("HTTP endpoint %s %s declares CLI path %q which has no handler in registeredHTTPHandlers()", ep.Method, ep.Pattern, key)
		}
		seen[key] = true
	}
	for key := range handlers {
		if !seen[key] {
			t.Errorf("CLI handler %q is registered in registeredHTTPHandlers() but missing from protocol.AllHTTPEndpoints()", key)
		}
	}
}
