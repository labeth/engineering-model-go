// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package reqlint

import (
	"reflect"
	"sort"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
)

// kindReq is a requirement of the fixture with a kind and its appliesTo.
func kindReq(id, text, kind string, appliesTo ...string) model.Requirement {
	r := req(id, text, appliesTo...)
	r.Kind = kind
	return r
}

// unmodeledPaths runs LintModelRequirementsEARS, the entry the model check
// uses, on the requirements with the architecture of setup and returns the
// sorted paths of behavior.requirement_unmodeled.
func unmodeledPaths(t *testing.T, setup func(*model.AuthoredArchitecture), reqs ...model.Requirement) []string {
	t.Helper()
	bundle := model.Bundle{Catalog: modelingCatalog()}
	if setup != nil {
		setup(&bundle.Architecture.AuthoredArchitecture)
	}
	got := []string{}
	for _, d := range LintModelRequirementsEARS(bundle, model.RequirementsDocument{Requirements: reqs}) {
		if d.Code == "behavior.requirement_unmodeled" {
			if d.Remedy == "" || d.Severity != "warning" {
				t.Errorf("%+v", d)
			}
			got = append(got, d.Path)
		}
	}
	sort.Strings(got)
	return got
}

// A requirement of kind invariant is modeled only by a machine invariant that
// lists it: appliesTo a machine does not count, and a model without a machine
// is asked too; a relational requirement is not asked, even when it is
// event-driven and nothing models it.
// Mutation: dropping lintInvariantsModeled from LintModelRequirementsEARS, or
// the relational case of kindExempt, changes the reported set.
// TRLC-LINKS: REQ-EMG-277
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func TestRequirementKindsInTheModeledCheck(t *testing.T) {
	retired := kindReq("REQ-RETIRED", textUbiq, "invariant")
	retired.Status = "retired"
	cases := []struct {
		name  string
		setup func(*model.AuthoredArchitecture)
		reqs  []model.Requirement
		want  []string
	}{
		{"invariant appliesTo a machine", withMachine, []model.Requirement{kindReq("REQ-INV", textEvent, "invariant", "SM-A")}, []string{"requirements[REQ-INV]"}},
		{"ubiquitous invariant without a machine", nil, []model.Requirement{kindReq("REQ-INV", textUbiq, "invariant")}, []string{"requirements[REQ-INV]"}},
		{"invariant listed by a machine invariant", withMachine, []model.Requirement{kindReq("REQ-LISTED", textEvent, "invariant")}, []string{}},
		{"retired invariant", nil, []model.Requirement{retired}, []string{}},
		{"relational is not asked", withMachine, []model.Requirement{kindReq("REQ-REL", textEvent, "relational")}, []string{}},
		{"bounded response is a reaction", withMachine, []model.Requirement{kindReq("REQ-BR", textEvent, "bounded-response")}, []string{"requirements[REQ-BR]"}},
	}
	for _, c := range cases {
		if got := unmodeledPaths(t, c.setup, c.reqs...); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: reported %v, want %v", c.name, got, c.want)
		}
	}
}
