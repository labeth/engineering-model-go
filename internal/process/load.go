// ENGMODEL-OWNER-UNIT: FU-PROCESS-EXPORTER
package process

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/labeth/engineering-model-go/internal/composition"
	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// LoadProjection loads the model at manifestPath, resolves the dependencies
// its process and method documents and subsystems name (the workspace and
// lock modes of resolution) and returns its projection, with the process
// diagnostics of the model and the diagnostics of the composition.
// TRLC-LINKS: REQ-EMG-268, REQ-EMG-270
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER, DO-PROCESS-PROJECTION
func LoadProjection(manifestPath string, resolution composition.ResolutionOptions) (Projection, error) {
	bundle, err := model.LoadBundle(manifestPath)
	if err != nil {
		return Projection{}, err
	}
	return ProjectBundle(bundle, resolution)
}

// ProjectBundle is LoadProjection for a loaded bundle.
// TRLC-LINKS: REQ-EMG-268, REQ-EMG-270
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER, DO-PROCESS-PROJECTION
func ProjectBundle(bundle model.Bundle, resolution composition.ResolutionOptions) (Projection, error) {
	p := BuildBundle(bundle)
	if composition.HasComposition(bundle) {
		result, err := composition.GenerateCompositionForBundle(bundle, resolution)
		if err != nil {
			return Projection{}, fmt.Errorf("compose %s: %w", bundle.ManifestPath, err)
		}
		p = Build(result)
	}
	p.Diagnostics = relativeDiagnostics(filepath.Dir(bundle.ManifestPath), validate.SortDiagnostics(append(validate.ProcessDiagnostics(bundle), p.Diagnostics...)))
	return p, nil
}

// relativeDiagnostics writes the paths below the model directory relative
// to it, so a projection does not depend on where the model is checked out.
// TRLC-LINKS: REQ-EMG-270
func relativeDiagnostics(dir string, diags []validate.Diagnostic) []validate.Diagnostic {
	if dir == "" || dir == "." {
		return diags
	}
	prefix := dir + string(filepath.Separator)
	for i := range diags {
		diags[i].Path = strings.ReplaceAll(diags[i].Path, prefix, "")
		diags[i].Message = strings.ReplaceAll(diags[i].Message, prefix, "")
	}
	return diags
}

// EncodeProjection writes the projection as indented JSON with a final
// newline; empty lists are written as [] so a reader needs no null check.
// TRLC-LINKS: REQ-EMG-270
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER, DO-PROCESS-PROJECTION
func EncodeProjection(p Projection) ([]byte, error) {
	p.fillEmpty()
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(p); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// fillEmpty replaces the nil top-level lists by empty ones.
// TRLC-LINKS: REQ-EMG-270
func (p *Projection) fillEmpty() {
	p.Modules = orEmpty(p.Modules)
	p.Phases, p.Roles, p.Tools = orEmpty(p.Phases), orEmpty(p.Roles), orEmpty(p.Tools)
	p.ArtifactTypes, p.Flows, p.Bindings = orEmpty(p.ArtifactTypes), orEmpty(p.Flows), orEmpty(p.Bindings)
	p.Standards, p.Applicability, p.Mappings = orEmpty(p.Standards), orEmpty(p.Applicability), orEmpty(p.Mappings)
	p.Coverage, p.UnboundSteps, p.Diagnostics = orEmpty(p.Coverage), orEmpty(p.UnboundSteps), orEmpty(p.Diagnostics)
}

// orEmpty is the list, or an empty one for nil.
// TRLC-LINKS: REQ-EMG-270
func orEmpty[T any](in []T) []T {
	if in == nil {
		return []T{}
	}
	return in
}
