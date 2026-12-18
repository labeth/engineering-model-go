// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

import (
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
)

// groupedProcessBundle is the base process module with two step groups,
// each named by one step: no finding.
func groupedProcessBundle() model.Bundle {
	b := baseProcessBundle()
	f := &b.Process.Process.Flows[0]
	f.StepGroups = []model.StepGroup{{ID: "BUILD", Title: "Build"}, {ID: "REVIEW", Title: "Review", When: "a change is ready"}}
	f.Steps[0].Group, f.Steps[1].Group = "BUILD", "REVIEW"
	return b
}

// A step whose group names a step group of its flow is no finding; one
// that names a group the flow does not define is process.step_group_unknown
// at the step's group, with its remedy, and a step group ID given twice in
// a flow is process.duplicate_id.
// Mutation: dropping the checkStepGroups call of ProcessDiagnostics fails this test.
// TRLC-LINKS: REQ-EMG-357
func TestProcessStepGroups(t *testing.T) {
	if codes := processCodes(groupedProcessBundle()); len(codes) != 0 {
		t.Fatalf("grouped bundle has findings %v", codes)
	}
	b := groupedProcessBundle()
	step(&b, 1).Group = "SHIP"
	if got := processFindings(b); got != "process.step_group_unknown@process.flows[0].steps[1].group remedy" {
		t.Fatalf("unknown group: %s", got)
	}
	b = groupedProcessBundle()
	b.Process.Process.Flows[0].StepGroups[1].ID = "BUILD"
	step(&b, 1).Group = "BUILD"
	if got := processFindings(b); got != "process.duplicate_id@process.flows[0].stepGroups[1] remedy" {
		t.Fatalf("duplicate group: %s", got)
	}
}

// processFindings is code@path of every local finding, with "remedy" after
// one that has a remedy.
func processFindings(b model.Bundle) string {
	var out []string
	for _, d := range ProcessDiagnostics(b) {
		item := d.Code + "@" + d.Path
		if d.Remedy != "" {
			item += " remedy"
		}
		out = append(out, item)
	}
	return strings.Join(out, ", ")
}

// Through Bundle the unknown step group is at enforce-new since v0.21 (a
// warning in v0.20): an error at every tier with maturity enforce-new, which
// a located defers entry of an open POA&M item of the project tier defers to
// a warning.
// Mutation: dropping the process.step_group_unknown row of engineRollouts, or
// keeping it at warn, fails this test.
// TRLC-LINKS: REQ-EMG-357
func TestProcessStepGroupIsEnforcedForNewFindings(t *testing.T) {
	b := libraryBundle(t)
	b.Process.Process.Flows = []model.ProcessFlow{{ID: "PROC-A", Title: "A", Version: "0.1.0", Owner: "roles::ROLE-ACME-CTO",
		StepGroups: []model.StepGroup{{ID: "BUILD", Title: "Build"}},
		Steps:      []model.ProcessStep{{ID: "S", Title: "S", Kind: "action", Group: "SHIP"}}}}
	if got := strings.Join(bundleCodes(b), " "); got != "process.step_group_unknown=error" {
		t.Fatalf("codes = %q", got)
	}
	found := codesOf(ApplyTierPolicy(b, Bundle(b)), "process.step_group_unknown")
	if len(found) != 1 || found[0].Maturity != string(MaturityEnforceNew) || found[0].Location == "" {
		t.Fatalf("finding = %+v, want one at enforce-new with a location", found)
	}
	deferWith(&b, "process.step_group_unknown", found[0].Location)
	if deferred := codesOf(ApplyTierPolicy(b, Bundle(b)), "process.step_group_unknown"); !deferredBy(deferred, "POAM-A") {
		t.Errorf("deferred finding: %+v, want a warning deferred by POAM-A", deferred)
	}
}
