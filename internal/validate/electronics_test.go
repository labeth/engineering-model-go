// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate_test

import (
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/testutil"
	. "github.com/labeth/engineering-model-go/internal/validate"
)

// The codes the tests expect.
const (
	codeElectronicsReference = "electronics.reference_unknown"
	codePortSignalMismatch   = "electronics.port_signal_mismatch"
	codeSignalWithoutPort    = "electronics.signal_without_port"
	codeRailOverloaded       = "electronics.rail_overloaded"
	codeRailOutOfRequirement = "electronics.rail_out_of_requirement"
	codePartIncomplete       = "electronics.part_incomplete"
	codeI2CAddressDuplicate  = "electronics.i2c_address_duplicate"
	codeConstraintInvalid    = "electronics.constraint_invalid"
	codeQuantityMissing      = "requirement.quantity_missing"
)

// electronicsModel is the fixture document the edits apply to.
const electronicsModel = "model/electronics.yml"

// electronicsFindings loads the electronics fixture with the edits and
// returns its electronics and requirement kind diagnostics.
func electronicsFindings(t *testing.T, edits ...testutil.Edit) []Diagnostic {
	t.Helper()
	b, err := model.LoadBundle(testutil.ElectronicsFixture(t, edits...))
	if err != nil {
		t.Fatal(err)
	}
	var out []Diagnostic
	for _, d := range Bundle(b) {
		if strings.HasPrefix(d.Code, "electronics.") || strings.HasPrefix(d.Code, "requirement.") || d.Code == "model.duplicate_id" {
			out = append(out, d)
		}
	}
	return out
}

// electronicsEdit is an edit of the electronics document of the fixture.
func electronicsEdit(old, new string) testutil.Edit {
	return testutil.Edit{File: electronicsModel, Old: old, New: new}
}

// finding is a code, a path prefix and a fragment of a message.
type finding struct {
	code, path, fragment string
}

// hasFinding reports whether a diagnostic of the code is at the path and
// says the fragment.
func hasFinding(diags []Diagnostic, f finding) bool {
	for _, d := range diags {
		if d.Code == f.code && strings.HasPrefix(d.Path, f.path) && strings.Contains(d.Message, f.fragment) {
			return true
		}
	}
	return false
}

// diagLines renders diagnostics for a failure message.
func diagLines(diags []Diagnostic) string {
	var out []string
	for _, d := range diags {
		out = append(out, d.Line())
	}
	return strings.Join(out, "\n")
}

// The fixture is clean, and every reference field of the electronics
// document reports a value that names nothing, or a record of the wrong
// kind, at its path (the probes refs.go marks checkedByElectronics).
// Mutation: dropping one field from references() leaves its probe without a
// finding.
// TRLC-LINKS: REQ-EMG-310
func TestElectronicsReferencesResolve(t *testing.T) {
	if diags := electronicsFindings(t); len(diags) != 0 {
		t.Fatalf("the clean fixture has findings:\n%s", diagLines(diags))
	}
	probes := []struct {
		old, new, path string
	}{
		{"    hardwareItem: HW-NODE-BOARD\n", "    hardwareItem: HW-NONE\n", "electronics.boards[0].hardwareItem"},
		{"    board: BRD-NODE\n    sheet: /\n", "    board: BRD-NONE\n    sheet: /\n", "electronics.blocks[0].board"},
		{"    realizes: [FU-HOST-LINK]\n", "    realizes: [REQ-NODE-001]\n", "electronics.blocks[0].realizes[0]"},
		{"    interface: HWIF-HOST-I2C\n    connector: J1\n    pin: \"3\"", "    interface: IF-SENSOR-DRIVER\n    connector: J1\n    pin: \"3\"", "electronics.ports[0].interface"},
		{"    source: BLK-POWER\n", "    source: FU-POWER\n", "electronics.rails[1].source"},
		{"{block: BLK-POWER, currentA: 0.05}", "{block: BLK-NONE, currentA: 0.05}", "electronics.rails[0].loads[0].block"},
		{"    netClass: NC-POWER\n", "    netClass: NC-NONE\n", "electronics.constraints[0].netClass"},
		{"    reasons: [REQ-NODE-004]\n", "    reasons: [RAIL-5V]\n", "electronics.constraints[0].reasons[0]"},
		{"i2c: {interface: HWIF-HOST-I2C, address: 0x48}", "i2c: {interface: HWIF-NONE, address: 0x48}", "electronics.parts[1].i2c.interface"},
		{"    requirements: [REQ-NODE-002]\n", "    requirements: [REQ-NODE-999]\n", "electronics.verifications[3].requirements[0]"},
		{"    kind: test\n", "    kind: test\n    board: BRD-NONE\n", "electronics.verifications[3].board"},
		{"    connector: J1\n    pin: \"3\"", "    board: BRD-NONE\n    connector: J1\n    pin: \"3\"", "electronics.ports[0].board"},
		{"    source: BLK-POWER\n", "    source: BLK-POWER\n    board: BRD-NONE\n", "electronics.rails[1].board"},
		{"part: PART-REG, from: RAIL-5V}", "part: PART-REG, from: RAIL-NONE}", "electronics.rails[1].supply.from"},
		{"part: PART-REG, from: RAIL-5V}", "part: PART-NONE, from: RAIL-5V}", "electronics.rails[1].supply.part"},
		{"    lifecycle: nrnd\n", "    lifecycle: nrnd\n    lifecycleDecision: REQ-NODE-001\n", "electronics.parts[2].lifecycleDecision"},
		{"dnp: [U3],", "dnp: [U3], substitutions: [{reference: U2, part: PART-NONE}],", "electronics.boards[0].variants[1].substitutions[0].part"},
		{"  generate:\n", "  mates:\n  - {id: MATE-X, interface: HWIF-NONE, a: {board: BRD-NODE, connector: J1}, b: {board: BRD-NODE, connector: J1}}\n  generate:\n", "electronics.mates[0].interface"},
		{"  generate:\n", "  mates:\n  - {id: MATE-X, a: {board: BRD-NONE, connector: J1}, b: {board: BRD-NODE, connector: J1}}\n  generate:\n", "electronics.mates[0].a.board"},
		{"  generate:\n", "  mates:\n  - {id: MATE-X, a: {board: BRD-NODE, connector: J1}, b: {board: BRD-NONE, connector: J1}}\n  generate:\n", "electronics.mates[0].b.board"},
	}
	for _, p := range probes {
		diags := electronicsFindings(t, electronicsEdit(p.old, p.new))
		if !hasFinding(diags, finding{codeElectronicsReference, p.path, ""}) {
			t.Errorf("%s: no %s:\n%s", p.path, codeElectronicsReference, diagLines(diags))
		}
	}
}

// An electronics ID that another record has is a duplicate ID.
// TRLC-LINKS: REQ-EMG-310
func TestElectronicsIDsJoinTheModel(t *testing.T) {
	diags := electronicsFindings(t, electronicsEdit("  - id: VER-NODE-BRINGUP\n", "  - id: VER-NODE-ERC\n"))
	if !hasFinding(diags, finding{"model.duplicate_id", "", "VER-NODE-ERC"}) {
		t.Errorf("no duplicate ID for two verifications with one ID:\n%s", diagLines(diags))
	}
}

// A port signal that its interface lacks, or a port net that is not the
// signal's, is a mismatch; a signal without a port is a warning.
// TRLC-LINKS: REQ-EMG-314
func TestPortSignalsMatchTheInterface(t *testing.T) {
	diags := electronicsFindings(t, electronicsEdit("    signal: SCL\n    net: I2C_SCL\n", "    signal: SCL\n    net: I2C_SDA\n"))
	if !hasFinding(diags, finding{codePortSignalMismatch, "electronics.ports[1]", "I2C_SDA"}) {
		t.Errorf("no net mismatch:\n%s", diagLines(diags))
	}
	diags = electronicsFindings(t, electronicsEdit("    signal: SCL\n    net: I2C_SCL\n", "    signal: CLK\n    net: I2C_SCL\n"))
	if !hasFinding(diags, finding{codePortSignalMismatch, "electronics.ports[1]", "CLK"}) {
		t.Errorf("no signal mismatch:\n%s", diagLines(diags))
	}
	for _, d := range diags {
		if d.Code == codeSignalWithoutPort && d.Severity != SeverityWarning {
			t.Errorf("signal_without_port is not a warning: %s", d.Line())
		}
	}
	if !hasFinding(diags, finding{codeSignalWithoutPort, "authoredArchitecture.hardwareInterfaces[0].signals[1]", "SCL"}) {
		t.Errorf("no signal_without_port for SCL:\n%s", diagLines(diags))
	}
}

// The budget passes at the margin and fails above it; the margin defaults
// to 20 percent and a rail may set its own.
// Mutation: dropping the margin lets 0.13 A pass on a 0.15 A rail.
// TRLC-LINKS: REQ-EMG-315
func TestRailBudgetWithMargin(t *testing.T) {
	at := electronicsFindings(t, electronicsEdit("{block: BLK-SENSOR, currentA: 0.012}", "{block: BLK-SENSOR, currentA: 0.125}"))
	if hasFinding(at, finding{codeRailOverloaded, "", ""}) {
		t.Errorf("0.125 A x 1.2 = 0.15 A is reported:\n%s", diagLines(at))
	}
	over := electronicsFindings(t, electronicsEdit("{block: BLK-SENSOR, currentA: 0.012}", "{block: BLK-SENSOR, currentA: 0.13}"))
	if !hasFinding(over, finding{codeRailOverloaded, "electronics.rails[1]", "RAIL-3V3"}) {
		t.Errorf("0.13 A is not reported:\n%s", diagLines(over))
	}
	noMargin := electronicsFindings(t,
		electronicsEdit("{block: BLK-SENSOR, currentA: 0.012}", "{block: BLK-SENSOR, currentA: 0.14}"),
		electronicsEdit("    maxCurrentA: 0.15\n", "    maxCurrentA: 0.15\n    marginPct: 0\n"))
	if hasFinding(noMargin, finding{codeRailOverloaded, "", ""}) {
		t.Errorf("marginPct 0 is not used:\n%s", diagLines(noMargin))
	}
}

// A parametric requirement on a rail checks the band of the rail; one
// without a bounded quantity is quantity_missing.
// TRLC-LINKS: REQ-EMG-316
func TestParametricRailRequirement(t *testing.T) {
	diags := electronicsFindings(t, electronicsEdit("    tolerancePct: 3\n", "    tolerancePct: 5\n"))
	if !hasFinding(diags, finding{codeRailOutOfRequirement, "requirements[1]", "REQ-NODE-002"}) {
		t.Errorf("a 5 %% band on 3.3 V is not outside 3.2..3.4:\n%s", diagLines(diags))
	}
	high, err := model.LoadBundle(testutil.ElectronicsFixture(t, testutil.Edit{File: "model/requirements.yml",
		Old: "min: 3.2, max: 3.4,", New: "min: 3.0, max: 3.35,"}))
	if err != nil {
		t.Fatal(err)
	}
	if !hasFinding(Bundle(high), finding{codeRailOutOfRequirement, "requirements[1]", "REQ-NODE-002"}) {
		t.Errorf("a 3 %% band on 3.3 V that is above 3.35 only is not outside 3.0..3.35")
	}
	b, err := model.LoadBundle(testutil.ElectronicsFixture(t, testutil.Edit{File: "model/requirements.yml",
		Old: "  quantity: {name: V(+3V3), min: 3.2, max: 3.4, unit: V}\n", New: ""}))
	if err != nil {
		t.Fatal(err)
	}
	if !hasFinding(Bundle(b), finding{codeQuantityMissing, "requirements[1]", "REQ-NODE-002"}) {
		t.Errorf("no quantity_missing for a parametric requirement without quantity")
	}
}

// A part without its identity is incomplete, and two parts with one I2C
// address on one interface are a duplicate.
// TRLC-LINKS: REQ-EMG-317, REQ-EMG-318
func TestPartsAreCompleteAndUnique(t *testing.T) {
	diags := electronicsFindings(t,
		electronicsEdit("    lifecycle: nrnd\n    alternates:\n    - {mpn: EEPROM-I2C-02B, manufacturer: Other Memories}\n    exportClass: EAR99\n", "    lifecycle: nrnd\n"),
		electronicsEdit("address: 0x50", "address: 0x48"))
	if !hasFinding(diags, finding{codePartIncomplete, "electronics.parts[2]", "exportClass"}) {
		t.Errorf("no part_incomplete:\n%s", diagLines(diags))
	}
	if !hasFinding(diags, finding{codeI2CAddressDuplicate, "electronics.parts[2].i2c.address", "PART-TEMP"}) {
		t.Errorf("no i2c_address_duplicate:\n%s", diagLines(diags))
	}
}

// A unit the constraint kind does not take and a pattern a KiCad condition
// cannot hold are invalid.
// TRLC-LINKS: REQ-EMG-319
func TestConstraintsFitKiCad(t *testing.T) {
	diags := electronicsFindings(t,
		electronicsEdit("    value: 0.4\n    unit: mm\n", "    value: 0.4\n    unit: ps\n"),
		electronicsEdit(`pattern: "+*"`, `pattern: "+'*"`))
	if !hasFinding(diags, finding{codeConstraintInvalid, "electronics.constraints[0].unit", "ps"}) {
		t.Errorf("ps on a track width is valid:\n%s", diagLines(diags))
	}
	if !hasFinding(diags, finding{codeConstraintInvalid, "electronics.netClasses[0].pattern", "quote"}) {
		t.Errorf("a quote in a pattern is valid:\n%s", diagLines(diags))
	}
	for kind, unit := range map[string]string{"length": "ps", "skew": "ps", "clearance": "mil"} {
		if p := ConstraintUnitProblem(model.LayoutConstraint{Kind: kind, Unit: unit}); p != "" {
			t.Errorf("%s in %s: %s", kind, unit, p)
		}
	}
	if ConstraintUnitProblem(model.LayoutConstraint{Kind: "via_count", Unit: "mm"}) == "" {
		t.Error("via_count with a unit is valid")
	}
}

// Every electronics code has a rule doc and a remedy.
// TRLC-LINKS: REQ-EMG-310, REQ-EMG-311
func TestEveryElectronicsCodeIsDocumented(t *testing.T) {
	seen := 0
	for _, d := range RuleDocs() {
		if !strings.HasPrefix(d.Code, "electronics.") && d.Code != "architecture.interface_one_sided" {
			continue
		}
		seen++
		if ElectronicsRemedy(d.Code) == "" {
			t.Errorf("%s has no remedy", d.Code)
		}
	}
	if seen < 24 {
		t.Errorf("only %d electronics rule docs", seen)
	}
}
