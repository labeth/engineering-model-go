// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package engmodel

import (
	"fmt"
	"os"
	"strings"

	"github.com/labeth/engineering-model-go/internal/composition"
)

// UnitPlacements answers, for a deployment variant of the bundle ("" for
// its default variant), where each functional unit runs: its hosts with
// their continuum tiers and the source of the answer, a placement of the
// project, the default tier of the product or none (ADR-EMG-335).
//
// A bundle with dependencies is composed first, so the units, groups and
// hosts the dependencies publish are placed as alias::ID with the layer and
// tiers their product gives them. The composition is resolved read-only, as
// the model server's read tools resolve it: the lock is checked, never
// written (no engmod.lock.yml or engmod.lock.local.yml is created or
// changed, whatever ENGMOD_LOCK says), and a cached module is reused
// without a registry lookup unless ENGMOD_MODULE_CACHE says otherwise; the
// workspace is that of the environment. A bundle the caller already
// enriched is not enriched twice.
//
// The answer is an error, and no placement is given, when the composition
// does not resolve (a dependency that cannot be read or fetched) or when it
// has an error finding other than one of the lock (composition.lock_*,
// which a read does not settle): an unpublished alias::ID, a dependency
// cycle, an unsatisfied contract. The error names the first findings with
// their codes and paths. A variant the deployment does not have is an
// error too.
// ENGMODEL-LINKS: FU-MODEL-LOADER, FU-SYSTEM-COMPOSITION, IF-GO-MODEL-LOADING, DO-MODEL-BUNDLE
// TRLC-LINKS: REQ-EMG-365
func UnitPlacements(bundle Bundle, variant string) ([]UnitPlacement, error) {
	composed, err := composedForPlacements(bundle)
	if err != nil {
		return nil, err
	}
	return composed.Architecture.AuthoredArchitecture.Placements(variant)
}

// composedForPlacements is the bundle enriched with the architecture its
// dependencies publish, resolved read-only; a bundle without composition is
// returned as it is.
// ENGMODEL-LINKS: FU-MODEL-LOADER, FU-SYSTEM-COMPOSITION
// TRLC-LINKS: REQ-EMG-365
func composedForPlacements(bundle Bundle) (Bundle, error) {
	if !composition.HasComposition(bundle) {
		return bundle, nil
	}
	result, err := composition.GenerateCompositionFromFileWith(bundle.ManifestPath, readOnlyResolution())
	if err != nil {
		return bundle, fmt.Errorf("compose %s for the unit placements: %w", bundle.ManifestPath, err)
	}
	if blocking := blockingFindings(result.Diagnostics); len(blocking) > 0 {
		return bundle, fmt.Errorf("the composition of %s has %d error finding(s), so no unit is placed: %s", bundle.ManifestPath, len(blocking), findingList(blocking))
	}
	return composition.BuildCompositionProjection(result).EnrichBundle(bundle, "architecture"), nil
}

// readOnlyResolution resolves a composition without writing: the lock is
// checked, and cached modules are reused unless ENGMOD_MODULE_CACHE is set.
// ENGMODEL-LINKS: FU-MODEL-LOADER, FU-SYSTEM-COMPOSITION
// TRLC-LINKS: REQ-EMG-365
func readOnlyResolution() ResolutionOptions {
	options := ResolutionOptions{Lock: LockModeCheck}
	if strings.TrimSpace(os.Getenv(ModuleCacheEnv)) == "" {
		options.ModuleCache = ModuleCacheReuse
	}
	return options
}

// blockingFindings are the error findings of a composition that blank the
// placements: every error but those of the lock.
// ENGMODEL-LINKS: FU-MODEL-LOADER, FU-SYSTEM-COMPOSITION
// TRLC-LINKS: REQ-EMG-365
func blockingFindings(diags []Diagnostic) []Diagnostic {
	var out []Diagnostic
	for _, d := range diags {
		if d.Severity == SeverityError && !strings.HasPrefix(d.Code, "composition.lock_") {
			out = append(out, d)
		}
	}
	return out
}

// maxNamedFindings is how many findings an error names.
const maxNamedFindings = 3

// findingList names the first findings as "code at path: message", and how
// many more there are.
// ENGMODEL-LINKS: FU-MODEL-LOADER
// TRLC-LINKS: REQ-EMG-365
func findingList(diags []Diagnostic) string {
	named := make([]string, 0, maxNamedFindings)
	for _, d := range diags[:min(len(diags), maxNamedFindings)] {
		named = append(named, fmt.Sprintf("%s at %s: %s", d.Code, d.Path, d.Message))
	}
	if more := len(diags) - len(named); more > 0 {
		named = append(named, fmt.Sprintf("and %d more", more))
	}
	return strings.Join(named, "; ")
}
