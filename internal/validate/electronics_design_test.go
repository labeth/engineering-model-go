// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate_test

import (
	"fmt"
	"testing"

	"github.com/labeth/engineering-model-go/internal/testutil"
)

// designCase is one edit of the electronics fixture and the finding it
// must give.
type designCase struct {
	name  string
	edits []testutil.Edit
	want  finding
}

// expectDesign checks each case on the electronics fixture.
func expectDesign(t *testing.T, cases []designCase) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if diags := electronicsFindings(t, c.edits...); !hasFinding(diags, c.want) {
				t.Errorf("no %s at %s with %q:\n%s", c.want.code, c.want.path, c.want.fragment, diagLines(diags))
			}
		})
	}
}

// The power tree adds the input current of a regulator to the rail it
// draws from, rejects a loop and checks the LDO's dropout and junction
// temperature.
// Mutation: leaving the regulator out of the demand of its input rail lets
// the overloaded 5 V rail pass.
// TRLC-LINKS: REQ-EMG-331
func TestPowerTreeAndRegulators(t *testing.T) {
	expectDesign(t, []designCase{
		{"input rail carries the regulator", []testutil.Edit{
			electronicsEdit("{block: BLK-SENSOR, currentA: 0.012}", "{block: BLK-SENSOR, currentA: 0.12}"),
			electronicsEdit("    maxCurrentA: 0.5\n", "    maxCurrentA: 0.15\n")},
			finding{"electronics.rail_overloaded", "electronics.rails[0]", "RAIL-5V"}},
		{"loop", []testutil.Edit{electronicsEdit("    maxCurrentA: 0.5\n", "    maxCurrentA: 0.5\n    supply: {kind: ldo, from: RAIL-3V3}\n")},
			finding{"electronics.power_tree_invalid", "electronics.rails[", "loop"}},
		{"dropout", []testutil.Edit{electronicsEdit("dropoutV: 1.1", "dropoutV: 1.6")},
			finding{"electronics.regulator_dropout", "electronics.rails[1].supply", "PART-REG"}},
		{"thermal", []testutil.Edit{electronicsEdit("thetaJA: 60", "thetaJA: 2000")},
			finding{"electronics.regulator_thermal", "electronics.rails[1].supply", "above its maximum of 125"}},
	})
	if diags := electronicsFindings(t); len(diags) != 0 {
		t.Errorf("the clean fixture has findings:\n%s", diagLines(diags))
	}
}

// An end-of-life part needs an accepted decision; variants have one
// default and unique names; a constraint names its reason.
// TRLC-LINKS: REQ-EMG-326, REQ-EMG-328, REQ-EMG-335
func TestPartLifecycleVariantsAndReasons(t *testing.T) {
	expectDesign(t, []designCase{
		{"eol part", []testutil.Edit{electronicsEdit("    lifecycle: nrnd\n", "    lifecycle: eol\n")},
			finding{"electronics.part_eol", "electronics.parts[2].lifecycle", "PART-EEPROM"}},
		{"two defaults", []testutil.Edit{electronicsEdit("{name: lite, dnp", "{name: lite, default: true, dnp")},
			finding{"electronics.variant_mismatch", "electronics.boards[0].variants", "2 default variants"}},
		{"repeated name", []testutil.Edit{electronicsEdit("{name: lite, dnp", "{name: full, dnp")},
			finding{"electronics.variant_mismatch", "electronics.boards[0].variants[1].name", "full"}},
		{"no reason", []testutil.Edit{electronicsEdit("    reasons: [REQ-NODE-004]\n", "")},
			finding{"electronics.constraint_unreasoned", "electronics.constraints[0].reasons", "CON-POWER-WIDTH"}},
	})
	kept := electronicsFindings(t, electronicsEdit("    lifecycle: nrnd\n", "    lifecycle: eol\n    lifecycleDecision: ADR-NODE-001\n"))
	if hasFinding(kept, finding{"electronics.part_eol", "", ""}) {
		t.Errorf("an eol part kept by an accepted decision is reported:\n%s", diagLines(kept))
	}
}

// A mate joins two connectors pin for pin or by its pin map; a pin whose
// mated pin carries another signal is a mismatch.
// Mutation: ignoring the pin map lets the swap pass.
// TRLC-LINKS: REQ-EMG-334
func TestBoardMatesCarryTheSameSignals(t *testing.T) {
	mate := "  mates:\n  - id: MATE-HOST\n    interface: HWIF-HOST-I2C\n    a: {board: BRD-NODE, connector: J1}\n    b: {board: BRD-NODE, connector: J1}\n%s  generate:\n"
	straight := electronicsFindings(t, electronicsEdit("  generate:\n", fmt.Sprintf(mate, "")))
	if hasFinding(straight, finding{"electronics.mate_pin_mismatch", "", ""}) {
		t.Errorf("a straight mate is reported:\n%s", diagLines(straight))
	}
	swapped := electronicsFindings(t, electronicsEdit("  generate:\n", fmt.Sprintf(mate, "    pinMap: [{a: \"3\", b: \"4\"}, {a: \"4\", b: \"3\"}]\n")))
	if !hasFinding(swapped, finding{"electronics.mate_pin_mismatch", "electronics.mates[0]", "pin 3 of J1"}) {
		t.Errorf("a swapped mate is not reported:\n%s", diagLines(swapped))
	}
}
