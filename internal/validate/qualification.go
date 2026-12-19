// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

// The rules of the qualification document (ADR-EMG-338): the references of
// its records, the acceptance of a passed or failed item by a person, and
// the checks that a reviewer of a qualified product reads first: a part
// whose temperature range does not cover the operating profile, an item
// whose configuration changed since it ran (suspect), a requirement with no
// item passed on the current configuration, a condition neither covered nor
// tailored out, a part not approved or from an unauthorised source,
// evidence above the information class of the model held in it, and a
// part's export class above the product's or pending at tier product. The
// matrix those checks read is in qualification_matrix.go.

import (
	"fmt"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// The codes of the qualification rules.
const (
	codeQualReference              = "qualification.reference_unknown"
	codeQualResultUnaccepted       = "qualification.result_unaccepted"
	codeQualPartTemperature        = "qualification.part_temperature_outside_environment"
	codeQualItemSuspect            = "qualification.item_suspect"
	codeQualRequirementUnqualified = "qualification.requirement_unqualified"
	codeQualConditionUncovered     = "qualification.condition_uncovered"
	codeQualPartNotApproved        = "qualification.part_not_approved"
	codeQualPartSourceUnauthorised = "qualification.part_source_unauthorised"
	codeQualEvidenceClass          = "qualification.evidence_class_exceeds_model"
	codeQualExportExceeds          = "qualification.export_class_exceeds_product"
	codeQualExportPending          = "qualification.export_pending"
	qualificationDocumentKey       = "qualification"
)

// qualChecker runs the rules of one qualification document.
type qualChecker struct {
	b      model.Bundle
	q      model.QualificationModel
	kinds  map[string]string
	matrix QualificationMatrix
	diags  []Diagnostic
}

// QualificationDiagnostics reports the findings of the qualification
// document of b; a model without one yields nothing.
// TRLC-LINKS: REQ-EMG-390, REQ-EMG-392, REQ-EMG-393, REQ-EMG-394, REQ-EMG-395, REQ-EMG-396, REQ-EMG-397, REQ-EMG-398, REQ-EMG-399
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func QualificationDiagnostics(b model.Bundle) []Diagnostic {
	if !b.Sources.Has(qualificationDocumentKey) {
		return nil
	}
	c := &qualChecker{b: b, q: b.Qualification.Qualification, kinds: qualificationKinds(b), matrix: BuildQualificationMatrix(b)}
	c.checkReferences()
	c.checkResults()
	c.checkSuspect()
	c.checkUnqualified()
	c.checkUncovered()
	c.checkPartTemperature()
	c.checkPartApproval()
	c.checkEvidenceClass()
	c.checkExport()
	return c.diags
}

// qualificationKinds maps the IDs a qualification reference may name to
// their kind: those an electronics reference may name, the standards of the
// process document, the obligations of the governance document and the
// records of the qualification document.
// TRLC-LINKS: REQ-EMG-390
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func qualificationKinds(b model.Bundle) map[string]string {
	kinds := ElectronicsKinds(b)
	add := func(kind string, ids ...string) {
		for _, id := range ids {
			kinds[strings.TrimSpace(id)] = kind
		}
	}
	add("standard", idsOf(b.Process.Process.Standards, func(x model.Standard) string { return x.ID })...)
	add("obligation", idsOf(b.Governance.Obligations, func(x model.Obligation) string { return x.ID })...)
	q := b.Qualification.Qualification
	add("certification_basis", idsOf(q.Bases, func(x model.CertificationBasis) string { return x.ID })...)
	add("environment_profile", idsOf(q.Profiles, func(x model.EnvironmentProfile) string { return x.ID })...)
	add("qualification_item", idsOf(q.Items, func(x model.QualificationItem) string { return x.ID })...)
	add("qualification_delta", idsOf(q.Deltas, func(x model.QualificationDelta) string { return x.ID })...)
	add("sensitivity", idsOf(q.Sensitivity, func(x model.Sensitivity) string { return x.ID })...)
	return kinds
}

// fail records an error with the remedy of its code.
// TRLC-LINKS: REQ-EMG-390
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *qualChecker) fail(code, path, message string) {
	c.diags = append(c.diags, Diagnostic{Code: code, Severity: SeverityError, Path: path, Message: message, Remedy: qualificationRemedies[code]})
}

// warn records a warning with the remedy of its code.
// TRLC-LINKS: REQ-EMG-398
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *qualChecker) warn(code, path, message string) {
	c.diags = append(c.diags, Diagnostic{Code: code, Severity: SeverityWarning, Path: path, Message: message, Remedy: qualificationRemedies[code]})
}

// checkResults reports a passed, passed_with_deviation or failed run
// without the complete acceptance of a person
// (qualification.result_unaccepted), and the fields of the acceptance of a
// run, a delta or a sensitivity row that do not resolve or name no person
// (model.invalid_acceptance, acceptance.actor_not_person).
// TRLC-LINKS: REQ-EMG-399
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *qualChecker) checkResults() {
	refs := NewAcceptanceRefs(c.b)
	for i, it := range c.q.Items {
		c.checkRuns(refs, indexedPath("qualification.items", i), it)
	}
	for i, d := range c.q.Deltas {
		c.checkAcceptance(refs, indexedPath("qualification.deltas", i), d.AcceptedBy)
	}
	for i, s := range c.q.Sensitivity {
		c.checkAcceptance(refs, indexedPath("qualification.sensitivity", i), s.AcceptedBy)
	}
}

// checkRuns checks the result and the acceptance of each run of an item.
// TRLC-LINKS: REQ-EMG-399
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *qualChecker) checkRuns(refs AcceptanceRefs, at string, it model.QualificationItem) {
	for k, run := range it.Runs {
		path := indexedPath(at+".runs", k)
		c.checkRunResult(path, it.ID, run)
		c.checkAcceptance(refs, path, run.AcceptedBy)
	}
}

// checkAcceptance reports the fields of the acceptance of the record at
// path that do not resolve or name no person.
// TRLC-LINKS: REQ-EMG-399
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *qualChecker) checkAcceptance(refs AcceptanceRefs, at string, rec *model.AcceptanceRecord) {
	if rec != nil {
		c.diags = append(c.diags, refs.fieldDiagnostics(at+".acceptedBy", rec)...)
	}
}

// checkRunResult reports a result run without a complete acceptance.
// TRLC-LINKS: REQ-EMG-399
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *qualChecker) checkRunResult(at, item string, run model.QualificationRun) {
	status := strings.TrimSpace(run.Status)
	if !model.IsResult(status) {
		return
	}
	if missing := AcceptanceIncomplete(run.AcceptedBy); len(missing) > 0 {
		c.fail(codeQualResultUnaccepted, at+".acceptedBy",
			fmt.Sprintf("a run of qualification item %s is %s without the acceptance of the person who set it; add acceptedBy with %s (%s), or set the status claimed, which is what an agent writes", strings.TrimSpace(item), status, strings.Join(missing, ", "), acceptanceFieldHelp))
	}
}

// boardOf is the board of the model with the ID, or nil.
// TRLC-LINKS: REQ-EMG-393
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func boardOf(b model.Bundle, id string) *model.Board {
	for i, x := range b.Electronics.Electronics.Boards {
		if strings.TrimSpace(x.ID) == strings.TrimSpace(id) {
			return &b.Electronics.Electronics.Boards[i]
		}
	}
	return nil
}
