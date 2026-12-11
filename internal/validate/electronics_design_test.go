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

// A mate between two boards maps the pins of the connector of one to the
// connector of the other: with the pin map each signal meets its own, a
// swapped map is a mismatch on the first board's pin, and without a map the
// pins 3 and 4 of J1 find no port on pins 3 and 4 of P1, whose ports are
// unmated.
// Mutation: reading end b from the connector of end a reports the mapped mate.
// TRLC-LINKS: REQ-EMG-334
func TestMatesBetweenTwoBoards(t *testing.T) {
	if diags := electronicsFindings(t, twoBoards(`    pinMap: [{a: "3", b: "1"}, {a: "4", b: "2"}]`+"\n")...); len(diags) != 0 {
		t.Errorf("a mate of two boards by its pin map is reported:\n%s", diagLines(diags))
	}
	swapped := electronicsFindings(t, twoBoards(`    pinMap: [{a: "3", b: "2"}, {a: "4", b: "1"}]`+"\n")...)
	if !hasFinding(swapped, finding{"electronics.mate_pin_mismatch", "electronics.mates[0]", "pin 3 of J1 on BRD-NODE carries HWIF-HOST-I2C SDA (PORT-J1-SDA), but the mated pin 2 of P1 on BRD-BREAKOUT carries HWIF-HOST-I2C SCL"}) {
		t.Errorf("a swapped mate of two boards is not reported:\n%s", diagLines(swapped))
	}
	unmapped := electronicsFindings(t, twoBoards("")...)
	for _, want := range []string{"mated pin 3 of P1 on BRD-BREAKOUT has no port", "pin 1 of P1 on BRD-BREAKOUT carries HWIF-HOST-I2C SDA (PORT-P1-SDA), but no pin of J1"} {
		if !hasFinding(unmapped, finding{"electronics.mate_pin_mismatch", "electronics.mates[0]", want}) {
			t.Errorf("a mate without its pin map lacks %q:\n%s", want, diagLines(unmapped))
		}
	}
}

// twoBoards are the edits that add a breakout board whose connector P1
// carries the host I2C signals on pins 1 and 2, put the ports of J1 on the
// node board and mate J1 with P1 with the pin map.
func twoBoards(pinMap string) []testutil.Edit {
	lite := "    - {name: lite, dnp: [U3], description: Without the EEPROM}\n"
	breakoutPorts := "  - {id: PORT-P1-SDA, board: BRD-BREAKOUT, interface: HWIF-HOST-I2C, connector: P1, pin: \"1\", signal: SDA, net: I2C_SDA, direction: bidirectional, voltage: 3.3}\n" +
		"  - {id: PORT-P1-SCL, board: BRD-BREAKOUT, interface: HWIF-HOST-I2C, connector: P1, pin: \"2\", signal: SCL, net: I2C_SCL, direction: out, voltage: 3.3}\n"
	mate := "  mates:\n  - id: MATE-BREAKOUT\n    interface: HWIF-HOST-I2C\n    a: {board: BRD-NODE, connector: J1}\n    b: {board: BRD-BREAKOUT, connector: P1}\n" + pinMap
	return []testutil.Edit{
		electronicsEdit(lite, lite+"  - id: BRD-BREAKOUT\n    name: Sensor breakout\n    schematic: hardware/breakout.kicad_sch\n"),
		electronicsEdit("  - id: PORT-J1-SDA\n", "  - id: PORT-J1-SDA\n    board: BRD-NODE\n"),
		electronicsEdit("  - id: PORT-J1-SCL\n", "  - id: PORT-J1-SCL\n    board: BRD-NODE\n"),
		electronicsEdit("  rails:\n", breakoutPorts+"  rails:\n"),
		electronicsEdit("  generate:\n", mate+"  generate:\n"),
	}
}
