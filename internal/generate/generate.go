// ENGMODEL-OWNER-UNIT: FU-CLI-ORCHESTRATION
package generate

import (
	"fmt"

	"github.com/labeth/engineering-model-go/internal/codescan"
	"github.com/labeth/engineering-model-go/internal/composition"
	"github.com/labeth/engineering-model-go/internal/model"
	mermaidrenderer "github.com/labeth/engineering-model-go/internal/render/mermaid"
	svgrenderer "github.com/labeth/engineering-model-go/internal/render/svg"
	"github.com/labeth/engineering-model-go/internal/validate"
	"github.com/labeth/engineering-model-go/internal/view"
)

// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION, FU-VIEW-PROJECTION, FU-ASCIIDOC-GENERATOR, FU-VALIDATION-ENGINE, CTRL-TRACEABILITY-COVERAGE, STATE-MODEL-INVALID, EVT-VALIDATION-FAILED
type Result struct {
	Bundle      model.Bundle
	View        view.ProjectedView
	Mermaid     string
	SVG         string
	Diagnostics []validate.Diagnostic
}

// GenerateFromFile loads a model and renders one view of it composed as
// engdoc renders it: the view and the validation see the dependencies'
// published entities (composition.ComposeForValidation), so an alias::ID
// reference validates, and the composition diagnostics are returned with
// those of the view.
// TRLC-LINKS: REQ-EMG-001, REQ-EMG-003, REQ-EMG-065, REQ-EMG-066
// ENGMODEL-LINKS: FLOW-MODEL-CHANGE-TO-VERIFIED-ARTIFACTS, FU-CLI-ORCHESTRATION, FU-VIEW-PROJECTION, FU-SYSTEM-COMPOSITION
func GenerateFromFile(architecturePath, viewID string) (Result, error) {
	bundle, err := codescan.LoadBundle(architecturePath)
	if err != nil {
		return Result{}, err
	}
	enriched, compositionDiags := composition.ComposeForValidation(bundle)
	result, err := Generate(enriched, viewID)
	result.Diagnostics = validate.SortDiagnostics(append(composition.ExcludeUnpublishedReferenceEchoes(result.Diagnostics, compositionDiags), compositionDiags...))
	if err == nil {
		result.SVG = svgrenderer.Render(result.View, architecturePath)
	}
	return result, err
}

// TRLC-LINKS: REQ-EMG-001, REQ-EMG-003, REQ-EMG-035, REQ-EMG-036
// ENGMODEL-LINKS: FLOW-MODEL-CHANGE-TO-VERIFIED-ARTIFACTS, FU-CLI-ORCHESTRATION, FU-VIEW-PROJECTION, FU-ASCIIDOC-GENERATOR, FU-VALIDATION-ENGINE, CTRL-TRACEABILITY-COVERAGE, STATE-MODEL-INVALID, EVT-VALIDATION-FAILED
func Generate(bundle model.Bundle, viewID string) (Result, error) {
	canonical, err := model.NewCanonicalBundle(bundle)
	if err != nil {
		return Result{Bundle: bundle}, err
	}
	bundle = canonical.Documents()
	diags := validate.Bundle(bundle)
	pv, viewDiags := view.Build(bundle, viewID)
	diags = append(diags, viewDiags...)
	diags = validate.SortDiagnostics(diags)

	if validate.HasErrors(viewDiags) {
		return Result{Bundle: bundle, View: pv, Diagnostics: diags}, fmt.Errorf("view projection failed")
	}

	mmd := mermaidrenderer.Render(pv)
	svg := svgrenderer.Render(pv, bundle.Architecture.Model.ID)
	return Result{Bundle: bundle, View: pv, Mermaid: mmd, SVG: svg, Diagnostics: diags}, nil
}
