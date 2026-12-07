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
// acceptedBy is decision.acceptance_unrecorded at its acceptedBy, naming the
// missing parts: an error, the severity of the rule, which Bundle and the
// tier policy cap at a warning while the rule is at warn (v0.13 and v0.14),
// an error at enforce-new in v0.15 and an enforced error since v0.16, and
// lifecycle.raise keeps an error. A proposed tier decision, another accepted decision and a tier
// decision with a complete record are not reported.
// Mutation: dropping the DEC-INFO-CLASS case misses decisions[2]; dropping
// the status check reports the proposed DEC-TIER-MVP; emitting it as a
// warning again leaves it a warning once the rule is promoted.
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
	assertAllEnforced(t, behaviorDiags(b, "decision.acceptance_unrecorded"))
	stagedAtWarn(t, "decision.acceptance_unrecorded")
	got := behaviorDiags(b, "decision.acceptance_unrecorded")
	if want := "decisions[1].acceptedBy,decisions[2].acceptedBy,decisions[6].acceptedBy"; pathList(got) != want {
		t.Fatalf("decision.acceptance_unrecorded paths = %v, want %s (%+v)", pathList(got), want, got)
	}
	for _, d := range got {
		if d.Severity != SeverityWarning || d.Maturity != string(MaturityWarn) || !strings.Contains(d.Message, "never an AI model") {
			t.Fatalf("must be a warning in rollout that says the actor is a person: %+v", d)
		}
	}
	assertRolledOutAtWarn(t, got[0])
	assertEnforcedAsAnError(t, b, "decision.acceptance_unrecorded")
	assertMessageHas(t, got[0], "add acceptedBy with actor, date, statement or decisionRef, independence (")
	assertMessageHas(t, got[2], "add acceptedBy with independence (")
}

// An accepted risk whose record has no independence is the error
// acceptance.independence_missing at its acceptedBy.independence, not
// risk.acceptance_unrecorded (whose rank-0 error it would make of every
// accepted risk of an existing model): an error at enforce-new in v0.15 and
// enforced since v0.16; at warn (v0.13 and v0.14) Bundle reports it as a
// warning with maturity warn. An independence
// outside author and other-person and a revision that is no full git SHA are
// model.invalid_acceptance at the field; a full SHA-1 and SHA-256 revision
// resolve, an abbreviated one does not. Resolves agrees.
// Mutation: dropping the independence_missing diagnostic reports nothing;
// accepting abbreviated SHAs accepts abc1234.
// TRLC-LINKS: REQ-EMG-231, REQ-EMG-238
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func TestAcceptanceRecordNeedsIndependenceAndAFullRevision(t *testing.T) {
	noIndependence := &model.AcceptanceRecord{Actor: "ACT-OWNER", Date: "2026-11-01", Statement: "I accept it."}
	badValues := &model.AcceptanceRecord{Actor: "ACT-OWNER", Date: "2026-11-01", Statement: "ok", Independence: "self", Revision: "abc1234"}
	sha1 := &model.AcceptanceRecord{Actor: "ACT-OWNER", Date: "2026-11-01", Statement: "ok", Independence: "other-person", Revision: strings.Repeat("a1", 20)}
	sha256 := &model.AcceptanceRecord{Actor: "ACT-OWNER", Date: "2026-11-01", Statement: "ok", Independence: "author", Revision: strings.Repeat("0f", 32)}
	b := acceptanceTestBundle([]model.Risk{
		{ID: "RISK-NO-IND", Title: "n", Statement: "n", Status: "accepted", AcceptedBy: noIndependence},
		{ID: "RISK-BAD", Title: "b", Statement: "b", Status: "accepted", AcceptedBy: badValues},
		{ID: "RISK-SHA1", Title: "s", Statement: "s", Status: "accepted", AcceptedBy: sha1},
		{ID: "RISK-SHA256", Title: "s", Statement: "s", Status: "accepted", AcceptedBy: sha256},
	}, nil)
	if got := behaviorDiags(b, "risk.acceptance_unrecorded"); len(got) != 0 {
		t.Fatalf("a record without independence is not risk.acceptance_unrecorded: %+v", got)
	}
	expect(t, behaviorDiags(b, "acceptance.independence_missing")).one(SeverityError, "authoredArchitecture.risks[0].acceptedBy.independence", "RISK-NO-IND")
	stagedAtWarn(t, "acceptance.independence_missing")
	missing := behaviorDiags(b, "acceptance.independence_missing")
	expect(t, missing).one(SeverityWarning, "authoredArchitecture.risks[0].acceptedBy.independence", "RISK-NO-IND", "author", "other-person")
	assertRolledOutAtWarn(t, missing[0])
	assertEnforcedAsAnError(t, b, "acceptance.independence_missing")
	invalid := behaviorDiags(b, "model.invalid_acceptance")
	if want := "authoredArchitecture.risks[1].acceptedBy.independence,authoredArchitecture.risks[1].acceptedBy.revision"; pathList(invalid) != want {
		t.Fatalf("model.invalid_acceptance paths = %v, want %s (%+v)", pathList(invalid), want, invalid)
	}
	assertMessageHas(t, invalid[0], `"self"`, "author, other-person")
	refs := NewAcceptanceRefs(b)
	for _, c := range []struct {
		rec  *model.AcceptanceRecord
		want bool
	}{{noIndependence, false}, {badValues, false}, {sha1, true}, {sha256, true}} {
		if got := refs.Resolves(model.Risk{AcceptedBy: c.rec}); got != c.want {
			t.Fatalf("Resolves(%+v) = %v, want %v", c.rec, got, c.want)
		}
	}
}

// assertAllEnforced checks that every finding is an error with no rollout
// maturity: the acceptance rules are enforced since v0.16 (at enforce-new in
// v0.15).
func assertAllEnforced(t *testing.T, diags []Diagnostic) {
	t.Helper()
	if len(diags) == 0 {
		t.Fatal("no finding of the enforced rule")
	}
	for _, d := range diags {
		if d.Severity != SeverityError || d.Maturity != "" {
			t.Fatalf("must be an enforced error since v0.16: %+v", d)
		}
	}
}

// assertEnforcedAsAnError checks that, with its row gone from the rollout
// table (the rule promoted to enforce), Bundle reports every finding of the
// code as an error: the rule is emitted at its own severity and only the
// table stages it.
func assertEnforcedAsAnError(t *testing.T, b model.Bundle, code string) {
	t.Helper()
	withoutRollout(t, code)
	got := behaviorDiags(b, code)
	if len(got) == 0 {
		t.Fatalf("%s enforced: not reported", code)
	}
	for _, d := range got {
		if d.Severity != SeverityError || d.Maturity != "" {
			t.Fatalf("%s enforced must be an error: %+v", code, d)
		}
	}
}

// assertRolledOutAtWarn checks that a finding is a warning with maturity
// warn at every tier, and an error when lifecycle.raise names its code.
func assertRolledOutAtWarn(t *testing.T, diag Diagnostic) {
	t.Helper()
	for _, tier := range model.Tiers {
		if d := severityAt(t, tierBundle(tier), diag); d.Severity != SeverityWarning || d.Maturity != string(MaturityWarn) {
			t.Fatalf("%s must be a warning at maturity warn at %s while at warn: %+v", diag.Code, tier, d)
		}
	}
	raisedBundle := tierBundle(model.TierOperational)
	raisedBundle.Manifest.Lifecycle.Raise = []string{diag.Code}
	if d := severityAt(t, raisedBundle, diag); d.Severity != SeverityError {
		t.Fatalf("lifecycle.raise makes %s an error: %+v", diag.Code, d)
	}
}

// The independence of an acceptance is a person's: same-model and
// other-model describe a review by an AI model, so they are
// model.invalid_acceptance at the independence of a person's record, with a
// message that says so; author and other-person resolve.
// Mutation: allowing the review values in allowedAcceptanceIndependence
// clears the errors.
// TRLC-LINKS: REQ-EMG-239
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func TestAcceptanceIndependenceIsAPersons(t *testing.T) {
	record := func(independence string) *model.AcceptanceRecord {
		return &model.AcceptanceRecord{Actor: "@jane", Date: "2026-11-01", Statement: "I accept it.", Independence: independence}
	}
	b := acceptanceTestBundle([]model.Risk{
		{ID: "RISK-SAME", Title: "s", Statement: "s", Status: "accepted", AcceptedBy: record("same-model")},
		{ID: "RISK-OTHER-MODEL", Title: "o", Statement: "o", Status: "accepted", AcceptedBy: record("other-model")},
		{ID: "RISK-AUTHOR", Title: "a", Statement: "a", Status: "accepted", AcceptedBy: record("author")},
		{ID: "RISK-PERSON", Title: "p", Statement: "p", Status: "accepted", AcceptedBy: record("other-person")},
	}, nil)
	b.Architecture.Decisions = append(b.Architecture.Decisions, decision("DEC-TIER-POC", "accepted", record("same-model")))
	invalid := behaviorDiags(b, "model.invalid_acceptance")
	want := "authoredArchitecture.risks[0].acceptedBy.independence,authoredArchitecture.risks[1].acceptedBy.independence,decisions[1].acceptedBy.independence"
	if pathList(invalid) != want {
		t.Fatalf("model.invalid_acceptance paths = %v, want %s (%+v)", pathList(invalid), want, invalid)
	}
	assertMessageHas(t, invalid[0], `"same-model"`, "review by an AI model", "author or other-person")
	assertErrorAtEveryTier(t, invalid[0])
	refs := NewAcceptanceRefs(b)
	for i, want := range []bool{false, false, true, true} {
		if got := refs.Resolves(b.Architecture.AuthoredArchitecture.Risks[i]); got != want {
			t.Fatalf("Resolves(%s) = %v, want %v", b.Architecture.AuthoredArchitecture.Risks[i].ID, got, want)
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
		"github-actions[bot]": "a bot account", "ef-implementer": "an engineering-flow agent", "ACT-AI-AGENT": "an agent or automation actor",
		"@labeth": "", "@acme/owners": "", "Jane Doe": "", "ACT-OWNER": "", "Ai Tanaka": "", "Claudette Ng": "", "": "",
	} {
		if got := ActorNotPerson(actor); got != want {
			t.Errorf("ActorNotPerson(%q) = %q, want %q", actor, got, want)
		}
	}
}

// ActorNotPerson also names an agent login written with @, @logins with a
// bot or agent word, the newer model and assistant names and o-series ids;
// a person's name that is also a model word (Devin, Kimi) passes when it is
// written as a name or a plain login, and is a model id in a compound.
// Mutation: not stripping @ before the agent-name lookup lets @ef-implementer
// through; dropping the @login word check lets @ci-bot through.
// TRLC-LINKS: REQ-EMG-240
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func TestActorNotPersonNamesAgentLoginsAndNewerModels(t *testing.T) {
	for actor, want := range map[string]string{
		"@ef-implementer": "an engineering-flow agent", "@ci-bot": "a bot or agent account", "@deploy-agent": "a bot or agent account",
		"@release-automation": "a bot or agent account", "qwen-2.5-coder": "an AI model id", "Cursor": "an AI model id",
		"devin-ai": "an AI model id", "kimi-k2": "an AI model id", "o3": "an AI model id", "o4-mini": "an AI model id",
		"coding-assistant": "an AI model id", "ACT-CI-PIPELINE": "an agent or automation actor",
		"Devin Miller": "", "@devin": "", "Kimi Laine": "", "@o365-admins": "", "@talbot": "", "Ai Tanaka": "",
	} {
		if got := ActorNotPerson(actor); got != want {
			t.Errorf("ActorNotPerson(%q) = %q, want %q", actor, got, want)
		}
	}
}

// An ACT-* actor is judged by its kind in the model and by its name: an
// actor of kind agent or system, and one named like an agent (AI Helper)
// whose ID says nothing, is acceptance.actor_not_person; kind person cannot
// clear an ID that names an agent; an ACT-* person resolves. Resolves agrees.
// Mutation: not reading the kind in NotPerson lets ACT-REVIEWER through;
// fieldDiagnostics calling ActorNotPerson instead of NotPerson reports only
// ACT-AI-OWNER.
// TRLC-LINKS: REQ-EMG-240
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func TestActorKindDecidesWhetherAnActorIsAPerson(t *testing.T) {
	record := func(actor string) *model.AcceptanceRecord {
		return &model.AcceptanceRecord{Actor: actor, Date: "2026-11-01", Statement: "I accept it.", Independence: "other-person"}
	}
	b := acceptanceTestBundle([]model.Risk{
		{ID: "RISK-AGENT", Title: "a", Statement: "a", Status: "accepted", AcceptedBy: record("ACT-REVIEWER")},
		{ID: "RISK-SYSTEM", Title: "s", Statement: "s", Status: "accepted", AcceptedBy: record("ACT-RELEASE")},
		{ID: "RISK-NAMED", Title: "n", Statement: "n", Status: "accepted", AcceptedBy: record("ACT-HELPER")},
		{ID: "RISK-CLAIMED", Title: "c", Statement: "c", Status: "accepted", AcceptedBy: record("ACT-AI-OWNER")},
		{ID: "RISK-PERSON", Title: "p", Statement: "p", Status: "accepted", AcceptedBy: record("ACT-OWNER")},
	}, nil)
	a := &b.Architecture.AuthoredArchitecture
	a.Actors = append(a.Actors,
		model.Actor{ID: "ACT-REVIEWER", Name: "Reviewer", Kind: model.ActorKindAgent},
		model.Actor{ID: "ACT-RELEASE", Name: "Release", Kind: model.ActorKindSystem},
		model.Actor{ID: "ACT-HELPER", Name: "AI Helper"},
		model.Actor{ID: "ACT-AI-OWNER", Name: "Owner", Kind: model.ActorKindPerson})
	a.Actors[0].Kind = model.ActorKindPerson
	got := behaviorDiags(b, "acceptance.actor_not_person")
	want := "authoredArchitecture.risks[0].acceptedBy.actor,authoredArchitecture.risks[1].acceptedBy.actor,authoredArchitecture.risks[2].acceptedBy.actor,authoredArchitecture.risks[3].acceptedBy.actor"
	if pathList(got) != want {
		t.Fatalf("acceptance.actor_not_person paths = %v, want %s (%+v)", pathList(got), want, got)
	}
	assertMessageHas(t, got[0], "an actor of kind agent")
	assertMessageHas(t, got[1], "an actor of kind system")
	assertMessageHas(t, got[2], `its name is "AI Helper"`)
	refs := NewAcceptanceRefs(b)
	for i, want := range []bool{false, false, false, false, true} {
		if got := refs.Resolves(a.Risks[i]); got != want {
			t.Fatalf("Resolves(%s) = %v, want %v", a.Risks[i].ID, got, want)
		}
	}
}

// The acceptance of a risk counts (Resolves) only when it can be relied on:
// a risk with acceptsFindings needs a revision; a decisionRef counts only
// when the decision has its own acceptedBy that resolves, so neither a
// decision without one nor a cycle of decisionRefs counts; and a risk with
// an owner counts only when the owner accepted it.
// Mutation: dropping the revision check resolves RISK-BLOCK; returning true
// for a set decisionRef resolves RISK-BY-BARE; dropping the owner check
// resolves RISK-NOT-OWNER.
// TRLC-LINKS: REQ-EMG-241
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, FU-GEMARA-EXPORTER
func TestRiskAcceptanceCountsOnlyWhenItCanBeReliedOn(t *testing.T) {
	byDecision := func(ref string) *model.AcceptanceRecord {
		return &model.AcceptanceRecord{Actor: "ACT-OWNER", Date: "2026-11-01", DecisionRef: ref, Statement: "I accept it.", Independence: "other-person"}
	}
	b := acceptanceTestBundle([]model.Risk{
		{ID: "RISK-BLOCK", Title: "b", Statement: "b", Status: "accepted", AcceptsFindings: []string{"pr.human_review_missing"}, AcceptedBy: byDecision("")},
		{ID: "RISK-BY-BARE", Title: "d", Statement: "d", Status: "accepted", AcceptedBy: byDecision("DEC-ACCEPT")},
		{ID: "RISK-BY-CYCLE", Title: "c", Statement: "c", Status: "accepted", AcceptedBy: byDecision("DEC-CYCLE-A")},
		{ID: "RISK-NOT-OWNER", Title: "o", Statement: "o", Status: "accepted", Owner: "@jane", AcceptedBy: byDecision("")},
		{ID: "RISK-BY-RECORDED", Title: "r", Statement: "r", Status: "accepted", Owner: "ACT-OWNER", AcceptedBy: byDecision("DEC-RECORDED")},
	}, nil)
	b.Architecture.Decisions = append(b.Architecture.Decisions,
		decision("DEC-CYCLE-A", "accepted", byDecision("DEC-CYCLE-B")),
		decision("DEC-CYCLE-B", "accepted", byDecision("DEC-CYCLE-A")),
		decision("DEC-RECORDED", "accepted", byDecision("")))
	refs := NewAcceptanceRefs(b)
	var resolving []string
	for _, r := range b.Architecture.AuthoredArchitecture.Risks {
		if refs.Resolves(r) {
			resolving = append(resolving, r.ID)
		}
	}
	if strings.Join(resolving, ",") != "RISK-BY-RECORDED" {
		t.Fatalf("Resolves = %v, want RISK-BY-RECORDED", resolving)
	}
	block := b.Architecture.AuthoredArchitecture.Risks[0]
	block.AcceptedBy.Revision = strings.Repeat("ab", 20)
	if !refs.Resolves(block) {
		t.Fatalf("a block acceptance with a revision counts: %+v", block.AcceptedBy)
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
	gpt := &model.AcceptanceRecord{Actor: "openai/gpt-5", Date: "2026-11-01", Statement: "ok", Independence: "other-person"}
	bot := &model.AcceptanceRecord{Actor: "github-actions[bot]", Date: "2026-11-01", Statement: "ok", Independence: "other-person"}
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
	if refs := NewAcceptanceRefs(b); refs.Resolves(model.Risk{AcceptedBy: gpt}) || !refs.Resolves(model.Risk{AcceptedBy: person}) {
		t.Fatalf("only the record of a person resolves: model %v, person %v", refs.Resolves(model.Risk{AcceptedBy: gpt}), refs.Resolves(model.Risk{AcceptedBy: person}))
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
	if got := strings.Join(rules.Enums["acceptanceRecord.independence"], ","); got != "author,other-person" {
		t.Errorf("enums acceptanceRecord.independence = %s", got)
	}
	assertTextHas(t, strings.Join(rules.FieldRules, "\n"), []string{"decision.acceptance_unrecorded", "acceptance.actor_not_person", "acceptsFindings", "independence (author"})
}
