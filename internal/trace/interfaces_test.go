// ENGMODEL-OWNER-UNIT: FU-ALLOCATION-TRACE
package trace

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/testutil"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// traceBoard builds the trace matrix of the electronics fixture with the
// edits, its code root the fixture folder.
func traceBoard(t *testing.T, edits ...testutil.Edit) (Matrix, []validate.Diagnostic) {
	t.Helper()
	manifest := testutil.ElectronicsFixture(t, edits...)
	testutil.NoGitAbove(t, filepath.Dir(manifest))
	m, diags, err := BuildFromFiles(manifest, filepath.Dir(manifest))
	if err != nil {
		t.Fatal(err)
	}
	return m, diags
}

// The I2C interface of the fixture has one row with the connector and both
// I2C parts as hardware and the Rust driver as software, status both; the
// requirement allocated to the sensor block is implemented by its sheet
// and verified by the bring-up test.
// Mutation: classifying the hardware items as software makes the row
// software-only.
// TRLC-LINKS: REQ-EMG-320, REQ-EMG-322
func TestInterfaceRowOfTheFixture(t *testing.T) {
	m, diags := traceBoard(t)
	if len(m.Interfaces) != 1 {
		t.Fatalf("interfaces = %+v", m.Interfaces)
	}
	row := m.Interfaces[0]
	got := fmt.Sprintf("%s %s ports=%d hardware=%s software=%s", row.ID, row.Status, len(row.Ports), hardwareOf(row), softwareOf(row))
	want := "HWIF-HOST-I2C both ports=2 hardware=J1/kicad_symbol,U2/kicad_symbol,U3/kicad_symbol software=firmware/src/sensor.rs"
	if got != want {
		t.Errorf("row = %s\nwant  %s", got, want)
	}
	if got := pathsOf(diags, codeInterfaceOneSided); len(got) != 0 {
		t.Errorf("a two-sided interface is one-sided: %v", got)
	}
	i := slices.IndexFunc(m.Requirements, func(r Row) bool { return r.ID == "REQ-NODE-001" })
	if i < 0 || len(m.Requirements[i].Code) == 0 {
		t.Errorf("REQ-NODE-001 has no hardware code ref")
	}
}

// hardwareOf are the sorted distinct symbol/kind pairs of the hardware
// side of a row.
func hardwareOf(row InterfaceRow) string {
	var out []string
	for _, r := range row.Hardware {
		out = append(out, r.Symbol+"/"+r.Kind)
	}
	slices.Sort(out)
	return strings.Join(slices.Compact(out), ",")
}

// softwareOf are the sorted distinct paths of the software side of a row.
func softwareOf(row InterfaceRow) string {
	var out []string
	for _, r := range row.Software {
		out = append(out, r.Path)
	}
	slices.Sort(out)
	return strings.Join(slices.Compact(out), ",")
}

// Without the Rust marker the interface is hardware-only and reported as
// one-sided, a warning at mvp and an error at operational.
// Mutation: skipping the hardware-only status loses the diagnostic.
// TRLC-LINKS: REQ-EMG-322
func TestOneSidedInterfaceIsReportedByTier(t *testing.T) {
	noDriver := testutil.Edit{File: "firmware/src/sensor.rs", Old: "// ENGMODEL-LINKS: HWIF-HOST-I2C\n", New: ""}
	for tier, want := range map[string]validate.Severity{"mvp": validate.SeverityWarning, "operational": validate.SeverityError} {
		m, diags := traceBoard(t, noDriver, testutil.Edit{File: "engmod.yml", Old: "  tier: prototype\n", New: "  tier: " + tier + "\n"})
		if m.Interfaces[0].Status != InterfaceHardware {
			t.Fatalf("%s: status = %s", tier, m.Interfaces[0].Status)
		}
		got := withCode(diags, codeInterfaceOneSided)
		if len(got) != 1 || got[0].Severity != want || got[0].Remedy == "" {
			t.Errorf("%s: one-sided diagnostics = %+v, want one %s", tier, got, want)
		}
	}
}

// withCode are the diagnostics of the code.
func withCode(diags []validate.Diagnostic, code string) []validate.Diagnostic {
	var out []validate.Diagnostic
	for _, d := range diags {
		if d.Code == code {
			out = append(out, d)
		}
	}
	return out
}

// A model without the electronics document has no interface rows.
// TRLC-LINKS: REQ-EMG-322
func TestNoInterfaceRowsWithoutElectronics(t *testing.T) {
	m, _ := traceBoard(t,
		testutil.Edit{File: "engmod.yml", Old: "  electronics: [model/electronics.yml]\n", New: ""},
		testutil.Edit{File: "model/requirements.yml", Old: "  appliesTo: [RAIL-3V3]\n", New: "  appliesTo: [HW-NODE-BOARD]\n"},
		testutil.Edit{File: "model/requirements.yml", Old: "  appliesTo: [BLK-SENSOR]\n", New: "  appliesTo: [HW-NODE-BOARD]\n"},
		testutil.Edit{File: "model/requirements.yml", Old: "  appliesTo: [BLK-CONN]\n", New: "  appliesTo: [HW-NODE-BOARD]\n"},
		testutil.Edit{File: "model/requirements.yml", Old: "  appliesTo: [BRD-NODE]\n", New: "  appliesTo: [HW-NODE-BOARD]\n"})
	if m.Interfaces != nil {
		t.Fatalf("interfaces without the document: %+v", m.Interfaces)
	}
}
