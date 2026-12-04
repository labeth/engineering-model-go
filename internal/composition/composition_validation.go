// ENGMODEL-OWNER-UNIT: FU-SYSTEM-COMPOSITION
package composition

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// ValidateComposed validates a loaded model as engdoc does: it resolves the
// composition (the workspace and lock of the environment), validates the
// bundle enriched with the dependencies' published architecture, behavior,
// assurance and compliance entities, so an alias::ID reference to a
// dependency element validates, and returns those diagnostics with the
// composition diagnostics; a validation error that repeats an unpublished
// reference is reported once, as composition.unpublished_reference. The tier
// policy is not applied. Every CLI that validates a model before it exports
// (exportgate.ValidationGate, engview) validates with it, so engtrace, engview
// and the exporters accept the model engdoc accepts.
// TRLC-LINKS: REQ-EMG-065, REQ-EMG-066, REQ-EMG-168
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, FU-VALIDATION-ENGINE
func ValidateComposed(bundle model.Bundle) []validate.Diagnostic {
	enriched, compositionDiags := ComposeForValidation(bundle)
	diags := ExcludeUnpublishedReferenceEchoes(validate.Bundle(enriched), compositionDiags)
	return append(diags, compositionDiags...)
}

// ComposeForValidation resolves the composition of a bundle with the default
// resolution options and returns the bundle to validate (ValidationBundle)
// with the composition diagnostics to report.
// TRLC-LINKS: REQ-EMG-065, REQ-EMG-066
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, FU-VALIDATION-ENGINE
func ComposeForValidation(bundle model.Bundle) (model.Bundle, []validate.Diagnostic) {
	composed, err := ComposeForGeneration(bundle, nil, ResolutionOptions{})
	return ValidationBundle(bundle, composed, err)
}

// ValidationBundle enriches the bundle with the dependencies' published
// architecture, behavior, assurance and compliance entities, so
// alias::ID references validate. Requirements are not imported. It returns the
// composition diagnostics to report: those of the resolution, or, without
// composition, an unpublished_reference for every alias::ID reference.
// TRLC-LINKS: REQ-EMG-065, REQ-EMG-066
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, FU-VALIDATION-ENGINE
func ValidationBundle(bundle model.Bundle, composed CompositionResult, compositionErr error) (model.Bundle, []validate.Diagnostic) {
	if !HasComposition(bundle) {
		return bundle, QualifiedReferenceDiagnostics(bundle, CompositionResult{})
	}
	if compositionErr != nil {
		return bundle, []validate.Diagnostic{{
			Code: "composition.resolve_failed", Severity: validate.SeverityError,
			Message: fmt.Sprintf("composition could not be resolved: %v", compositionErr),
			Path:    bundle.ManifestPath,
		}}
	}
	projection := BuildCompositionProjection(composed)
	enriched := projection.EnrichBundle(bundle, "architecture", "behavior", "assurance", "compliance")
	return enriched, composed.Diagnostics
}

// ExcludeUnpublishedReferenceEchoes drops the generic validation errors that
// repeat a composition.unpublished_reference (the same alias::ID reported as a
// broken reference, unknown flow target, unknown owner, ...), so each
// unpublished reference is reported once with its field path.
// TRLC-LINKS: REQ-EMG-065
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, FU-SYSTEM-COMPOSITION
func ExcludeUnpublishedReferenceEchoes(diags, compositionDiags []validate.Diagnostic) []validate.Diagnostic {
	unpublished := unpublishedReferences(compositionDiags)
	if len(unpublished) == 0 {
		return diags
	}
	out := diags[:0:0]
	for _, d := range diags {
		if !echoesUnpublishedReference(d, unpublished) {
			out = append(out, d)
		}
	}
	return out
}

// unpublishedReferences is the set of alias::ID references that the
// composition diagnostics report as unpublished.
// TRLC-LINKS: REQ-EMG-065
func unpublishedReferences(compositionDiags []validate.Diagnostic) map[string]bool {
	unpublished := map[string]bool{}
	for _, d := range compositionDiags {
		if d.Code != "composition.unpublished_reference" {
			continue
		}
		if ref, ok := firstQuoted(d.Message); ok {
			unpublished[ref] = true
		}
	}
	return unpublished
}

// echoesUnpublishedReference reports whether a generic validation error
// repeats one of the unpublished references.
// TRLC-LINKS: REQ-EMG-065
func echoesUnpublishedReference(d validate.Diagnostic, unpublished map[string]bool) bool {
	if d.Severity != validate.SeverityError || strings.HasPrefix(d.Code, "composition.") {
		return false
	}
	for ref := range unpublished {
		if strings.Contains(d.Message, strconv.Quote(ref)) {
			return true
		}
	}
	return false
}

// firstQuoted returns the first Go-quoted string in a diagnostic message.
// TRLC-LINKS: REQ-EMG-065
func firstQuoted(message string) (string, bool) {
	start := strings.Index(message, `"`)
	if start < 0 {
		return "", false
	}
	for end := start + 1; end < len(message); end++ {
		if message[end] == '"' && message[end-1] != '\\' {
			value, err := strconv.Unquote(message[start : end+1])
			return value, err == nil
		}
	}
	return "", false
}
