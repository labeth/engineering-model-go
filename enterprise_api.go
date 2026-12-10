// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package engmodel

// The enterprise architecture API (ADR-EMG-294): the record types of the
// enterprise and governance documents of Bundle, the common identity blocks,
// the decision authority and the owner and fit checks a tool that reads or
// edits enterprise records reuses instead of its own. The records share the
// strategy index (NewStrategyIndex) and the strategy reference checks.

import (
	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// Enterprise architecture types. Each is an alias of the internal model type,
// like the model types of model_api.go.
type (
	// ExtRef is a record's identity in its source system; XRef an opaque
	// reference to a record of another environment.
	ExtRef = model.ExtRef
	XRef   = model.XRef
	// RefList is a field that takes one reference or a list (strategy
	// serves).
	RefList = model.RefList
	// DecisionAuthority is the decision-rights level and deciding role of a
	// decision.
	DecisionAuthority = model.DecisionAuthority

	// The enterprise document.
	EnterpriseDocument = model.EnterpriseDocument
	CapabilityMap      = model.CapabilityMap
	BusinessCapability = model.BusinessCapability
	ValueStage         = model.ValueStage
	ValueStream        = model.ValueStream
	DataDomain         = model.DataDomain
	OrgUnit            = model.OrgUnit
	CapabilitySupport  = model.CapabilitySupport
	Application        = model.Application
	// The classification and handling of a data domain (ADR-EMG-302).
	DataDomainScope     = model.DataDomainScope
	DataDomainPlacement = model.DataDomainPlacement
	SchemeMapping       = model.SchemeMapping

	// The governance document.
	GovernanceDocument = model.GovernanceDocument
	ObligationBinding  = model.ObligationBinding
	DataEffect         = model.DataEffect
	ObligationScope    = model.ObligationScope
	Obligation         = model.Obligation
	Principle          = model.Principle
	PolicyClause       = model.PolicyClause
	Policy             = model.Policy
	Guardrail          = model.Guardrail
	DecisionLevel      = model.DecisionLevel
	// The organisation's account of an obligation (ADR-EMG-303).
	SourceLink    = model.SourceLink
	KeyDate       = model.KeyDate
	ObligationAsk = model.ObligationAsk

	// The extension document (ADR-EMG-300): data per namespace about the
	// module and its entities, passed through unchanged.
	ExtensionDocument = model.ExtensionDocument
	Extension         = model.Extension
)

// ModuleKindLibrary is module.kind of a module of reference data that other
// modules depend on and link to.
const ModuleKindLibrary = model.ModuleKindLibrary

// HasRecordDocuments reports whether the bundle names a strategy,
// enterprise or governance document.
// ENGMODEL-LINKS: FU-MODEL-LOADER
// TRLC-LINKS: REQ-EMG-301, REQ-EMG-308
func HasRecordDocuments(b Bundle) bool {
	return model.HasRecordDocuments(b)
}

// OwnerPrefixes returns the prefixes an owner reference may name.
// ENGMODEL-LINKS: FU-MODEL-LOADER
// TRLC-LINKS: REQ-EMG-302, REQ-EMG-308
func OwnerPrefixes() []string {
	return model.OwnerPrefixes()
}

// EnterpriseDiagnostics reports the owners and fits of the enterprise and
// governance records (ownership.owner_missing, ownership.owner_unresolved,
// capability.fit_missing) at the severity the rule emits; ValidateBundle
// applies the tier policy and the rollout to them.
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
// TRLC-LINKS: REQ-EMG-304, REQ-EMG-305, REQ-EMG-308
func EnterpriseDiagnostics(b Bundle) []Diagnostic {
	return validate.EnterpriseDiagnostics(b)
}

// AccountabilityDiagnostics reports the standards without edition, the
// flows without version or owner and the initiatives without owner, which
// the tier policy keys (ADR-EMG-299).
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
// TRLC-LINKS: REQ-EMG-311
func AccountabilityDiagnostics(b Bundle) []Diagnostic {
	return validate.AccountabilityDiagnostics(b)
}

// EnterpriseRemedy returns the remedy of an enterprise rule code, or "" for
// any other code.
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
// TRLC-LINKS: REQ-EMG-304, REQ-EMG-308
func EnterpriseRemedy(code string) string {
	return validate.EnterpriseRemedy(code)
}
