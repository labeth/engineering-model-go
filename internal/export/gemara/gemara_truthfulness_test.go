// ENGMODEL-OWNER-UNIT: FU-GEMARA-EXPORTER
package gemara

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	gemaraproj "github.com/gemaraproj/go-gemara"

	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// gemaraTruthBundle is a minimal in-memory model with one control, one
// verification, two risks and two POA&M items. Callers mutate it per test.
func gemaraTruthBundle(method string) model.Bundle {
	var b model.Bundle
	b.Architecture.Model = model.ModelMeta{ID: "truth-model", Title: "Truth Model"}
	a := &b.Architecture.AuthoredArchitecture
	a.Controls = []model.Control{{ID: "CTRL-A", Name: "Control A", Category: "access", Description: "Restrict access."}}
	a.ControlVerifications = []model.ControlVerification{{ID: "CV-A", ControlRef: "CTRL-A", RiskRefs: []string{"RISK-A"}, Method: method, Status: "pass"}}
	a.Risks = []model.Risk{
		{ID: "RISK-A", Title: "Risk A", Likelihood: "medium", Impact: "high", Response: "mitigate"},
		{ID: "RISK-B", Title: "Risk B", Likelihood: "low", Impact: "low", Response: "mitigate"},
	}
	a.POAMItems = []model.POAMItem{
		{ID: "POAM-A", RiskRef: "RISK-A", Milestone: "fix", DueDate: "2026-12-01", Status: "in-progress"},
		{ID: "POAM-B", RiskRef: "RISK-B"},
	}
	return b
}

func generateTruth(t *testing.T, b model.Bundle) Result {
	t.Helper()
	res, err := Generate(b, Options{AuthorName: "Generator Name", Date: "2026-06-26T00:00:00Z"})
	if err != nil {
		t.Fatalf("generate gemara: %v", err)
	}
	if !res.HasPolicy {
		t.Fatalf("expected a policy")
	}
	return res
}

// hasDiagnostic reports whether a diagnostic with the code names every part in
// its message.
func hasDiagnostic(diags []validate.Diagnostic, code string, parts ...string) bool {
	for _, d := range diags {
		if d.Code == code && containsAll(d.Message, parts...) {
			return true
		}
	}
	return false
}

// hasXrefError reports whether an error of the artifact satisfies match.
func hasXrefError(errs []CrossReferenceError, artifact string, match func(CrossReferenceError) bool) bool {
	for _, e := range errs {
		if e.Artifact == artifact && match(e) {
			return true
		}
	}
	return false
}

// copyDocs copies a rendered artifact set so a test can mutate it.
func copyDocs(yaml map[string]string) map[string]string {
	docs := map[string]string{}
	for k, v := range yaml {
		docs[k] = v
	}
	return docs
}

// A model without owners must not present the generator's author as the
// accountable policy contact.
// TRLC-LINKS: REQ-EMG-015
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
func TestGemaraPolicyContactsNotSetWithoutOwners(t *testing.T) {
	res := generateTruth(t, gemaraTruthBundle("test"))
	assertSingleNotSetContact(t, "responsible", res.Policy.Contacts.Responsible)
	assertSingleNotSetContact(t, "accountable", res.Policy.Contacts.Accountable)
	if res.Policy.Metadata.Author.Name != "Generator Name" {
		t.Fatalf("metadata.author.name = %q, want the generator author", res.Policy.Metadata.Author.Name)
	}
	if !hasDiagnostic(res.Diagnostics, "gemara.policy_contacts_not_set") {
		t.Fatalf("expected gemara.policy_contacts_not_set diagnostic, got %+v", res.Diagnostics)
	}
}

// TRLC-LINKS: REQ-EMG-015
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
func assertSingleNotSetContact(t *testing.T, role string, contacts []gemaraproj.Contact) {
	t.Helper()
	if len(contacts) != 1 || contacts[0].Name != "not set" {
		t.Fatalf("%s contacts = %+v, want a single \"not set\" contact", role, contacts)
	}
}

// TRLC-LINKS: REQ-EMG-015
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
func TestGemaraPolicyContactsFromModelOwners(t *testing.T) {
	b := gemaraTruthBundle("test")
	a := &b.Architecture.AuthoredArchitecture
	a.Actors = []model.Actor{{ID: "ACT-SEC", Name: "Security Lead"}}
	b.Catalog.Catalog.Actors = []model.CatalogEntry{{ID: "ACT-OPS", Name: "operations engineer"}}
	a.Risks[0].Owner = "ACT-SEC"
	a.ControlVerifications[0].Owner = "ACT-OPS"
	a.Risks[1].Owner = "ACT-SEC"
	res := generateTruth(t, b)
	got := []string{}
	for _, c := range res.Policy.Contacts.Accountable {
		got = append(got, c.Name)
	}
	if strings.Join(got, ",") != "Security Lead,operations engineer" {
		t.Fatalf("accountable contacts = %v", got)
	}
	if len(res.Policy.Contacts.Responsible) != 2 {
		t.Fatalf("responsible contacts = %+v", res.Policy.Contacts.Responsible)
	}
	for _, d := range res.Diagnostics {
		if d.Code == "gemara.policy_contacts_not_set" {
			t.Fatalf("unexpected not-set diagnostic with owners present")
		}
	}
}

// The policy claims no automated gate or continuous evaluation the model does
// not state; automated intent evaluation appears only for test verifications.
// TRLC-LINKS: REQ-EMG-015
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
func TestGemaraPolicyHasNoUnsupportedAdherenceClaims(t *testing.T) {
	res := generateTruth(t, gemaraTruthBundle("analysis"))
	pol := res.Policy
	assertNoGateEnforcement(t, pol.Adherence.EnforcementMethods)
	assertNoAutomatedMethods(t, "enforcement", pol.Adherence.EnforcementMethods)
	assertNoAutomatedMethods(t, "analysis-only model evaluation", pol.Adherence.EvaluationMethods)
	for _, ap := range pol.Adherence.AssessmentPlans {
		assertNoAutomatedMethods(t, "assessment plan "+ap.Id, ap.EvaluationMethods)
	}
	assertNoUnsupportedTimelineOrClaims(t, res)

	auto := generateTruth(t, gemaraTruthBundle("test")).Policy
	if !hasAutomatedIntentMethod(auto.Adherence.EvaluationMethods) {
		t.Fatalf("test verification should yield an automated EM-INTENT method: %+v", auto.Adherence.EvaluationMethods)
	}
}

// TRLC-LINKS: REQ-EMG-015
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
func assertNoGateEnforcement(t *testing.T, methods []gemaraproj.AcceptedMethod) {
	t.Helper()
	for _, m := range methods {
		if m.Type == gemaraproj.MethodGate || m.Id == "ENM-GATE" {
			t.Fatalf("policy claims a gate enforcement method: %+v", m)
		}
	}
}

// TRLC-LINKS: REQ-EMG-015
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
func assertNoAutomatedMethods(t *testing.T, what string, methods []gemaraproj.AcceptedMethod) {
	t.Helper()
	for _, m := range methods {
		if m.Mode == gemaraproj.ModeAutomated {
			t.Fatalf("%s must not claim automated methods: %+v", what, m)
		}
	}
}

// TRLC-LINKS: REQ-EMG-015
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
func assertNoUnsupportedTimelineOrClaims(t *testing.T, res Result) {
	t.Helper()
	plan := res.Policy.ImplementationPlan
	if plan.EvaluationTimeline.Notes != "not set in the model" || plan.EnforcementTimeline.Notes != "not set in the model" {
		t.Fatalf("timeline notes = %q / %q", plan.EvaluationTimeline.Notes, plan.EnforcementTimeline.Notes)
	}
	doc := res.YAML["policy"]
	for _, claim := range []string{"continuous", "ENM-GATE", "Gate", "block release"} {
		if strings.Contains(doc, claim) {
			t.Fatalf("policy YAML contains unsupported claim %q:\n%s", claim, doc)
		}
	}
}

// TRLC-LINKS: REQ-EMG-015
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
func hasAutomatedIntentMethod(methods []gemaraproj.AcceptedMethod) bool {
	for _, m := range methods {
		if m.Id == "EM-INTENT" && m.Mode == gemaraproj.ModeAutomated {
			return true
		}
	}
	return false
}

// TRLC-LINKS: REQ-EMG-015
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
func TestGemaraRiskCategoryAppetiteMarkedAsDefault(t *testing.T) {
	res := generateTruth(t, gemaraTruthBundle("test"))
	if len(res.RiskCatalog.Groups) != 1 {
		t.Fatalf("risk categories = %+v", res.RiskCatalog.Groups)
	}
	g := res.RiskCatalog.Groups[0]
	if !strings.Contains(g.Description, "Risk appetite not set in the model; default applied") {
		t.Fatalf("risk category description does not disclose the default: %q", g.Description)
	}
	if g.MaxSeverity != gemaraproj.InvalidSeverity || strings.Contains(res.YAML["risk-catalog"], "max-severity") {
		t.Fatalf("max-severity must stay unset, got %v", g.MaxSeverity)
	}
}

// The enforcement log references only evaluation-log entries that exist and
// does not invent a status.
// TRLC-LINKS: REQ-EMG-015
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
func TestGemaraEnforcementLogHasNoDanglingReferences(t *testing.T) {
	b := gemaraTruthBundle("test")
	res := generateTruth(t, b)
	// Gemara requires every action to cite at least one assessment: POAM-A
	// (risk with a verification) becomes an action, POAM-B (no evaluated
	// risk) is left out and reported, rather than an action citing nothing.
	assertEnforcementCitesEvaluation(t, res)
	assertUnstatedPOAMDefaults(t)
	evalRes, err := GenerateEvaluationLog(b, model.RequirementsDocument{}, EvalRun{CodeRoot: "", Options: Options{Date: "2026-06-26T00:00:00Z"}})
	if err != nil {
		t.Fatalf("evaluation log: %v", err)
	}
	docs := copyDocs(res.YAML)
	docs["evaluation-log"] = evalRes.YAML
	if errs := CheckCrossReferences(docs); len(errs) != 0 {
		t.Fatalf("cross-reference errors: %+v", errs)
	}
}

// TRLC-LINKS: REQ-EMG-015
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
func assertEnforcementCitesEvaluation(t *testing.T, res Result) {
	t.Helper()
	if !res.HasEnforcement || len(res.EnforcementLog.Actions) != 1 {
		t.Fatalf("expected one enforcement action, got %d", len(res.EnforcementLog.Actions))
	}
	first := res.EnforcementLog.Actions[0]
	if len(first.Justification.Assessments) != 1 || first.Justification.Assessments[0].Log.EntryId != "CV-A" {
		t.Fatalf("POAM-A should cite evaluation entry CV-A, got %+v", first.Justification.Assessments)
	}
	if first.Justification.Assessments[0].Result != gemaraproj.Passed {
		t.Fatalf("finding result should mirror the verification status, got %v", first.Justification.Assessments[0].Result)
	}
	assertEveryActionCitesAssessment(t, res)
}

// assertEveryActionCitesAssessment checks that POAM-B is reported as
// unjustified and that every rendered action cites an assessment.
// TRLC-LINKS: REQ-EMG-015
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
func assertEveryActionCitesAssessment(t *testing.T, res Result) {
	t.Helper()
	if first := res.EnforcementLog.Actions[0]; first.Message == nil || strings.Contains(*first.Message, "status: open") {
		t.Fatalf("unexpected status default in %v", first.Message)
	}
	if !hasDiagnostic(res.Diagnostics, "gemara.enforcement_unjustified", "POAM-B") {
		t.Fatalf("POAM-B must be reported as unjustified: %+v", res.Diagnostics)
	}
	for _, action := range res.EnforcementLog.Actions {
		if len(action.Justification.Assessments) == 0 {
			t.Fatalf("an enforcement action without an assessment violates the Gemara schema: %+v", action)
		}
	}
}

// TRLC-LINKS: REQ-EMG-015
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
func assertUnstatedPOAMDefaults(t *testing.T) {
	t.Helper()
	// An action for an item without a status says so instead of inventing one.
	unset := gemaraTruthBundle("test")
	unset.Architecture.AuthoredArchitecture.POAMItems = []model.POAMItem{{ID: "POAM-U", RiskRef: "RISK-A"}}
	if msg := generateTruth(t, unset).EnforcementLog.Actions[0].Message; msg == nil || !strings.Contains(*msg, "status: not set") {
		t.Fatalf("unexpected status default in %v", msg)
	}
	// Without any evaluated risk there is no enforcement log at all (Gemara
	// requires at least one action).
	none := gemaraTruthBundle("test")
	none.Architecture.AuthoredArchitecture.ControlVerifications = nil
	if generateTruth(t, none).HasEnforcement {
		t.Fatal("an enforcement log without justified actions must not be rendered")
	}
}

// Every example model's rendered artifact set must be internally resolvable.
// TRLC-LINKS: REQ-EMG-015
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
func TestGemaraCrossReferencesResolveForExamples(t *testing.T) {
	models := append([]string{"engmod.yml"}, gemaraExampleModels...)
	for _, modelPath := range models {
		modelPath := modelPath
		t.Run(filepath.Base(filepath.Dir(modelPath)), func(t *testing.T) {
			docs := renderGemaraSet(t, modelPath)
			if errs := CheckCrossReferences(docs); len(errs) != 0 {
				t.Fatalf("cross-reference errors: %+v", errs)
			}
		})
	}
}

// TRLC-LINKS: REQ-EMG-015
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
func TestGemaraCrossReferenceCheckReportsInjectedDanglingRef(t *testing.T) {
	docs := renderGemaraSet(t, filepath.Join("examples", "payments-engineering-sample", "engmod.yml"))
	risks := docs["risk-catalog"]
	if !strings.Contains(risks, "TS-PAYMENTS-RISK-TICKET-TAMPER") {
		t.Fatalf("fixture changed: risk catalog no longer cites TS-PAYMENTS-RISK-TICKET-TAMPER")
	}
	docs["risk-catalog"] = strings.Replace(risks, "TS-PAYMENTS-RISK-TICKET-TAMPER", "TS-DOES-NOT-EXIST", 1)
	errs := CheckCrossReferences(docs)
	if len(errs) == 0 {
		t.Fatalf("expected a dangling reference error")
	}
	if !hasXrefError(errs, "risk-catalog", func(e CrossReferenceError) bool { return e.EntryId == "TS-DOES-NOT-EXIST" }) {
		t.Fatalf("dangling TS-DOES-NOT-EXIST not reported: %+v", errs)
	}

	if !strings.Contains(docs["policy"], "reference-id: ENGMOD-CONTROL-CATALOG") {
		t.Fatalf("fixture changed: policy no longer imports ENGMOD-CONTROL-CATALOG")
	}
	docs["policy"] = strings.Replace(docs["policy"], "reference-id: ENGMOD-CONTROL-CATALOG", "reference-id: ENGMOD-MISSING-CATALOG", 1)
	errs = CheckCrossReferences(docs)
	if !hasXrefError(errs, "policy", func(e CrossReferenceError) bool { return e.ReferenceId == "ENGMOD-MISSING-CATALOG" }) {
		t.Fatalf("unresolved reference-id not reported: %+v", errs)
	}
}

func renderGemaraSet(t *testing.T, modelPath string) map[string]string {
	t.Helper()
	bundle, err := model.LoadBundle(modelPath)
	if err != nil {
		t.Fatalf("load bundle: %v", err)
	}
	opts := Options{Version: "1.0.0", Date: "2026-06-26T00:00:00Z"}
	res, err := Generate(bundle, opts)
	if err != nil {
		t.Fatalf("generate gemara: %v", err)
	}
	docs := map[string]string{}
	for k, v := range res.YAML {
		docs[k] = v
	}
	evalRes, err := GenerateEvaluationLog(bundle, bundle.Requirements, EvalRun{CodeRoot: "", Options: opts})
	if err != nil {
		t.Fatalf("evaluation log: %v", err)
	}
	if evalRes.HasContent {
		docs["evaluation-log"] = evalRes.YAML
	}
	return docs
}

// An enforcement action is Enforced only for a completed POA&M item and
// Tolerated only for an accepted one; planned, in-progress, deferred and unset
// items are Undetermined, and so is the aggregate while any item is open.
// TRLC-LINKS: REQ-EMG-015, REQ-EMG-062
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
func TestGemaraEnforcementDispositionFollowsPOAMStatus(t *testing.T) {
	b := gemaraTruthBundle("test")
	a := &b.Architecture.AuthoredArchitecture
	a.POAMItems = []model.POAMItem{
		{ID: "POAM-1", RiskRef: "RISK-A", Milestone: "m", Status: "completed"},
		{ID: "POAM-2", RiskRef: "RISK-A", Milestone: "m", Status: "accepted"},
		{ID: "POAM-3", RiskRef: "RISK-A", Milestone: "m", Status: "planned"},
		{ID: "POAM-4", RiskRef: "RISK-A", Milestone: "m", Status: "in-progress"},
		{ID: "POAM-5", RiskRef: "RISK-A", Milestone: "m", Status: "deferred"},
		{ID: "POAM-6", RiskRef: "RISK-A", Milestone: "m"},
	}
	// Each item has an evaluated risk (RISK-A, CV-A), so each is an action.
	res := generateTruth(t, b)
	assertActionDispositions(t, res, a.POAMItems)
	if res.EnforcementLog.Disposition != gemaraproj.DispositionUndetermined {
		t.Fatalf("aggregate with open items = %v, want Undetermined", res.EnforcementLog.Disposition)
	}
	if !strings.Contains(res.YAML["enforcement-log"], "disposition: Undetermined") {
		t.Fatalf("Undetermined must serialize:\n%s", res.YAML["enforcement-log"])
	}
	assertAggregateDispositions(t, &b)
}

// TRLC-LINKS: REQ-EMG-015
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
func assertActionDispositions(t *testing.T, res Result, items []model.POAMItem) {
	t.Helper()
	want := []gemaraproj.Disposition{gemaraproj.DispositionEnforced, gemaraproj.DispositionTolerated, gemaraproj.DispositionUndetermined, gemaraproj.DispositionUndetermined, gemaraproj.DispositionUndetermined, gemaraproj.DispositionUndetermined}
	if len(res.EnforcementLog.Actions) != len(want) {
		t.Fatalf("actions = %d, want %d", len(res.EnforcementLog.Actions), len(want))
	}
	for i, w := range want {
		if got := res.EnforcementLog.Actions[i].Disposition; got != w {
			t.Errorf("%s disposition = %v, want %v", items[i].ID, got, w)
		}
	}
}

// TRLC-LINKS: REQ-EMG-015
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
func assertAggregateDispositions(t *testing.T, b *model.Bundle) {
	t.Helper()
	a := &b.Architecture.AuthoredArchitecture
	for _, tc := range []struct {
		statuses []string
		want     gemaraproj.Disposition
	}{
		{[]string{"planned", "planned"}, gemaraproj.DispositionUndetermined},
		{[]string{"accepted", "accepted"}, gemaraproj.DispositionTolerated},
		{[]string{"completed", "accepted"}, gemaraproj.DispositionEnforced},
		{[]string{"completed", "completed"}, gemaraproj.DispositionEnforced},
	} {
		a.POAMItems = nil
		for i, st := range tc.statuses {
			a.POAMItems = append(a.POAMItems, model.POAMItem{ID: "POAM-" + string(rune('A'+i)), RiskRef: "RISK-A", Milestone: "m", Status: st})
		}
		if got := generateTruth(t, *b).EnforcementLog.Disposition; got != tc.want {
			t.Errorf("aggregate for %v = %v, want %v", tc.statuses, got, tc.want)
		}
	}
}

// Policy risks.mitigated lists only closed risks; accepted lists risks with a
// resolving owner acceptance record and status accepted, or response accept
// and a status other than open. Open and mitigating risks, an accepted risk
// without a record, one whose record names no actor of the model, and
// response accept while open are in neither list and a diagnostic says so.
// Mutation: dropping the acceptance record condition lists RISK-UNRECORDED;
// checking only completeness (AcceptanceMissing) lists RISK-UNRESOLVED.
// TRLC-LINKS: REQ-EMG-015, REQ-EMG-062, REQ-EMG-085
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
func TestGemaraPolicyRisksFollowRiskStatus(t *testing.T) {
	res := generateTruth(t, policyRiskStatusBundle())
	var mitigated, accepted []string
	for _, r := range res.Policy.Risks.Mitigated {
		mitigated = append(mitigated, r.Risk.EntryId)
	}
	for _, r := range res.Policy.Risks.Accepted {
		accepted = append(accepted, r.Risk.EntryId)
	}
	if strings.Join(mitigated, ",") != "RISK-CLOSED" {
		t.Fatalf("mitigated = %v, want only RISK-CLOSED", mitigated)
	}
	if strings.Join(accepted, ",") != "RISK-ACCEPTED,RISK-ACCEPT-RESPONSE" {
		t.Fatalf("accepted = %v", accepted)
	}
	untreated := []string{"RISK-OPEN", "RISK-MITIGATING", "RISK-UNRECORDED", "RISK-ACCEPT-OPEN", "RISK-UNRESOLVED"}
	if !hasDiagnostic(res.Diagnostics, "gemara.policy_risks_untreated", untreated...) {
		t.Fatalf("expected gemara.policy_risks_untreated naming the open risks, got %+v", res.Diagnostics)
	}
}

// policyRiskStatusBundle is the truth bundle with one risk per treatment state.
// TRLC-LINKS: REQ-EMG-015
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
func policyRiskStatusBundle() model.Bundle {
	b := gemaraTruthBundle("test")
	a := &b.Architecture.AuthoredArchitecture
	rec := &model.AcceptanceRecord{Actor: "ACT-A", Date: "2026-11-01", Statement: "I accept it.", Independence: "other-person"}
	a.Actors = []model.Actor{{ID: "ACT-A", Name: "Owner A"}}
	a.Risks = []model.Risk{
		{ID: "RISK-UNRESOLVED", Title: "x", Likelihood: "low", Impact: "low", Status: "accepted", Response: "accept", AcceptedBy: &model.AcceptanceRecord{Actor: "ACT-NOBODY", Date: "2026-11-01", Statement: "I accept it.", Independence: "other-person"}},
		{ID: "RISK-OPEN", Title: "o", Likelihood: "low", Impact: "low", Status: "open", Response: "mitigate"},
		{ID: "RISK-MITIGATING", Title: "m", Likelihood: "low", Impact: "low", Status: "mitigating", Response: "mitigate"},
		{ID: "RISK-CLOSED", Title: "c", Likelihood: "low", Impact: "low", Status: "closed", Response: "mitigate"},
		{ID: "RISK-ACCEPTED", Title: "a", Likelihood: "low", Impact: "low", Status: "accepted", Response: "mitigate", AcceptedBy: rec},
		{ID: "RISK-ACCEPT-RESPONSE", Title: "r", Likelihood: "low", Impact: "low", Status: "mitigating", Response: "accept", Rationale: "cheap", AcceptedBy: rec},
		{ID: "RISK-UNRECORDED", Title: "u", Likelihood: "low", Impact: "low", Status: "accepted", Response: "accept"},
		{ID: "RISK-ACCEPT-OPEN", Title: "w", Likelihood: "low", Impact: "low", Status: "open", Response: "accept", AcceptedBy: rec},
	}
	a.ControlVerifications[0].RiskRefs = []string{"RISK-OPEN"}
	a.POAMItems = []model.POAMItem{{ID: "POAM-A", RiskRef: "RISK-OPEN", Milestone: "m", Status: "planned"}}
	return b
}

// The default metadata author is the generator, typed Software; an explicit
// AuthorType overrides it.
// TRLC-LINKS: REQ-EMG-015, REQ-EMG-062
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
func TestGemaraGeneratorAuthorIsSoftware(t *testing.T) {
	res, err := Generate(gemaraTruthBundle("test"), Options{Date: "2026-06-26T00:00:00Z"})
	if err != nil {
		t.Fatal(err)
	}
	au := res.Policy.Metadata.Author
	if au.Id != "engmod" || au.Type != gemaraproj.Software {
		t.Fatalf("default author = %+v, want engmod typed Software", au)
	}
	if !strings.Contains(res.YAML["policy"], "type: Software") {
		t.Fatalf("policy YAML must carry author type Software")
	}
	res, err = Generate(gemaraTruthBundle("test"), Options{AuthorName: "Jane Doe", AuthorType: gemaraproj.Human, Date: "2026-06-26T00:00:00Z"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Policy.Metadata.Author.Type != gemaraproj.Human {
		t.Fatalf("AuthorType override ignored: %+v", res.Policy.Metadata.Author)
	}
}

// The model consistency check passes on the rendered set and catches an
// Enforced action for an open POA&M item, a non-closed risk listed as
// mitigated, and a non-accepted risk listed as accepted.
// TRLC-LINKS: REQ-EMG-015, REQ-EMG-062
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
func TestGemaraModelConsistencyCatchesOverclaims(t *testing.T) {
	b := gemaraTruthBundle("test")
	a := &b.Architecture.AuthoredArchitecture
	a.Risks[0].Status = "open"
	a.Risks[1].Status = "closed"
	res := generateTruth(t, b)
	docs := copyDocs(res.YAML)
	if errs := CheckModelConsistency(b, docs); len(errs) != 0 {
		t.Fatalf("rendered set must be consistent, got %+v", errs)
	}
	enf := docs["enforcement-log"]
	if !strings.Contains(enf, "disposition: Undetermined") {
		t.Fatalf("fixture changed: no Undetermined action:\n%s", enf)
	}
	docs["enforcement-log"] = strings.ReplaceAll(enf, "disposition: Undetermined", "disposition: Enforced")
	pol := docs["policy"]
	docs["policy"] = strings.Replace(pol, "entry-id: RISK-B", "entry-id: RISK-A", 1)
	errs := CheckModelConsistency(b, docs)
	enforced := hasXrefError(errs, "enforcement-log", func(e CrossReferenceError) bool { return strings.Contains(e.Message, "POAM-A") })
	mitigated := hasXrefError(errs, "policy", func(e CrossReferenceError) bool { return strings.Contains(e.Message, "RISK-A") })
	if !enforced || !mitigated {
		t.Fatalf("expected enforcement and policy overclaims, got %+v", errs)
	}
}

// The model consistency check rejects a policy that lists under
// risks.accepted a risk whose status is accepted but that has no acceptedBy
// record, or whose record does not resolve (an actor the model does not
// have), and accepts the rendered policy, which lists only the recorded risk.
// Mutation: making the consistency check's accepted predicate ignore the
// acceptance record (status only) reports no error for RISK-B.
// TRLC-LINKS: REQ-EMG-085, REQ-EMG-015
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
func TestGemaraModelConsistencyRejectsUnrecordedAcceptedRisk(t *testing.T) {
	b := gemaraTruthBundle("test")
	a := &b.Architecture.AuthoredArchitecture
	a.Actors = []model.Actor{{ID: "ACT-A", Name: "Owner A"}}
	a.Risks[0].Status = "accepted"
	a.Risks[0].AcceptedBy = &model.AcceptanceRecord{Actor: "ACT-A", Date: "2026-11-01", Statement: "I accept it.", Independence: "other-person"}
	a.Risks[1].Status = "accepted"
	res := generateTruth(t, b)
	docs := copyDocs(res.YAML)
	if errs := CheckModelConsistency(b, docs); len(errs) != 0 {
		t.Fatalf("rendered set must be consistent, got %+v", errs)
	}
	pol := docs["policy"]
	if !strings.Contains(pol, "id: ACC-RISK-A") || strings.Contains(pol, "ACC-RISK-B") {
		t.Fatalf("fixture changed: the policy must accept only RISK-A:\n%s", pol)
	}
	// List RISK-B (no record) as accepted, then RISK-A with an unresolved actor.
	docs["policy"] = strings.Replace(pol, "entry-id: RISK-A", "entry-id: RISK-B", 1)
	assertUnrecordedAcceptanceReported(t, CheckModelConsistency(b, docs))
	docs["policy"] = pol
	a.Risks[0].AcceptedBy.Actor = "ACT-NOBODY"
	errs := CheckModelConsistency(b, docs)
	if len(errs) != 1 || errs[0].EntryId != "RISK-A" {
		t.Fatalf("want one policy error for RISK-A with an unresolved actor, got %+v", errs)
	}
}

// assertUnrecordedAcceptanceReported requires one policy error for RISK-B
// under risks.accepted.
// TRLC-LINKS: REQ-EMG-085, REQ-EMG-015
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, CTRL-TRACEABILITY-COVERAGE
func assertUnrecordedAcceptanceReported(t *testing.T, errs []CrossReferenceError) {
	t.Helper()
	if len(errs) != 1 {
		t.Fatalf("want one policy error for RISK-B under risks.accepted, got %+v", errs)
	}
	if e := errs[0]; e.Artifact != "policy" || e.EntryId != "RISK-B" || !strings.HasPrefix(e.Path, "risks.accepted[") {
		t.Fatalf("want one policy error for RISK-B under risks.accepted, got %+v", errs)
	}
}

// validate's gemara.control_needs_review warns at exactly the controls the
// rendered evaluation log gives Needs Review: no verification, partial only,
// partial with pass; not partial with fail, pass, or not-run only.
// Mutation: letting a failed verification not outrank one that needs review
// in validate.ControlNeedsReview warns at CTRL-FAILED, which the log marks
// Failed.
// TRLC-LINKS: REQ-EMG-083, REQ-EMG-015
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, FU-VALIDATION-ENGINE
func TestGemaraNeedsReviewWarningMatchesEvaluationLog(t *testing.T) {
	b := needsReviewBundle()
	res, err := GenerateEvaluationLog(b, b.Requirements, EvalRun{CodeRoot: "", Options: Options{Date: "2026-06-26T00:00:00Z"}})
	if err != nil {
		t.Fatal(err)
	}
	var logged []string
	for _, ev := range res.EvaluationLog.Evaluations {
		if ev.Result == gemaraproj.NeedsReview {
			logged = append(logged, ev.Control.EntryId)
		}
	}
	warned := needsReviewWarnings(b)
	if strings.Join(logged, ",") != "CTRL-NONE,CTRL-PARTIAL,CTRL-MIXED" || strings.Join(warned, ",") != strings.Join(logged, ",") {
		t.Fatalf("evaluation log Needs Review %v, validation warnings %v; want both CTRL-NONE,CTRL-PARTIAL,CTRL-MIXED", logged, warned)
	}
}

// needsReviewBundle is the truth bundle with one control per verification mix.
// TRLC-LINKS: REQ-EMG-083, REQ-EMG-015
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, FU-VALIDATION-ENGINE
func needsReviewBundle() model.Bundle {
	b := gemaraTruthBundle("test")
	a := &b.Architecture.AuthoredArchitecture
	a.Controls = nil
	a.ControlVerifications = nil
	for _, c := range []struct {
		id       string
		statuses []string
	}{
		{"CTRL-NONE", nil}, {"CTRL-PARTIAL", []string{"partial"}}, {"CTRL-MIXED", []string{"partial", "pass"}},
		{"CTRL-FAILED", []string{"partial", "fail"}}, {"CTRL-PASS", []string{"pass"}}, {"CTRL-NOTRUN", []string{"not-run"}},
	} {
		a.Controls = append(a.Controls, model.Control{ID: c.id, Name: c.id, Category: "c", Description: "d"})
		for i, status := range c.statuses {
			a.ControlVerifications = append(a.ControlVerifications, model.ControlVerification{ID: fmt.Sprintf("CV-%s-%d", c.id, i), ControlRef: c.id, Method: "analysis", Status: status})
		}
	}
	return b
}

// needsReviewWarnings are the control ids validation warns about as needing review.
// TRLC-LINKS: REQ-EMG-083, REQ-EMG-015
// ENGMODEL-LINKS: FU-GEMARA-EXPORTER, FU-VALIDATION-ENGINE
func needsReviewWarnings(b model.Bundle) []string {
	var warned []string
	for _, d := range validate.Bundle(b) {
		if d.Code != "gemara.control_needs_review" {
			continue
		}
		idx := strings.TrimSuffix(strings.TrimPrefix(d.Path, "authoredArchitecture.controls["), "]")
		var i int
		fmt.Sscanf(idx, "%d", &i)
		warned = append(warned, b.Architecture.AuthoredArchitecture.Controls[i].ID)
	}
	return warned
}
