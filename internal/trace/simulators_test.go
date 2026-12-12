// ENGMODEL-OWNER-UNIT: FU-ALLOCATION-TRACE
package trace

import (
	"fmt"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/testutil"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// The fixture board has two simulator rows: the external Renode emulator,
// pinned and covering U2 through its platform file, and the in-project
// host model covering U2 and U3 through the marker of its code.
// Mutation: matching the code items by board instead of simulator ID
// gives each row the other's coverage.
// TRLC-LINKS: REQ-EMG-343
func TestSimulatorRowsOfTheFixture(t *testing.T) {
	m, diags := traceBoard(t)
	var got []string
	for _, r := range m.Simulators {
		got = append(got, simulatorRowText(r))
	}
	want := []string{
		"SIM-NODE-RENODE BRD-NODE firmware_emulator external unit= tool=renode@1.15.3 config=sim/node.repl covers=[U2] parts=[PART-TEMP] code=[sim/node.repl:1] covering",
		"SIM-NODE-HOST BRD-NODE host_model project unit=FU-NODE-SIM tool= config= covers=[U2 U3] parts=[PART-EEPROM PART-TEMP] code=[sim/host_model.py:2] covering",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("rows:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	for _, d := range diags {
		if strings.HasPrefix(d.Code, "electronics.simulator_") {
			t.Errorf("simulator finding on the clean fixture: %s", d.Line())
		}
	}
}

// simulatorRowText is a simulator row on one line.
func simulatorRowText(r SimulatorRow) string {
	var code []string
	for _, c := range r.Code {
		code = append(code, fmt.Sprintf("%s:%d", c.Path, c.Line))
	}
	return fmt.Sprintf("%s %s %s %s unit=%s tool=%s config=%s covers=%v parts=%v code=%v %s",
		r.ID, r.Board, r.Kind, r.Source, r.Unit, r.Tool, r.Config, r.Covers, r.Parts, code, r.Status)
}

// Without the host model's marker its row covers nothing, and the trace
// reports the host model's unit and the uncovered EEPROM by tier: deferred
// at prototype, warnings at mvp and errors at product (ADR-EMG-330).
// Mutation: a tier row other than DDWEE changes a severity.
// TRLC-LINKS: REQ-EMG-341, REQ-EMG-343
func TestSimulatorFindingsFollowTheTier(t *testing.T) {
	unmarked := testutil.Edit{File: "sim/host_model.py", Old: "# ENGMODEL-SIMULATES: BRD-NODE: U2, PART-EEPROM\n", New: ""}
	for tier, want := range map[string]string{"prototype": "warning deferred", "mvp": "warning", "product": "error"} {
		m, diags := traceBoard(t, unmarked, testutil.Edit{File: "engmod.yml", Old: "  tier: prototype\n", New: "  tier: " + tier + "\n"})
		if m.Simulators[1].Status != SimulatorNone || len(m.Simulators[1].Code) != 0 {
			t.Errorf("%s: host model row = %+v", tier, m.Simulators[1])
		}
		expectOneAt(t, diags, tier+": "+want)
	}
}

// tieredSimulatorCodes are the findings of the unmarked host model.
var tieredSimulatorCodes = []string{"electronics.simulator_unit_missing", "electronics.simulator_part_uncovered"}

// expectOneAt asserts that each tiered simulator code is one diagnostic with
// the severity text of want, "tier: severity".
func expectOneAt(t *testing.T, diags []validate.Diagnostic, want string) {
	t.Helper()
	tier, severity, _ := strings.Cut(want, ": ")
	for _, code := range tieredSimulatorCodes {
		got := withCode(diags, code)
		if len(got) != 1 || severityText(got[0]) != severity {
			t.Errorf("%s: %s = %+v, want one %s", tier, code, got, severity)
		}
	}
}

// severityText is the severity of a diagnostic, with deferred when it is.
func severityText(d validate.Diagnostic) string {
	if d.Deferred {
		return string(d.Severity) + " deferred"
	}
	return string(d.Severity)
}

// A model without the electronics document has no simulator rows.
// TRLC-LINKS: REQ-EMG-343
func TestNoSimulatorRowsWithoutElectronics(t *testing.T) {
	m, _ := traceBoard(t,
		testutil.Edit{File: "engmod.yml", Old: "  electronics: [model/electronics.yml]\n", New: ""},
		testutil.Edit{File: "model/requirements.yml", Old: "  appliesTo: [RAIL-3V3]\n", New: "  appliesTo: [HW-NODE-BOARD]\n"})
	if m.Simulators != nil {
		t.Errorf("simulator rows without the document: %+v", m.Simulators)
	}
}
