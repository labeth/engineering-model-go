// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

import (
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/labeth/engineering-model-go/internal/model"
)

// aiTierText is the text of a tier decision with the AI decides lines given.
func aiTierText(lines ...string) string {
	return strings.Join(append([]string{"Tier: product", "Bundles: foundation"}, lines...), "\n")
}

// aiRecord is the acceptance record an AI agent writes under AI decides.
func aiRecord(actor, date string) *model.AcceptanceRecord {
	return &model.AcceptanceRecord{Actor: actor, Date: date, Statement: "Options A and B; A is cheaper to undo.", Role: AIDecidesRole, Independence: "same-model"}
}

// aiBundle is the model aiDecidesBundle builds.
type aiBundle struct {
	tierDate   string           // the date the owner accepted the tier decision
	riskStatus string           // the status of RISK-AI-DECIDES
	tierLines  []string         // the AI decides lines of the tier decision
	decisions  []model.Decision // the decisions after the tier decision
}

// aiDecidesBundle is a model at tier product whose tier decision (accepted
// by the owner on o.tierDate) has the AI decides lines o.tierLines, with the
// risk RISK-AI-DECIDES of status o.riskStatus (with response accept and
// accepted by the owner when accepted), the agent actor ACT-AI-AGENT and the
// system actor ACT-CI, and the decisions o.decisions after the tier decision.
func aiDecidesBundle(o aiBundle) model.Bundle {
	risk := model.Risk{ID: "RISK-AI-DECIDES", Title: "AI decides", Statement: "AI agents decide without a person.", Status: o.riskStatus}
	if o.riskStatus == "accepted" {
		risk.Response, risk.AcceptedBy = "accept", ownerRecord()
	}
	b := acceptanceTestBundle([]model.Risk{risk}, nil)
	a := &b.Architecture.AuthoredArchitecture
	a.Actors = append(a.Actors, model.Actor{ID: "ACT-AI-AGENT", Name: "Coding agent", Kind: model.ActorKindAgent}, model.Actor{ID: "ACT-CI", Name: "Build", Kind: model.ActorKindSystem})
	b.Manifest.Lifecycle = &model.ManifestLifecycle{Tier: "product", Bundles: []string{"foundation"}, TierDecision: "DEC-TIER-PRODUCT"}
	tier := decision("DEC-TIER-PRODUCT", "accepted", ownerRecord())
	tier.AcceptedBy.Date, tier.Decision = o.tierDate, aiTierText(o.tierLines...)
	b.Architecture.Decisions = append(b.Architecture.Decisions, tier)
	b.Architecture.Decisions = append(b.Architecture.Decisions, o.decisions...)
	return b
}

// aiOn are the tier decision lines that turn the option on.
var aiOn = []string{"AI decides: yes", "AI decides risk: RISK-AI-DECIDES"}

// codesAt maps the path of each diagnostic of the codes given to every code
// reported there, sorted and joined by +, so a second code at the same path
// is seen.
func codesAt(diags []Diagnostic, codes ...string) map[string]string {
	wanted, byPath := setOf(codes), map[string][]string{}
	for _, d := range diags {
		if wanted[d.Code] {
			byPath[d.Path] = append(byPath[d.Path], d.Code)
		}
	}
	out := map[string]string{}
	for path, found := range byPath {
		sort.Strings(found)
		out[path] = strings.Join(found, "+")
	}
	return out
}

// aiCodes are the codes the AI decides option changes.
var aiCodes = []string{"acceptance.actor_not_person", "acceptance.ai_decided", "acceptance.ai_decided_while_off", "model.invalid_acceptance"}

// With AI decides: yes and RISK-AI-DECIDES accepted by the owner, a decision
// an AI agent accepted (a model id or an ACT-* actor of kind agent, role
// ai-decides, independence same-model) is no acceptance.actor_not_person and
// no model.invalid_acceptance but acceptance.ai_decided, a warning at its
// actor that names the decision, the agent, the date and the risk, so a
// person can audit it.
// Mutation: dropping the on case of verdictAt reports actor_not_person;
// keeping the independence problem reports model.invalid_acceptance.
// TRLC-LINKS: REQ-EMG-301
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func TestAIDecidesLetsAnAIAgentAcceptADecision(t *testing.T) {
	b := aiDecidesBundle(aiBundle{tierDate: "2026-11-27", riskStatus: "accepted", tierLines: aiOn, decisions: []model.Decision{
		decision("DEC-OQ-CACHE", "accepted", aiRecord("claude-opus-5-5", "2026-12-11")),
		decision("DEC-OQ-PORT", "accepted", aiRecord("ACT-AI-AGENT", "2026-12-12"))}})
	got := codesAt(acceptanceDiagnostics(b), aiCodes...)
	want := map[string]string{"decisions[2].acceptedBy.actor": "acceptance.ai_decided", "decisions[3].acceptedBy.actor": "acceptance.ai_decided"}
	if !equalMaps(got, want) {
		t.Fatalf("diagnostics = %v, want %v", got, want)
	}
	d := codesOf(acceptanceDiagnostics(b), "acceptance.ai_decided")[0]
	if d.Severity != SeverityWarning {
		t.Fatalf("acceptance.ai_decided must be a warning: %+v", d)
	}
	assertMessageHas(t, d, "DEC-OQ-CACHE", "claude-opus-5-5", "2026-12-11", "RISK-AI-DECIDES", "a person audits it")
}

// The option is on only when the tier decision has AI decides: yes and an AI
// decides risk: line that names a risk of the model accepted by a person;
// otherwise the acceptance of an AI agent stays acceptance.actor_not_person,
// whose message says why the option is not on.
// Mutation: dropping the Resolves check turns the option on with a risk an
// AI agent accepted; dropping the status check turns it on with an open risk
// whose response is mitigate, although its owner record is complete.
// TRLC-LINKS: REQ-EMG-301
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func TestAIDecidesNeedsTheRiskAcceptedByAPerson(t *testing.T) {
	agentAccepted := aiDecidesBundle(aiBundle{tierDate: "2026-11-27", riskStatus: "accepted", tierLines: aiOn})
	agentAccepted.Architecture.AuthoredArchitecture.Risks[0].AcceptedBy = aiRecord("claude-opus-5-5", "2026-12-11")
	mitigated := aiDecidesBundle(aiBundle{tierDate: "2026-11-27", riskStatus: "open", tierLines: aiOn})
	mitigated.Architecture.AuthoredArchitecture.Risks[0].Response = "mitigate"
	mitigated.Architecture.AuthoredArchitecture.Risks[0].AcceptedBy = ownerRecord()
	tier := func(riskStatus string, lines ...string) model.Bundle {
		return aiDecidesBundle(aiBundle{tierDate: "2026-11-27", riskStatus: riskStatus, tierLines: lines})
	}
	for name, tc := range map[string]struct {
		b    model.Bundle
		want string
	}{
		"proposed risk":      {tier("open", aiOn...), "RISK-AI-DECIDES is not accepted by a person"},
		"open risk mitigate": {mitigated, "RISK-AI-DECIDES is not accepted by a person"},
		"risk by an agent":   {agentAccepted, "RISK-AI-DECIDES is not accepted by a person"},
		"no risk line":       {tier("accepted", aiOn[:1]...), "without an AI decides risk: RISK-<ID> line"},
		"unknown risk":       {tier("accepted", "AI decides: yes", "AI decides risk: RISK-OTHER"), "RISK-OTHER is no risk of the model"},
		"AI decides: no":     {tier("accepted", "AI decides: no", "AI decides risk: RISK-AI-DECIDES"), "says AI decides: no"},
		"no AI decides line": {tier("accepted"), "has no AI decides: yes line"},
	} {
		t.Run(name, func(t *testing.T) {
			b := tc.b
			b.Architecture.Decisions = append(b.Architecture.Decisions, decision("DEC-OQ-CACHE", "accepted", aiRecord("claude-opus-5-5", "2026-12-11")))
			assertMessageHas(t, notPersonAt(t, acceptanceDiagnostics(b), indexedPath("decisions", len(b.Architecture.Decisions)-1)), "AI decides is off", tc.want)
		})
	}
}

// Even with the option on, an AI agent never accepts a tier or information
// class decision, a decision that sets the option, a risk or a threat
// scenario, and its acceptance needs role ai-decides and a review
// independence (same-model or other-model); a bot account and an actor of
// kind system are no AI agent, so the person rules apply to them.
// Mutation: dropping the DEC-TIER-* case of aiExcluded lets an AI agent
// accept DEC-TIER-POC; dropping the DEC-INFO-CLASS-* case lets it accept
// DEC-INFO-CLASS-EXPORT; dropping the AI decides line case lets it accept
// DEC-WIDEN; dropping the role check accepts DEC-NO-ROLE; dropping the
// independence check accepts DEC-AUTHOR; counting a bot account or an actor
// of kind system as an AI agent accepts DEC-BOT or DEC-CI; dropping the
// actor_not_person check of the person rules accepts the risk and the threat
// scenario.
// TRLC-LINKS: REQ-EMG-302
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func TestAIDecidesNeverCoversTheExcludedRecords(t *testing.T) {
	noRole, personIndependence := aiRecord("claude-opus-5-5", "2026-12-11"), aiRecord("claude-opus-5-5", "2026-12-11")
	noRole.Role, personIndependence.Independence = "decide", model.IndependenceAuthor
	widen := decision("DEC-WIDEN", "accepted", aiRecord("claude-opus-5-5", "2026-12-11"))
	widen.Decision = "AI decides: yes"
	b := aiDecidesBundle(aiBundle{tierDate: "2026-11-27", riskStatus: "accepted", tierLines: aiOn, decisions: []model.Decision{
		decision("DEC-TIER-POC", "superseded", aiRecord("claude-opus-5-5", "2026-12-11")),
		decision("DEC-INFO-CLASS", "accepted", aiRecord("ACT-AI-AGENT", "2026-12-11")),
		widen,
		decision("DEC-NO-ROLE", "accepted", noRole),
		decision("DEC-AUTHOR", "accepted", personIndependence),
		decision("DEC-BOT", "accepted", aiRecord("github-actions[bot]", "2026-12-11")),
		decision("DEC-CI", "accepted", aiRecord("ACT-CI", "2026-12-11")),
		decision("DEC-INFO-CLASS-EXPORT", "accepted", aiRecord("claude-opus-5-5", "2026-12-11"))}})
	a := &b.Architecture.AuthoredArchitecture
	a.Risks = append(a.Risks, model.Risk{ID: "RISK-OTHER", Title: "o", Statement: "o", Status: "accepted", AcceptedBy: aiRecord("claude-opus-5-5", "2026-12-11")})
	a.ThreatScenarios = []model.ThreatScenario{{ID: "TS-A", Title: "t", AppliesTo: []string{"FU-A"}, Status: "accepted", AcceptedBy: aiRecord("ACT-AI-AGENT", "2026-12-11")}}
	diags := acceptanceDiagnostics(b)
	notPerson := codesAt(diags, "acceptance.actor_not_person")
	for _, path := range []string{"decisions[2]", "decisions[3]", "decisions[4]", "decisions[5]", "decisions[7]", "decisions[8]", "decisions[9]", "authoredArchitecture.risks[1]", "authoredArchitecture.threatScenarios[0]"} {
		if notPerson[path+".acceptedBy.actor"] == "" {
			t.Errorf("%s: an AI agent's acceptance must stay acceptance.actor_not_person, got %v", path, notPerson)
		}
	}
	assertMessageHas(t, notPersonAt(t, diags, "decisions[2]"), "tier or information class decision", "even with AI decides on")
	assertMessageHas(t, notPersonAt(t, diags, "decisions[4]"), "sets the AI decides option")
	assertMessageHas(t, notPersonAt(t, diags, "decisions[5]"), "has role ai-decides")
	if got := codesAt(diags, "model.invalid_acceptance")["decisions[6].acceptedBy.independence"]; got == "" {
		t.Errorf("an AI-decided acceptance with independence author must be model.invalid_acceptance: %+v", diags)
	}
	if got := codesAt(diags, "acceptance.ai_decided"); len(got) != 1 || got["decisions[6].acceptedBy.actor"] == "" {
		t.Errorf("only DEC-AUTHOR counts as AI-decided, got %v", got)
	}
}

// notPersonAt is the acceptance.actor_not_person of a record; the test stops
// when the record has none.
func notPersonAt(t *testing.T, diags []Diagnostic, record string) Diagnostic {
	t.Helper()
	for _, d := range codesOf(diags, "acceptance.actor_not_person") {
		if d.Path == record+".acceptedBy.actor" {
			return d
		}
	}
	t.Fatalf("%s has no acceptance.actor_not_person: %+v", record, diags)
	return Diagnostic{}
}

// When the option is off again, an AI agent's acceptance dated on or before
// the acceptance date of the tier decision (made while it was on) stays
// valid and is acceptance.ai_decided_while_off, a warning that asks a person
// to review it; one dated after it, or without a date, is
// acceptance.actor_not_person as before the option.
// Mutation: comparing with Before instead of After drops the record of the
// day the option was turned off; dropping madeWhileOn refuses every record.
// TRLC-LINKS: REQ-EMG-303
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func TestAIDecidesOffKeepsTheRecordsMadeWhileOn(t *testing.T) {
	b := aiDecidesBundle(aiBundle{tierDate: "2026-12-20", riskStatus: "accepted", tierLines: []string{"AI decides: no"}, decisions: []model.Decision{
		decision("DEC-OQ-EARLY", "accepted", aiRecord("claude-opus-5-5", "2026-12-11")),
		decision("DEC-OQ-SAME-DAY", "accepted", aiRecord("claude-opus-5-5", "2026-12-20")),
		decision("DEC-OQ-LATE", "accepted", aiRecord("claude-opus-5-5", "2026-12-21")),
		decision("DEC-OQ-UNDATED", "accepted", aiRecord("claude-opus-5-5", ""))}})
	got := codesAt(acceptanceDiagnostics(b), "acceptance.ai_decided_while_off", "acceptance.actor_not_person")
	want := map[string]string{
		"decisions[2].acceptedBy.actor": "acceptance.ai_decided_while_off",
		"decisions[3].acceptedBy.actor": "acceptance.ai_decided_while_off",
		"decisions[4].acceptedBy.actor": "acceptance.actor_not_person",
		"decisions[5].acceptedBy.actor": "acceptance.actor_not_person",
	}
	if !equalMaps(got, want) {
		t.Fatalf("diagnostics = %v, want %v", got, want)
	}
	d := codesOf(acceptanceDiagnostics(b), "acceptance.ai_decided_while_off")[0]
	assertMessageHas(t, d, "DEC-OQ-EARLY", "while AI decides was on", "a person reviews it")
}

// An approved requirement whose notes say AI approved: <agent> <date> is
// acceptance.ai_decided at its notes while the option is on and
// acceptance.ai_decided_while_off when it was approved while it was on; an
// approval dated after the option was turned off does not count, so the
// requirement is lifecycle.requirement_unapproved. A requirement without the
// line is not listed.
// Mutation: dropping aiRequirementDiagnostics lists no requirement; dropping
// the refused case lets the late approval count.
// TRLC-LINKS: REQ-EMG-304
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func TestAIDecidesListsTheRequirementsAnAIAgentApproved(t *testing.T) {
	reqs := []model.Requirement{
		{ID: "REQ-A", Text: "a", Status: "approved", Notes: "Context.\nAI approved: claude-opus-5-5 2026-12-11"},
		{ID: "REQ-B", Text: "b", Status: "implemented", Notes: "AI approved: ACT-AI-AGENT on 2026-12-21"},
		{ID: "REQ-C", Text: "c", Status: "approved", Notes: "Approved by the owner."},
	}
	on := aiDecidesBundle(aiBundle{tierDate: "2026-12-20", riskStatus: "accepted", tierLines: aiOn})
	off := aiDecidesBundle(aiBundle{tierDate: "2026-12-20", riskStatus: "accepted", tierLines: []string{"AI decides: no"}})
	on.Requirements.Requirements, off.Requirements.Requirements = reqs, reqs
	codes := []string{"acceptance.ai_decided", "acceptance.ai_decided_while_off", "lifecycle.requirement_unapproved"}
	if got, want := codesAt(lifecycleDiagnostics(on, time.Time{}), codes...), map[string]string{"requirements[0].notes": "acceptance.ai_decided", "requirements[1].notes": "acceptance.ai_decided"}; !equalMaps(got, want) {
		t.Fatalf("on: diagnostics = %v, want %v", got, want)
	}
	if got, want := codesAt(lifecycleDiagnostics(off, time.Time{}), codes...), map[string]string{"requirements[0].notes": "acceptance.ai_decided_while_off", "requirements[1].status": "lifecycle.requirement_unapproved"}; !equalMaps(got, want) {
		t.Fatalf("off: diagnostics = %v, want %v", got, want)
	}
	d := codesOf(lifecycleDiagnostics(off, time.Time{}), "lifecycle.requirement_unapproved")[0]
	assertMessageHas(t, d, "REQ-B", "does not count", "a person approves it")
}

// Only an explicit AI decides: no line turns the option off; a model that
// never turned it on (no AI decides line or another value) counts no record
// of an AI agent, whatever its date: an AI acceptance dated on or before the acceptance of the tier
// decision is acceptance.actor_not_person, whose message says AI decides is
// off and, without role ai-decides, does not point to that role, and an
// approved requirement with an AI approved: line of that date is
// lifecycle.requirement_unapproved.
// Mutation: dropping the turnedOff check of madeWhileOn counts each early
// record as acceptance.ai_decided_while_off.
// TRLC-LINKS: REQ-EMG-303, REQ-EMG-304
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func TestAIDecidesNeverOnCountsNoAIRecord(t *testing.T) {
	noRole := aiRecord("claude-opus-5-5", "2026-12-11")
	noRole.Role = ""
	for name, tc := range map[string]struct {
		riskStatus string
		lines      []string
	}{
		"no AI decides line": {"accepted", nil},
		"another value":      {"accepted", []string{"AI decides: maybe", "AI decides risk: RISK-AI-DECIDES"}},
	} {
		t.Run(name, func(t *testing.T) {
			b := aiDecidesBundle(aiBundle{tierDate: "2026-12-20", riskStatus: tc.riskStatus, tierLines: tc.lines, decisions: []model.Decision{
				decision("DEC-OQ-EARLY", "accepted", aiRecord("claude-opus-5-5", "2026-12-11")),
				decision("DEC-OQ-SAME-DAY", "accepted", aiRecord("ACT-AI-AGENT", "2026-12-20")),
				decision("DEC-OQ-NO-ROLE", "accepted", noRole)}})
			b.Requirements.Requirements = []model.Requirement{{ID: "REQ-A", Text: "a", Status: "approved", Notes: "AI approved: claude-opus-5-5 2026-12-11"}}
			diags := acceptanceDiagnostics(b)
			got := codesAt(diags, "acceptance.ai_decided_while_off", "acceptance.ai_decided", "acceptance.actor_not_person")
			want := map[string]string{
				"decisions[2].acceptedBy.actor": "acceptance.actor_not_person",
				"decisions[3].acceptedBy.actor": "acceptance.actor_not_person",
				"decisions[4].acceptedBy.actor": "acceptance.actor_not_person",
			}
			if !equalMaps(got, want) {
				t.Fatalf("diagnostics = %v, want %v", got, want)
			}
			assertMessageHas(t, notPersonAt(t, diags, "decisions[2]"), "AI decides is off")
			if d := notPersonAt(t, diags, "decisions[4]"); strings.Contains(d.Message, "has role "+AIDecidesRole) {
				t.Errorf("a model that never turned the option on must not point to role %s: %s", AIDecidesRole, d.Message)
			}
			codes := []string{"acceptance.ai_decided", "acceptance.ai_decided_while_off", "lifecycle.requirement_unapproved"}
			if got, want := codesAt(lifecycleDiagnostics(b, time.Time{}), codes...), map[string]string{"requirements[0].status": "lifecycle.requirement_unapproved"}; !equalMaps(got, want) {
				t.Fatalf("requirement: diagnostics = %v, want %v", got, want)
			}
		})
	}
}

// Reopening the risk (status open, response mitigate, its owner record kept)
// while the tier decision still says AI decides: yes turns the option off
// without the grace of an explicit AI decides: no: the engine cannot tell a
// reopened risk from one no person ever accepted, so an AI acceptance dated
// on or before the acceptance of the tier decision is
// acceptance.actor_not_person, whose message says the risk is not accepted by
// a person. To keep the records made while it was on, the owner writes AI
// decides: no and accepts the tier decision again.
// Mutation: dropping the turnedOff check of madeWhileOn counts the early
// record as acceptance.ai_decided_while_off.
// TRLC-LINKS: REQ-EMG-301, REQ-EMG-303
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func TestAIDecidesOffByReopeningTheRiskCountsNoAIRecord(t *testing.T) {
	b := aiDecidesBundle(aiBundle{tierDate: "2026-12-20", riskStatus: "accepted", tierLines: aiOn, decisions: []model.Decision{
		decision("DEC-OQ-EARLY", "accepted", aiRecord("claude-opus-5-5", "2026-12-11")),
		decision("DEC-OQ-LATE", "accepted", aiRecord("claude-opus-5-5", "2026-12-21"))}})
	risk := &b.Architecture.AuthoredArchitecture.Risks[0]
	risk.Status, risk.Response = "open", "mitigate"
	diags := acceptanceDiagnostics(b)
	got := codesAt(diags, "acceptance.ai_decided_while_off", "acceptance.ai_decided", "acceptance.actor_not_person")
	want := map[string]string{"decisions[2].acceptedBy.actor": "acceptance.actor_not_person", "decisions[3].acceptedBy.actor": "acceptance.actor_not_person"}
	if !equalMaps(got, want) {
		t.Fatalf("diagnostics = %v, want %v", got, want)
	}
	assertMessageHas(t, notPersonAt(t, diags, "decisions[2]"), "AI decides is off", "RISK-AI-DECIDES is not accepted by a person")
}

// equalMaps reports whether two string maps hold the same entries.
func equalMaps(got, want map[string]string) bool {
	if len(got) != len(want) {
		return false
	}
	for k, v := range want {
		if got[k] != v {
			return false
		}
	}
	return true
}
