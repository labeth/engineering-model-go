// ENGMODEL-OWNER-UNIT: FU-ALLOCATION-TRACE
package trace

import (
	"slices"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/testutil"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// noDriverLink drops the interface marker of the hand-written driver.
var noDriverLink = testutil.Edit{File: "firmware/src/sensor.rs", Old: "// ENGMODEL-LINKS: HWIF-HOST-I2C\n", New: ""}

// The generated files of all six languages carry ENGMODEL-LINKS:
// HWIF-HOST-I2C, but they are the contract of the interface, not its
// implementation: without the driver's marker the interface is still
// hardware-only and one-sided, and the row lists the six files as its
// contract.
// Mutation: dropping the contract case of interfaceRow counts the
// generated files as software and the interface passes as both.
// TRLC-LINKS: REQ-EMG-336
func TestAGeneratedContractDoesNotImplementTheInterface(t *testing.T) {
	m, diags := traceBoard(t, noDriverLink)
	row := m.Interfaces[0]
	if row.Status != InterfaceHardware || len(row.Software) != 0 {
		t.Fatalf("status = %s, software = %s; the generated files implement the interface", row.Status, softwareOf(row))
	}
	var contract []string
	for _, r := range row.Contract {
		contract = append(contract, r.Path)
	}
	slices.Sort(contract)
	if got := strings.Join(slices.Compact(contract), ","); got != "firmware/include/board.h,firmware/src/board.rs,host/board.py,host/board.ts,host/hwcontract/board.go,rtl/board.sv" {
		t.Errorf("contract = %s", got)
	}
	got := withCode(diags, codeInterfaceOneSided)
	if len(got) != 1 || !strings.Contains(got[0].Message, "contract, not its implementation") {
		t.Errorf("one-sided diagnostics = %+v", got)
	}
}

// The fixture's driver links the data object the interface carries, so
// neither data finding fires; without that marker the data object is
// unlinked, at the dataObjects of the interface.
// Mutation: counting the generated files, which link every data object,
// as a unit on the interface hides the finding.
// TRLC-LINKS: REQ-EMG-337
func TestADataObjectNoDriverLinksIsReported(t *testing.T) {
	_, diags := traceBoard(t)
	if got := append(withCode(diags, codeInterfaceDataUnlinked), withCode(diags, codeInterfaceDataUndeclared)...); len(got) != 0 {
		t.Errorf("the fixture has data findings: %+v", got)
	}
	_, diags = traceBoard(t, testutil.Edit{File: "firmware/src/sensor.rs", Old: "// ENGMODEL-LINKS: DATA-TEMP-SAMPLE\n", New: ""})
	got := withCode(diags, codeInterfaceDataUnlinked)
	if len(got) != 1 || got[0].Path != "authoredArchitecture.hardwareInterfaces[0].dataObjects" || !holdsAll(got[0], "DATA-TEMP-SAMPLE", "FU-SENSING") {
		t.Errorf("unlinked = %+v", got)
	}
}

// Code that links the interface and a data object of the model the
// interface does not carry is reported at the code.
// Mutation: comparing with all data objects of the model instead of the
// interface's loses the finding.
// TRLC-LINKS: REQ-EMG-337
func TestCodeNamingADataObjectTheInterfaceDoesNotCarryIsReported(t *testing.T) {
	_, diags := traceBoard(t,
		testutil.Edit{File: "model/architecture.yml", Old: "    name: Temperature sample\n", New: "    name: Temperature sample\n  - id: DATA-CALIBRATION\n    name: Calibration\n"},
		testutil.Edit{File: "firmware/src/sensor.rs", Old: "// ENGMODEL-LINKS: DATA-TEMP-SAMPLE\n", New: "// ENGMODEL-LINKS: DATA-TEMP-SAMPLE, DATA-CALIBRATION\n"})
	got := withCode(diags, codeInterfaceDataUndeclared)
	if len(got) != 1 || !strings.Contains(got[0].Path, "sensor.rs") || !holdsAll(got[0], "DATA-CALIBRATION") {
		t.Errorf("undeclared = %+v", got)
	}
}

// holdsAll reports whether a diagnostic has a remedy and a message that
// holds every fragment.
func holdsAll(d validate.Diagnostic, fragments ...string) bool {
	for _, f := range fragments {
		if !strings.Contains(d.Message, f) {
			return false
		}
	}
	return d.Remedy != ""
}

// A hand-written file that carries ENGMODEL-GENERATED, and a generated
// file whose marker names another subcommand than the one that writes it,
// are errors; the fixture's own generated files are not.
// Mutation: accepting any engkicad subcommand misses the header that says
// rust.
// TRLC-LINKS: REQ-EMG-336
func TestAForeignGeneratedMarkerIsReported(t *testing.T) {
	_, diags := traceBoard(t)
	if got := withCode(diags, codeGeneratedMarkerForeign); len(got) != 0 {
		t.Errorf("the fixture has foreign markers: %+v", got)
	}
	_, diags = traceBoard(t,
		testutil.Edit{File: "firmware/src/sensor.rs", Old: "// ENGMODEL-OWNER-UNIT: FU-SENSING\n", New: "// ENGMODEL-OWNER-UNIT: FU-SENSING\n// ENGMODEL-GENERATED: engkicad rust\n"},
		testutil.Edit{File: "firmware/include/board.h", Old: "ENGMODEL-GENERATED: engkicad c", New: "ENGMODEL-GENERATED: engkicad rust"})
	var paths []string
	for _, d := range withCode(diags, codeGeneratedMarkerForeign) {
		if d.Severity != validate.SeverityError || d.Remedy == "" {
			t.Errorf("foreign marker = %+v", d)
		}
		paths = append(paths, d.Path)
	}
	slices.Sort(paths)
	if got := strings.Join(paths, ","); got != "firmware/include/board.h,firmware/src/sensor.rs" {
		t.Errorf("foreign markers at %s", got)
	}
}
