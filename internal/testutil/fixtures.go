// ENGMODEL-OWNER-UNIT: FU-SYSTEM-COMPOSITION
package testutil

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
)

// modelSchemaVersion is the current model schema version as the text that
// follows "schemaVersion: " in every fixture document (ADR-EMG-077): the
// fixtures take the number from model.CurrentSchemaVersion, so a release that
// raises it does not edit them.
var modelSchemaVersion = strconv.Itoa(model.CurrentSchemaVersion)

// CompleteSwitches is the manifest text of the lifecycle of a complete model at tier poc, with every
// switch the validator requires (ADR-EMG-061): lifecycle with bundles and an
// accepted DEC-TIER-POC, requirementLinks guided (strict is required from mvp).
const CompleteSwitches = `requirementLinks: guided
lifecycle:
  tier: poc
  bundles: [foundation]
  tierDecision: DEC-TIER-POC
`

// TierDecisionPoC is a decisions.yml with the accepted decision, with the
// owner's acceptance record, that records CompleteSwitches.
var TierDecisionPoC = `schemaVersion: ` + modelSchemaVersion + `
decisions:
  - id: DEC-TIER-POC
    title: Fixture runs at the poc tier with the foundation bundle
    status: accepted
    date: 2026-11-12
    acceptedBy:
      actor: "@fixture-owner"
      date: "2026-11-12"
      statement: Accepted by the owner of the fixture.
      independence: author
    context: A test fixture is a complete model at one stated tier.
    decision: |-
      Tier: PoC
      Bundles: foundation
    consequences:
      - The fixture meets the required lifecycle switches.
`

// manifestKey matches a top-level manifest key at the start of a line.
// TRLC-LINKS: REQ-EMG-162, REQ-EMG-163, REQ-EMG-164
func manifestKey(manifestExtra, key string) bool {
	return regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(key) + `:`).MatchString(manifestExtra)
}

// withCompleteSwitches adds the lifecycle of CompleteSwitches to a manifest
// block that writes no lifecycle key itself, and requirementLinks guided
// unless the block writes requirementLinks. A block with its own lifecycle is
// returned unchanged. The boolean reports whether the lifecycle (and with it
// the need for the accepted DEC-TIER-POC) was added.
// TRLC-LINKS: REQ-EMG-162, REQ-EMG-163, REQ-EMG-164
func withCompleteSwitches(manifestExtra string) (string, bool) {
	if manifestKey(manifestExtra, "lifecycle") {
		return manifestExtra, false
	}
	if manifestKey(manifestExtra, "requirementLinks") {
		return manifestExtra + strings.TrimPrefix(CompleteSwitches, "requirementLinks: guided\n"), true
	}
	return manifestExtra + CompleteSwitches, true
}

// V2Module is the module WriteV2ModuleFiles writes: its path, version and
// model ID, the manifest text inserted before the documents block and the body
// of architecture.yml.
type V2Module struct{ Path, Version, ModelID, ManifestExtra, Architecture string }

// WriteV2ModuleFiles writes a schema-v2 model module (cue.mod, engmod.yml and
// the eight domain documents) to dir; manifestExtra is inserted before the
// documents block and architecture is the body of architecture.yml. The module
// is complete at tier poc (lifecycle, accepted DEC-TIER-POC, requirementLinks
// guided, lintRun mode guided); manifestExtra that writes lifecycle itself
// gets no lifecycle, no DEC-TIER-POC (an empty decisions document) and, as
// one that writes requirementLinks, no requirementLinks added.
// TRLC-LINKS: REQ-EMG-047, REQ-EMG-048, REQ-EMG-049, REQ-EMG-051
func WriteV2ModuleFiles(t testing.TB, dir string, m V2Module) {
	t.Helper()
	modulePath, version, modelID := m.Path, m.Version, m.ModelID
	manifestExtra, architecture := m.ManifestExtra, m.Architecture
	if err := os.MkdirAll(filepath.Join(dir, "cue.mod"), 0o755); err != nil {
		t.Fatal(err)
	}
	WriteFile(t, filepath.Join(dir, "cue.mod", "module.cue"), "module: \""+modulePath+"\"\nlanguage: version: \"v0.17.0\"\n")
	manifestExtra, addedLifecycle := withCompleteSwitches(manifestExtra)
	WriteFile(t, filepath.Join(dir, "engmod.yml"), `schemaVersion: `+modelSchemaVersion+`
module:
  path: `+modulePath+`
  version: `+version+`
  modelId: `+modelID+`
  title: `+modelID+`
  introduction: ""
  kind: system
`+manifestExtra+`documents:
  catalog: [model/catalog.yml]
  requirements: [model/requirements.yml]
  architecture: [model/architecture.yml]
  behavior: [model/behavior.yml]
  assurance: [model/assurance.yml]
  compliance: [model/compliance.yml]
  views: [model/views.yml]
  decisions: [model/decisions.yml]
`)
	WriteFile(t, filepath.Join(dir, "model", "catalog.yml"), "schemaVersion: "+modelSchemaVersion+"\ncatalog: {}\n")
	WriteFile(t, filepath.Join(dir, "model", "requirements.yml"), "schemaVersion: "+modelSchemaVersion+"\nlintRun: {mode: guided}\nrequirements:\n  - id: REQ-CHILD\n    text: Child requirement.\n  - id: REQ-SHARED-001\n    text: Shared requirement.\n  - id: REQ-PARENT\n    text: Parent requirement.\n")
	WriteFile(t, filepath.Join(dir, "model", "architecture.yml"), "schemaVersion: "+modelSchemaVersion+"\narchitecture:\n"+architecture)
	WriteFile(t, filepath.Join(dir, "model", "behavior.yml"), "schemaVersion: "+modelSchemaVersion+"\nbehavior: {}\n")
	WriteFile(t, filepath.Join(dir, "model", "assurance.yml"), "schemaVersion: "+modelSchemaVersion+"\nassurance: {}\n")
	WriteFile(t, filepath.Join(dir, "model", "compliance.yml"), "schemaVersion: "+modelSchemaVersion+"\ncompliance: {}\n")
	WriteFile(t, filepath.Join(dir, "model", "views.yml"), "schemaVersion: "+modelSchemaVersion+"\nviews: []\n")
	// DEC-TIER-POC records only the lifecycle this helper added; a manifest with
	// its own lifecycle names its own decision and gets no stray one.
	decisions := "schemaVersion: " + modelSchemaVersion + "\ndecisions: []\n"
	if addedLifecycle {
		decisions = TierDecisionPoC
	}
	WriteFile(t, filepath.Join(dir, "model", "decisions.yml"), decisions)
}

// ifaceManifest is the manifest of the example.com/iface@v0 module.
var ifaceManifest = `schemaVersion: ` + modelSchemaVersion + `
module:
  path: example.com/iface@v0
  version: v0.1.0
  modelId: iface
  title: Interface
  introduction: ""
  kind: system
` + CompleteSwitches + `publications:
  - id: public
    architecture: [FG-NATS, FU-NATS, IF-WS, DO-WS, ACT-OWNER, CAP-SCHEMA]
    assurance: [TB-BUS, CTRL-SCHEMA]
documents:
  catalog: [model/catalog.yml]
  requirements: [model/requirements.yml]
  architecture: [model/architecture.yml]
  behavior: [model/behavior.yml]
  assurance: [model/assurance.yml]
  compliance: [model/compliance.yml]
  views: [model/views.yml]
  decisions: [model/decisions.yml]
`

// ifaceArchitecture is the architecture document of the iface module.
var ifaceArchitecture = `schemaVersion: ` + modelSchemaVersion + `
architecture:
  functionalGroups:
    - id: FG-NATS
      name: NATS
  functionalUnits:
    - id: FU-NATS
      name: NATS contract
      group: FG-NATS
  actors:
    - id: ACT-OWNER
      name: Owner
  interfaces:
    - id: IF-WS
      name: World state
      protocol: nats
      endpoint: simfam.ws.v1
      owner: FU-NATS
  dataObjects:
    - id: DO-WS
      name: World state message
  contract:
    provides:
      - id: CAP-SCHEMA
        kind: capability
`

// ifaceAssurance is the assurance document of the iface module.
var ifaceAssurance = `schemaVersion: ` + modelSchemaVersion + `
assurance:
  controls:
    - id: CTRL-SCHEMA
      name: Schema validation
      category: input-integrity
      description: Validate payloads.
  trustBoundaries:
    - id: TB-BUS
      name: Bus
      description: Message bus.
      boundaryType: network
      members: [FU-NATS]
`

// WriteInterfaceModule writes the example.com/iface@v0 module: it publishes an
// FG, FU, IF, DO, actor, trust boundary, control and the capability CAP-SCHEMA.
// TRLC-LINKS: REQ-EMG-065
func WriteInterfaceModule(t testing.TB, dir string) {
	t.Helper()
	WriteFile(t, filepath.Join(dir, "cue.mod", "module.cue"), "module: \"example.com/iface@v0\"\nlanguage: version: \"v0.17.0\"\n")
	WriteFile(t, filepath.Join(dir, "engmod.yml"), ifaceManifest)
	WriteFile(t, filepath.Join(dir, "model", "catalog.yml"), "schemaVersion: "+modelSchemaVersion+"\ncatalog: {}\n")
	WriteFile(t, filepath.Join(dir, "model", "requirements.yml"), "schemaVersion: "+modelSchemaVersion+"\nlintRun: {mode: guided}\nrequirements:\n  - id: REQ-IF-001\n    text: Interface requirement.\n    realizes: [CAP-SCHEMA]\n")
	WriteFile(t, filepath.Join(dir, "model", "architecture.yml"), ifaceArchitecture)
	WriteFile(t, filepath.Join(dir, "model", "behavior.yml"), "schemaVersion: "+modelSchemaVersion+"\nbehavior: {}\n")
	WriteFile(t, filepath.Join(dir, "model", "assurance.yml"), ifaceAssurance)
	WriteFile(t, filepath.Join(dir, "model", "compliance.yml"), "schemaVersion: "+modelSchemaVersion+"\ncompliance: {}\n")
	WriteFile(t, filepath.Join(dir, "model", "views.yml"), "schemaVersion: "+modelSchemaVersion+"\nviews: []\n")
	WriteFile(t, filepath.Join(dir, "model", "decisions.yml"), TierDecisionPoC)
}

// CompositionModule is the module WriteV2CompositionModule writes: its path,
// version and model ID, the publication name and the architecture and
// requirement IDs the publication holds.
type CompositionModule struct {
	Path, Version, ModelID, Publication string
	ArchitectureIDs, RequirementIDs     []string
}

// WriteV2CompositionModule writes a v2 module that provides one capability
// (the first architecture ID) and publishes the given IDs as publication.
// TRLC-LINKS: REQ-EMG-047, REQ-EMG-048, REQ-EMG-049, REQ-EMG-051
func WriteV2CompositionModule(t testing.TB, dir string, m CompositionModule) {
	t.Helper()
	architectureIDs, requirementIDs := m.ArchitectureIDs, m.RequirementIDs
	capabilityID := "CAP-CHILD"
	if len(architectureIDs) > 0 {
		capabilityID = architectureIDs[0]
	}
	requirementID := "REQ-CHILD"
	if len(requirementIDs) > 0 {
		requirementID = requirementIDs[0]
	}
	WriteV2ModuleFiles(t, dir, V2Module{Path: m.Path, Version: m.Version, ModelID: m.ModelID, Architecture: `  contract:
    provides:
      - id: ` + capabilityID + `
        kind: capability
`})
	fixtureRealization{requirement: requirementID, capability: capabilityID}.write(t, dir)
	var publicationYAML strings.Builder
	publicationYAML.WriteString("publications:\n  - id: " + m.Publication + "\n")
	if len(architectureIDs) > 0 {
		publicationYAML.WriteString("    architecture: [" + strings.Join(architectureIDs, ", ") + "]\n")
	}
	if len(requirementIDs) > 0 {
		publicationYAML.WriteString("    requirements: [" + strings.Join(requirementIDs, ", ") + "]\n")
	}
	path := filepath.Join(dir, "engmod.yml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	WriteFile(t, path, strings.Replace(string(data), "documents:\n", publicationYAML.String()+"documents:\n", 1))
}

// fixtureRealization is the requirement of a WriteV2CompositionModule module
// that realizes its capability (provides.ref was removed, ADR-EMG-075).
type fixtureRealization struct{ requirement, capability string }

// fixtureRequirementTexts are the requirements WriteV2ModuleFiles writes, in
// order, with their text.
var fixtureRequirementTexts = []struct{ id, text string }{
	{"REQ-CHILD", "Child requirement."}, {"REQ-SHARED-001", "Shared requirement."}, {"REQ-PARENT", "Parent requirement."},
}

// write replaces the fixed requirements of the module in dir by the same
// requirements, the realizing one with realizes; the realizing requirement is
// added when the fixed ones lack it.
// TRLC-LINKS: REQ-EMG-047
func (r fixtureRealization) write(t testing.TB, dir string) {
	t.Helper()
	var b strings.Builder
	b.WriteString("schemaVersion: " + modelSchemaVersion + "\nlintRun: {mode: guided}\nrequirements:\n")
	found := false
	for _, x := range fixtureRequirementTexts {
		b.WriteString("  - id: " + x.id + "\n    text: " + x.text + "\n")
		if x.id == r.requirement {
			found = true
			b.WriteString("    realizes: [" + r.capability + "]\n")
		}
	}
	if !found {
		b.WriteString("  - id: " + r.requirement + "\n    text: Provider requirement.\n    realizes: [" + r.capability + "]\n")
	}
	WriteFile(t, filepath.Join(dir, "model", "requirements.yml"), b.String())
}

// V2Parent is the parent WriteV2CompositionParent writes: its dependencies
// block and the body of its architecture document.
type V2Parent struct{ Dependencies, Architecture string }

// WriteV2CompositionParent writes the example.com/parent@v1 module with the
// given dependencies block and architecture body.
// TRLC-LINKS: REQ-EMG-047, REQ-EMG-048, REQ-EMG-049, REQ-EMG-051
func WriteV2CompositionParent(t testing.TB, dir string, p V2Parent) {
	t.Helper()
	WriteV2ModuleFiles(t, dir, V2Module{Path: "example.com/parent@v1", Version: "v1.0.0", ModelID: "PARENT", ManifestExtra: p.Dependencies, Architecture: p.Architecture})
}

// OCIModule is the module WriteOCIModuleFixture writes: its path, model ID,
// capability and the requirement realizing it.
type OCIModule struct{ Path, ModelID, CapabilityID, RequirementID string }

// WriteOCIModuleFixture writes a publishable module providing capabilityID
// (realized by requirementID) under the publication "public".
// TRLC-LINKS: REQ-EMG-047, REQ-EMG-048
func WriteOCIModuleFixture(t testing.TB, dir string, m OCIModule) {
	t.Helper()
	WriteV2CompositionModule(t, dir, CompositionModule{Path: m.Path, Version: "v0.1.0", ModelID: m.ModelID, Publication: "public", ArchitectureIDs: []string{m.CapabilityID}, RequirementIDs: []string{m.RequirementID}})
}

// OCIParent is the dependency WriteParentWithOCIModule declares: the module
// path and version.
type OCIParent struct{ Path, Version string }

// WriteParentWithOCIModule writes a parent depending on modulePath@version as
// alias "shared", composing it as SUB-SHARED.
// TRLC-LINKS: REQ-EMG-047, REQ-EMG-048
func WriteParentWithOCIModule(t testing.TB, dir string, d OCIParent) {
	t.Helper()
	WriteV2CompositionParent(t, dir, V2Parent{Dependencies: `dependencies:
  - alias: shared
    path: ` + d.Path + `
    version: ` + d.Version + `
    publications: [public]
`, Architecture: `  composition:
    subsystems:
      - id: SUB-SHARED
        dependency: shared
        publication: public
`})
}

// WithoutSwitches rewrites the manifest at path without the lifecycle and
// requirementLinks that CompleteSwitches added: the incomplete model that the
// tests of kept library behaviour (a scan or a load of a model without a
// tier) need. The validator reports such a model as an error.
// TRLC-LINKS: REQ-EMG-162, REQ-EMG-163, REQ-EMG-164
func WithoutSwitches(t testing.TB, manifest string) {
	t.Helper()
	data, err := os.ReadFile(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), CompleteSwitches) {
		t.Fatalf("%s does not hold the complete switches", manifest)
	}
	WriteFile(t, manifest, strings.Replace(string(data), CompleteSwitches, "", 1))
}
