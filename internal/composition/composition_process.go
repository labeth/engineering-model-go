// ENGMODEL-OWNER-UNIT: FU-SYSTEM-COMPOSITION
package composition

// Process imports (ADR-EMG-264): a module with a process or method document
// resolves the dependencies its references name, without a subsystem, and
// a module of kind process resolves every dependency it declares (a company
// process pins the modules it composes). An import is published through
// the union of the publications the dependency selects; its process
// references are then checked against the resolved dependencies.

import (
	"fmt"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// processImportAliases returns the dependency aliases a bundle resolves as
// process imports: every declared alias of a module of kind process, else
// the aliases its process and method documents reference; aliases that a
// subsystem already resolves are left out.
// TRLC-LINKS: REQ-EMG-268
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION
func processImportAliases(bundle model.Bundle) []string {
	subsystems := map[string]bool{}
	for _, sub := range bundle.Architecture.Composition.Subsystems {
		subsystems[strings.TrimSpace(sub.Dependency)] = true
	}
	var out []string
	for _, alias := range candidateImportAliases(bundle) {
		if !subsystems[alias] {
			out = append(out, alias)
		}
	}
	return out
}

// candidateImportAliases are the aliases a bundle would import before the
// subsystem aliases are taken out.
// TRLC-LINKS: REQ-EMG-268
func candidateImportAliases(bundle model.Bundle) []string {
	if strings.TrimSpace(bundle.Manifest.Module.Kind) != model.ModuleKindProcess {
		return model.ProcessDependencyAliases(bundle)
	}
	var out []string
	for _, d := range bundle.Manifest.Dependencies {
		out = append(out, strings.TrimSpace(d.Alias))
	}
	return out
}

// resolveImport resolves one process import of the system and adopts it.
// TRLC-LINKS: REQ-EMG-268
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, DEP-LOCAL-WORKSPACE
func (s *systemResolution) resolveImport(alias string) {
	dependency, ok := s.dependencies[alias]
	if !ok {
		return
	}
	manifest, dir, digest, diags := s.resolver.resolveDependency(dependency, s.ref.manifestPath)
	s.out.diags = append(s.out.diags, diags...)
	if manifest == "" {
		return
	}
	child := s.resolver.resolveSystem(systemRef{dependency: alias, manifestPath: manifest, local: s.resolver.replaced(dependency)}, s.ancestry, false)
	s.out.diags = append(s.out.diags, child.diags...)
	if child.system != nil {
		s.adoptImport(resolvedDependency{dependency: dependency, manifest: manifest, dir: dir, digest: digest}, child)
	}
}

// adoptImport checks the identity of a resolved import, publishes it
// through every publication the dependency selects and makes it an import
// of the system, with its provenance and, for the root, its lock entry.
// TRLC-LINKS: REQ-EMG-268
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION
func (s *systemResolution) adoptImport(located resolvedDependency, resolved resolvedSystem) {
	child, dependency := resolved.system, located.dependency
	child.Local = s.resolver.replaced(dependency)
	if child.ModulePath != dependency.Path || child.Version != dependency.Version {
		s.out.diags = append(s.out.diags, errDiag("composition.module_identity", fmt.Sprintf("dependency %q requested %s@%s but its manifest declares %s@%s", dependency.Alias, dependency.Path, dependency.Version, child.ModulePath, child.Version), located.manifest))
		return
	}
	s.out.diags = append(s.out.diags, selectedPublicationDiagnostics(child, dependency, located.manifest)...)
	child.PublishedIDs, child.PublishedFacet = map[string]bool{}, map[string]string{}
	for _, id := range dependency.Publications {
		publication, ok := publicationByID(child.Bundle.Manifest.Publications, id)
		if !ok {
			continue
		}
		child.Publication = joinPublication(child.Publication, id)
		visible, facets, _ := validatePublication(child.Bundle, publication)
		mergeVisible(child, visible, facets)
		s.out.provenance = append(s.out.provenance, publicationProvenance(dependency.Alias, located, publishedChild{child: child, publication: publication})...)
	}
	s.out.system.Imports = append(s.out.system.Imports, child)
	s.out.provenance = append(s.out.provenance, resolved.provenance...)
	s.out.locks = append(s.out.locks, resolved.locks...)
	s.lock(located)
}

// joinPublication lists the publications an import is published through.
// TRLC-LINKS: REQ-EMG-268
func joinPublication(have, id string) string {
	if have == "" {
		return id
	}
	return have + "," + id
}

// mergeVisible adds the IDs and facets of one publication to an import.
// TRLC-LINKS: REQ-EMG-268
func mergeVisible(child *ComposedSystem, visible map[string]bool, facets map[string]string) {
	for id := range visible {
		child.PublishedIDs[id] = true
	}
	for id, facet := range facets {
		child.PublishedFacet[id] = facet
	}
}

// lock records the lock entry of a dependency of the root system once.
// TRLC-LINKS: REQ-EMG-048, REQ-EMG-268
func (s *systemResolution) lock(located resolvedDependency) {
	dependency := located.dependency
	if !s.root || s.lockedAliases[dependency.Alias] {
		return
	}
	s.out.locks = append(s.out.locks, CompositionLockDependency{
		Alias: dependency.Alias, Path: dependency.Path, Version: dependency.Version,
		Publications: append([]string(nil), dependency.Publications...), Digest: located.digest,
	})
	s.lockedAliases[dependency.Alias] = true
}

// processImports returns the resolved dependencies of a system as the
// process references see them: its imports and its subsystem children, by
// alias.
// TRLC-LINKS: REQ-EMG-268
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION
func processImports(sys *ComposedSystem) map[string]validate.ProcessImport {
	out := map[string]validate.ProcessImport{}
	for _, child := range append(append([]*ComposedSystem(nil), sys.Children...), sys.Imports...) {
		published := child.PublishedIDs
		out[child.Dependency] = validate.ProcessImport{
			Index:   model.NewProcessIndex(child.Bundle),
			Visible: func(id string) bool { return published[id] },
		}
	}
	return out
}

// processReferenceDiagnostics checks the process references of a system to
// its resolved dependencies.
// TRLC-LINKS: REQ-EMG-268
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, FU-VALIDATION-ENGINE
func processReferenceDiagnostics(sys *ComposedSystem, path string) []validate.Diagnostic {
	diags := validate.ProcessImportDiagnostics(sys.Bundle, processImports(sys))
	for i := range diags {
		diags[i].Path = path + ":" + diags[i].Path
	}
	return diags
}
