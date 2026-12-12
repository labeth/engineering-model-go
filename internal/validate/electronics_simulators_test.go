// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate_test

import (
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/testutil"
	. "github.com/labeth/engineering-model-go/internal/validate"
)

// The board and the unit of a simulator must name a board and a functional
// unit; a duplicate simulator ID is a duplicate ID.
// Mutation: dropping simulatorRefs from references() leaves the probes
// without a finding.
// TRLC-LINKS: REQ-EMG-339
func TestSimulatorReferencesResolve(t *testing.T) {
	expectDesign(t, []designCase{
		{"unknown board", []testutil.Edit{electronicsEdit("    board: BRD-NODE\n    kind: firmware_emulator", "    board: BRD-NONE\n    kind: firmware_emulator")},
			finding{codeElectronicsReference, "electronics.simulators[0].board", "BRD-NONE"}},
		{"unknown unit", []testutil.Edit{electronicsEdit("    unit: FU-NODE-SIM\n", "    unit: FU-NONE\n")},
			finding{codeElectronicsReference, "electronics.simulators[1].unit", "FU-NONE"}},
		{"unit of another kind", []testutil.Edit{electronicsEdit("    unit: FU-NODE-SIM\n", "    unit: HW-NODE-BOARD\n")},
			finding{codeElectronicsReference, "electronics.simulators[1].unit", "is a hardware_item"}},
		{"duplicate ID", []testutil.Edit{electronicsEdit("  - id: SIM-NODE-HOST\n", "  - id: SIM-NODE-RENODE\n")},
			finding{"model.duplicate_id", "", "SIM-NODE-RENODE"}},
	})
}

// The schema holds a simulator to its kind and source: an unknown kind or
// source, an in-project simulator without a unit or with a tool or covers,
// and an external one without a tool or a configuration file, or with a
// unit, do not load.
// Mutation: dropping a conditional block of #BoardSimulator loads a case.
// TRLC-LINKS: REQ-EMG-339
func TestSimulatorSchemaHoldsKindAndSource(t *testing.T) {
	cases := map[string][2]string{
		"unknown kind":          {"    kind: host_model\n", "    kind: emulator\n"},
		"unknown source":        {"    source: project\n", "    source: vendor\n"},
		"project without unit":  {"    unit: FU-NODE-SIM\n", ""},
		"project with covers":   {"    unit: FU-NODE-SIM\n", "    unit: FU-NODE-SIM\n    covers: [U2]\n"},
		"project with a tool":   {"    unit: FU-NODE-SIM\n", "    unit: FU-NODE-SIM\n    tool: {name: renode, version: 1.15.3}\n"},
		"external without tool": {"    tool: {name: renode,", "    toolx: {name: renode,"},
		"external without file": {"    config: sim/node.repl\n", ""},
		"external with a unit":  {"    config: sim/node.repl\n", "    config: sim/node.repl\n    unit: FU-NODE-SIM\n"},
		"tool without a name":   {"tool: {name: renode,", "tool: {"},
		"ID of another prefix":  {"  - id: SIM-NODE-HOST\n", "  - id: SIMX-NODE-HOST\n"},
	}
	for name, c := range cases {
		manifest := testutil.ElectronicsFixture(t, electronicsEdit(c[0], c[1]))
		if _, err := model.LoadBundle(manifest); err == nil || !strings.Contains(err.Error(), "simulators") {
			t.Errorf("%s: load error = %v, want one at electronics.simulators", name, err)
		}
	}
}

// The simulator codes have the tier rows of ADR-EMG-330: a board without a
// simulator, an uncovered part and a simulator without its code or
// configuration are deferred at poc and prototype, warnings at mvp and
// errors from product; an unpinned tool is a warning up to mvp and an
// error from product; an unknown marker is no tier row (an error at every
// tier).
// Mutation: another row for one of the codes fails its line.
// TRLC-LINKS: REQ-EMG-341, REQ-EMG-342
func TestSimulatorCodesFollowTheirTierRows(t *testing.T) {
	want := map[string]string{
		"electronics.simulator_missing":           "deferred deferred warning error error",
		"electronics.simulator_part_uncovered":    "deferred deferred warning error error",
		"electronics.simulator_unit_missing":      "deferred deferred warning error error",
		"electronics.simulator_config_missing":    "deferred deferred warning error error",
		"electronics.simulator_external_unpinned": "warning warning warning error error",
	}
	got := tierRowsOf(want)
	for code, row := range want {
		if got[code] != row {
			t.Errorf("%s = %q, want %q", code, got[code], row)
		}
	}
	if TierKeyed("electronics.simulator_marker_unknown") {
		t.Errorf("simulator_marker_unknown is tier keyed")
	}
}

// tierRowsOf are the severities of the tier rows of the codes, by code.
func tierRowsOf(codes map[string]string) map[string]string {
	got := map[string]string{}
	for _, r := range TierPolicy() {
		if _, ok := codes[r.Code]; ok {
			got[r.Code] = strings.Join(r.Severities[:], " ")
		}
	}
	return got
}

// Every simulator code has a remedy.
// Mutation: dropping a remedy fails its code.
// TRLC-LINKS: REQ-EMG-340, REQ-EMG-341, REQ-EMG-342
func TestSimulatorCodesHaveRemedies(t *testing.T) {
	for _, code := range []string{"electronics.simulator_missing", "electronics.simulator_part_uncovered", "electronics.simulator_external_unpinned",
		"electronics.simulator_config_missing", "electronics.simulator_marker_unknown", "electronics.simulator_unit_missing"} {
		if ElectronicsRemedy(code) == "" {
			t.Errorf("%s has no remedy", code)
		}
	}
}
