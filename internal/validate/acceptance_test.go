// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

import (
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
)

// acceptanceTestBundle is a valid bundle with an owner actor, one decision and
// the given risks and threat scenarios.
func acceptanceTestBundle(risks []model.Risk, threats []model.ThreatScenario) model.Bundle {
	b := behaviorTestBundle(nil, nil)
	a := &b.Architecture.AuthoredArchitecture
	a.Actors = []model.Actor{{ID: "ACT-OWNER", Name: "Owner"}}
	a.Risks = risks
	a.ThreatScenarios = threats
	b.Architecture.Decisions = []model.Decision{{ID: "DEC-ACCEPT", Title: "Accept", Status: "accepted", Date: "2026-11-01", Context: "The owner said: accept it.", Decision: "Accept.", Consequences: []string{"Risk accepted."}}}
	return b
}

// An accepted risk (status accepted or response accept) and an accepted threat
// scenario without acceptedBy are errors at their acceptedBy field that name
// the fields to add; a risk with response accept and status open is also a
// warning at its status. A complete record (actor, date, statement) or a
// decisionRef clears the error.
// Mutation: dropping the response accept condition misses RISK-RESPONSE.
// TRLC-LINKS: REQ-EMG-085
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, CTRL-TRACEABILITY-COVERAGE
func TestAcceptedRecordsNeedAnOwnerAcceptance(t *testing.T) {
	b := acceptanceTestBundle(
		[]model.Risk{
			{ID: "RISK-STATUS", Title: "s", Statement: "s", Status: "accepted", Response: "mitigate"},
			{ID: "RISK-RESPONSE", Title: "r", Statement: "r", Status: "open", Response: "accept"},
			{ID: "RISK-MITIGATING", Title: "m", Statement: "m", Status: "mitigating", Response: "mitigate"},
		},
		[]model.ThreatScenario{{ID: "TS-A", Title: "t", AppliesTo: []string{"FU-A"}, Status: "accepted"}},
	)
	assertUnrecordedAcceptances(t, b)
	expect(t, behaviorDiags(b, "risk.accept_while_open")).one(SeverityWarning, "authoredArchitecture.risks[1].status")
	completeAcceptances(b)
	if got := behaviorDiags(b, "risk.acceptance_unrecorded"); len(got) != 0 {
		t.Fatalf("complete records must clear the error, got %+v", got)
	}
	if hasErrors(Bundle(b)) {
		t.Fatalf("bundle with complete acceptance records has errors: %+v", Bundle(b))
	}
}

// pathList is the paths of the diagnostics, comma separated.
func pathList(diags []Diagnostic) string {
	paths := []string{}
	for _, d := range diags {
		paths = append(paths, d.Path)
	}
	return strings.Join(paths, ",")
}

// assertUnrecordedAcceptances checks that the accepted risks and threat scenario without acceptedBy are errors naming the fields to add.
func assertUnrecordedAcceptances(t *testing.T, b model.Bundle) {
	t.Helper()
	got := behaviorDiags(b, "risk.acceptance_unrecorded")
	for _, d := range got {
		if d.Severity != SeverityError || !strings.Contains(d.Message, "add acceptedBy with actor, date, statement or decisionRef (") {
			t.Fatalf("diagnostic must be an error naming the missing actor, date, statement or decisionRef: %+v", d)
		}
	}
	want := "authoredArchitecture.risks[0].acceptedBy,authoredArchitecture.risks[1].acceptedBy,authoredArchitecture.threatScenarios[0].acceptedBy"
	if pathList(got) != want {
		t.Fatalf("risk.acceptance_unrecorded paths = %v, want %s", pathList(got), want)
	}
}

// completeAcceptances gives the two risks and the threat scenario complete acceptance records.
func completeAcceptances(b model.Bundle) {
	a := &b.Architecture.AuthoredArchitecture
	a.Risks[0].AcceptedBy = &model.AcceptanceRecord{Actor: "ACT-OWNER", Date: "2026-11-01", Statement: "I accept this risk.", Independence: "other-person"}
	a.Risks[1].AcceptedBy = &model.AcceptanceRecord{Actor: "ACT-OWNER", Date: "2026-11-01", DecisionRef: "DEC-ACCEPT", Independence: "other-person"}
	a.ThreatScenarios[0].AcceptedBy = &model.AcceptanceRecord{Actor: "ACT-OWNER", Date: "2026-11-01", Statement: "Accepted.", Independence: "other-person"}
}

// A partial record names exactly the missing parts, and an acceptedBy actor,
// date or decisionRef that does not resolve is model.invalid_acceptance.
// Mutation: not checking the actor against the actors reports no
// model.invalid_acceptance for ACT-NOBODY; dropping the actor check from
// AcceptanceMissing changes the missing-parts list.
// TRLC-LINKS: REQ-EMG-085
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func TestAcceptanceRecordFieldsResolve(t *testing.T) {
	b := acceptanceTestBundle(
		[]model.Risk{
			{ID: "RISK-PARTIAL", Title: "p", Statement: "p", Status: "accepted", AcceptedBy: &model.AcceptanceRecord{Actor: "ACT-OWNER"}},
			{ID: "RISK-BAD", Title: "b", Statement: "b", Status: "accepted", AcceptedBy: &model.AcceptanceRecord{Actor: "ACT-NOBODY", Date: "1 Nov", DecisionRef: "DEC-NONE", Independence: "other-person"}},
		}, nil)
	expect(t, behaviorDiags(b, "risk.acceptance_unrecorded")).one(SeverityError, "authoredArchitecture.risks[0].acceptedBy", "add acceptedBy with date, statement or decisionRef (")
	assertAcceptanceMissing(t)
	invalid := behaviorDiags(b, "model.invalid_acceptance")
	for _, d := range invalid {
		if d.Severity != SeverityError {
			t.Fatalf("model.invalid_acceptance must be an error: %+v", d)
		}
	}
	want := "authoredArchitecture.risks[1].acceptedBy.actor,authoredArchitecture.risks[1].acceptedBy.date,authoredArchitecture.risks[1].acceptedBy.decisionRef"
	if pathList(invalid) != want {
		t.Fatalf("model.invalid_acceptance paths = %v, want %s", pathList(invalid), want)
	}
}

// assertAcceptanceMissing checks the parts AcceptanceMissing and
// AcceptanceIncomplete name for partial, actorless and nil records:
// independence only in AcceptanceIncomplete.
func assertAcceptanceMissing(t *testing.T) {
	t.Helper()
	for _, c := range []struct {
		rec              *model.AcceptanceRecord
		want, incomplete string
	}{
		{&model.AcceptanceRecord{Actor: "ACT-OWNER"}, "date|statement or decisionRef", "date|statement or decisionRef|independence"},
		{&model.AcceptanceRecord{Date: "2026-11-01", DecisionRef: "DEC-ACCEPT", Independence: "other-person"}, "actor", "actor"},
		{nil, "actor|date|statement or decisionRef", "actor|date|statement or decisionRef|independence"},
	} {
		if got := AcceptanceMissing(c.rec); strings.Join(got, "|") != c.want {
			t.Fatalf("AcceptanceMissing(%+v) = %v, want %s", c.rec, got, c.want)
		}
		if got := AcceptanceIncomplete(c.rec); strings.Join(got, "|") != c.incomplete {
			t.Fatalf("AcceptanceIncomplete(%+v) = %v, want %s", c.rec, got, c.incomplete)
		}
	}
}

// A record resolves only when the date is a real calendar date (2026-13-45 is
// not), and a decisionRef names a decision with status accepted; a proposed
// decision is model.invalid_acceptance. A risk accepted by another actor than
// its owner is the warning risk.acceptance_not_owner at the actor; a risk
// without an owner, or accepted by its owner, is not. Resolves agrees: only
// the owner's acceptance of a risk with an owner counts, and a decisionRef to
// a decision without its own acceptedBy does not (REQ-EMG-241).
// Mutation: matching the date with the YYYY-MM-DD pattern instead of
// time.Parse accepts 2026-13-45; not checking the decision status accepts
// DEC-PROPOSED; dropping the owner comparison reports no
// risk.acceptance_not_owner.
// TRLC-LINKS: REQ-EMG-085
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, FU-GEMARA-EXPORTER
func TestAcceptanceRecordNeedsCalendarDateAcceptedDecisionAndOwner(t *testing.T) {
	b := acceptanceTestBundle(
		[]model.Risk{
			{ID: "RISK-DATE", Title: "d", Statement: "d", Status: "accepted", Owner: "ACT-OWNER", AcceptedBy: &model.AcceptanceRecord{Actor: "ACT-OWNER", Date: "2026-13-45", Statement: "ok", Independence: "other-person"}},
			{ID: "RISK-PROPOSED", Title: "p", Statement: "p", Status: "accepted", Owner: "ACT-OWNER", AcceptedBy: &model.AcceptanceRecord{Actor: "ACT-OWNER", Date: "2026-11-01", DecisionRef: "DEC-PROPOSED", Independence: "other-person"}},
			{ID: "RISK-OTHER", Title: "o", Statement: "o", Status: "accepted", Owner: "ACT-OWNER", AcceptedBy: &model.AcceptanceRecord{Actor: "ACT-OTHER", Date: "2026-11-01", Statement: "I accept it.", Independence: "other-person"}},
			{ID: "RISK-NO-OWNER", Title: "n", Statement: "n", Status: "accepted", AcceptedBy: &model.AcceptanceRecord{Actor: "ACT-OTHER", Date: "2026-11-01", DecisionRef: "DEC-ACCEPT", Independence: "other-person"}},
		}, nil)
	a := &b.Architecture.AuthoredArchitecture
	a.Actors = append(a.Actors, model.Actor{ID: "ACT-OTHER", Name: "Other"})
	b.Architecture.Decisions = append(b.Architecture.Decisions, model.Decision{ID: "DEC-PROPOSED", Title: "Maybe", Status: "proposed", Date: "2026-11-01", Context: "c", Decision: "d", Consequences: []string{"c"}})
	invalid := behaviorDiags(b, "model.invalid_acceptance")
	want := "authoredArchitecture.risks[0].acceptedBy.date,authoredArchitecture.risks[1].acceptedBy.decisionRef"
	if pathList(invalid) != want {
		t.Fatalf("model.invalid_acceptance paths = %v, want %s (%+v)", pathList(invalid), want, invalid)
	}
	assertMessageHas(t, invalid[1], `status "proposed"`)
	expect(t, behaviorDiags(b, "risk.acceptance_not_owner")).one(SeverityWarning, "authoredArchitecture.risks[2].acceptedBy.actor", "ACT-OTHER", "ACT-OWNER")
	refs := NewAcceptanceRefs(b)
	var resolving []string
	for _, r := range a.Risks {
		if refs.Resolves(r) {
			resolving = append(resolving, r.ID)
		}
	}
	if len(resolving) != 0 {
		t.Fatalf("Resolves = %v, want none: RISK-OTHER is not accepted by its owner and DEC-ACCEPT records no acceptance", resolving)
	}
}

// An acceptance record with a decisionRef but no statement is a warning at
// its statement, for a risk and for a threat scenario: the owner's words
// belong on the risk itself. A record with both, and one with a statement
// only, report nothing.
// Mutation: checking only risks misses TS-DEC; reporting a record that also
// has a statement reports RISK-BOTH.
// TRLC-LINKS: REQ-EMG-116
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func TestAcceptanceByDecisionOnlyWarns(t *testing.T) {
	b := acceptanceTestBundle(
		[]model.Risk{
			{ID: "RISK-DEC", Title: "d", Statement: "d", Status: "accepted", Owner: "ACT-OWNER", AcceptedBy: &model.AcceptanceRecord{Actor: "ACT-OWNER", Date: "2026-11-01", DecisionRef: "DEC-ACCEPT", Independence: "other-person"}},
			{ID: "RISK-BOTH", Title: "b", Statement: "b", Status: "accepted", AcceptedBy: &model.AcceptanceRecord{Actor: "ACT-OWNER", Date: "2026-11-01", DecisionRef: "DEC-ACCEPT", Statement: "I accept it.", Independence: "other-person"}},
			{ID: "RISK-WORDS", Title: "w", Statement: "w", Status: "accepted", AcceptedBy: &model.AcceptanceRecord{Actor: "ACT-OWNER", Date: "2026-11-01", Statement: "I accept it.", Independence: "other-person"}},
		},
		[]model.ThreatScenario{{ID: "TS-DEC", Title: "t", AppliesTo: []string{"FU-A"}, Status: "accepted", AcceptedBy: &model.AcceptanceRecord{Actor: "ACT-OWNER", Date: "2026-11-01", DecisionRef: "DEC-ACCEPT", Independence: "other-person"}}},
	)
	got := behaviorDiags(b, "risk.acceptance_by_decision_only")
	for _, d := range got {
		if d.Severity != SeverityWarning || !strings.Contains(d.Message, "DEC-ACCEPT") || !strings.Contains(d.Message, "statement") {
			t.Fatalf("must be a warning naming the decision and statement: %+v", d)
		}
	}
	if want := "authoredArchitecture.risks[0].acceptedBy.statement,authoredArchitecture.threatScenarios[0].acceptedBy.statement"; pathList(got) != want {
		t.Fatalf("risk.acceptance_by_decision_only paths = %v, want %s", pathList(got), want)
	}
	if hasErrors(Bundle(b)) {
		t.Fatalf("decision-only acceptance must stay a warning: %+v", Bundle(b))
	}
}

// A risk dependencies entry must be a dependency alias declared in
// engmod.yml: an unknown or empty alias is model.invalid_risk_dependency
// (error) at the entry, naming the declared aliases; a declared alias reports
// nothing.
// TRLC-LINKS: REQ-EMG-126
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func TestRiskDependencyMustBeADeclaredAlias(t *testing.T) {
	b := acceptanceTestBundle([]model.Risk{
		{ID: "RISK-DEP", Title: "d", Statement: "d", Status: "open", Dependencies: []string{"encoder", "nosuch"}},
	}, nil)
	b.Manifest.Dependencies = []model.ManifestDependency{{Alias: "encoder", Path: "models.example/encoder@v0", Version: "v0.1.0"}}
	expect(t, behaviorDiags(b, "model.invalid_risk_dependency")).one(SeverityError, "authoredArchitecture.risks[0].dependencies[1]", `"nosuch"`, "encoder")
	b.Architecture.AuthoredArchitecture.Risks[0].Dependencies = []string{"encoder"}
	if got := behaviorDiags(b, "model.invalid_risk_dependency"); len(got) != 0 {
		t.Fatalf("a declared alias must not be reported: %+v", got)
	}
}
