// ENGMODEL-OWNER-UNIT: FU-MCP-SERVER
package mcp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/testutil"
)

// model.patch never records that a person verified a datasheet value: a
// set, append or remove under verified, and a value that carries one, are
// refused and nothing is written; unsetting verified withdraws the claim
// and is not refused as a verification (ADR-EMG-337).
// TRLC-LINKS: REQ-EMG-380
func TestModelPatchNeverRecordsAVerification(t *testing.T) {
	dir := filepath.Dir(testutil.ElectronicsFixture(t))
	s := initializedServerAt(t, dir)
	path := filepath.Join(dir, "model", "electronics.yml")
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	verified := map[string]any{"by": "@hw-reviewer", "on": "2024-04-02"}
	source := map[string]any{"page": 2, "by": "ai", "verified": verified}
	for name, args := range map[string]map[string]any{
		"set a verifier":     {"document": "electronics", "id": "PART-TEMP", "write": true, "set": map[string]any{"i2c.source.verified": verified}},
		"set a verify field": {"document": "electronics", "id": "PART-REG", "write": true, "set": map[string]any{"thermal.source.verified.by": "@hw-reviewer"}},
		"set a carried one":  {"document": "electronics", "id": "PART-TEMP", "write": true, "set": map[string]any{"i2c.source": source}},
		"append a carried":   {"document": "electronics", "id": "PART-TEMP", "write": true, "append": map[string]any{"supplyPins": map[string]any{"pin": "VIO", "maxV": 3.6, "source": source}}},
	} {
		payload, isErr := s.callToolRaw(t, "model.patch", args)
		if !isErr || !strings.Contains(toString(payload["error"].(map[string]any)["message"]), "only a person verifies a datasheet value") {
			t.Errorf("%s must be refused because only a person verifies a value: %+v", name, payload)
		}
	}
	if after, _ := os.ReadFile(path); string(after) != string(before) {
		t.Fatal("a refused verification was written")
	}
	payload, _ := s.callToolRaw(t, "model.patch", map[string]any{"document": "electronics", "id": "PART-REG", "unset": []any{"supplyPins"}})
	if strings.Contains(toString(payload), "only a person verifies") {
		t.Errorf("an unset is refused as a verification: %+v", payload)
	}
}
