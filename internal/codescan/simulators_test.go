// ENGMODEL-OWNER-UNIT: FU-CODEMAP-INFERENCE
package codescan

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/electronics"
	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/testutil"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// A marker value names the board before the colon and the parts after it,
// comma separated; without a colon it names the board alone.
// Mutation: splitting at the last colon or keeping empty entries fails a
// case.
// TRLC-LINKS: REQ-EMG-340
func TestParseSimulates(t *testing.T) {
	cases := map[string]string{
		"BRD-NODE: U2, PART-EEPROM": "BRD-NODE [U2 PART-EEPROM]",
		" BRD-NODE:U2,,U3 ":         "BRD-NODE [U2 U3]",
		"BRD-NODE":                  "BRD-NODE []",
		"":                          " []",
	}
	for in, want := range cases {
		board, parts := ParseSimulates(in)
		if got := fmt.Sprintf("%s %v", board, parts); got != want {
			t.Errorf("ParseSimulates(%q) = %s, want %s", in, got, want)
		}
	}
}

// The code scan reads the ENGMODEL-SIMULATES markers of every comment
// syntax, on any line, with the owner unit of the file and a source
// relative to the model folder; the fixture host model has one. Its
// simulator findings reach the code index: without the marker the host
// model is simulator_unit_missing.
// Mutation: reading only the first lines of a file, or dropping the owner
// unit, loses a marker or makes it foreign.
// TRLC-LINKS: REQ-EMG-340, REQ-EMG-343
func TestSimulatorMarkersAreReadFromTheCode(t *testing.T) {
	cSource := "// ENGMODEL-OWNER-UNIT: FU-NODE-SIM\n#include <stdint.h>\n\n/* ENGMODEL-SIMULATES: BRD-NODE: U3 */\nstatic uint8_t eeprom[256];\n\n// ENGMODEL-SIMULATES: BRD-NODE: U2\nint temp;\n"
	manifest := testutil.ElectronicsFixture(t)
	testutil.NoGitAbove(t, filepath.Dir(manifest))
	testutil.WriteFile(t, filepath.Join(filepath.Dir(manifest), "sim", "devices.c"), cSource)
	b, err := model.LoadBundle(manifest)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, m := range SimulatorMarkers(b) {
		got = append(got, fmt.Sprintf("%s %s %v %s", m.Source, m.Board, m.Parts, m.Unit))
	}
	want := "sim/devices.c:4 BRD-NODE [U3] FU-NODE-SIM\nsim/devices.c:7 BRD-NODE [U2] FU-NODE-SIM\nsim/host_model.py:2 BRD-NODE [U2 PART-EEPROM] FU-NODE-SIM"
	if strings.Join(got, "\n") != want {
		t.Errorf("markers:\n%s\nwant:\n%s", strings.Join(got, "\n"), want)
	}
	if diags := SimulatorDiagnostics(b, electronics.Scan(b)); len(diags) != 0 {
		t.Errorf("the fixture with its markers has simulator findings: %+v", diags)
	}
}

// InferCodeItems gives one simulator item per marker and external
// simulator, with the references it covers, and reports the simulator
// findings with the other electronics findings.
// Mutation: not passing the markers to the electronics check makes the
// host model unit_missing.
// TRLC-LINKS: REQ-EMG-340, REQ-EMG-343
func TestCodeItemsCarryTheSimulators(t *testing.T) {
	items, diags := InferCodeItems(loadSimFixture(t), "")
	if got, want := simulatorItems(items), "SIM-NODE-HOST sim/host_model.py:2 [U2 U3]\nSIM-NODE-RENODE sim/node.repl:1 [U2]"; got != want {
		t.Errorf("simulator items:\n%s\nwant:\n%s", got, want)
	}
	for _, d := range diags {
		if strings.HasPrefix(d.Code, "electronics.simulator_") {
			t.Errorf("simulator finding on the clean fixture: %s", d.Line())
		}
	}
	_, diags = InferCodeItems(loadSimFixture(t, testutil.Edit{File: "sim/host_model.py", Old: "# ENGMODEL-SIMULATES: BRD-NODE: U2, PART-EEPROM\n", New: ""}), "")
	if !slices.ContainsFunc(diags, func(d validate.Diagnostic) bool { return d.Code == electronics.CodeSimulatorUnitMissing }) {
		t.Errorf("no %s without the marker: %+v", electronics.CodeSimulatorUnitMissing, diags)
	}
}

// loadSimFixture loads a copy of the electronics fixture with the edits.
func loadSimFixture(t *testing.T, edits ...testutil.Edit) model.Bundle {
	t.Helper()
	manifest := testutil.ElectronicsFixture(t, edits...)
	testutil.NoGitAbove(t, filepath.Dir(manifest))
	b, err := model.LoadBundle(manifest)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// simulatorItems are the simulator code items as element, source and the
// references they cover, one per line.
func simulatorItems(items []CodeItem) string {
	var got []string
	for _, it := range items {
		if it.Kind == electronics.KindSimulator {
			got = append(got, fmt.Sprintf("%s %s %v", it.Element, it.Source, it.Simulates))
		}
	}
	return strings.Join(got, "\n")
}
