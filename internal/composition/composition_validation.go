// ENGMODEL-OWNER-UNIT: FU-SYSTEM-COMPOSITION
package composition

// Validation of a model with its composition, shared by engdoc and the
// exporters' validation gate so both accept and refuse the same alias::ID
// references.

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// ValidateComposed validates bundle with the dependencies' published entities
// (composing it with options unless given is set) and returns the validation
// diagnostics followed by the composition diagnostics, each unpublished
// alias::ID reference reported once.
// TRLC-LINKS: REQ-EMG-065, REQ-EMG-066, REQ-EMG-125
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, FU-VALIDATION-ENGINE
func ValidateComposed(bundle model.Bundle, given *CompositionResult, options ResolutionOptions) []validate.Diagnostic {
	composed, err := ComposeForGeneration(bundle, given, options)
	validated, compositionDiags := ValidationBundle(bundle, composed, err)
	diags := ExcludeUnpublishedReferenceEchoes(validate.Bundle(validated), compositionDiags)
	return append(diags, compositionDiags...)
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
			Code: "resolve_failed", Severity: validate.SeverityError,
			Message: fmt.Sprintf("composition could not be resolved: %v", compositionErr),
			Path:    bundle.ManifestPath,
		}}
	}
	projection := BuildCompositionProjection(composed)
	enriched := projection.EnrichBundle(bundle, "architecture", "behavior", "assurance", "compliance")
	return enriched, composed.Diagnostics
}

// ExcludeUnpublishedReferenceEchoes drops the generic validation errors that
// repeat a unpublished_reference (the same alias::ID reported as a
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
		if d.Code != "unpublished_reference" {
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
	if d.Severity != validate.SeverityError || strings.HasPrefix(d.Code, "") {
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
