// ENGMODEL-OWNER-UNIT: FU-PROCESS-EXPORTER
package process

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/composition"
)

const (
	delivery  = "models.example.com/flows/delivery@v0"
	roles     = "models.example.com/company/roles@v0"
	standards = "models.example.com/standards/example@v0"
)

// exampleProjection is the projection of the company module of the process
// family example, composed in a temporary copy.
func exampleProjection(t *testing.T) Projection {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("..", "..", "examples", "process-family"))); err != nil {
		t.Fatal(err)
	}
	p, err := LoadProjection(filepath.Join(dir, "repos", "company", "engmod.yml"), composition.ResolutionOptions{})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// stepsByRef indexes the steps of a projection by reference.
func stepsByRef(p Projection) map[string]Step {
	out := map[string]Step{}
	for _, f := range p.Flows {
		for _, s := range f.Steps {
			out[s.Ref] = s
		}
	}
	return out
}

// The projection of the company module holds the published entities of
// every composed module with canonical references: the delivery flows with
// roles of the role registry, step successors, the hand-off target, the
// method bindings on their steps and the clauses of the catalogs.
// Mutation: resolving a qualified reference in the module that writes it instead of the dependency fails this test.
// TRLC-LINKS: REQ-EMG-268, REQ-EMG-270
func TestProjectionResolvesReferencesAcrossModules(t *testing.T) {
	p := exampleProjection(t)
	steps := stepsByRef(p)
	reqs, decide := steps[delivery+"::PROC-CHANGE/REQS"], steps[delivery+"::PROC-CHANGE/DECIDE"]
	got := []string{
		fmt.Sprint(len(p.Diagnostics), len(p.Modules), len(p.Flows), len(p.Roles), len(p.Bindings)),
		reqs.Performer.Role, reqs.Next[0], reqs.Bindings[0], steps[delivery+"::PROC-CHANGE/RELEASE"].Target,
		decide.RAPID.D[0], decide.Branches[1].Next, p.Mappings[0].Standard,
	}
	want := []string{
		"0 4 4 7 2",
		roles + "::ROLE-MODELER-AGENT", delivery + "::PROC-CHANGE/BUILD", delivery + "::MB-CHANGE-REQS", delivery + "::PROC-RELEASE/NOTES",
		roles + "::ROLE-RELEASE-MANAGER", delivery + "::PROC-CHANGE/BUILD", standards + "::STD-EXQ",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// coverageOf returns the statuses of the clauses of the standard.
func coverageOf(covs []StandardCoverage, std string) string {
	for _, c := range covs {
		if strings.HasSuffix(c.Standard, "::"+std) {
			return clauseStatuses(c)
		}
	}
	return ""
}

// clauseStatuses lists ID=status of every clause of a coverage.
func clauseStatuses(c StandardCoverage) string {
	var out []string
	for _, cl := range c.Clauses {
		out = append(out, cl.ID+"="+cl.Status)
	}
	return strings.Join(out, " ")
}

// Coverage gives each clause covered, partly, gap, n/a or external; a flow
// rolls up the flows its subflow steps call; the tier and bundles drop what
// does not apply; confirmed-only counts confirmed mappings only.
// Mutation: not rolling up through subflow steps fails the PROC-CHANGE case.
// TRLC-LINKS: REQ-EMG-269
func TestCoverageStatusesAndFilters(t *testing.T) {
	p := exampleProjection(t)
	cases := []struct {
		name, std, want string
		opts            CoverageOptions
	}{
		{"all flows", "STD-EXQ", "4.4=partly 7.1.4=n/a 7.2=gap 7.5=partly 8.3.3=covered 8.3.4=covered 8.5.6=covered 9.2=external 9.3=external", CoverageOptions{}},
		{"prototype tier", "STD-EXQ", "4.4=partly 7.1.4=n/a 7.2=gap 7.5=gap 8.3.3=covered 8.3.4=gap 8.5.6=covered 9.2=external 9.3=external", CoverageOptions{Tier: "prototype"}},
		{"mvp without security", "STD-EXQ", "4.4=partly 7.1.4=n/a 7.2=gap 7.5=gap 8.3.3=covered 8.3.4=covered 8.5.6=covered 9.2=external 9.3=external", CoverageOptions{Tier: "mvp", Bundles: []string{"foundation"}}},
		{"confirmed only", "STD-EXQ", "4.4=gap 7.1.4=n/a 7.2=gap 7.5=gap 8.3.3=covered 8.3.4=gap 8.5.6=gap 9.2=external 9.3=external", CoverageOptions{ConfirmedOnly: true}},
		{"change flow with its review subflow", "STD-EXSEC", "PO.1=partly PW.4=partly PW.7=covered PS.2=partly RV.1=gap", CoverageOptions{Flows: []string{delivery + "::PROC-CHANGE"}}},
		{"review flow only", "STD-EXSEC", "PO.1=gap PW.4=gap PW.7=covered PS.2=gap RV.1=gap", CoverageOptions{Flows: []string{delivery + "::PROC-REVIEW"}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := coverageOf(Coverage(p, tc.opts), tc.std); got != tc.want {
				t.Fatalf("coverage\n%s\nwant\n%s", got, tc.want)
			}
		})
	}
	if c := p.Coverage[0].Counts; c != (CoverageCounts{Clauses: 9, Covered: 3, Partly: 2, Gap: 1, NotApplicable: 1, External: 2}) {
		t.Fatalf("counts of the projection %+v", c)
	}
}

// A step without a method binding is listed as unbound, a subflow or
// hand-off step is not.
// TRLC-LINKS: REQ-EMG-269, REQ-EMG-270
func TestUnboundSteps(t *testing.T) {
	got := strings.Join(exampleProjection(t).UnboundSteps, " ")
	if strings.Contains(got, "PROC-CHANGE/REQS") || strings.Contains(got, "PROC-CHANGE/REVIEW") || !strings.Contains(got, "PROC-CHANGE/DECIDE") {
		t.Fatalf("unbound steps %s", got)
	}
}

// The committed projection of the example is what engprocess export writes
// today (the validation gauntlet regenerates it too).
// TRLC-LINKS: REQ-EMG-270
func TestExampleProjectionIsFresh(t *testing.T) {
	data, err := EncodeProjection(exampleProjection(t))
	if err != nil {
		t.Fatal(err)
	}
	committed, err := os.ReadFile(filepath.Join("..", "..", "examples", "process-family", "repos", "company", "generated", "PROCESS.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, committed) {
		t.Fatal("examples/process-family/repos/company/generated/PROCESS.json is stale: run engprocess export --model examples/process-family/repos/company/engmod.yml --out examples/process-family/repos/company/generated/PROCESS.json")
	}
}
