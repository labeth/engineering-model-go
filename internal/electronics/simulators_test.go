// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package electronics

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/validate"
)

// The paths of the fixture simulator files the mutations edit.
const (
	hostModelFile = "sim/host_model.py"
	hostMarker    = "BRD-NODE: U2, PART-EEPROM"
)

// fixtureMarkers are the markers the code scan reads from the fixture: the
// one marker of the host board model.
func fixtureMarkers() []SimulatorMarker {
	return []SimulatorMarker{{Board: "BRD-NODE", Parts: []string{"U2", "PART-EEPROM"}, Unit: "FU-NODE-SIM", Source: hostModelFile + ":2"}}
}

// simulatorFindings are the simulator diagnostics and trace items of a
// fixture copy with the markers.
func simulatorFindings(t *testing.T, markers []SimulatorMarker, mutations ...mutation) ([]validate.Diagnostic, []SimulatorTrace) {
	t.Helper()
	b := load(t, copyFixture(t, mutations...))
	return CheckSimulators(b, Scan(b), markers)
}

// finding is one expected simulator diagnostic: its code, path, a fragment
// of its message and its severity.
type finding struct {
	code, path, fragment string
	severity             validate.Severity
}

// matches reports whether a diagnostic is the finding with a remedy.
func (f finding) matches(d validate.Diagnostic) bool {
	if d.Code != f.code || d.Path != f.path || d.Severity != f.severity {
		return false
	}
	return strings.Contains(d.Message, f.fragment) && d.Remedy != ""
}

// expectSimulator asserts that the diagnostics are exactly the finding.
func expectSimulator(t *testing.T, diags []validate.Diagnostic, want finding) {
	t.Helper()
	if len(diags) != 1 {
		t.Fatalf("want one %s, got:\n%s", want.code, lines(diags))
	}
	if d := diags[0]; !want.matches(d) {
		t.Errorf("got %s (remedy %q)\nwant %s [%s] at %s with %q", d.Line(), d.Remedy, want.code, want.severity, want.path, want.fragment)
	}
}

// The fixture board has an external Renode emulator that covers U2 and an
// in-project host model whose marker covers U2 and the EEPROM part (U3):
// both I2C devices, the parts the firmware sees, are covered and nothing
// is reported. The trace items are the configuration file of the external
// simulator and the marker of the host model, with their parts.
// Mutation: dropping the PART-* resolution of a marker leaves U3 uncovered.
// TRLC-LINKS: REQ-EMG-341, REQ-EMG-343
func TestSimulatorsOfTheFixtureAreClean(t *testing.T) {
	diags, items := simulatorFindings(t, fixtureMarkers())
	if len(diags) != 0 {
		t.Fatalf("the clean fixture has simulator findings:\n%s", lines(diags))
	}
	var got []string
	for _, it := range items {
		got = append(got, fmt.Sprintf("%s %s %s covers=%v links=%v", it.Element, it.Kind, it.Source, it.Covers, it.ModelLinks))
	}
	want := []string{
		"SIM-NODE-RENODE simulator sim/node.repl:1 covers=[U2] links=[BRD-NODE PART-TEMP SIM-NODE-RENODE]",
		"SIM-NODE-HOST simulator sim/host_model.py:2 covers=[U2 U3] links=[BRD-NODE PART-EEPROM PART-TEMP SIM-NODE-HOST]",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("items:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// A board that no simulator names is simulator_missing at the board, a
// warning before the tier policy.
// Mutation: counting the simulators of any board as the board's hides it.
// TRLC-LINKS: REQ-EMG-341
func TestABoardWithoutASimulatorIsMissing(t *testing.T) {
	diags, _ := simulatorFindings(t, nil, edit(electronicsFile, "    board: BRD-NODE\n    kind: firmware_emulator", "    board: BRD-NONE\n    kind: firmware_emulator"),
		edit(electronicsFile, "    board: BRD-NODE\n    kind: host_model", "    board: BRD-NONE\n    kind: host_model"))
	expectSimulator(t, withCode(diags, CodeSimulatorMissing), finding{CodeSimulatorMissing, "electronics.boards[0]", "BRD-NODE has no simulator", validate.SeverityWarning})
}

// A part the firmware sees that no simulator covers is uncovered at its
// symbol: without the host model's marker the Renode emulator covers U2
// only, so the EEPROM U3 is uncovered. firmwareVisible: false on its part
// answers it; the regulator U1 and the passives are never asked, unless
// their part says firmwareVisible: true.
// Mutation: treating every fitted IC as covered, or skipping the
// firmwareVisible override, fails one of the cases.
// TRLC-LINKS: REQ-EMG-341
func TestAFirmwareVisiblePartNoSimulatorCoversIsUncovered(t *testing.T) {
	markers := []SimulatorMarker{{Board: "BRD-NODE", Parts: []string{"U2"}, Unit: "FU-NODE-SIM", Source: hostModelFile + ":2"}}
	diags, _ := simulatorFindings(t, markers)
	expectSimulator(t, diags, finding{CodeSimulatorPartUncovered, "hardware/sensor.kicad_sch:67", "part U3 (PART-EEPROM) of board BRD-NODE", validate.SeverityWarning})
	hidden := edit(electronicsFile, "    i2c: {interface: HWIF-HOST-I2C, address: 0x50}\n", "    i2c: {interface: HWIF-HOST-I2C, address: 0x50}\n    firmwareVisible: false\n")
	if diags, _ := simulatorFindings(t, markers, hidden); len(diags) != 0 {
		t.Errorf("a part with firmwareVisible: false is asked:\n%s", lines(diags))
	}
	shown := edit(electronicsFile, "    regulator: {dropoutV: 1.1, quiescentA: 0.005, source: {page: 5, ref: Table 6.5 Electrical characteristics, row: Dropout voltage at 1 A, by: human}}\n", "    regulator: {dropoutV: 1.1, quiescentA: 0.005, source: {page: 5, ref: Table 6.5 Electrical characteristics, row: Dropout voltage at 1 A, by: human}}\n    firmwareVisible: true\n")
	diags, _ = simulatorFindings(t, fixtureMarkers(), shown)
	expectSimulator(t, diags, finding{CodeSimulatorPartUncovered, "hardware/power.kicad_sch:32", "part U1 (PART-REG)", validate.SeverityWarning})
}

// The firmware sees an IC that shares a signal net with another IC even
// without EM_IF and an I2C address: with neither on the sensor and the
// EEPROM, their SCL and SDA pins still join them. Without the netlist they
// are no longer visible.
// Mutation: dropping the shared net rule, or counting passive pins as
// signal pins, changes the visible set.
// TRLC-LINKS: REQ-EMG-341
func TestAnICOnASignalNetWithAnotherICIsVisible(t *testing.T) {
	strip := strippedInterfaces()
	if got := visibleRefs(t, strip...); got != "U2,U3" {
		t.Errorf("visible with the shared nets = %s, want U2,U3", got)
	}
	if got := visibleRefs(t, append(strip, edit(electronicsFile, "    netlist: hardware/node.net.xml\n", ""))...); got != "" {
		t.Errorf("visible without a netlist = %s, want none", got)
	}
}

// strippedInterfaces are the mutations that take the EM_IF of the sensor and
// the EEPROM and the I2C addresses of their parts away.
func strippedInterfaces() []mutation {
	return []mutation{
		edit(sensorSheetFile, `(property "EM_IF" "HWIF-HOST-I2C"`, `(property "EM_NOTE" "HWIF-HOST-I2C"`),
		edit(sensorSheetFile, `(property "EM_IF" "HWIF-HOST-I2C"`, `(property "EM_NOTE" "HWIF-HOST-I2C"`),
		edit(electronicsFile, "    i2c: {interface: HWIF-HOST-I2C, address: 0x48, source: {page: 9, ref: Table 7.1 Address pin connections, row: ADD0 to GND, quote: \"GND 1001000 (48h)\", by: ai, agent: example-model 1.0}}\n", ""),
		edit(electronicsFile, "    i2c: {interface: HWIF-HOST-I2C, address: 0x50}\n", ""),
	}
}

// A rail, ground or unconnected net joins no ICs: with the supply and
// ground pins of the sensor and the EEPROM as input pins and the bus nets
// renamed unconnected, neither is visible.
// Mutation: counting any net with signal pins as a signal net makes both
// visible through +3V3.
// TRLC-LINKS: REQ-EMG-341
func TestARailOrUnconnectedNetJoinsNoICs(t *testing.T) {
	net := "hardware/node.net.xml"
	mutations := append(strippedInterfaces(),
		edit(net, `ref="U2" pin="1" pinfunction="VDD_1" pintype="power_in"`, `ref="U2" pin="1" pinfunction="VDD_1" pintype="input"`),
		edit(net, `ref="U3" pin="1" pinfunction="VDD_1" pintype="power_in"`, `ref="U3" pin="1" pinfunction="VDD_1" pintype="input"`),
		edit(net, `ref="U2" pin="2" pinfunction="GND_2" pintype="power_in"`, `ref="U2" pin="2" pinfunction="GND_2" pintype="input"`),
		edit(net, `ref="U3" pin="2" pinfunction="GND_2" pintype="power_in"`, `ref="U3" pin="2" pinfunction="GND_2" pintype="input"`),
		edit(net, `name="I2C_SCL"`, `name="unconnected-(U2-SCL-Pad4)"`),
		edit(net, `name="I2C_SDA"`, `name="unconnected-(U2-SDA-Pad3)"`))
	if got := visibleRefs(t, mutations...); got != "" {
		t.Errorf("visible through rail, ground or unconnected nets = %s, want none", got)
	}
}

// An I2C address of its part alone makes an IC visible: without EM_IF and
// a netlist, the EEPROM with its address is visible and the sensor without
// one is not.
// Mutation: ignoring the I2C address hides the EEPROM.
// TRLC-LINKS: REQ-EMG-341
func TestAnI2CAddressMakesAnICVisible(t *testing.T) {
	mutations := strippedInterfaces()
	mutations = append(mutations[:3], edit(electronicsFile, "    netlist: hardware/node.net.xml\n", ""))
	if got := visibleRefs(t, mutations...); got != "U3" {
		t.Errorf("visible with the EEPROM address alone = %s, want U3", got)
	}
}

// visibleRefs are the references of the parts of the fixture board the
// firmware sees, comma separated.
func visibleRefs(t *testing.T, mutations ...mutation) string {
	t.Helper()
	b := load(t, copyFixture(t, mutations...))
	var refs []string
	for _, s := range firmwareVisibleParts(newIndex(b), Scan(b).Boards[0]) {
		refs = append(refs, s.Reference)
	}
	slices.Sort(refs)
	return strings.Join(refs, ",")
}

// An external tool without an exact version, or with a digest that is no
// sha256 or sha512 digest, is unpinned at that field.
// Mutation: accepting any version string, or any digest, passes a case.
// TRLC-LINKS: REQ-EMG-342
func TestAnUnpinnedExternalToolIsReported(t *testing.T) {
	for _, v := range []string{"latest", "^1.15", ">=1.15.0", "1.x", "1.15.*", "main"} {
		diags, _ := simulatorFindings(t, fixtureMarkers(), edit(electronicsFile, "version: 1.15.3,", "version: \""+v+"\","))
		expectSimulator(t, diags, finding{CodeSimulatorExternalUnpinned, "electronics.simulators[0].tool.version", fmt.Sprintf("%q", v), validate.SeverityWarning})
	}
	diags, _ := simulatorFindings(t, fixtureMarkers(), edit(electronicsFile, "digest: \"sha256:", "digest: \"md5:"))
	expectSimulator(t, diags, finding{CodeSimulatorExternalUnpinned, "electronics.simulators[0].tool.digest", "md5:", validate.SeverityWarning})
	for _, v := range []string{"1.15.3", "v1.15.3", "1.15.3+20250101git1a2b3c", "2.0.0-rc1"} {
		if diags, _ := simulatorFindings(t, fixtureMarkers(), edit(electronicsFile, "version: 1.15.3,", "version: \""+v+"\",")); len(diags) != 0 {
			t.Errorf("version %s is unpinned:\n%s", v, lines(diags))
		}
	}
}

// An external simulator without a tool, which the schema refuses, is
// unpinned at the tool field when the check gets one.
// Mutation: skipping the missing tool reports nothing.
// TRLC-LINKS: REQ-EMG-342
func TestAnExternalSimulatorWithoutAToolIsUnpinned(t *testing.T) {
	b := load(t, copyFixture(t))
	b.Electronics.Electronics.Simulators[0].Tool = nil
	diags, _ := CheckSimulators(b, Scan(b), fixtureMarkers())
	expectSimulator(t, diags, finding{CodeSimulatorExternalUnpinned, "electronics.simulators[0].tool", "names no tool", validate.SeverityWarning})
}

// A configuration file that is missing or a symlink is
// simulator_config_missing at the config field.
// Mutation: skipping the file check passes the missing file.
// TRLC-LINKS: REQ-EMG-342
func TestAMissingConfigurationFileIsReported(t *testing.T) {
	diags, _ := simulatorFindings(t, fixtureMarkers(), edit(electronicsFile, "config: sim/node.repl", "config: sim/gone.repl"))
	expectSimulator(t, diags, finding{CodeSimulatorConfigMissing, "electronics.simulators[0].config", "sim/gone.repl", validate.SeverityError})
}

// A marker that names an unknown board, a part the board lacks or sits in
// a file of a unit no in-project simulator of the board has, and a covers
// entry the board lacks, are simulator_marker_unknown.
// Mutation: skipping one of the resolutions passes its case.
// TRLC-LINKS: REQ-EMG-340
func TestAnUnknownMarkerIsReported(t *testing.T) {
	cases := []struct {
		name   string
		marker SimulatorMarker
		path   string
		says   string
	}{
		{"unknown board", SimulatorMarker{Board: "BRD-NONE", Parts: []string{"U2"}, Unit: "FU-NODE-SIM", Source: "sim/x.py:1"}, "sim/x.py:1", `"BRD-NONE", which is no board`},
		{"unknown part", SimulatorMarker{Board: "BRD-NODE", Parts: []string{"U2", "PART-EEPROM", "U9"}, Unit: "FU-NODE-SIM", Source: "sim/x.py:1"}, "sim/x.py:1", `names "U9"`},
		{"foreign unit", SimulatorMarker{Board: "BRD-NODE", Parts: []string{"U2", "U3"}, Unit: "FU-SENSING", Source: "sim/x.py:1"}, "sim/x.py:1", "has unit FU-SENSING"},
	}
	for _, c := range cases {
		diags, _ := simulatorFindings(t, append(fixtureMarkers(), c.marker))
		expectSimulator(t, diags, finding{CodeSimulatorMarkerUnknown, c.path, c.says, validate.SeverityError})
	}
	diags, _ := simulatorFindings(t, fixtureMarkers(), edit(electronicsFile, "covers: [U2]", "covers: [U2, PART-NONE]"))
	expectSimulator(t, diags, finding{CodeSimulatorMarkerUnknown, "electronics.simulators[0].covers[1]", `covers "PART-NONE"`, validate.SeverityError})
}

// An in-project simulator whose unit carries no marker of its board is
// simulator_unit_missing; its parts are then uncovered by it.
// Mutation: counting a marker of another unit for the simulator hides it.
// TRLC-LINKS: REQ-EMG-340
func TestAnInProjectSimulatorWithoutMarkersIsUnitMissing(t *testing.T) {
	diags, _ := simulatorFindings(t, nil)
	expectSimulator(t, withCode(diags, CodeSimulatorUnitMissing), finding{CodeSimulatorUnitMissing, "electronics.simulators[1].unit", "unit FU-NODE-SIM", validate.SeverityError})
	if got := withCode(diags, CodeSimulatorPartUncovered); len(got) != 1 || !strings.Contains(got[0].Message, "U3") {
		t.Errorf("without the host model U3 is not the one uncovered part:\n%s", lines(diags))
	}
}

// A model without the electronics document has no simulator findings.
// TRLC-LINKS: REQ-EMG-341
func TestNoSimulatorFindingsWithoutElectronics(t *testing.T) {
	b := load(t, copyFixture(t))
	b.Sources = nil
	if diags, items := CheckSimulators(b, Result{}, fixtureMarkers()); diags != nil || items != nil {
		t.Errorf("findings without the document: %v %v", diags, items)
	}
}
