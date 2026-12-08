// ENGMODEL-OWNER-UNIT: FU-MCP-SERVER
package mcp

import (
	"path/filepath"
	"testing"
)

// An initialize request without initializationOptions.modelPath loads the
// server's default model path; an explicit modelPath wins over it, and a
// server without a default stays without a model.
// Mutation: ignoring the default, or letting it override the request's
// modelPath, fails this test.
// TRLC-LINKS: REQ-EMG-007
// ENGMODEL-LINKS: FU-MCP-SERVER
func TestInitializeFallsBackToTheDefaultModelPath(t *testing.T) {
	payments, err := filepath.Abs(filepath.Join("..", "..", "examples", "payments-engineering-sample", "engmod.yml"))
	if err != nil {
		t.Fatal(err)
	}
	dalc, err := filepath.Abs(filepath.Join("..", "..", "examples", "dal-c-flight-control-sample", "engmod.yml"))
	if err != nil {
		t.Fatal(err)
	}
	initialize := func(s *Server, params map[string]any) {
		t.Helper()
		if resp := rpcCall(t, s, map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": params}); resp["error"] != nil {
			t.Fatalf("initialize: %+v", resp["error"])
		}
	}

	s := NewServer()
	s.SetDefaultModelPath(payments)
	initialize(s, map[string]any{})
	if s.bundle == nil || s.modelPath != payments {
		t.Fatalf("no modelPath: loaded %q, want the default %q", s.modelPath, payments)
	}

	explicit := NewServer()
	explicit.SetDefaultModelPath(payments)
	initialize(explicit, map[string]any{"initializationOptions": map[string]any{"modelPath": dalc}})
	if explicit.modelPath != dalc {
		t.Fatalf("explicit modelPath: loaded %q, want %q", explicit.modelPath, dalc)
	}

	none := NewServer()
	initialize(none, map[string]any{})
	if none.bundle != nil {
		t.Fatalf("no default: loaded %q, want no model", none.modelPath)
	}
}
