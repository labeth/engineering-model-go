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

// fullGitSHA is a full SHA-1 or SHA-256 git object name, lowercase: an
// abbreviated one can become ambiguous, and a policy compares it exactly.
var fullGitSHA = regexp.MustCompile(`^(?:[0-9a-f]{40}|[0-9a-f]{64})$`)

// providerModel is the provider/model form of a model id, for example
// anthropic/claude-opus or openai/gpt-5; an @org/team handle is not one.
var providerModel = regexp.MustCompile(`(?i)^[a-z0-9][a-z0-9._-]*/[a-z0-9][a-z0-9._:-]*$`)

// modelFamilies are words that name AI model families or coding assistants;
// an actor with one of them as a word is a model id, not a person.
var modelFamilies = setOf([]string{
	"claude", "opus", "sonnet", "haiku", "gpt", "chatgpt", "codex", "copilot", "gemini", "llama", "mistral", "deepseek", "grok",
})

// idAgentWords are words that mark an ACT-* actor ID as an AI agent (for
// example ACT-AI-AGENT); they are checked only in ID form, since Ai is also a
// person's name.
var idAgentWords = setOf([]string{"ai", "llm", "agent", "bot"})

// independenceProblem is the problem of a set independence that is not one
// of the values.
// TRLC-LINKS: REQ-EMG-231
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func independenceProblem(rec *model.AcceptanceRecord) *AcceptanceProblem {
	value := strings.TrimSpace(rec.Independence)
	if value == "" || allowedAcceptanceIndependence[value] {
		return nil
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

// ActorNotPerson returns why an acceptance actor is not a person (an AI
// model id, a bot account or an engineering-flow agent), or "" for an ACT-*
// actor, an @login or a name. Words are compared case-insensitively.
// TRLC-LINKS: REQ-EMG-233
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func ActorNotPerson(actor string) string {
	actor = strings.TrimSpace(actor)
	lower := strings.ToLower(actor)
	switch {
	case actor == "":
		return ""
	case strings.HasSuffix(lower, "[bot]"):
		return "a bot account"
	case setOf(aiAgentNames)[lower]:
		return "an engineering-flow agent"
	case !strings.HasPrefix(actor, "@") && providerModel.MatchString(actor):
		return "a provider/model id"
	}
	return modelWordReason(actor)
}

// modelWordReason returns why the words of an actor name an AI model or
// agent, or "".
// TRLC-LINKS: REQ-EMG-233
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func modelWordReason(actor string) string {
	isID := strings.HasPrefix(actor, "ACT-")
	for _, word := range strings.FieldsFunc(strings.ToLower(actor), notAlphanumeric) {
		if modelFamilies[word] || strings.HasPrefix(word, "gpt") {
			return "an AI model id"
		}
		if isID && idAgentWords[word] {
			return "an AI agent actor"
		}
	}
	return ""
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
//   - decision.acceptance_unrecorded (warning) at acceptedBy of an accepted
//     DEC-TIER-* or DEC-INFO-CLASS decision whose acceptedBy is missing or
//     lacks actor, date, statement or decisionRef, or independence. It is a
//     warning while its rule is at warn in the rollout table (v0.13,
//     ADR-EMG-095); lifecycle.raise raises it to an error today.
//   - model.invalid_acceptance and acceptance.actor_not_person (errors) at
//     the fields of the acceptedBy of any decision, as for risks.
//
// TRLC-LINKS: REQ-EMG-232, REQ-EMG-233
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, CTRL-TRACEABILITY-COVERAGE
func decisionAcceptanceDiagnostics(refs AcceptanceRefs, decisions []model.Decision) []Diagnostic {
	var diags []Diagnostic
	for i, d := range decisions {
		path := indexedPath("decisions", i) + ".acceptedBy"
		if missing := AcceptanceMissing(d.AcceptedBy); acceptanceExpected(d) && len(missing) > 0 {
			diags = append(diags, Diagnostic{Code: "decision.acceptance_unrecorded", Severity: SeverityWarning, Path: path,
				Message: fmt.Sprintf("decision %s is accepted without a record of who accepted it; add acceptedBy with %s (%s)", strings.TrimSpace(d.ID), strings.Join(missing, ", "), acceptanceFieldHelp)})
		}
		diags = append(diags, refs.fieldDiagnostics(path, d.AcceptedBy)...)
	}
	return diags
}
