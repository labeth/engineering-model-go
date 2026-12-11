// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package electronics

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/testutil"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// The design package files of the fixture the mutations edit.
const (
	pcbFile     = "hardware/node.kicad_pcb"
	projectFile = "hardware/node.kicad_pro"
	drcFile     = "test-results/kicad/drc.json"
	liteBOMFile = "hardware/bom/lite.csv"
	fullBOMFile = "hardware/bom/full.csv"
)

// redCase is one mutation of the fixture and the finding it must give.
type redCase struct {
	name  string
	edits []mutation
	want  expectation
}

// runRed checks each case: the mutated fixture reports the code and no
// error of another code.
func runRed(t *testing.T, cases []redCase) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			expectOnly(t, findings(t, copyFixture(t, c.edits...)), c.want)
		})
	}
}

// The board file is held to the schematic and the parts: a footprint
// changed on the board, one missing, an extra one, one not the part's, a
// pad on another net, a layer count and a missing outline.
// Mutation: comparing footprints by reference only, or skipping the pad
// nets, lets the matching case pass.
// TRLC-LINKS: REQ-EMG-323
func TestBoardFileIsHeldToTheSchematic(t *testing.T) {
	runRed(t, []redCase{
		{"footprint changed on the board", []mutation{edit(pcbFile, `(footprint "Package_SO:SOIC-8_3.9x4.9mm_P1.27mm"`, `(footprint "Package_SO:SOIC-8_5.3x5.3mm_P1.27mm"`)},
			want(CodeFootprintMismatch, "U3", "SOIC-8_5.3x5.3mm")},
		{"symbol footprint not the part's", []mutation{edit(electronicsFile, "    footprint: Package_SON:WSON-6_1.5x1.5mm_P0.5mm\n", "    footprint: Package_SON:WSON-6_2x2mm_P0.65mm\n")},
			want(CodeFootprintMismatch, "U2", "PART-TEMP")},
		{"footprint missing on the board", []mutation{edit(pcbFile, "\t(footprint \"Resistor_SMD:R_0402_1005Metric\" (layer \"F.Cu\") (at 45 20)\n\t\t(property \"Reference\" \"R2\"", "\t(footprint \"Resistor_SMD:R_0402_1005Metric\" (layer \"F.Cu\") (at 45 20)\n\t\t(property \"Reference\" \"\"")},
			want(CodeFootprintMissing, "R2")},
		{"footprint without a symbol", []mutation{edit(pcbFile, "(attr board_only exclude_from_pos_files exclude_from_bom)", "(attr through_hole)")},
			want(CodeFootprintExtra, "H1")},
		{"pad on another net", []mutation{edit(pcbFile, `(pad "2" smd rect (at 0 0) (size 1 1) (layers "F.Cu") (net 5 "I2C_SDA"))`, `(pad "2" smd rect (at 0 0) (size 1 1) (layers "F.Cu") (net 4 "I2C_SCL"))`)},
			want(CodePCBNetMismatch, "R1", "pad 2 on I2C_SCL, pin on I2C_SDA")},
		{"layer count", []mutation{edit(electronicsFile, "    layers: 2\n", "    layers: 4\n")},
			want(CodePCBStackupMismatch, "2 copper layers", "the model 4")},
		{"no outline", []mutation{edit(pcbFile, `(layer "Edge.Cuts"))`, `(layer "F.Fab"))`)},
			want(CodePCBStackupMismatch, "no outline")},
		{"revision", []mutation{edit(pcbFile, `(rev "A")`, `(rev "B")`)},
			want(CodeRevisionMismatch, "board file", `"B"`)},
	})
}

// A symbol without a Footprint property is footprint_missing, and a DNP
// symbol needs no footprint on the board.
// TRLC-LINKS: REQ-EMG-323
func TestFootprintPropertyIsRequired(t *testing.T) {
	missing := copyFixture(t, edit(sensorSheetFile, `(property "Footprint" "Resistor_SMD:R_0402_1005Metric"`, `(property "Footprint" ""`))
	if got := lines(withCode(findings(t, missing), CodeFootprintMissing)); !strings.Contains(got, "has no Footprint") {
		t.Errorf("an empty Footprint is not reported:\n%s", got)
	}
}

// The DRC report gives one finding per item by its list, accepts waived
// items and is required for a board with a board file; its errors fail the
// drc verification, tier-set warnings below product.
// Mutation: dropping the waiver match reports the waived item, and failing
// the verification on a waived item fails the waived case.
// TRLC-LINKS: REQ-EMG-324
func TestDRCReportItemsAreFindings(t *testing.T) {
	unrouted := `"unconnected_items": [{"type": "unconnected_items", "severity": "error", "description": "Missing connection", "items": [{"description": "Pad 3 [I2C_SDA] of J1"}]}]`
	runRed(t, []redCase{
		{"unrouted", []mutation{edit(drcFile, `"unconnected_items": []`, unrouted)}, want(CodeDRCUnrouted, "I2C_SDA")},
		{"clearance", []mutation{edit(drcFile, `"violations": []`, `"violations": [{"type": "clearance", "severity": "error", "description": "Clearance violation"}]`)}, want(CodeDRCViolation, "clearance")},
		{"parity", []mutation{edit(drcFile, `"schematic_parity": []`, `"schematic_parity": [{"type": "missing_footprint", "severity": "error", "description": "Missing footprint U3"}]`)}, want(CodeDRCParity, "U3")},
		{"no report", []mutation{edit(electronicsFile, "    evidence: test-results/kicad/drc.json\n", "")}, want(CodeDRCReportMissing, "no drc verification")},
	})
	waived := copyFixture(t, edit(drcFile, `"unconnected_items": []`, unrouted),
		edit(electronicsFile, "    evidence: test-results/kicad/drc.json\n", "    evidence: test-results/kicad/drc.json\n    waivers:\n    - {type: unconnected_items, match: J1, reason: bodge wire on the prototype}\n"))
	if diags := findings(t, waived); len(diags) != 0 {
		t.Errorf("a waived item is reported:\n%s", lines(diags))
	}
	if got := drcStatus(t, waived); got != "pass" {
		t.Errorf("the drc verification is %q with only a waived item, want pass", got)
	}
	b := load(t, copyFixture(t, edit(drcFile, `"unconnected_items": []`, unrouted)))
	if got := drcStatus(t, b.ManifestPath); got != "fail" {
		t.Errorf("the drc verification is %q with an unrouted item", got)
	}
	tiered := validate.ApplyTierPolicy(b, Scan(b).Diagnostics)
	if d := withCode(tiered, CodeDRCUnrouted); len(d) != 1 || d[0].Severity != validate.SeverityWarning {
		t.Errorf("drc_unrouted at prototype is not a warning: %s", lines(d))
	}
}

// drcStatus is the status of the verification VER-NODE-DRC of the model.
func drcStatus(t *testing.T, manifest string) string {
	t.Helper()
	b := load(t, manifest)
	for _, v := range Verifications(b, Scan(b)) {
		if v.ID == "VER-NODE-DRC" {
			return v.Status
		}
	}
	return "missing"
}

// The net classes of the project file are the NC records: a class the
// model lacks, a changed pattern, a default below a constraint and rules
// next to another file are drift.
// TRLC-LINKS: REQ-EMG-325
func TestProjectNetClassesAreTheModel(t *testing.T) {
	runRed(t, []redCase{
		{"pattern", []mutation{edit(projectFile, `"pattern": "I2C_*"`, `"pattern": "SDA*"`)}, want(CodeNetClassDrift, "NC-I2C", "SDA*")},
		{"track width", []mutation{edit(projectFile, `"track_width": 0.4`, `"track_width": 0.25`)}, want(CodeNetClassDrift, "NC-POWER", "CON-POWER-WIDTH")},
		{"unknown class", []mutation{edit(projectFile, `"name": "NC-I2C"`, `"name": "I2C"`)}, want(CodeNetClassDrift, `"I2C"`)},
		{"missing class", []mutation{edit(projectFile, `"name": "NC-I2C"`, `"name": "I2C"`)}, want(CodeNetClassDrift, `has no net class "NC-I2C"`)},
		{"rules path", []mutation{edit(electronicsFile, "    rules: hardware/node.kicad_dru\n", "    rules: hardware/rules.kicad_dru\n")}, want(CodeGeneratedStale, "KiCad reads hardware/node.kicad_dru")},
	})
}

// The BOM export of each variant has complete and consistent fitted rows
// and is the variant: its DNP references and substitutions.
// Mutation: skipping DNP rows in the variant check lets the lite export
// fit U3.
// TRLC-LINKS: REQ-EMG-327, REQ-EMG-328
func TestBOMExportsAreCheckedPerVariant(t *testing.T) {
	runRed(t, []redCase{
		{"no MPN", []mutation{edit(fullBOMFile, `"CAP-1U-0603"`, `""`)}, want(CodeBOMIncomplete, "C3")},
		{"one MPN two values", []mutation{edit(fullBOMFile, `"R2","4k7"`, `"R2","10k"`)}, want(CodeBOMInconsistent, "RES-4K7-0402", "10k")},
		{"lite fits U3", []mutation{edit(liteBOMFile, `"PART-EEPROM","DNP"`, `"PART-EEPROM",""`)}, want(CodeVariantMismatch, "lite", "U3 is DNP in the model but fitted")},
		{"unknown reference", []mutation{edit(electronicsFile, "dnp: [U3]", "dnp: [U9]")}, want(CodeVariantMismatch, "U9")},
		{"substitution", []mutation{edit(electronicsFile, "dnp: [U3]", "dnp: [U3], substitutions: [{reference: U2, part: PART-REG}]")}, want(CodeVariantMismatch, "substituted U2")},
		{"missing export", []mutation{edit(electronicsFile, "    - {name: lite,", "    - {name: mini, dnp: [U3]}\n    - {name: lite,")}, want(CodeBOMIncomplete, `variant "mini"`)},
	})
}

// The normalized BOM groups the references of one line, lists the DNP
// ones as not fitted, carries the part data and is byte-stable.
// TRLC-LINKS: REQ-EMG-327
func TestNormalizedBOM(t *testing.T) {
	b := load(t, copyFixture(t))
	scan := Scan(b).Boards[0]
	in := BOMInput{Variant: "lite", Rows: scan.BOMs["lite"], Parts: b.Electronics.Electronics.Parts}
	n := NormalizeBOM(scan.Board, in)
	if n.Format != BOMFormat || n.Revision != "A" || len(n.Lines) != 9 {
		t.Fatalf("normalized BOM = %+v", n)
	}
	checkBOMLines(t, n.Lines)
	again := NormalizeBOM(scan.Board, in)
	if string(again.JSON()) != string(n.JSON()) || string(again.CSV()) != string(n.CSV()) {
		t.Error("the normalized BOM is not stable")
	}
	if !strings.HasPrefix(string(n.CSV()), "Board,Revision,Variant,Part,MPN") {
		t.Errorf("CSV header: %q", strings.SplitN(string(n.CSV()), "\n", 2)[0])
	}
}

// checkLastLine holds the last line of the lite BOM: the unfitted U3
// with its alternate.
func checkLastLine(t *testing.T, last BOMLine) {
	t.Helper()
	if last.Fitted || strings.Join(last.References, ",") != "U3" || len(last.Alternates) != 1 {
		t.Errorf("the last line is not the unfitted U3 with its alternate: %+v", last)
	}
}

// checkBOMLines holds the lines of the lite BOM: the unfitted U3 last,
// with its alternate, and the two 4k7 resistors on one line.
func checkBOMLines(t *testing.T, lines []BOMLine) {
	t.Helper()
	checkLastLine(t, lines[len(lines)-1])
	for _, l := range lines {
		if l.MPN == "RES-4K7-0402" && (l.Quantity != 2 || strings.Join(l.References, ",") != "R1,R2") {
			t.Errorf("the resistors are not one line: %+v", l)
		}
	}
}

// Pull-ups, decoupling and connector pin maps are checked on the netlist.
// Mutation: counting a DNP or an off-sheet capacitor as decoupling lets
// the missing-capacitor case pass.
// TRLC-LINKS: REQ-EMG-332
func TestNetlistAnalyses(t *testing.T) {
	runRed(t, []redCase{
		{"no pull-up", []mutation{withoutBoardFile, edit(netlistFile, `<node ref="R1" pin="2" pintype="passive"/>`, ``)},
			want(CodePullupMissing, "I2C_SDA", "HWIF-HOST-I2C")},
		{"open collectors", []mutation{withoutBoardFile, edit(netlistFile, `<node ref="R1" pin="2" pintype="passive"/>`, ``),
			edit(netlistFile, `pinfunction="SDA_3" pintype="bidirectional"/>
      <node ref="U3" pin="3" pinfunction="SDA_3" pintype="bidirectional"/>`, `pinfunction="SDA_3" pintype="open_collector"/>
      <node ref="U3" pin="3" pinfunction="SDA_3" pintype="open_collector"/>`)},
			want(CodePullupMissing, "net I2C_SDA", "joins open-collector pins")},
		{"no decoupling", []mutation{withoutBoardFile, edit(netlistFile, `<node ref="C2" pin="1" pintype="passive"/>`, ``)},
			want(CodeDecouplingMissing, "U2", "+3V3", "/sensor/")},
	})
	unmapped := copyFixture(t, withoutBoardFile, edit(netlistFile, `<node ref="D1" pin="1" pinfunction="K_1" pintype="passive"/>`, `<node ref="D1" pin="1" pinfunction="K_1" pintype="passive"/></net><net code="9" name="SPARE"><node ref="J1" pin="9" pintype="passive"/>`))
	got := withCode(findings(t, unmapped), CodeConnectorPinUnmapped)
	if len(got) != 1 || got[0].Severity != validate.SeverityWarning || !strings.Contains(got[0].Message, "pin 9 (SPARE)") {
		t.Errorf("an unmapped connector pin is not one warning:\n%s", lines(got))
	}
}

// A simulation verification passes when its measure is within its limits.
// TRLC-LINKS: REQ-EMG-333
func TestSimulationMeasure(t *testing.T) {
	sim := "  - id: VER-NODE-SIM\n    kind: simulation\n    evidence: test-results/sim.log\n    measure: {name: i_led, min: 0.004, max: 0.006, unit: A}\n    requirements: [REQ-NODE-003]\n  - id: VER-NODE-BRINGUP\n"
	for _, c := range []struct{ log, want string }{
		{"Circuit: led\ni_led               =  5.12e-03 at= 1.0e-03\n", "pass"},
		{"i_led = 7e-03\n", "fail"},
		{"no measure here\n", "fail"},
	} {
		manifest := copyFixture(t, edit(electronicsFile, "  - id: VER-NODE-BRINGUP\n", sim))
		testutil.WriteFile(t, filepath.Join(filepath.Dir(manifest), "test-results", "sim.log"), c.log)
		if got := statusOf(t, manifest, "VER-NODE-SIM"); got != c.want {
			t.Errorf("%q: status %q, want %q", c.log, got, c.want)
		}
	}
}

// statusOf is the status of one electronics verification of a model.
func statusOf(t *testing.T, manifest, id string) string {
	t.Helper()
	b := load(t, manifest)
	for _, v := range Verifications(b, Scan(b)) {
		if v.ID == id {
			return v.Status
		}
	}
	return ""
}

// Each layout constraint is a kicad_rule trace item at its rule,
// implementing the requirements among its reasons.
// TRLC-LINKS: REQ-EMG-335
func TestConstraintsAreRuleTraceItems(t *testing.T) {
	b := load(t, copyFixture(t))
	byElement := map[string]TraceItem{}
	for _, it := range TraceItems(b, Scan(b)) {
		if it.Kind == KindRule {
			byElement[it.Element] = it
		}
	}
	width := byElement["CON-POWER-WIDTH"]
	if width.Source != "hardware/node.kicad_dru:4" || strings.Join(width.Implements, ",") != "REQ-NODE-004" {
		t.Errorf("CON-POWER-WIDTH item = %+v", width)
	}
	length := byElement["CON-I2C-LENGTH"]
	if len(length.Implements) != 0 || !strings.Contains(strings.Join(length.ModelLinks, ","), "ADR-NODE-001") {
		t.Errorf("CON-I2C-LENGTH item = %+v", length)
	}
}
