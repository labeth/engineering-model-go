// ENGMODEL-OWNER-UNIT: FU-MCP-SERVER
package mcp

import (
	"encoding/json"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/testutil"
)

// kindModelServer is a server on a module whose requirement REQ-REL is
// relational with evidence test and whose REQ-PLAIN has no kind.
func kindModelServer(t *testing.T) *Server {
	t.Helper()
	dir := t.TempDir()
	testutil.WriteV2ModuleFiles(t, dir, testutil.V2Module{Path: "example.com/kinds@v0", Version: "v0.1.0", ModelID: "KINDS", Architecture: "  functionalUnits: []\n"})
	testutil.WriteFile(t, filepath.Join(dir, "model", "requirements.yml"), "schemaVersion: 3\nlintRun: {mode: guided}\nrequirements:\n"+
		"  - id: REQ-REL\n    text: The system shall write the same map file for the same inputs.\n    kind: relational\n    evidence: [test]\n"+
		"  - id: REQ-PLAIN\n    text: The system shall log.\n")
	return initializedServerAt(t, dir)
}

// requirements.get returns the kind fields with the requirement and its
// effective kind, reaction for a requirement without kind.
// Mutation: dropping the kind entry of the card fails this test.
// TRLC-LINKS: REQ-EMG-279
// ENGMODEL-LINKS: FU-MCP-SERVER
func TestRequirementsGetReturnsTheKindFields(t *testing.T) {
	s := kindModelServer(t)
	card := s.callToolPayload(t, "requirements.get", map[string]any{"requirementId": "REQ-REL"})
	requirement, _ := card["requirement"].(map[string]any)
	if card["kind"] != "relational" || requirement["kind"] != "relational" || !slices.Equal(anyStrings(requirement["evidence"]), []string{"test"}) {
		t.Fatalf("REQ-REL card: kind %v, requirement %+v", card["kind"], requirement)
	}
	if plain := s.callToolPayload(t, "requirements.get", map[string]any{"requirementId": "REQ-PLAIN"}); plain["kind"] != "reaction" {
		t.Fatalf("REQ-PLAIN card kind = %v, want reaction", plain["kind"])
	}
}

// model.authoringContract lists the kind fields of a requirement, the
// requirementDeadline field set and the enums requirement.kind and
// requirement.evidence.
// Mutation: dropping requirementDeadline from fieldSetTypes or an enum from
// enumTables fails this test.
// TRLC-LINKS: REQ-EMG-279
// ENGMODEL-LINKS: FU-MCP-SERVER, DO-MODEL-AUTHORING-CONTRACT
func TestAuthoringContractListsTheKindFields(t *testing.T) {
	payload := kindModelServer(t).callToolPayload(t, "model.authoringContract", map[string]any{})
	data, _ := json.Marshal(payload["rules"])
	var rules struct {
		Enums     map[string][]string `json:"enums"`
		FieldSets map[string][]string `json:"fieldSets"`
	}
	if err := json.Unmarshal(data, &rules); err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"kind", "forEach", "deadline", "until", "after", "evidence"} {
		if !slices.Contains(rules.FieldSets["requirement"], field) {
			t.Errorf("requirement field set %v lacks %s", rules.FieldSets["requirement"], field)
		}
	}
	if got := strings.Join(rules.FieldSets["requirementDeadline"], ","); got != "bound,unit,clock" {
		t.Errorf("requirementDeadline field set = %s, want bound,unit,clock", got)
	}
	if got := strings.Join(rules.Enums["requirement.kind"], ","); got != "bounded-response,invariant,liveness,parametric,reaction,relational" {
		t.Errorf("enum requirement.kind = %s", got)
	}
	if got := strings.Join(rules.Enums["requirement.evidence"], ","); got != "analysis,test,translation-validation" {
		t.Errorf("enum requirement.evidence = %s", got)
	}
}

// anyStrings converts a decoded JSON list to strings.
func anyStrings(v any) []string {
	list, _ := v.([]any)
	out := make([]string, 0, len(list))
	for _, x := range list {
		s, _ := x.(string)
		out = append(out, s)
	}
	return out
}
