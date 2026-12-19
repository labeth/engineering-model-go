// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package engmodel

// The hardware qualification API (ADR-EMG-338): the record types of the
// qualification document and of the qualification fields of a part, and
// the qualification matrix a tool draws: each item with its runs and its
// state on the current configuration (suspect and carried over derived,
// never written), and the derived temperature envelope of each basis.

import (
	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// Qualification types. Each is an alias of the internal type, like the
// model types of model_api.go.
type (
	QualificationDocument  = model.QualificationDocument
	QualificationModel     = model.QualificationModel
	QualificationLadders   = model.QualificationLadders
	CertificationBasis     = model.CertificationBasis
	BasisStandard          = model.BasisStandard
	BasisSafety            = model.BasisSafety
	Workmanship            = model.Workmanship
	PartsPolicy            = model.PartsPolicy
	ExportDetermination    = model.ExportDetermination
	ProductBaseline        = model.ProductBaseline
	FirmwareVersion        = model.FirmwareVersion
	EnvironmentProfile     = model.EnvironmentProfile
	Condition              = model.Condition
	ConditionQuantity      = model.ConditionQuantity
	QualificationItem      = model.QualificationItem
	QualificationRun       = model.QualificationRun
	RunBy                  = model.RunBy
	RunDeviation           = model.RunDeviation
	QualificationDelta     = model.QualificationDelta
	DeltaDisposition       = model.DeltaDisposition
	Sensitivity            = model.Sensitivity
	QualifiedConfiguration = model.QualifiedConfiguration
	QualifiedBoard         = model.QualifiedBoard
	QualEvidence           = model.QualEvidence
	PartTempRange          = model.PartTempRange
	PartQualification      = model.PartQualification
	PartApproval           = model.PartApproval

	// The qualification matrix (BuildQualificationMatrix).
	QualificationMatrix   = validate.QualificationMatrix
	QualificationRow      = validate.QualificationRow
	QualificationRunView  = validate.QualificationRunView
	QualificationChange   = validate.QualificationChange
	QualificationProposal = validate.QualificationProposal
	QualificationEvidence = validate.QualificationEvidence
	QualificationEnvelope = validate.QualificationEnvelope
)

// The states of a qualification run, and the derived state of an item
// whose last result is on a configuration that is no longer the current
// one.
const (
	QualPlanned             = model.QualPlanned
	QualClaimed             = model.QualClaimed
	QualPassed              = model.QualPassed
	QualPassedWithDeviation = model.QualPassedWithDeviation
	QualFailed              = model.QualFailed
	QualSuspect             = model.QualSuspect
)

// BuildQualificationMatrix is the qualification matrix of a bundle: a row
// per qualification item with its runs, whether each run is current, the
// item's state on the current configuration (planned, claimed, passed,
// passed_with_deviation, failed or suspect, carried over when an earlier
// result still holds), what changed since a suspect item's last result and
// the dispositions the accepted sensitivity rows propose for it, and the
// derived temperature envelope of each basis. It reads the model and the
// release manifests the boards name, nothing else; a bundle without a
// qualification document has an empty matrix.
// ENGMODEL-LINKS: FU-MODEL-LOADER, IF-GO-MODEL-LOADING, FU-VALIDATION-ENGINE
// TRLC-LINKS: REQ-EMG-400
func BuildQualificationMatrix(b Bundle) QualificationMatrix {
	return validate.BuildQualificationMatrix(b)
}

// QualificationDiagnostics reports the findings of the qualification
// document of a bundle (the qualification.* codes, ADR-EMG-338); Bundle
// validation reports them too.
// ENGMODEL-LINKS: FU-MODEL-LOADER, IF-GO-MODEL-LOADING, FU-VALIDATION-ENGINE
// TRLC-LINKS: REQ-EMG-390
func QualificationDiagnostics(b Bundle) []Diagnostic {
	return validate.QualificationDiagnostics(b)
}
