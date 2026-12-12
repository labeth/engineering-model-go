// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package electronics

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/validate"
)

// withoutBoardFile drops the board file of the fixture, for the tests of
// a netlist mutation the board file would also report.
var withoutBoardFile = edit(electronicsFile, "    pcb: hardware/node.kicad_pcb\n", "")

// The paths of the fixture files the mutations edit.
const (
	netlistFile     = "hardware/node.net.xml"
	rootSheetFile   = "hardware/node.kicad_sch"
	sensorSheetFile = "hardware/sensor.kicad_sch"
	electronicsFile = "model/electronics.yml"
)

// The generic fixture is clean: every sheet and symbol is in a block, every
// marker resolves, the ports, nets, rails, supplies and I2C addresses agree
// and the generated files are current.
// Mutation: dropping a check's guard or loosening a comparison makes one of
// the RED tests below pass on the clean fixture instead.
// TRLC-LINKS: REQ-EMG-311, REQ-EMG-312, REQ-EMG-313, REQ-EMG-314, REQ-EMG-315, REQ-EMG-316, REQ-EMG-317, REQ-EMG-318
func TestCleanFixtureHasNoFinding(t *testing.T) {
	diags := findings(t, copyFixture(t))
	if len(diags) != 0 {
		t.Fatalf("the clean fixture has findings:\n%s", lines(diags))
	}
	r := Scan(load(t, copyFixture(t)))
	if len(r.Boards) != 1 || len(r.Boards[0].Schematic.Sheets) != 3 || r.Boards[0].Netlist == nil {
		t.Fatalf("scan read %d boards; want one with three sheets and a netlist", len(r.Boards))
	}
	if got := r.Boards[0].SymbolBlock["U2"]; got != "BLK-SENSOR" {
		t.Errorf("U2 is in block %q, want BLK-SENSOR", got)
	}
}

// Swapping the nets of the two I2C connector pins in the netlist (the pins
// are wired the wrong way round) is reported at both ports.
// Mutation: comparing the port net with the signal net of the model instead
// of the netlist net of the pin lets the swap pass.
// TRLC-LINKS: REQ-EMG-314
func TestSwappedPinsAreAPortNetMismatch(t *testing.T) {
	manifest := copyFixture(t, withoutBoardFile,
		edit(netlistFile, `<node ref="J1" pin="4" pinfunction="Pin_4_4"`, `<node ref="J1" pin="X" pinfunction="Pin_4_4"`),
		edit(netlistFile, `<node ref="J1" pin="3" pinfunction="Pin_3_3"`, `<node ref="J1" pin="4" pinfunction="Pin_3_3"`),
		edit(netlistFile, `<node ref="J1" pin="X" pinfunction="Pin_4_4"`, `<node ref="J1" pin="3" pinfunction="Pin_4_4"`),
	)
	expectOnly(t, findings(t, manifest), want(CodePortNetMismatch, "PORT-J1-SDA", "PORT-J1-SCL", "I2C_SCL", "I2C_SDA"))
}

// An EM_IF that names no hardware interface is a link finding.
// Mutation: skipping EM_IF in the link check lets it pass.
// TRLC-LINKS: REQ-EMG-313
func TestUnknownInterfaceMarkerIsALinkFinding(t *testing.T) {
	manifest := copyFixture(t, edit(sensorSheetFile, `(property "EM_IF" "HWIF-HOST-I2C" (at 76.2`, `(property "EM_IF" "HWIF-UNKNOWN" (at 76.2`))
	expectOnly(t, findings(t, manifest), want(CodeLinkUnknown, "EM_IF", "HWIF-UNKNOWN"))
}

// An EM_PART that names a record of another kind says which kind it is.
// TRLC-LINKS: REQ-EMG-313
func TestMarkerOfTheWrongKindNamesTheKind(t *testing.T) {
	manifest := copyFixture(t, edit(sensorSheetFile, `(property "EM_PART" "PART-TEMP"`, `(property "EM_PART" "REQ-NODE-001"`))
	diags := findings(t, manifest)
	got := lines(withCode(diags, CodeLinkUnknown))
	if !strings.Contains(got, "is a requirement") || !strings.Contains(got, "takes a part") {
		t.Fatalf("want a link finding that names the requirement kind, got:\n%s", lines(diags))
	}
}

// A sheet below the root without EM_BLOCK is reported even when a block of
// the model names it (the schematic must carry the link), and a sheet that
// no block names either is an orphan.
// Mutation: letting a block that names the sheet stand in for its marker
// makes the first case pass.
// TRLC-LINKS: REQ-EMG-312
func TestMissingBlockMarkerIsReported(t *testing.T) {
	noMarker := edit(rootSheetFile, `(property "EM_BLOCK" "BLK-SENSOR" (at 127 92 0) (effects (font (size 1.27 1.27)) (hide yes)))`, ``)
	expectOnly(t, findings(t, copyFixture(t, noMarker)), want(CodeBlockMarkerMissing, "/sensor/", "BLK-SENSOR"))

	orphan := copyFixture(t, noMarker, edit(electronicsFile, "    sheet: /sensor/\n", "    sheet: /elsewhere/\n"))
	diags := findings(t, orphan)
	for _, code := range []string{CodeSheetOrphan, CodeSymbolOrphan, CodeBlockSheetMismatch} {
		if len(withCode(diags, code)) == 0 {
			t.Errorf("no %s for a sheet that no block names:\n%s", code, lines(diags))
		}
	}
}

// A rail whose loads with the 20 % margin exceed its maximum current is
// overloaded.
// Mutation: comparing the loads without the margin lets 0.13 A on a 0.15 A
// rail pass.
// TRLC-LINKS: REQ-EMG-315
func TestOverloadedRailIsReported(t *testing.T) {
	manifest := copyFixture(t, edit(electronicsFile, "{block: BLK-SENSOR, currentA: 0.012}", "{block: BLK-SENSOR, currentA: 0.13}"))
	expectOnly(t, findings(t, manifest), want("electronics.rail_overloaded", "RAIL-3V3"))
}

// Two parts with one I2C address on one bus are reported by the model and
// on the SDA net of the netlist.
// Mutation: keying the bus check by part instead of address lets it pass.
// TRLC-LINKS: REQ-EMG-317
func TestDuplicateI2CAddressIsReported(t *testing.T) {
	manifest := copyFixture(t, edit(electronicsFile, "address: 0x50", "address: 0x48"))
	diags := withCode(findings(t, manifest), CodeI2CAddressDuplicate)
	text := lines(diags)
	if len(diags) != 2 || !strings.Contains(text, "PART-EEPROM") || !strings.Contains(text, "U2 and U3") {
		t.Fatalf("want one model and one bus finding, got:\n%s", text)
	}
}

// A rail above the rating of a supply pin on it is reported, and so is the
// parametric requirement the rail leaves.
// Mutation: checking only maxV of the part, or dropping the requirement
// check, loses one of the two findings.
// TRLC-LINKS: REQ-EMG-316
func TestOvervoltageIsReported(t *testing.T) {
	manifest := copyFixture(t, edit(electronicsFile, "    nominalV: 3.3\n", "    nominalV: 5\n"))
	diags := findings(t, manifest)
	supply := lines(withCode(diags, CodeSupplyVoltage))
	for _, ref := range []string{"VDD of U2", "VDD of U3"} {
		if !strings.Contains(supply, ref) {
			t.Errorf("no supply finding for %s:\n%s", ref, lines(diags))
		}
	}
	if !strings.Contains(lines(withCode(diags, "electronics.rail_out_of_requirement")), "REQ-NODE-002") {
		t.Errorf("no requirement finding for the rail:\n%s", lines(diags))
	}
}

// A power input on a net that is no rail and no ground is reported.
// TRLC-LINKS: REQ-EMG-315
func TestPowerPinOffRailIsReported(t *testing.T) {
	manifest := copyFixture(t, withoutBoardFile, edit(netlistFile, `<net code="2" name="+5V" class="Default">`, `<net code="2" name="+5V_RAW" class="Default">`))
	expectOnly(t, findings(t, manifest), want(CodePowerPinUnrailed, "VIN", "U1", "+5V_RAW"))
}

// A symbol with EM_IF that reaches no signal net is reported, and so is a
// signal net that no part with the EM_IF reaches; a part on one signal only
// (a pull-up) is no finding while another part reaches the other.
// Mutation: requiring every signal per symbol reports the pull-up.
// TRLC-LINKS: REQ-EMG-314
func TestInterfaceNetsAreReachedByTheMarkedParts(t *testing.T) {
	pullUp := copyFixture(t, edit(sensorSheetFile, `(property "Reference" "R1" (at 76.2 107.3 0) (effects (font (size 1.27 1.27))))`,
		`(property "Reference" "R1" (at 76.2 107.3 0) (effects (font (size 1.27 1.27)))) (property "EM_IF" "HWIF-HOST-I2C" (at 0 0 0) (effects (hide yes)))`))
	if diags := findings(t, pullUp); len(diags) != 0 {
		t.Fatalf("a pull-up with EM_IF on one signal is a finding:\n%s", lines(diags))
	}
	noSCL := copyFixture(t,
		edit(rootSheetFile, `(property "EM_IF" "HWIF-HOST-I2C" (at 50.8 50.8 0) (effects (font (size 1.27 1.27)) (hide yes)))`, ``),
		edit(netlistFile, `<node ref="U2" pin="4" pinfunction="SCL_4" pintype="input"/>`, ``),
		edit(netlistFile, `<node ref="U3" pin="4" pinfunction="SCL_4" pintype="input"/>`, ``))
	expectOnly(t, findings(t, noSCL), want(CodeInterfaceUnconnected, "no symbol with EM_IF HWIF-HOST-I2C has a pin on I2C_SCL"))
	offBus := copyFixture(t,
		edit(netlistFile, `<node ref="U3" pin="3" pinfunction="SDA_3" pintype="bidirectional"/>`, ``),
		edit(netlistFile, `<node ref="U3" pin="4" pinfunction="SCL_4" pintype="input"/>`, ``))
	expectOnly(t, findings(t, offBus), want(CodeInterfaceUnconnected, "symbol U3 has EM_IF HWIF-HOST-I2C but no pin on any of its signal nets"))
}

// A symbol MPN that is not its part's mpn is a mismatch; an MPN without a
// Manufacturer is a warning.
// TRLC-LINKS: REQ-EMG-318
func TestSymbolPartIsCheckedAgainstTheModel(t *testing.T) {
	manifest := copyFixture(t,
		edit(sensorSheetFile, `(property "MPN" "TEMP-I2C-01"`, `(property "MPN" "TEMP-I2C-99"`),
		edit(sensorSheetFile, `(property "Manufacturer" "Example Memories" (at 127 76.2 0) (effects (font (size 1.27 1.27)) (hide yes)))`, ``))
	diags := findings(t, manifest)
	if !strings.Contains(lines(withCode(diags, CodePartMismatch)), "TEMP-I2C-99") {
		t.Errorf("no part mismatch:\n%s", lines(diags))
	}
	warn := withCode(diags, CodeSymbolPartIncomplete)
	if len(warn) != 1 || warn[0].Severity != validate.SeverityWarning {
		t.Errorf("want one symbol_part_incomplete warning, got:\n%s", lines(warn))
	}
}

// A netlist with a component the schematic lacks is stale; a board without
// a netlist says that the net checks do not run, as a warning.
// TRLC-LINKS: REQ-EMG-311
func TestNetlistIsFreshAndPresent(t *testing.T) {
	for name, change := range map[string]mutation{
		"J9 only in the netlist":   edit(netlistFile, "  </components>", "    <comp ref=\"J9\"></comp>\n  </components>"),
		"J1 only in the schematic": edit(netlistFile, netlistComp(t, "J1"), ""),
	} {
		if len(withCode(findings(t, copyFixture(t, change)), CodeNetlistStale)) == 0 {
			t.Errorf("a netlist with %s is not stale", name)
		}
	}
	missing := copyFixture(t, edit(electronicsFile, "    netlist: hardware/node.net.xml\n", ""))
	diags := findings(t, missing)
	got := withCode(diags, CodeNetlistMissing)
	if len(got) != 1 || got[0].Severity != validate.SeverityWarning || validate.HasErrors(diags) {
		t.Fatalf("want only the netlist_missing warning, got:\n%s", lines(diags))
	}
}

// netlistComp is the comp element of a reference in the fixture netlist.
func netlistComp(t *testing.T, ref string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "node", netlistFile))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	_, after, found := strings.Cut(text, `    <comp ref="`+ref+`">`)
	body, _, closed := strings.Cut(after, "    </comp>\n")
	if !found || !closed {
		t.Fatalf("no comp %s in the fixture netlist", ref)
	}
	return `    <comp ref="` + ref + `">` + body + "    </comp>\n"
}

// A schematic that does not parse or a sheet that includes itself is
// unreadable, and the scan goes on with what it read.
// TRLC-LINKS: REQ-EMG-311
func TestUnreadableSchematicIsReported(t *testing.T) {
	broken := copyFixture(t, edit(sensorSheetFile, `(kicad_sch`, `((kicad_sch`))
	if !strings.Contains(lines(withCode(findings(t, broken), CodeUnreadable)), "sensor.kicad_sch") {
		t.Errorf("an unbalanced sensor sheet is not reported")
	}
	cycle := copyFixture(t, edit(rootSheetFile, `"power.kicad_sch"`, `"node.kicad_sch"`))
	if !strings.Contains(lines(withCode(findings(t, cycle), CodeUnreadable)), "node.kicad_sch") {
		t.Errorf("a sheet that includes the root is not reported")
	}
}

// A committed generated file that differs from what the model generates is
// stale.
// Mutation: comparing only the file size lets a changed value pass.
// TRLC-LINKS: REQ-EMG-319, REQ-EMG-321
func TestStaleGeneratedFilesAreReported(t *testing.T) {
	manifest := copyFixture(t, edit(electronicsFile, "    value: 0.4\n", "    value: 0.5\n"),
		edit(electronicsFile, "    pin: \"4\"\n", "    pin: \"5\"\n"))
	diags := withCode(findings(t, manifest), CodeGeneratedStale)
	text := lines(diags)
	if !strings.Contains(text, "node.kicad_dru") || !strings.Contains(text, "board.rs") {
		t.Fatalf("want both generated files stale, got:\n%s", text)
	}
}
