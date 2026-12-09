// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

// The accountability fields the schema no longer requires (ADR-EMG-299): a
// standard's edition, a flow's version and owner, an initiative's owner and
// a decision that is still a draft. A module converted from another tool
// holds them as debt at prototype, so each is a rule keyed by the tier (row
// WWEEE: a warning at poc and prototype, an error from mvp, as the schema
// error it replaces was) instead of a schema error that stops the module at
// every tier.

import (
	"fmt"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// The codes of the accountability fields.
const (
	codeStandardEditionMissing  = "process.standard_edition_missing"
	codeFlowVersionMissing      = "process.flow_version_missing"
	codeFlowOwnerMissing        = "process.flow_owner_missing"
	codeInitiativeOwnerMissing  = "strategy.initiative_owner_missing"
	codeDecisionDraft           = "decision.draft"
	codeDecisionDraftIncomplete = "decision.draft_incomplete"
	decisionStatusDraft         = "draft"
)

// accountabilityRemedies are the remedies of the accountability codes.
var accountabilityRemedies = map[string]string{
	codeStandardEditionMissing:  "write the edition of the standard (edition: the year or version the clauses are from, or \"draft YYYY-MM\" for a draft of the organisation's own standard)",
	codeFlowVersionMissing:      "give the flow its semantic version (version: MAJOR.MINOR.PATCH; start at 0.1.0)",
	codeFlowOwnerMissing:        "name the role that owns the flow (owner: a ROLE- of the process document, local or alias::ROLE-)",
	codeInitiativeOwnerMissing:  "name the one accountable owner of the initiative (owner: a ROLE-, ORG-, TEAM-, ACT- or STK- record, local or alias::ID)",
	codeDecisionDraft:           "decide the draft: set status proposed, accepted or rejected once its date, context, decision and consequences are written",
	codeDecisionDraftIncomplete: "write the missing date (YYYY-MM-DD), context, decision text and at least one consequence of the draft decision",
}

// AccountabilityRemedy returns the remedy of an accountability code, or ""
// for any other code.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func AccountabilityRemedy(code string) string {
	return accountabilityRemedies[code]
}

// AccountabilityDiagnostics reports the standards without edition, the
// flows without version or owner and the initiatives without owner, as
// errors that the tier policy keys; the draft decisions are reported by the
// decision checks of Bundle.
// TRLC-LINKS: REQ-EMG-311
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func AccountabilityDiagnostics(b model.Bundle) []Diagnostic {
	var fields []accountableField
	for i, s := range b.Process.Process.Standards {
		fields = append(fields, accountableField{codeStandardEditionMissing, indexedPath("process.standards", i), "standard " + s.ID, "edition", s.Edition})
	}
	for i, f := range b.Process.Process.Flows {
		path := indexedPath("process.flows", i)
		fields = append(fields, accountableField{codeFlowVersionMissing, path, "flow " + f.ID, "version", f.Version},
			accountableField{codeFlowOwnerMissing, path, "flow " + f.ID, "owner", f.Owner})
	}
	for i, n := range b.Roadmap.Initiatives {
		fields = append(fields, accountableField{codeInitiativeOwnerMissing, indexedPath("roadmap.initiatives", i), "initiative " + n.ID, "owner", n.Owner})
	}
	var diags []Diagnostic
	for _, f := range fields {
		if strings.TrimSpace(f.value) == "" {
			diags = append(diags, Diagnostic{Code: f.code, Severity: SeverityError, Path: f.path, Message: fmt.Sprintf("%s has no %s", f.record, f.field), Remedy: accountabilityRemedies[f.code]})
		}
	}
	return diags
}

// accountableField is one accountability field of a record: the code its
// absence is, the record path and name, the field and its value.
type accountableField struct {
	code, path, record, field, value string
}
