// ENGMODEL-OWNER-UNIT: FU-SYSTEM-COMPOSITION
package composition

// The CUE registry the engine fetches modules from. CUE itself falls back to
// its public registry (registry.cue.works) for every module that CUE_REGISTRY
// routes nowhere: when it is unset, and when it names prefix routes only. The
// engine does not: it resolves with none as the default registry in both
// cases, so a composition fetches nothing from a registry the project did not
// name, and a person opts in by naming one (for example registry.cue.works).

import (
	"errors"
	"os"
	"strings"

	"cuelang.org/go/mod/modconfig"
	"cuelang.org/go/mod/modregistry"
)

// CUERegistryNone is the CUE_REGISTRY value that routes every module to no
// registry.
const CUERegistryNone = "none"

// CUERegistry is the CUE_REGISTRY value the engine resolves modules with: the
// environment's, with none as the default registry when it names no default.
// TRLC-LINKS: REQ-EMG-047
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, REF-CUE-OCI-MODULE-REGISTRY
func CUERegistry() string {
	return WithNoPublicDefault(os.Getenv("CUE_REGISTRY"))
}

// WithNoPublicDefault returns the CUE_REGISTRY value v with none as its
// default registry when it names no default: none for a blank v, v when one
// of its routes has no module prefix, and v followed by none when it has
// prefix routes only. A file: or inline: configuration is returned as it is:
// CUE gives one without a defaultRegistry its public registry as the
// default, so such a configuration names its defaultRegistry itself (none
// for no registry).
// TRLC-LINKS: REQ-EMG-047, REQ-EMG-080
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, REF-CUE-OCI-MODULE-REGISTRY
func WithNoPublicDefault(v string) string {
	v = strings.TrimSpace(v)
	if IsRegistryConfig(v) {
		return v
	}
	routes, _ := strings.CutPrefix(v, "simple:")
	if strings.TrimSpace(routes) == "" {
		return CUERegistryNone
	}
	if HasDefaultRoute(strings.Split(routes, ",")) {
		return v
	}
	return v + "," + CUERegistryNone
}

// IsRegistryConfig reports whether a CUE_REGISTRY value is a file: or
// inline: registry configuration instead of a list of routes.
// TRLC-LINKS: REQ-EMG-047, REQ-EMG-080
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, REF-CUE-OCI-MODULE-REGISTRY
func IsRegistryConfig(v string) bool {
	v = strings.TrimSpace(v)
	return strings.HasPrefix(v, "file:") || strings.HasPrefix(v, "inline:")
}

// HasDefaultRoute reports whether a CUE_REGISTRY route list names a default
// registry: a part without a module prefix.
// TRLC-LINKS: REQ-EMG-047, REQ-EMG-080
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, REF-CUE-OCI-MODULE-REGISTRY, IF-GO-PKG-COMPOSITION
func HasDefaultRoute(routes []string) bool {
	for _, part := range routes {
		if part = strings.TrimSpace(part); part != "" && !strings.Contains(part, "=") {
			return true
		}
	}
	return false
}

// cueRegistrySet reports whether the environment names a CUE registry.
// TRLC-LINKS: REQ-EMG-047
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, REF-CUE-OCI-MODULE-REGISTRY
func cueRegistrySet() bool {
	return strings.TrimSpace(os.Getenv("CUE_REGISTRY")) != ""
}

// NewModuleResolver is the CUE module resolver of CUERegistry, with CUE's
// own logins and credential helpers.
// TRLC-LINKS: REQ-EMG-047, REQ-EMG-068
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, REF-CUE-OCI-MODULE-REGISTRY, IF-GO-PKG-COMPOSITION
func NewModuleResolver() (*modconfig.Resolver, error) {
	return modconfig.NewResolver(&modconfig.Config{CUERegistry: CUERegistry()})
}

// fetchHint is the advice a fetch that found no registry for the module adds
// when CUE_REGISTRY is not set; another failure (a cache folder, lock or
// unpack error) gets none. modregistry reports a module that resolves to no
// registry as ErrNotFound (it maps ErrRegistryNotFound to it).
// TRLC-LINKS: REQ-EMG-360
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION
func fetchHint(err error) string {
	if cueRegistrySet() || !errors.Is(err, modregistry.ErrNotFound) {
		return ""
	}
	return "; CUE_REGISTRY is not set, so the engine uses no registry: " +
		"set CUE_REGISTRY to the registry that publishes the module (CUE's public one is registry.cue.works) " +
		"or replace the module with a workspace checkout"
}
