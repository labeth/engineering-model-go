// ENGMODEL-OWNER-UNIT: FU-SYSTEM-COMPOSITION
package composition

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cuelang.org/go/mod/modregistry"

	"github.com/labeth/engineering-model-go/internal/testutil"
)

// unsetCUERegistry removes CUE_REGISTRY for the test and restores it after.
func unsetCUERegistry(t *testing.T) {
	t.Helper()
	t.Setenv("CUE_REGISTRY", "")
	if err := os.Unsetenv("CUE_REGISTRY"); err != nil {
		t.Fatal(err)
	}
}

// resolvedHost is the registry host the module resolver of the engine
// gives the fixture module, and whether it gives one.
func resolvedHost(t *testing.T) (string, bool) {
	t.Helper()
	resolver, err := NewModuleResolver()
	if err != nil {
		t.Fatal(err)
	}
	loc, ok := resolver.ResolveToLocation("models.atlas.example/shared-edge@v0", "v0.1.0")
	return loc.Host, ok
}

// An unset or blank CUE_REGISTRY resolves no module to a registry, where
// CUE itself would use its public registry; a set one is used as it is.
// Mutation: falling back to the environment as CUE does (no none default)
// resolves the module to registry.cue.works and fails this test.
// TRLC-LINKS: REQ-EMG-047
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, REF-CUE-OCI-MODULE-REGISTRY
func TestAnUnsetCUERegistryResolvesToNoRegistry(t *testing.T) {
	unsetCUERegistry(t)
	if got := CUERegistry(); got != "none" {
		t.Errorf("unset: CUERegistry() = %q, want none", got)
	}
	if host, ok := resolvedHost(t); ok {
		t.Errorf("unset: the module resolves to %s, want no registry", host)
	}
	for _, c := range []struct{ value, wantHost string }{
		{"  ", ""},
		{"example.com/other=127.0.0.1:5000+insecure", ""},
		{"simple:", ""},
		{"127.0.0.1:5000+insecure", "127.0.0.1:5000"},
	} {
		t.Setenv("CUE_REGISTRY", c.value)
		if host, _ := resolvedHost(t); host != c.wantHost {
			t.Errorf("CUE_REGISTRY=%q: the module resolves to %q, want %q", c.value, host, c.wantHost)
		}
	}
}

// A CUE_REGISTRY value gets none as its default registry exactly when it
// names no default; a file: or inline: configuration is kept as it is.
// Mutation: appending none after a default, or not after prefix routes
// only, fails this test.
// TRLC-LINKS: REQ-EMG-047
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, REF-CUE-OCI-MODULE-REGISTRY
func TestWithNoPublicDefault(t *testing.T) {
	for v, want := range map[string]string{
		"":                                "none",
		"  ":                              "none",
		"none":                            "none",
		"simple:":                         "none",
		"registry.example.com":            "registry.example.com",
		" registry.example.com ":          "registry.example.com",
		"a.example=r.example.com":         "a.example=r.example.com,none",
		"a.example=r.example.com,none":    "a.example=r.example.com,none",
		"a.example=r.example.com,reg.com": "a.example=r.example.com,reg.com",
		"simple:a.example=r.example.com":  "simple:a.example=r.example.com,none",
		"file:/etc/cue/registry.cue":      "file:/etc/cue/registry.cue",
		"inline:{}":                       "inline:{}",
	} {
		if got := WithNoPublicDefault(v); got != want {
			t.Errorf("WithNoPublicDefault(%q) = %q, want %q", v, got, want)
		}
	}
}

// A composition with a registry dependency and no CUE_REGISTRY reports the
// dependency as composition.module_fetch_failed, and the message says that
// no registry is set and how to name one. That no registry is contacted is
// TestAnUnsetCUERegistryResolvesToNoRegistry.
// Mutation: dropping the hint, or adding it when CUE_REGISTRY is set, fails this test.
// TRLC-LINKS: REQ-EMG-047, REQ-EMG-360
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, REF-CUE-OCI-MODULE-REGISTRY
func TestAFetchWithoutCUERegistrySaysHowToSetOne(t *testing.T) {
	unsetCUERegistry(t)
	workspace := filepath.Join(t.TempDir(), "workspace")
	testutil.WriteParentWithOCIModule(t, workspace, testutil.OCIParent{Path: "models.atlas.example/shared-edge@v0", Version: "v0.1.0"})
	testutil.WorkspaceBoundary(t, workspace) // no workspace above TMPDIR, and no module cache of one
	res, err := GenerateCompositionFromFile(filepath.Join(workspace, "engmod.yml"))
	requireEqual(t, err, nil)
	d := firstDiag(res.Diagnostics, "composition.module_fetch_failed")
	if d == nil {
		t.Fatalf("no fetch failure without a registry: %v", res.Diagnostics)
	}
	if !strings.Contains(d.Message, `dependency "shared"`) {
		t.Errorf("the failure does not name the dependency: %s", d.Message)
	}
	if !strings.Contains(d.Message, "CUE_REGISTRY is not set, so the engine uses no registry") || !strings.Contains(d.Message, "registry.cue.works") {
		t.Errorf("the failure does not say how to set a registry: %s", d.Message)
	}
	// A set CUE_REGISTRY whose routes do not name the module: the fetch
	// finds no registry (none is its default) and contacts nothing.
	t.Setenv("CUE_REGISTRY", "other.example=127.0.0.1:1+insecure")
	res, err = GenerateCompositionFromFile(filepath.Join(workspace, "engmod.yml"))
	requireEqual(t, err, nil)
	if d := firstDiag(res.Diagnostics, "composition.module_fetch_failed"); d == nil || strings.Contains(d.Message, "CUE_REGISTRY is not set") {
		t.Errorf("a set CUE_REGISTRY gets the unset hint: %v", d)
	}
}

// The hint is added only to a failure that found no registry for the module,
// and only while CUE_REGISTRY is not set or blank.
// Mutation: adding the hint to every failure, or not trimming a blank
// CUE_REGISTRY, fails this test.
// TRLC-LINKS: REQ-EMG-360
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION
func TestTheFetchHintIsOnlyForAMissingRegistry(t *testing.T) {
	unsetCUERegistry(t)
	if fetchHint(fmt.Errorf("fetch: %w", modregistry.ErrNotFound)) == "" {
		t.Error("no hint for a module that resolves to no registry")
	}
	if got := fetchHint(errors.New("mkdir .engmod/modules: permission denied")); got != "" {
		t.Errorf("a local failure gets the hint: %q", got)
	}
	t.Setenv("CUE_REGISTRY", "  ")
	if fetchHint(fmt.Errorf("fetch: %w", modregistry.ErrNotFound)) == "" {
		t.Error("no hint for a blank CUE_REGISTRY")
	}
}
