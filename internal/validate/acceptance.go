// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

import (
	"fmt"
	"strings"
	"time"

	"github.com/labeth/engineering-model-go/internal/model"
)

// riskRecordedAccepted reports whether a risk is recorded as accepted: status
// accepted or response accept.
// TRLC-LINKS: REQ-EMG-085
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, FU-GEMARA-EXPORTER
func riskRecordedAccepted(r model.Risk) bool {
	return strings.EqualFold(strings.TrimSpace(r.Status), "accepted") || strings.EqualFold(strings.TrimSpace(r.Response), "accept")
}

// AcceptanceMissing returns the parts an acceptance record lacks: actor,
// date, statement or decisionRef, and independence. It is empty for a
// complete record.
// TRLC-LINKS: REQ-EMG-085, REQ-EMG-231
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, FU-GEMARA-EXPORTER
func AcceptanceMissing(rec *model.AcceptanceRecord) []string {
	if rec == nil {
		return []string{"actor", "date", "statement or decisionRef", "independence"}
	}
	var missing []string
	for _, part := range []struct {
		name  string
		blank bool
	}{
		{"actor", blank(rec.Actor)},
		{"date", blank(rec.Date)},
		{"statement or decisionRef", blank(rec.Statement) && blank(rec.DecisionRef)},
		{"independence", blank(rec.Independence)},
	} {
		if part.blank {
			missing = append(missing, part.name)
		}
	}
	return missing
}

// blank reports whether a value is empty after trimming.
// TRLC-LINKS: REQ-EMG-231
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func blank(value string) bool {
	return strings.TrimSpace(value) == ""
}

// AcceptanceRefs resolves the references of acceptance records against one
// model: its actors and its decisions with their status. Validation and the
// Gemara policy share it, so a record the policy lists as accepted is one
// validation accepts.
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, FU-GEMARA-EXPORTER
type AcceptanceRefs struct {
	actors    map[string]bool
	decisions map[string]string // decision ID to lowercased status
}

// AcceptanceProblem is one acceptedBy field that does not resolve.
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
type AcceptanceProblem struct {
	Field   string // actor, date, decisionRef, independence or revision
	Message string
}

// NewAcceptanceRefs collects the actors and decisions of a bundle.
// TRLC-LINKS: REQ-EMG-085
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, FU-GEMARA-EXPORTER
func NewAcceptanceRefs(b model.Bundle) AcceptanceRefs {
	refs := AcceptanceRefs{actors: map[string]bool{}, decisions: map[string]string{}}
	for _, a := range b.Architecture.AuthoredArchitecture.Actors {
		refs.actors[strings.TrimSpace(a.ID)] = true
	}
	for _, d := range b.Architecture.Decisions {
		refs.decisions[strings.TrimSpace(d.ID)] = strings.ToLower(strings.TrimSpace(d.Status))
	}
	return refs
}

// Problems returns the fields of a record that are set but do not resolve:
// an ACT-* actor that is no actor of the model, a date that is no calendar
// date in YYYY-MM-DD, a decisionRef that is no decision or a decision whose
// status is not accepted, an independence that is not one of the values and
// a revision that is no full git SHA.
// TRLC-LINKS: REQ-EMG-085, REQ-EMG-231
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, FU-GEMARA-EXPORTER
func (r AcceptanceRefs) Problems(rec *model.AcceptanceRecord) []AcceptanceProblem {
	if rec == nil {
		return nil
	}
	var out []AcceptanceProblem
	for _, p := range []*AcceptanceProblem{r.actorProblem(rec), dateProblem(rec), r.decisionProblem(rec), independenceProblem(rec), revisionProblem(rec)} {
		if p != nil {
			out = append(out, *p)
		}
	}
	return out
}

// actorProblem is the problem of a set ACT-* actor that is no actor of the
// model. An actor in another form is a person's @login or name, which the
// model does not list (acceptance.actor_not_person checks it is no AI model).
// TRLC-LINKS: REQ-EMG-085, REQ-EMG-230
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, FU-GEMARA-EXPORTER
func (r AcceptanceRefs) actorProblem(rec *model.AcceptanceRecord) *AcceptanceProblem {
	if actor := strings.TrimSpace(rec.Actor); strings.HasPrefix(actor, "ACT-") && !r.actors[actor] {
		return &AcceptanceProblem{"actor", fmt.Sprintf("acceptedBy actor %q is not an actor; name an ACT-* actor of the model, or the person by @login or name", actor)}
	}
	return nil
}

// dateProblem is the problem of a set date that is no YYYY-MM-DD calendar date.
// TRLC-LINKS: REQ-EMG-085
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, FU-GEMARA-EXPORTER
func dateProblem(rec *model.AcceptanceRecord) *AcceptanceProblem {
	date := strings.TrimSpace(rec.Date)
	if date == "" {
		return nil
	}
	if _, err := time.Parse(time.DateOnly, date); err != nil {
		return &AcceptanceProblem{"date", fmt.Sprintf("acceptedBy date %q is not a YYYY-MM-DD calendar date", date)}
	}
	return nil
}

// decisionProblem is the problem of a set decisionRef that is no decision or a decision not accepted.
// TRLC-LINKS: REQ-EMG-085
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, FU-GEMARA-EXPORTER
func (r AcceptanceRefs) decisionProblem(rec *model.AcceptanceRecord) *AcceptanceProblem {
	ref := strings.TrimSpace(rec.DecisionRef)
	if ref == "" {
		return nil
	}
	status, ok := r.decisions[ref]
	switch {
	case !ok:
		return &AcceptanceProblem{"decisionRef", fmt.Sprintf("acceptedBy decisionRef %q is not a decision", ref)}
	case status != "accepted":
		return &AcceptanceProblem{"decisionRef", fmt.Sprintf("acceptedBy decisionRef %q is a decision with status %q, not accepted", ref, status)}
	}
	return nil
}

// Resolves reports whether a record is complete, every field resolves and
// its actor is a person: the condition for listing a risk as accepted.
// TRLC-LINKS: REQ-EMG-085, REQ-EMG-233
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, FU-GEMARA-EXPORTER
func (r AcceptanceRefs) Resolves(rec *model.AcceptanceRecord) bool {
	return len(AcceptanceMissing(rec)) == 0 && len(r.Problems(rec)) == 0 && ActorNotPerson(rec.Actor) == ""
}

// acceptanceDiagnostics reports accepted risks and threat scenarios without an
// owner acceptance record:
//
//   - risk.acceptance_unrecorded (error) at acceptedBy of a risk with status
//     accepted or response accept, or a threat scenario with status accepted,
//     whose acceptedBy is missing or lacks actor, date, statement and
//     decisionRef, or independence.
//   - model.invalid_acceptance (error) at an acceptedBy ACT-* actor that is
//     no actor, a date that is not a YYYY-MM-DD calendar date, a decisionRef
//     that is no decision or a decision that is not accepted, an independence
//     that is no value and a revision that is no full git SHA.
//   - risk.acceptance_not_owner (warning) at the acceptedBy actor of a risk
//     with an owner when the actor is another actor than the owner.
//   - risk.accept_while_open (warning) at the status of a risk with response
//     accept and status open.
//   - risk.acceptance_by_decision_only (warning) at acceptedBy.statement of a
//     risk or threat scenario whose record has a decisionRef but no
//     statement: the owner's own words belong on the risk (REQ-EMG-116).
//   - acceptance.actor_not_person (error) at an acceptedBy actor that names
//     an AI model, a bot or an agent (REQ-EMG-233).
//   - risk.acceptance_unrecorded also names revision for an accepted risk
//     with acceptsFindings whose record has no revision (REQ-EMG-234).
//
// The acceptance records of decisions are checked by
// decisionAcceptanceDiagnostics (REQ-EMG-232).
//
// Imported alias::ID records belong to their own model and are skipped; the
// schema rejects :: in authored risk and threat scenario IDs, so only
// composition enrichment produces them.
// TRLC-LINKS: REQ-EMG-085, REQ-EMG-116, REQ-EMG-232, REQ-EMG-233, REQ-EMG-234
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, CTRL-TRACEABILITY-COVERAGE
func acceptanceDiagnostics(b model.Bundle) []Diagnostic {
	a := b.Architecture.AuthoredArchitecture
	refs := NewAcceptanceRefs(b)
	var diags []Diagnostic
	for i, r := range a.Risks {
		if !isImported(strings.TrimSpace(r.ID)) {
			diags = append(diags, riskAcceptanceDiagnostics(refs, indexedPath("authoredArchitecture.risks", i), r)...)
		}
	}
	diags = append(diags, threatAcceptanceDiagnostics(refs, a.ThreatScenarios)...)
	return append(diags, decisionAcceptanceDiagnostics(refs, b.Architecture.Decisions)...)
}

// threatAcceptanceDiagnostics checks the acceptance record of each local threat scenario.
// TRLC-LINKS: REQ-EMG-085, REQ-EMG-116
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, CTRL-TRACEABILITY-COVERAGE
func threatAcceptanceDiagnostics(refs AcceptanceRefs, scenarios []model.ThreatScenario) []Diagnostic {
	var diags []Diagnostic
	for i, ts := range scenarios {
		id := strings.TrimSpace(ts.ID)
		if isImported(id) {
			continue
		}
		record := acceptedRecord{kind: "threat scenario", id: id, path: indexedPath("authoredArchitecture.threatScenarios", i), accepted: strings.EqualFold(strings.TrimSpace(ts.Status), "accepted"), rec: ts.AcceptedBy}
		diags = append(diags, refs.recordDiagnostics(record)...)
	}
	return diags
}

// acceptedRecord is a risk or threat scenario with its acceptance record;
// needsRevision marks a record that accepts blocking findings.
type acceptedRecord struct {
	kind, id, path string
	accepted       bool
	needsRevision  bool
	rec            *model.AcceptanceRecord
}

// missing is the parts the acceptance record lacks, revision included when
// the record accepts blocking findings.
// TRLC-LINKS: REQ-EMG-085, REQ-EMG-231, REQ-EMG-234
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (a acceptedRecord) missing() []string {
	missing := AcceptanceMissing(a.rec)
	if a.needsRevision && (a.rec == nil || blank(a.rec.Revision)) {
		missing = append(missing, "revision")
	}
	return missing
}

// riskAcceptanceDiagnostics checks the acceptance record of one local risk, its
// owner and the open risk that is to be accepted.
// TRLC-LINKS: REQ-EMG-085, REQ-EMG-116
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, CTRL-TRACEABILITY-COVERAGE
func riskAcceptanceDiagnostics(refs AcceptanceRefs, path string, r model.Risk) []Diagnostic {
	id := strings.TrimSpace(r.ID)
	diags := refs.recordDiagnostics(acceptedRecord{kind: "risk", id: id, path: path, accepted: riskRecordedAccepted(r), needsRevision: len(r.AcceptsFindings) > 0, rec: r.AcceptedBy})
	if owner := strings.TrimSpace(r.Owner); owner != "" && r.AcceptedBy != nil {
		if actor := strings.TrimSpace(r.AcceptedBy.Actor); actor != "" && actor != owner {
			diags = append(diags, Diagnostic{
				Code: "risk.acceptance_not_owner", Severity: SeverityWarning,
				Message: fmt.Sprintf("risk %s was accepted by %s, but its owner is %s; record the owner's acceptance, or make the accepting actor the owner", id, actor, owner),
				Path:    path + ".acceptedBy.actor",
			})
		}
	}
	if strings.EqualFold(strings.TrimSpace(r.Response), "accept") && strings.EqualFold(strings.TrimSpace(r.Status), "open") {
		diags = append(diags, Diagnostic{
			Code: "risk.accept_while_open", Severity: SeverityWarning,
			Message: fmt.Sprintf("risk %s has response accept but status open; set status accepted once the owner has accepted it, or the response it is waiting for", id),
			Path:    path + ".status",
		})
	}
	return diags
}

// recordDiagnostics reports an accepted record without a complete acceptance
// record, the fields of its acceptance record that do not resolve and an
// acceptance by decision alone.
// TRLC-LINKS: REQ-EMG-085, REQ-EMG-116, REQ-EMG-231, REQ-EMG-233, REQ-EMG-234
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, CTRL-TRACEABILITY-COVERAGE
func (r AcceptanceRefs) recordDiagnostics(a acceptedRecord) []Diagnostic {
	var diags []Diagnostic
	if missing := a.missing(); a.accepted && len(missing) > 0 {
		diags = append(diags, Diagnostic{
			Code: "risk.acceptance_unrecorded", Severity: SeverityError,
			Message: fmt.Sprintf("%s %s is accepted without an owner acceptance record; add acceptedBy with %s (%s), or set the status the risk really has", a.kind, a.id, strings.Join(missing, ", "), acceptanceFieldHelp),
			Path:    a.path + ".acceptedBy",
		})
	}
	diags = append(diags, r.fieldDiagnostics(a.path+".acceptedBy", a.rec)...)
	if a.rec != nil && strings.TrimSpace(a.rec.DecisionRef) != "" && strings.TrimSpace(a.rec.Statement) == "" {
		diags = append(diags, Diagnostic{
			Code: "risk.acceptance_by_decision_only", Severity: SeverityWarning,
			Message: fmt.Sprintf("%s %s is accepted through decision %s without a statement; add acceptedBy.statement with the owner's own words accepting this %s (ask the owner about this %s by name, not bundled with other choices)", a.kind, a.id, strings.TrimSpace(a.rec.DecisionRef), a.kind, a.kind),
			Path:    a.path + ".acceptedBy.statement",
		})
	}
	return diags
}

// acceptanceFieldHelp says what each field of an acceptance record holds.
const acceptanceFieldHelp = "actor: the person who accepted, an ACT-* actor, @login or name, never an AI model; date: YYYY-MM-DD; " +
	"statement: their own words, or decisionRef: an accepted decision quoting them; independence: author, same-model, other-model or other-person; " +
	"revision: the full git commit or tree SHA the acceptance applies to"

// fieldDiagnostics reports the fields of an acceptance record at path that do
// not resolve (model.invalid_acceptance) and an actor that is no person
// (acceptance.actor_not_person).
// TRLC-LINKS: REQ-EMG-085, REQ-EMG-231, REQ-EMG-233
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, CTRL-TRACEABILITY-COVERAGE
func (r AcceptanceRefs) fieldDiagnostics(path string, rec *model.AcceptanceRecord) []Diagnostic {
	var diags []Diagnostic
	for _, p := range r.Problems(rec) {
		diags = append(diags, Diagnostic{Code: "model.invalid_acceptance", Severity: SeverityError, Message: p.Message, Path: path + "." + p.Field})
	}
	if rec == nil {
		return diags
	}
	if reason := ActorNotPerson(rec.Actor); reason != "" {
		diags = append(diags, Diagnostic{Code: "acceptance.actor_not_person", Severity: SeverityError, Path: path + ".actor",
			Message: fmt.Sprintf("acceptedBy actor %q is %s, not a person: an acceptance records a person's decision, and an agent never accepts on the owner's behalf; name the person who accepted (@login or name) and record the model's check as a review, not as the acceptance", strings.TrimSpace(rec.Actor), reason)})
	}
	return diags
}
