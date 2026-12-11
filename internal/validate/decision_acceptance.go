// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/labeth/engineering-model-go/internal/model"
)

// allowedAcceptanceIndependence is the vocabulary of acceptedBy.independence.
var allowedAcceptanceIndependence = setOf(model.Independences)

// reviewIndependences are the independence values of a review line that
// describe a check by an AI model; they are no independence of a person's
// acceptance (REQ-EMG-239).
var reviewIndependences = setOf([]string{"same-model", "other-model"})

// fullGitSHA is a full SHA-1 or SHA-256 git object name, lowercase: an
// abbreviated one can become ambiguous, and a policy compares it exactly.
var fullGitSHA = regexp.MustCompile(`^(?:[0-9a-f]{40}|[0-9a-f]{64})$`)

// providerModel is the provider/model form of a model id, for example
// anthropic/claude-opus or openai/gpt-5; an @org/team handle is not one.
var providerModel = regexp.MustCompile(`(?i)^[a-z0-9][a-z0-9._-]*/[a-z0-9][a-z0-9._:-]*$`)

// oSeriesModel is a word that is an o-series model id (o1, o3, o4).
var oSeriesModel = regexp.MustCompile(`^o[1-9]$`)

// modelFamilies are words that name AI model families or coding assistants;
// an actor with one of them as a word is a model id, not a person.
var modelFamilies = setOf([]string{
	"claude", "opus", "sonnet", "haiku", "gpt", "chatgpt", "codex", "copilot", "gemini", "llama", "mistral", "deepseek", "grok",
	"qwen", "cursor", "windsurf", "aider", "openhands",
})

// compoundModelWords are words that name an AI model or assistant but are
// also people's names or common words (Devin, Kimi): they mark a model id
// only inside a compound written without spaces, such as devin-ai or kimi-k2,
// never in a name written with spaces or as the whole actor.
var compoundModelWords = setOf([]string{"devin", "kimi", "assistant"})

// aiAgentNameSet is aiAgentNames as a set, built once.
var aiAgentNameSet = setOf(aiAgentNames)

// idAgentWords are words that mark an ACT-* actor (its ID or name) or an
// @login as an AI agent, a bot or automation (for example ACT-AI-AGENT,
// @ci-bot); they are not checked in a person's name, since Ai is also a
// person's name.
var idAgentWords = setOf([]string{"ai", "llm", "agent", "agents", "bot", "bots", "assistant", "automation", "pipeline"})

// independenceProblem is the problem of a set independence that is not one
// of the values of a person's acceptance: a review value (same-model,
// other-model) gets its own message.
// TRLC-LINKS: REQ-EMG-231, REQ-EMG-239
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func independenceProblem(rec *model.AcceptanceRecord) *AcceptanceProblem {
	value := strings.TrimSpace(rec.Independence)
	switch {
	case value == "" || allowedAcceptanceIndependence[value]:
		return nil
	case reviewIndependences[value]:
		return &AcceptanceProblem{"independence", fmt.Sprintf("acceptedBy independence %q describes a review by an AI model, not a person's acceptance; a person who accepts is %s (record the model's check as a review)", value, strings.Join(model.Independences, " or "))}
	}
	return &AcceptanceProblem{"independence", fmt.Sprintf("acceptedBy independence %q must be one of %s", value, strings.Join(model.Independences, ", "))}
}

// revisionProblem is the problem of a set revision that is no full git SHA.
// TRLC-LINKS: REQ-EMG-231, REQ-EMG-234
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func revisionProblem(rec *model.AcceptanceRecord) *AcceptanceProblem {
	value := strings.TrimSpace(rec.Revision)
	if value == "" || fullGitSHA.MatchString(value) {
		return nil
	}
	return &AcceptanceProblem{"revision", fmt.Sprintf("acceptedBy revision %q is not a full git commit or tree SHA (40 or 64 lowercase hexadecimal digits)", value)}
}

// ActorNotPerson returns why an acceptance actor, read without a model, is
// not a person (an AI model id, a bot account or agent login, or an
// engineering-flow agent), or "" for an ACT-* actor, an @login or a name that
// names none. Words are compared case-insensitively.
// TRLC-LINKS: REQ-EMG-233, REQ-EMG-240
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func ActorNotPerson(actor string) string {
	actor = strings.TrimSpace(actor)
	lower := strings.ToLower(actor)
	login := strings.TrimPrefix(lower, "@")
	switch {
	case actor == "":
		return ""
	case strings.HasSuffix(lower, "[bot]"):
		return "a bot account"
	case aiAgentNameSet[login]:
		return "an engineering-flow agent"
	case !strings.HasPrefix(actor, "@") && providerModel.MatchString(actor):
		return "a provider/model id"
	}
	return modelWordReason(actor)
}

// modelWordReason returns why the words of an actor name an AI model, an
// agent or a bot, or "".
// TRLC-LINKS: REQ-EMG-233, REQ-EMG-240
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func modelWordReason(actor string) string {
	words := strings.FieldsFunc(strings.ToLower(actor), notAlphanumeric)
	if hasModelWord(words) || (isCompound(actor, words) && hasCompoundModelWord(words)) {
		return "an AI model id"
	}
	if !hasAgentWord(words) {
		return ""
	}
	return agentFormReason(actor)
}

// agentFormReason is the reason of an actor with an agent word: an ACT-*
// actor ID or an @login names an agent; a name with one is a person's
// (Ai Tanaka).
// TRLC-LINKS: REQ-EMG-233, REQ-EMG-240
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func agentFormReason(actor string) string {
	switch {
	case strings.HasPrefix(actor, "ACT-"):
		return "an agent or automation actor"
	case strings.HasPrefix(actor, "@"):
		return "a bot or agent account"
	}
	return ""
}

// isCompound reports whether an actor of several words is written without
// spaces, as an id or login is (devin-ai), not as a person's name.
// TRLC-LINKS: REQ-EMG-240
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func isCompound(actor string, words []string) bool {
	return len(words) > 1 && !strings.ContainsFunc(actor, unicode.IsSpace)
}

// hasModelWord reports whether one of the words names an AI model family or
// coding assistant, a gpt* model or an o-series model.
// TRLC-LINKS: REQ-EMG-233, REQ-EMG-240
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func hasModelWord(words []string) bool {
	for _, word := range words {
		if modelFamilies[word] || strings.HasPrefix(word, "gpt") || oSeriesModel.MatchString(word) {
			return true
		}
	}
	return false
}

// hasCompoundModelWord reports whether one of the words is a model word that
// is also a person's name or a common word (compoundModelWords).
// TRLC-LINKS: REQ-EMG-240
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func hasCompoundModelWord(words []string) bool {
	for _, word := range words {
		if compoundModelWords[word] {
			return true
		}
	}
	return false
}

// hasAgentWord reports whether one of the words marks an AI agent, a bot or
// automation.
// TRLC-LINKS: REQ-EMG-233, REQ-EMG-240
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func hasAgentWord(words []string) bool {
	for _, word := range words {
		if idAgentWords[word] {
			return true
		}
	}
	return false
}

// notAlphanumeric reports whether a rune separates the words of an actor.
// TRLC-LINKS: REQ-EMG-233
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func notAlphanumeric(r rune) bool {
	return !unicode.IsLetter(r) && !unicode.IsDigit(r)
}

// acceptanceExpected reports whether a decision is one whose acceptance must
// be recorded: an accepted DEC-TIER-* or DEC-INFO-CLASS decision.
// TRLC-LINKS: REQ-EMG-232
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func acceptanceExpected(d model.Decision) bool {
	id := strings.TrimSpace(d.ID)
	scoped := strings.HasPrefix(id, "DEC-TIER-") || id == "DEC-INFO-CLASS" || strings.HasPrefix(id, "DEC-INFO-CLASS-")
	return scoped && strings.EqualFold(strings.TrimSpace(d.Status), "accepted")
}

// decisionAcceptanceDiagnostics checks the acceptance records of decisions:
//
//   - decision.acceptance_unrecorded (an error, the severity of the rule) at
//     acceptedBy of an accepted DEC-TIER-* or DEC-INFO-CLASS decision whose
//     acceptedBy is missing or lacks actor, date, statement or decisionRef, or
//     independence. Its rule was at warn in v0.13 and v0.14 (ADR-EMG-095,
//     ADR-EMG-261) and at enforce-new in v0.15, and is enforced from v0.16, as
//     is acceptance.independence_missing: an error at every tier that no POA&M
//     defers entry defers.
//   - model.invalid_acceptance and acceptance.actor_not_person (errors) at
//     the fields of the acceptedBy of any decision, as for risks.
//
// TRLC-LINKS: REQ-EMG-232, REQ-EMG-233
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, CTRL-TRACEABILITY-COVERAGE
func decisionAcceptanceDiagnostics(refs AcceptanceRefs, ai aiDecides, decisions []model.Decision) []Diagnostic {
	var diags []Diagnostic
	for i, d := range decisions {
		path := indexedPath("decisions", i) + ".acceptedBy"
		if missing := AcceptanceIncomplete(d.AcceptedBy); acceptanceExpected(d) && len(missing) > 0 {
			diags = append(diags, Diagnostic{Code: "decision.acceptance_unrecorded", Severity: SeverityError, Path: path,
				Message: fmt.Sprintf("decision %s is accepted without a record of who accepted it; add acceptedBy with %s (%s)", strings.TrimSpace(d.ID), strings.Join(missing, ", "), acceptanceFieldHelp)})
		}
		diags = append(diags, refs.decisionFieldDiagnostics(path, ai, d)...)
	}
	return diags
}

// decisionFieldDiagnostics checks the fields of a decision's acceptedBy: as
// for risks, except that under the AI decides option the acceptance of an AI
// agent counts (ADR-EMG-301) and is listed for audit instead of being
// acceptance.actor_not_person, with same-model or other-model as its
// independence.
// TRLC-LINKS: REQ-EMG-232, REQ-EMG-233, REQ-EMG-301, REQ-EMG-302, REQ-EMG-303
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, CTRL-TRACEABILITY-COVERAGE
func (r AcceptanceRefs) decisionFieldDiagnostics(path string, ai aiDecides, d model.Decision) []Diagnostic {
	verdict, why := ai.decisionVerdict(r, d)
	counts := verdict == aiAllowed || verdict == aiWhileOn
	var diags []Diagnostic
	for _, p := range r.Problems(d.AcceptedBy) {
		if !counts || p.Field != "independence" {
			diags = append(diags, invalidAcceptance(path, p))
		}
	}
	if counts {
		return append(diags, ai.aiDecisionDiagnostics(path, d, verdict)...)
	}
	return append(diags, r.notPersonDiagnostics(path, d.AcceptedBy, why)...)
}
