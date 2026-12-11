// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/labeth/engineering-model-go/internal/model"
)

// The AI decides option (ADR-EMG-301): the accepted tier decision that
// lifecycle.tierDecision names may hold the labelled lines
//
//	AI decides: yes | no
//	AI decides risk: RISK-<ID>
//
// With AI decides: yes and the named risk accepted by a person (a complete,
// resolving acceptedBy), an AI agent may accept a decision and approve a
// requirement. Each such record is listed for a person to audit
// (acceptance.ai_decided). A risk, a threat scenario, a tier or information
// class decision and a decision that sets the option are never accepted by
// an AI agent. The option has three states: on; turned off, an explicit AI
// decides: no line, under which the records an AI agent dated on or before
// the acceptance of the tier decision still count; and never on (no AI
// decides line, another value, or yes without a risk a person accepted),
// under which no record of an AI agent counts.

// AIDecidesRole is the acceptedBy.role of an acceptance an AI agent recorded
// under the AI decides option.
const AIDecidesRole = "ai-decides"

// aiDecidesLine is a labelled AI decides: or AI decides risk: line.
var aiDecidesLine = regexp.MustCompile(`(?im)^[ \t]*AI decides([ \t]+risk)?[ \t]*:[ \t]*(.*?)[ \t]*$`)

// aiApprovedLine is the AI approved: line of a requirement's notes, naming
// the agent and the date of its approval.
var aiApprovedLine = regexp.MustCompile(`(?im)^[ \t]*AI approved[ \t]*:[ \t]*(.*?)[ \t]*$`)

// calendarDate finds a YYYY-MM-DD date in a text.
var calendarDate = regexp.MustCompile(`\b\d{4}-\d{2}-\d{2}\b`)

// aiAgentWords are the words of an ACT-* actor or its name that mark an AI
// agent; bot, automation and pipeline mark automation, which never decides.
var aiAgentWords = setOf([]string{"ai", "llm", "agent", "agents", "assistant"})

// aiDecides is the state of the option in a model: on, turned off (an
// explicit AI decides: no line), the risk it names, why it is not on, and the
// acceptance date of the tier decision (records an AI agent dated after it
// do not count once the option is turned off; none counts when it was never
// on).
type aiDecides struct {
	on, requested, turnedOff bool
	risk, reason             string
	since                    time.Time
}

// readAIDecides reads the option from the accepted tier decision that
// lifecycle.tierDecision names.
// TRLC-LINKS: REQ-EMG-301
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func readAIDecides(b model.Bundle, refs AcceptanceRefs) aiDecides {
	dec := namedTierDecision(b)
	if dec == nil {
		return aiDecides{reason: "the model has no accepted tier decision (lifecycle.tierDecision)"}
	}
	state := aiDecides{since: acceptanceDate(dec.AcceptedBy)}
	value, risk := aiDecidesLabels(dec.Decision)
	word, id := firstWord(value), strings.TrimSpace(dec.ID)
	state.requested, state.risk = strings.EqualFold(word, "yes"), risk
	if !state.requested {
		state.turnedOff = strings.EqualFold(word, "no")
		state.reason = fmt.Sprintf("tier decision %s has no AI decides: yes line", id)
		if state.turnedOff {
			state.reason = fmt.Sprintf("tier decision %s says AI decides: no", id)
		}
		return state
	}
	state.reason = aiDecidesRiskProblem(b, refs, risk)
	state.on = state.reason == ""
	return state
}

// namedTierDecision is the accepted decision lifecycle.tierDecision names, or nil.
// TRLC-LINKS: REQ-EMG-301
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func namedTierDecision(b model.Bundle) *model.Decision {
	l := b.Manifest.Lifecycle
	if l == nil || blank(l.TierDecision) {
		return nil
	}
	dec := findDecision(b.Architecture.Decisions, strings.TrimSpace(l.TierDecision))
	if dec == nil || !strings.EqualFold(strings.TrimSpace(dec.Status), "accepted") {
		return nil
	}
	return dec
}

// aiDecidesLabels returns the values of the first AI decides: and AI decides
// risk: lines of a decision text.
// TRLC-LINKS: REQ-EMG-301
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func aiDecidesLabels(text string) (value, risk string) {
	var seenValue, seenRisk bool
	for _, m := range aiDecidesLine.FindAllStringSubmatch(text, -1) {
		switch {
		case m[1] == "" && !seenValue:
			value, seenValue = m[2], true
		case m[1] != "" && !seenRisk:
			risk, seenRisk = m[2], true
		}
	}
	return value, firstWord(risk)
}

// aiDecidesRiskProblem says why the risk an AI decides: yes line names does
// not turn the option on, or "": the model has it, it is recorded accepted
// and its acceptance resolves to a person.
// TRLC-LINKS: REQ-EMG-301
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func aiDecidesRiskProblem(b model.Bundle, refs AcceptanceRefs, id string) string {
	if id == "" {
		return "the tier decision has AI decides: yes without an AI decides risk: RISK-<ID> line"
	}
	for _, r := range b.Architecture.AuthoredArchitecture.Risks {
		if strings.TrimSpace(r.ID) != id {
			continue
		}
		if !riskRecordedAccepted(r) || !refs.Resolves(r) {
			return fmt.Sprintf("AI decides risk %s is not accepted by a person (status accepted and a complete acceptedBy of a person)", id)
		}
		return ""
	}
	return fmt.Sprintf("AI decides risk %s is no risk of the model", id)
}

// firstWord is the first field of a value, or "".
// TRLC-LINKS: REQ-EMG-301
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func firstWord(value string) string {
	if fields := strings.Fields(value); len(fields) > 0 {
		return fields[0]
	}
	return ""
}

// acceptanceDate is the date of an acceptance record, or the zero time.
// TRLC-LINKS: REQ-EMG-303
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func acceptanceDate(rec *model.AcceptanceRecord) time.Time {
	if rec == nil {
		return time.Time{}
	}
	return parseDate(rec.Date)
}

// parseDate reads a YYYY-MM-DD date, or returns the zero time.
// TRLC-LINKS: REQ-EMG-303
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func parseDate(value string) time.Time {
	t, err := time.Parse(time.DateOnly, strings.TrimSpace(value))
	if err != nil {
		return time.Time{}
	}
	return t
}

// madeWhileOn reports whether a record of an AI agent dated date counts
// while the option is off: the tier decision turned it off with an explicit
// AI decides: no line, and the record is dated on or before the acceptance
// date of that tier decision (an undated tier acceptance bounds nothing: every
// dated record is after the zero time). A model that never turned the option
// on has no such record.
// TRLC-LINKS: REQ-EMG-303
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (s aiDecides) madeWhileOn(date time.Time) bool {
	return s.turnedOff && !date.IsZero() && !date.After(s.since)
}

// refusal says why a record of an AI agent does not count while the option
// is not on.
// TRLC-LINKS: REQ-EMG-301, REQ-EMG-303
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (s aiDecides) refusal() string {
	if s.turnedOff {
		return "AI decides is off (" + s.reason + ") and the record is not dated on or before the acceptance of the tier decision"
	}
	return "AI decides is off (" + s.reason + ")"
}

// IsAIActor reports whether an acceptance actor is an AI agent: an AI model
// id, a provider/model id, an engineering-flow agent, an ACT-* actor of kind
// agent, or an ACT-* actor whose ID or name has an AI or agent word. A bot
// account and an actor of kind system are automation, not an AI agent.
// TRLC-LINKS: REQ-EMG-301
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (r AcceptanceRefs) IsAIActor(actor string) bool {
	actor = strings.TrimSpace(actor)
	if aiNotPersonKinds[ActorNotPerson(actor)] {
		return true
	}
	return strings.HasPrefix(actor, "ACT-") && r.isAIModelActor(actor)
}

// aiNotPersonKinds are the ActorNotPerson answers that name an AI agent.
var aiNotPersonKinds = setOf([]string{"an AI model id", "a provider/model id", "an engineering-flow agent"})

// isAIModelActor reports whether an ACT-* actor is an AI agent: of kind
// agent when the model gives its kind, otherwise when its ID or name has an
// AI or agent word.
// TRLC-LINKS: REQ-EMG-301
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (r AcceptanceRefs) isAIModelActor(id string) bool {
	a, ok := r.actors[id]
	if !ok {
		return hasAIAgentWord(id)
	}
	if kind := strings.TrimSpace(a.Kind); kind != "" {
		return kind == model.ActorKindAgent
	}
	return hasAIAgentWord(id) || hasAIAgentName(a.Name)
}

// hasAIAgentName reports whether an actor name has an AI agent word or a
// model word.
// TRLC-LINKS: REQ-EMG-301
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func hasAIAgentName(name string) bool {
	return hasAIAgentWord(name) || hasModelWord(words(name))
}

// hasAIAgentWord reports whether a text has an AI agent word.
// TRLC-LINKS: REQ-EMG-301
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func hasAIAgentWord(text string) bool {
	for _, w := range words(text) {
		if aiAgentWords[w] {
			return true
		}
	}
	return false
}

// words are the lowercase alphanumeric words of a text.
// TRLC-LINKS: REQ-EMG-301
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func words(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), notAlphanumeric)
}

// aiExcluded says why a decision is never accepted by an AI agent, or "": a
// tier or information class decision, or a decision whose text sets the AI
// decides option.
// TRLC-LINKS: REQ-EMG-302
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func aiExcluded(d model.Decision) string {
	id := strings.TrimSpace(d.ID)
	switch {
	case strings.HasPrefix(id, "DEC-TIER-"), id == "DEC-INFO-CLASS", strings.HasPrefix(id, "DEC-INFO-CLASS-"):
		return fmt.Sprintf("%s is a tier or information class decision, which only a person accepts", id)
	case aiDecidesLine.MatchString(d.Decision):
		return fmt.Sprintf("%s sets the AI decides option, which only a person accepts", id)
	}
	return ""
}

// aiVerdict is how an acceptance record of an AI agent counts.
type aiVerdict int

const (
	aiNotAI   aiVerdict = iota // the actor is no AI agent: the person rules apply
	aiAllowed                  // the option is on: acceptance.ai_decided
	aiWhileOn                  // made while the option was on: acceptance.ai_decided_while_off
	aiRefused                  // never counts: acceptance.actor_not_person
)

// decisionVerdict says how the acceptance of a decision by an AI agent
// counts, and why it does not when refused.
// TRLC-LINKS: REQ-EMG-301, REQ-EMG-302, REQ-EMG-303
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (s aiDecides) decisionVerdict(refs AcceptanceRefs, d model.Decision) (aiVerdict, string) {
	rec := d.AcceptedBy
	if rec == nil || !refs.IsAIActor(rec.Actor) {
		return aiNotAI, ""
	}
	if why := aiExcluded(d); why != "" {
		return aiRefused, why + ", even with AI decides on"
	}
	if strings.TrimSpace(rec.Role) != AIDecidesRole {
		if !s.on && !s.turnedOff {
			return aiRefused, s.refusal()
		}
		return aiRefused, "an acceptance an AI agent records under AI decides has role " + AIDecidesRole
	}
	return s.verdictAt(parseDate(rec.Date))
}

// verdictAt is the verdict of a record of an AI agent dated date: allowed
// while the option is on, counted with a warning when dated on or before the
// acceptance of a tier decision that turned it off, refused otherwise.
// TRLC-LINKS: REQ-EMG-301, REQ-EMG-303
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (s aiDecides) verdictAt(date time.Time) (aiVerdict, string) {
	switch {
	case s.on:
		return aiAllowed, ""
	case s.madeWhileOn(date):
		return aiWhileOn, ""
	}
	return aiRefused, s.refusal()
}

// aiDecisionDiagnostics reports the acceptance of a decision by an AI agent
// that counts: acceptance.ai_decided (warning) while the option is on,
// acceptance.ai_decided_while_off (warning) for one made while it was on,
// and model.invalid_acceptance at an independence that is no review value.
// TRLC-LINKS: REQ-EMG-301, REQ-EMG-303
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, CTRL-TRACEABILITY-COVERAGE
func (s aiDecides) aiDecisionDiagnostics(path string, d model.Decision, verdict aiVerdict) []Diagnostic {
	rec, id := d.AcceptedBy, strings.TrimSpace(d.ID)
	var diags []Diagnostic
	if value := strings.TrimSpace(rec.Independence); value != "" && !reviewIndependences[value] {
		diags = append(diags, Diagnostic{Code: "model.invalid_acceptance", Severity: SeverityError, Path: path + ".independence",
			Message: fmt.Sprintf("acceptedBy independence %q is not a value of an AI agent's acceptance; an acceptance an AI agent records under AI decides is same-model or other-model", value)})
	}
	who := fmt.Sprintf("decision %s was accepted by the AI agent %s on %s", id, strings.TrimSpace(rec.Actor), strings.TrimSpace(rec.Date))
	return append(diags, s.auditDiagnostic(path+".actor", who, verdict))
}

// auditDiagnostic is the warning that lists one record of an AI agent for a
// person to audit.
// TRLC-LINKS: REQ-EMG-301, REQ-EMG-303, REQ-EMG-304
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, CTRL-TRACEABILITY-COVERAGE
func (s aiDecides) auditDiagnostic(path, who string, verdict aiVerdict) Diagnostic {
	if verdict == aiWhileOn {
		return Diagnostic{Code: "acceptance.ai_decided_while_off", Severity: SeverityWarning, Path: path,
			Message: who + " while AI decides was on; AI decides is now off (" + s.reason + "): a person reviews it and records their own acceptance or approval"}
	}
	return Diagnostic{Code: "acceptance.ai_decided", Severity: SeverityWarning, Path: path,
		Message: who + " under AI decides (" + s.risk + "): a person audits it"}
}

// aiRequirementDiagnostics reports a requirement whose notes have an AI
// approved: line: acceptance.ai_decided while the option is on,
// acceptance.ai_decided_while_off for an approval made while it was on, and
// lifecycle.requirement_unapproved for an approved requirement whose AI
// approval does not count.
// TRLC-LINKS: REQ-EMG-304
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (s aiDecides) aiRequirementDiagnostics(path string, r model.Requirement) []Diagnostic {
	m := aiApprovedLine.FindStringSubmatch(r.Notes)
	if m == nil {
		return nil
	}
	value := strings.TrimSpace(m[1])
	verdict, why := s.verdictAt(parseDate(calendarDate.FindString(value)))
	who := fmt.Sprintf("requirement %s was approved by an AI agent (AI approved: %s)", strings.TrimSpace(r.ID), value)
	if verdict != aiRefused {
		return []Diagnostic{s.auditDiagnostic(path+".notes", who, verdict)}
	}
	status := strings.ToLower(strings.TrimSpace(r.Status))
	if status == "" || status == "draft" || status == "proposed" {
		return nil
	}
	return []Diagnostic{{Code: "lifecycle.requirement_unapproved", Severity: SeverityWarning, Path: path + ".status",
		Message: fmt.Sprintf("%s, which does not count: %s; a person approves it, or set status proposed", who, why)}}
}
