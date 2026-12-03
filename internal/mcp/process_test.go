// ENGMODEL-OWNER-UNIT: FU-MCP-SERVER
package mcp

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// processServer is a server initialized with the company module of a copy
// of the process family example.
func processServer(t *testing.T) *Server {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("..", "..", "examples", "process-family"))); err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(dir, "repos", "company")
	s := NewServer()
	resp := rpcCall(t, s, map[string]any{"jsonrpc": "2.0", "id": 1, "method": "initialize",
		"params": map[string]any{"initializationOptions": map[string]any{"modelPath": filepath.Join(base, "engmod.yml"), "repoRoot": base}}})
	if resp["error"] != nil {
		t.Fatalf("initialize: %+v", resp["error"])
	}
	return s
}

// jsonText is the JSON of a value, for substring checks.
func jsonText(t *testing.T, v any) string {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// The process tools answer from the composed projection: a flow by alias,
// a step with its binding, its criteria, the clauses a step maps and the
// steps that map a clause, and the coverage of one standard rolled up from
// a flow at a tier.
// TRLC-LINKS: REQ-EMG-273
func TestProcessTools(t *testing.T) {
	s := processServer(t)
	cases := []struct {
		tool string
		args map[string]any
		want string
	}{
		{"process.flow", map[string]any{"flowId": "delivery::PROC-CHANGE"}, `"ref":"models.example.com/flows/delivery@v0::PROC-CHANGE"`},
		{"process.step", map[string]any{"stepId": "PROC-CHANGE/REQS"}, `"ref":"models.example.com/flows/delivery@v0::MB-CHANGE-REQS"`},
		{"process.criteria", map[string]any{"stepId": "PROC-CHANGE/DECIDE"}, `"text":"The decider is not the author."`},
		{"process.clauses", map[string]any{"stepId": "PROC-CHANGE/REQS"}, `"clause":"models.example.com/standards/example@v0::STD-EXQ/4.4"`},
		{"process.clauses", map[string]any{"clauseId": "PW.7"}, `"source":"models.example.com/flows/delivery@v0::PROC-REVIEW/COMMENT"`},
		{"process.coverage", map[string]any{"standardId": "std::STD-EXSEC", "flowId": "delivery::PROC-REVIEW", "tier": "mvp"}, `"counts":{"clauses":5,"covered":1,"external":0,"gap":4`},
	}
	for _, tc := range cases {
		t.Run(tc.tool, func(t *testing.T) {
			if got := jsonText(t, s.callToolPayload(t, tc.tool, tc.args)); !strings.Contains(got, tc.want) {
				t.Fatalf("%s\nwants %s", got, tc.want)
			}
		})
	}
}

// A process tool refuses an unknown flow, a step that no module defines and
// an argument it does not take.
// TRLC-LINKS: REQ-EMG-273, REQ-EMG-008
func TestProcessToolErrors(t *testing.T) {
	s := processServer(t)
	for _, tc := range []struct {
		tool string
		args map[string]any
	}{
		{"process.flow", map[string]any{"flowId": "PROC-NONE"}},
		{"process.step", map[string]any{"stepId": "PROC-CHANGE/NONE"}},
	} {
		if _, isErr := s.callToolRaw(t, tc.tool, tc.args); !isErr {
			t.Errorf("%s %v: no error", tc.tool, tc.args)
		}
	}
	resp := rpcCall(t, s, map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/call",
		"params": map[string]any{"name": "process.coverage", "arguments": map[string]any{"level": "A2"}}})
	if resp["error"] == nil {
		t.Fatal("process.coverage accepted the argument level")
	}
}
