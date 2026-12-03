// ENGMODEL-OWNER-UNIT: FU-MCP-SERVER
package mcp

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// tierDecisionAccepted is the acceptance record given to DEC-TIER-MVP of
// the payments sample, and blockRisk the accepted SSO risk with a block
// acceptance for one revision.
const (
	tierDecisionAccepted = "  acceptedBy:\n    actor: '@payments-owner'\n    date: 2026-11-27\n    statement: tier answered at init\n    independence: author\n    role: decide\n"
	// examplePaymentsAcceptance is the acceptance record of DEC-TIER-MVP in
	// the payments sample, which tierDecisionAccepted replaces.
	examplePaymentsAcceptance = "  acceptedBy:\n    actor: \"@example-owner\"\n    date: \"2026-11-12\"\n    statement: Accepted by the owner of the example.\n    role: owner\n    independence: author\n"
	blockRisk                 = "    status: accepted\n    acceptsFindings: [pr.human_review_missing]\n    acceptedBy:\n      actor: ACT-PLATFORM-OPERATOR\n      date: 2026-11-27\n      statement: I accept the missing human review for this revision.\n      independence: other-person\n      revision: 0123456789abcdef0123456789abcdef01234567\n    likelihood: medium\n    impact: high\n    response: accept\n    owner: ACT-PLATFORM-OPERATOR\n"
)

// fixtureEdit replaces the first old text of a fixture file with new.
type fixtureEdit struct{ path, old, new string }

// apply makes the edit, failing when the fixture no longer holds old.
// ENGMODEL-LINKS: FU-MCP-SERVER
func (e fixtureEdit) apply(t *testing.T) {
	t.Helper()
	data, err := os.ReadFile(e.path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), e.old) {
		t.Fatalf("fixture changed: %q not found in %s", e.old, e.path)
	}
	if err := os.WriteFile(e.path, []byte(strings.Replace(string(data), e.old, e.new, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}

// entityRef is the ID of an entity and the kind model.entity must give it.
type entityRef struct{ id, kind string }

// entityJSON is the entity of a model.entity call as JSON text, after
// checking its kind.
// ENGMODEL-LINKS: FU-MCP-SERVER
func entityJSON(t *testing.T, s *Server, ref entityRef) string {
	t.Helper()
	payload := s.callToolPayload(t, "model.entity", map[string]any{"entityId": ref.id})
	if payload["exists"] != true || payload["kind"] != ref.kind {
		t.Fatalf("model.entity %s: want an existing %s, got %+v", ref.id, ref.kind, payload)
	}
	data, err := json.Marshal(payload["entity"])
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// model.entity returns a decision by ID with its acceptedBy record, and a
// risk with its acceptsFindings and a record with independence and revision.
// Mutation: dropping the decision lookup from authoredEntity makes
// DEC-TIER-MVP unknown.
// TRLC-LINKS: REQ-EMG-235
// ENGMODEL-LINKS: FU-MCP-SERVER
func TestModelEntityShowsAcceptanceRecords(t *testing.T) {
	dir := copyPaymentsTree(t)
	fixtureEdit{filepath.Join(dir, "model", "decisions.yml"), examplePaymentsAcceptance, tierDecisionAccepted}.apply(t)
	fixtureEdit{filepath.Join(dir, "model", "assurance.yml"), ssoRiskBlock, blockRisk}.apply(t)
	s := initializedServerAt(t, dir)
	decision := entityJSON(t, s, entityRef{"DEC-TIER-MVP", "decision"})
	check(t, "model.entity decision lacks its acceptance").textHas(decision, `"AcceptedBy":{`, `"Actor":"@payments-owner"`, `"Independence":"author"`, `"Role":"decide"`)
	risk := entityJSON(t, s, entityRef{"RISK-PAYMENTS-SSO-MFA-GAP", "risk"})
	check(t, "model.entity risk lacks its block acceptance").textHas(risk, `"AcceptsFindings":["pr.human_review_missing"]`, `"Revision":"0123456789abcdef0123456789abcdef01234567"`, `"Independence":"other-person"`)
}
