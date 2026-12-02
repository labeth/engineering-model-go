// ENGMODEL-OWNER-UNIT: FU-MCP-SERVER
package mcp

// Kani proof harnesses in the MCP tools (REQ-EMG-253): tests.forRequirement
// lists the harnesses that link a requirement apart from its tests, and
// trace.matrix carries the proof state of each row and the summary counts.

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// proofsMCPServer is the Quint payments fixture with a Rust crate whose
// harness links REQ-PAYMENTS-001 and a Rust test that links REQ-PAYMENTS-002.
func proofsMCPServer(t *testing.T) *Server {
	t.Helper()
	root := formalFixtureRoot(t)
	files := map[string]string{
		"crate/Cargo.toml": "[package]\nname = \"pay\"\nversion = \"0.1.0\"\n",
		"crate/src/lib.rs": "// ENGMODEL-OWNER-UNIT: FU-PAYMENTS-AUTH\n// TRLC-" + "LINKS: REQ-PAYMENTS-001\npub fn grant(x: u8) -> u8 { x }\n" +
			"#[cfg(kani)]\nmod proofs {\n    // TRLC-" + "LINKS: REQ-PAYMENTS-001\n    #[kani::proof]\n    fn grant_keeps() { let x = kani::any(); assert!(super::grant(x) == x); }\n}\n",
		"crate/tests/grant.rs": "// TRLC-" + "LINKS: REQ-PAYMENTS-002\n#[test]\nfn grants() {}\n",
	}
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return initializeModelAt(t, root)
}

// tests.forRequirement lists a harness under proofs with kind proof, never
// under tests, and a test under tests only.
// TRLC-LINKS: REQ-EMG-253
func TestTestsForRequirementListsProofsApart(t *testing.T) {
	s := proofsMCPServer(t)
	tests, proofs, _ := s.testsAndProofsForRequirement("REQ-PAYMENTS-001")
	requireEqual(t, []int{len(tests), len(proofs)}, []int{0, 1})
	requireEqual(t, []any{proofs[0]["path"], proofs[0]["kind"]}, []any{"crate/src/lib.rs", "proof"})
	tests, proofs, _ = s.testsAndProofsForRequirement("REQ-PAYMENTS-002")
	requireEqual(t, []int{len(tests), len(proofs)}, []int{1, 0})
}

// trace.matrix gives a proof-linked row its harnesses with the result of the
// run record (none here: unrecorded) and counts it in the summary.
// TRLC-LINKS: REQ-EMG-253
func TestTraceMatrixShowsProofs(t *testing.T) {
	payload, err := proofsMCPServer(t).traceMatrix(false)
	if err != nil {
		t.Fatal(err)
	}
	row := traceRowsByID(map[string]any{"requirements": toAnySlice(payload["requirements"])})["REQ-PAYMENTS-001"]
	summary := payload["summary"].(map[string]any)
	requireEqual(t, []any{row["proofLinked"], row["proved"], summary["proofLinked"], summary["proved"]}, []any{true, false, 1, 0})
}

// toAnySlice turns the rows of a payload into the form traceRowsByID reads.
func toAnySlice(rows any) []any {
	var out []any
	for _, row := range rows.([]map[string]any) {
		out = append(out, row)
	}
	return out
}

// requireEqual fails unless got deeply equals want.
func requireEqual[T any](t *testing.T, got, want T) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}
