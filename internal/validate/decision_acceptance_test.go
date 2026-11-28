// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

import (
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
)

// ownerRecord is a complete acceptance record of the owner, by @login.
func ownerRecord() *model.AcceptanceRecord {
	return &model.AcceptanceRecord{Actor: "@owner", Date: "2026-11-27", Statement: "tier answered at init", Independence: model.IndependenceAuthor, Role: "decide"}
}

// decisionAcceptanceBundle is the acceptance test bundle with the decisions
// given in place of its own.
func decisionAcceptanceBundle(decisions ...model.Decision) model.Bundle {
	b := acceptanceTestBundle(nil, nil)
	b.Architecture.Decisions = append(b.Architecture.Decisions, decisions...)
	return b
}

// decision is an accepted decision with the ID and acceptance record given.
func decision(id, status string, rec *model.AcceptanceRecord) model.Decision {
	return model.Decision{ID: id, Title: id, Status: status, Date: "2026-11-27", Context: "c", Decision: "d", Consequences: []string{"c"}, AcceptedBy: rec}
}

// An accepted DEC-TIER-* or DEC-INFO-CLASS decision without a complete
// acceptedBy is the warning decision.acceptance_unrecorded at its acceptedBy,
// naming the missing parts; a proposed tier decision, another accepted
// decision and a tier decision with a complete record are not reported.
// Mutation: dropping the DEC-INFO-CLASS case misses decisions[2]; dropping
// the status check reports the proposed DEC-TIER-MVP.
// TRLC-LINKS: REQ-EMG-232
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func TestAcceptedTierAndInformationClassDecisionsNeedAcceptedBy(t *testing.T) {
	partial := ownerRecord()
	partial.Independence = ""
	b := decisionAcceptanceBundle(
		decision("DEC-TIER-POC", "accepted", nil),
		decision("DEC-INFO-CLASS", "accepted", nil),
		decision("DEC-TIER-MVP", "proposed", nil),
		decision("DEC-OTHER", "accepted", nil),
		decision("DEC-TIER-PRODUCT", "accepted", ownerRecord()),
		decision("DEC-TIER-PROTOTYPE", "accepted", partial),
	)
	got := behaviorDiags(b, "decision.acceptance_unrecorded")
	if want := "decisions[1].acceptedBy,decisions[2].acceptedBy,decisions[6].acceptedBy"; pathList(got) != want {
		t.Fatalf("decision.acceptance_unrecorded paths = %v, want %s (%+v)", pathList(got), want, got)
	}
	for _, d := range got {
		if d.Severity != SeverityWarning || !strings.Contains(d.Message, "never an AI model") {
			t.Fatalf("must be a warning that says the actor is a person: %+v", d)
		}
	}
	assertMessageHas(t, got[0], "add acceptedBy with actor, date, statement or decisionRef, independence (")
	assertMessageHas(t, got[2], "add acceptedBy with independence (")
}

// An acceptance record without independence is incomplete: an accepted risk
// with one is risk.acceptance_unrecorded naming independence. An
// independence outside author, same-model, other-model and other-person and
// a revision that is no full git SHA are model.invalid_acceptance at the
// field; a full SHA-1 and SHA-256 revision resolve, an abbreviated one does
// not. Resolves agrees.
// Mutation: dropping independence from AcceptanceMissing clears the error;
// accepting abbreviated SHAs accepts abc1234.
// TRLC-LINKS: REQ-EMG-231
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func TestAcceptanceRecordNeedsIndependenceAndAFullRevision(t *testing.T) {
	noIndependence := &model.AcceptanceRecord{Actor: "ACT-OWNER", Date: "2026-11-01", Statement: "I accept it."}
	badValues := &model.AcceptanceRecord{Actor: "ACT-OWNER", Date: "2026-11-01", Statement: "ok", Independence: "self", Revision: "abc1234"}
	sha1 := &model.AcceptanceRecord{Actor: "ACT-OWNER", Date: "2026-11-01", Statement: "ok", Independence: "other-person", Revision: strings.Repeat("a1", 20)}
	sha256 := &model.AcceptanceRecord{Actor: "ACT-OWNER", Date: "2026-11-01", Statement: "ok", Independence: "same-model", Revision: strings.Repeat("0f", 32)}
	b := acceptanceTestBundle([]model.Risk{
		{ID: "RISK-NO-IND", Title: "n", Statement: "n", Status: "accepted", AcceptedBy: noIndependence},
		{ID: "RISK-BAD", Title: "b", Statement: "b", Status: "accepted", AcceptedBy: badValues},
		{ID: "RISK-SHA1", Title: "s", Statement: "s", Status: "accepted", AcceptedBy: sha1},
		{ID: "RISK-SHA256", Title: "s", Statement: "s", Status: "accepted", AcceptedBy: sha256},
	}, nil)
	expect(t, behaviorDiags(b, "risk.acceptance_unrecorded")).one(SeverityError, "authoredArchitecture.risks[0].acceptedBy", "add acceptedBy with independence (", "other-person")
	invalid := behaviorDiags(b, "model.invalid_acceptance")
	if want := "authoredArchitecture.risks[1].acceptedBy.independence,authoredArchitecture.risks[1].acceptedBy.revision"; pathList(invalid) != want {
		t.Fatalf("model.invalid_acceptance paths = %v, want %s (%+v)", pathList(invalid), want, invalid)
	}
	assertMessageHas(t, invalid[0], `"self"`, "author, same-model, other-model, other-person")
	refs := NewAcceptanceRefs(b)
	for _, c := range []struct {
		rec  *model.AcceptanceRecord
		want bool
	}{{noIndependence, false}, {badValues, false}, {sha1, true}, {sha256, true}} {
		if got := refs.Resolves(c.rec); got != c.want {
			t.Fatalf("Resolves(%+v) = %v, want %v", c.rec, got, c.want)
		}
	}
}

// ActorNotPerson names model ids, provider/model forms, bot accounts,
// registered engineering-flow agents and AI agent actor IDs, and lets an
// ACT-* actor, an @login, an @org/team handle and a person's name through.
// TRLC-LINKS: REQ-EMG-233
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func TestActorNotPersonNamesModelsBotsAndAgents(t *testing.T) {
	for actor, want := range map[string]string{
		"claude-opus-5-5": "an AI model id", "Claude Opus": "an AI model id", "gpt-5": "an AI model id", "GPT4o": "an AI model id",
		"opus": "an AI model id", "claude-code": "an AI model id", "anthropic/claude-opus-5-5": "a provider/model id", "openai/o3": "a provider/model id",
		"github-actions[bot]": "a bot account", "ef-implementer": "an engineering-flow agent", "ACT-AI-AGENT": "an AI agent actor",
		"@labeth": "", "@saab/owners": "", "Jane Doe": "", "ACT-OWNER": "", "Ai Tanaka": "", "Claudette Ng": "", "": "",
	} {
		if got := ActorNotPerson(actor); got != want {
			t.Errorf("ActorNotPerson(%q) = %q, want %q", actor, got, want)
		}
	}
}

// A model-looking actor in the acceptedBy of a decision, a risk or a threat
// scenario is the error acceptance.actor_not_person at the actor, rank 0 at
// every tier; an @login and a name are accepted.
// Mutation: not calling ActorNotPerson in fieldDiagnostics reports nothing;
// not calling it in Resolves lets the Gemara policy list a model's acceptance.
// TRLC-LINKS: REQ-EMG-233
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func TestAcceptanceActorMustBeAPerson(t *testing.T) {
	model5 := ownerRecord()
	model5.Actor = "claude-opus-5-5"
	gpt := &model.AcceptanceRecord{Actor: "openai/gpt-5", Date: "2026-11-01", Statement: "ok", Independence: "other-model"}
	bot := &model.AcceptanceRecord{Actor: "github-actions[bot]", Date: "2026-11-01", Statement: "ok", Independence: "other-model"}
	person := &model.AcceptanceRecord{Actor: "Jane Doe", Date: "2026-11-01", Statement: "ok", Independence: "other-person"}
	b := acceptanceTestBundle(
		[]model.Risk{{ID: "RISK-GPT", Title: "g", Statement: "g", Status: "accepted", AcceptedBy: gpt}, {ID: "RISK-JANE", Title: "j", Statement: "j", Status: "accepted", AcceptedBy: person}},
		[]model.ThreatScenario{{ID: "TS-BOT", Title: "t", AppliesTo: []string{"FU-A"}, Status: "accepted", AcceptedBy: bot}},
	)
	b.Architecture.Decisions = append(b.Architecture.Decisions, decision("DEC-TIER-POC", "accepted", model5), decision("DEC-TIER-MVP", "accepted", ownerRecord()))
	got := behaviorDiags(b, "acceptance.actor_not_person")
	want := "authoredArchitecture.risks[0].acceptedBy.actor,authoredArchitecture.threatScenarios[0].acceptedBy.actor,decisions[1].acceptedBy.actor"
	if pathList(got) != want {
		t.Fatalf("acceptance.actor_not_person paths = %v, want %s (%+v)", pathList(got), want, got)
	}
	assertMessageHas(t, got[2], `"claude-opus-5-5"`, "an AI model id", "never accepts on the owner's behalf", "review")
	assertErrorAtEveryTier(t, got[0])
	if d := behaviorDiags(b, "model.invalid_acceptance"); len(d) != 0 {
		t.Fatalf("a person's name and @login resolve: %+v", d)
	}
	if refs := NewAcceptanceRefs(b); refs.Resolves(gpt) || !refs.Resolves(person) {
		t.Fatalf("only the record of a person resolves: model %v, person %v", refs.Resolves(gpt), refs.Resolves(person))
	}
}

// assertErrorAtEveryTier checks that a diagnostic stays an error, never
// deferred, at every tier.
func assertErrorAtEveryTier(t *testing.T, diag Diagnostic) {
	t.Helper()
	for _, tier := range model.Tiers {
		if d := severityAt(t, tierBundle(tier), diag); d.Severity != SeverityError || d.Deferred {
			t.Fatalf("%s must be an error at %s: %+v", diag.Code, tier, d)
		}
	}
}

// A risk that accepts blocking findings (acceptsFindings) is accepted only
// for one revision: an accepted one whose record has no revision is
// risk.acceptance_unrecorded naming revision; with a full SHA it is
// complete, and a risk without acceptsFindings needs no revision.
// Mutation: not setting needsRevision from acceptsFindings clears the error.
// TRLC-LINKS: REQ-EMG-234
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func TestBlockAcceptanceNeedsARevision(t *testing.T) {
	rec := &model.AcceptanceRecord{Actor: "ACT-OWNER", Date: "2026-11-27", Statement: "I accept the missing human review for this revision.", Independence: "other-person", Role: "owner"}
	b := acceptanceTestBundle([]model.Risk{
		{ID: "RISK-PR-BLOCK", Title: "b", Statement: "b", Status: "accepted", Owner: "ACT-OWNER", AcceptsFindings: []string{"pr.human_review_missing", "pr.size_over_limit"}, AcceptedBy: rec},
		{ID: "RISK-PLAIN", Title: "p", Statement: "p", Status: "accepted", AcceptedBy: &model.AcceptanceRecord{Actor: "ACT-OWNER", Date: "2026-11-27", Statement: "ok", Independence: "other-person"}},
	}, nil)
	expect(t, behaviorDiags(b, "risk.acceptance_unrecorded")).one(SeverityError, "authoredArchitecture.risks[0].acceptedBy", "add acceptedBy with revision (")
	rec.Revision = strings.Repeat("c3", 20)
	if got := behaviorDiags(b, "risk.acceptance_unrecorded"); len(got) != 0 {
		t.Fatalf("a block acceptance with a revision is complete: %+v", got)
	}
	if hasErrors(Bundle(b)) {
		t.Fatalf("complete block acceptance has errors: %+v", Bundle(b))
	}
}

// The authoring contract shows the acceptance record on decisions and the
// block acceptance on risks: decision acceptedBy and risk acceptsFindings
// with their types, the role, revision and independence fields of
// acceptanceRecord, the independence vocabulary and the field rule naming
// the new codes.
// Mutation: dropping the acceptedBy field of model.Decision fails this test.
// TRLC-LINKS: REQ-EMG-230
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, DO-MODEL-AUTHORING-CONTRACT
func TestAuthoringContractShowsAcceptanceRecords(t *testing.T) {
	rules := AuthoringRules()
	for _, c := range []struct{ kind, field, want string }{
		{"decision", "acceptedBy", "object of acceptanceRecord"},
		{"risk", "acceptsFindings", "list<string>"},
		{"acceptanceRecord", "role", "string"},
		{"acceptanceRecord", "revision", "string"},
		{"acceptanceRecord", "independence", "string"},
	} {
		if got := fieldTypeText(rules, c.kind, c.field); got != c.want {
			t.Errorf("fieldTypes.%s.%s = %s, want %s", c.kind, c.field, got, c.want)
		}
	}
	if got := strings.Join(rules.Enums["acceptanceRecord.independence"], ","); got != "author,other-model,other-person,same-model" {
		t.Errorf("enums acceptanceRecord.independence = %s", got)
	}
	assertTextHas(t, strings.Join(rules.FieldRules, "\n"), []string{"decision.acceptance_unrecorded", "acceptance.actor_not_person", "acceptsFindings", "independence (author"})
}
