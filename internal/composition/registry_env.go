// ENGMODEL-OWNER-UNIT: FU-SYSTEM-COMPOSITION
package composition

// The CUE registry the engine fetches modules from. CUE itself falls back to
// its public registry (registry.cue.works) when CUE_REGISTRY is unset; the
// engine does not. An unset or empty CUE_REGISTRY resolves as none, so a
// composition fetches nothing from a registry the project did not name, and a
// person opts in by setting CUE_REGISTRY (for example to registry.cue.works).

import (
	"os"
	"strings"

	"cuelang.org/go/mod/modconfig"
)

// CUERegistryNone is the CUE_REGISTRY value that routes every module to no
// registry.
const CUERegistryNone = "none"

// cueRegistry is the CUE_REGISTRY value the engine resolves modules with:
// the environment's, or none when it is unset or empty.
// TRLC-LINKS: REQ-EMG-047
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, REF-CUE-OCI-MODULE-REGISTRY
func cueRegistry() string {
	if v := strings.TrimSpace(os.Getenv("CUE_REGISTRY")); v != "" {
		return v
	}
	return CUERegistryNone
}

// cueRegistrySet reports whether the environment names a CUE registry.
// TRLC-LINKS: REQ-EMG-047
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, REF-CUE-OCI-MODULE-REGISTRY
func cueRegistrySet() bool {
	return strings.TrimSpace(os.Getenv("CUE_REGISTRY")) != ""
}

// newModuleResolver is the CUE module resolver of cueRegistry, with CUE's
// own logins and credential helpers.
// TRLC-LINKS: REQ-EMG-047
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, REF-CUE-OCI-MODULE-REGISTRY
func newModuleResolver() (*modconfig.Resolver, error) {
	return modconfig.NewResolver(&modconfig.Config{CUERegistry: cueRegistry()})
}

// fetchHint is the advice a failed fetch adds when no registry is set.
// TRLC-LINKS: REQ-EMG-047
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION
func fetchHint() string {
	if cueRegistrySet() {
		return ""
	}
	return "; CUE_REGISTRY is not set, so the engine uses no registry: set CUE_REGISTRY to the registry that publishes the module (CUE's public one is registry.cue.works) or replace the module with a workspace checkout"
}
