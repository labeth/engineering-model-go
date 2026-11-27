// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

const validManifest = `schemaVersion: 3
module:
  path: example.com/test@v1
  version: v1.0.0
  modelId: TEST-MODEL
  title: Test model
  introduction: Test introduction
  kind: system
documents:
  catalog: [model/catalog.yml]
  requirements: [model/requirements.yml]
  architecture: [model/architecture.yml]
  behavior: [model/behavior.yml]
  assurance: [model/assurance.yml]
  compliance: [model/compliance.yml]
  views: [model/views.yml]
  decisions: [model/decisions.yml]
dependencies: []
publications: []
inferenceHints: {}
`

// TRLC-LINKS: REQ-EMG-044, REQ-EMG-046, REQ-EMG-051
func TestLoadBundleAggregatesSchemaV2Domains(t *testing.T) {
	dir := writeV2Fixture(t, validManifest)
	bundle, err := LoadBundle(filepath.Join(dir, "engmod.yml"))
	if err != nil {
		t.Fatal(err)
	}
	requireAggregatedDomains(t, bundle)
	if got := bundle.Architecture.AuthoredArchitecture.Mappings; len(got) != 1 || got[0].Type != "writes" {
		t.Fatalf("relationships were not aggregated as mappings: %+v", got)
	}
	if got := bundle.Design.Design.FunctionalUnits; len(got) != 1 || got[0].Views["intent"].Narrative != "Narrative" {
		t.Fatalf("view narratives were not aggregated into design: %+v", got)
	}
	requireQualifiedRequirement(t, bundle)
	requireDocumentDefinitions(t, bundle)
	if _, err := LoadCanonicalBundle(filepath.Join(dir, "engmod.yml")); err != nil {
		t.Fatalf("load canonical bundle from manifest: %v", err)
	}
}

// requireAggregatedDomains fails unless the architecture of the fixture bundle
// carries its model id, unit, machine states, control and compliance profile.
func requireAggregatedDomains(t *testing.T, bundle Bundle) {
	t.Helper()
	architecture := bundle.Architecture
	authored := architecture.AuthoredArchitecture
	if architecture.Model.ID != "TEST-MODEL" || len(authored.FunctionalUnits) != 1 || len(authored.MachineStates()) != 2 {
		t.Fatalf("domain documents were not aggregated: %+v", architecture)
	}
	if len(authored.Controls) != 1 || len(architecture.Compliance.Profiles) != 1 {
		t.Fatalf("domain documents were not aggregated: %+v", architecture)
	}
}

// requireQualifiedRequirement fails unless the fixture requirement loaded with
// its qualification metadata.
func requireQualifiedRequirement(t *testing.T, bundle Bundle) {
	t.Helper()
	got := bundle.Requirements.Requirements
	if len(got) != 1 || got[0].Title != "Qualified requirement" {
		t.Fatalf("requirement qualification metadata was not loaded: %+v", got)
	}
	if got[0].VerificationMethods[0] != "test" || !got[0].Derived {
		t.Fatalf("requirement qualification metadata was not loaded: %+v", got)
	}
}

// requireDocumentDefinitions fails unless the fixture document definition
// loaded with its control identifier and content references.
func requireDocumentDefinitions(t *testing.T, bundle Bundle) {
	t.Helper()
	got := bundle.Views.Documents
	if len(got) != 1 || got[0].Control.Identifier != "DOC-001" || got[0].ContentRefs[0] != "REQ-A" {
		t.Fatalf("document definitions were not loaded: %+v", got)
	}
}

// TRLC-LINKS: REQ-EMG-044, REQ-EMG-046
func TestLoadBundleRejectsArchitectureEntryPoint(t *testing.T) {
	dir := writeV2Fixture(t, validManifest)
	_, err := LoadBundle(filepath.Join(dir, "model", "architecture.yml"))
	if err == nil || !strings.Contains(err.Error(), "engmod.yml") {
		t.Fatalf("expected manifest-only entry rejection, got %v", err)
	}
	_, err = LoadCanonicalBundle(filepath.Join(dir, "model", "architecture.yml"))
	if err == nil || !strings.Contains(err.Error(), "engmod.yml") {
		t.Fatalf("expected canonical manifest-only entry rejection, got %v", err)
	}
}

// TRLC-LINKS: REQ-EMG-044, REQ-EMG-046
func TestSchemaV2RejectsMissingSchemaVersion(t *testing.T) {
	dir := writeV2Fixture(t, strings.TrimPrefix(validManifest, "schemaVersion: 3\n"))
	_, err := LoadBundle(filepath.Join(dir, "engmod.yml"))
	if err == nil || !strings.Contains(err.Error(), "schemaVersion") {
		t.Fatalf("expected required schemaVersion error, got %v", err)
	}
}

// TRLC-LINKS: REQ-EMG-044, REQ-EMG-046
func TestManifestRequiresEveryExplicitDomainDocument(t *testing.T) {
	fields := []string{"catalog", "requirements", "architecture", "behavior", "assurance", "compliance", "views", "decisions"}
	for _, field := range fields {
		t.Run(field, func(t *testing.T) {
			line := "  " + field + ": [model/" + field + ".yml]\n"
			dir := writeV2Fixture(t, strings.Replace(validManifest, line, "", 1))
			_, err := LoadBundle(filepath.Join(dir, "engmod.yml"))
			if err == nil || !strings.Contains(err.Error(), "documents."+field) {
				t.Fatalf("expected missing %s path error, got %v", field, err)
			}
		})
	}
}

// TRLC-LINKS: REQ-EMG-044, REQ-EMG-046
func TestLoadBundleUsesOnlyExplicitDocumentPaths(t *testing.T) {
	manifest := strings.Replace(validManifest, "catalog: [model/catalog.yml]", "catalog: [model/vocabulary.yml]", 1)
	dir := writeV2Fixture(t, manifest)
	if err := os.Rename(filepath.Join(dir, "model", "catalog.yml"), filepath.Join(dir, "model", "vocabulary.yml")); err != nil {
		t.Fatal(err)
	}
	bundle, err := LoadBundle(filepath.Join(dir, "engmod.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if files := bundle.Sources.Files("catalog"); len(files) != 1 || filepath.Base(files[0]) != "vocabulary.yml" {
		t.Fatalf("explicit catalog path was not used: %v", files)
	}
}

// inferenceHints.topLevel no longer exists (D22: no model can know it is
// top level): the manifest load rejects it, and so does each strict layer
// on its own, the CUE schema and the typed decode.
// TRLC-LINKS: REQ-EMG-090
func TestManifestRejectsInferenceHintsTopLevel(t *testing.T) {
	manifest := strings.Replace(validManifest, "inferenceHints: {}\n", "inferenceHints:\n  topLevel: true\n", 1)
	dir := writeV2Fixture(t, manifest)
	if _, err := LoadBundle(filepath.Join(dir, "engmod.yml")); err == nil || !strings.Contains(err.Error(), "topLevel") {
		t.Fatalf("want a load error naming topLevel, got %v", err)
	}
	var doc ManifestDocument
	if err := validateCanonicalParts([]DocumentPart{{Path: "engmod.yml", Data: []byte(manifest)}}, &doc); err == nil || !strings.Contains(err.Error(), "topLevel") {
		t.Fatalf("want a CUE schema error naming topLevel, got %v", err)
	}
	dec := yaml.NewDecoder(strings.NewReader(manifest))
	dec.KnownFields(true)
	if err := dec.Decode(&doc); err == nil || !strings.Contains(err.Error(), "topLevel") {
		t.Fatalf("want a typed decode error naming topLevel, got %v", err)
	}
}

// TRLC-LINKS: REQ-EMG-046
func TestSchemaV2RejectsUnknownFieldsAndRelationshipKinds(t *testing.T) {
	t.Run("unknown field", func(t *testing.T) {
		dir := writeV2Fixture(t, validManifest)
		path := filepath.Join(dir, "model", "behavior.yml")
		source := readTestFile(t, path) + "unexpected: true\n"
		writeTestFile(t, path, source)
		_, err := LoadBundle(filepath.Join(dir, "engmod.yml"))
		if err == nil || !strings.Contains(err.Error(), "unexpected") {
			t.Fatalf("expected strict unknown-field error, got %v", err)
		}
	})
	t.Run("unsupported relationship", func(t *testing.T) {
		dir := writeV2Fixture(t, validManifest)
		path := filepath.Join(dir, "model", "behavior.yml")
		source := strings.Replace(readTestFile(t, path), "type: writes", "type: arbitrary", 1)
		writeTestFile(t, path, source)
		_, err := LoadBundle(filepath.Join(dir, "engmod.yml"))
		if err == nil || !strings.Contains(err.Error(), "relationships.0.type") {
			t.Fatalf("expected typed relationship error, got %v", err)
		}
	})
}

// An authored risk or threat scenario ID with :: is rejected at load: alias::ID
// is reserved for entities imported by composition, which validation skips as
// belonging to another model, so a local alias-looking ID cannot dodge the
// acceptance check. A plain ID loads.
// Mutation: dropping the !~"::" constraint from #LocalID loads both bundles.
// TRLC-LINKS: REQ-EMG-085, REQ-EMG-035
// ENGMODEL-LINKS: FU-MODEL-LOADER, FU-VALIDATION-ENGINE
func TestSchemaRejectsQualifiedLocalRiskAndThreatIDs(t *testing.T) {
	for name, entry := range map[string]string{
		"risk":           "  risks:\n    - id: %s\n      title: R\n      status: accepted\n",
		"threatScenario": "  threatScenarios:\n    - id: %s\n      title: T\n      status: accepted\n      appliesTo: [FU-A]\n",
	} {
		t.Run(name, func(t *testing.T) {
			requireRejectedOnlyWhenQualified(t, entry, "dep::RISK-X")
			requireRejectedOnlyWhenQualified(t, entry, "RISK-X")
		})
	}
}

// requireRejectedOnlyWhenQualified loads the fixture with the entry format
// filled with id and fails unless the load is rejected exactly when the id is
// an alias::ID.
func requireRejectedOnlyWhenQualified(t *testing.T, entry, id string) {
	t.Helper()
	err := loadWithAssuranceEntry(t, fmt.Sprintf(entry, id))
	if qualified := strings.Contains(id, "::"); qualified != (err != nil) {
		t.Fatalf("id %q: load error %v, want rejected only for alias::ID", id, err)
	}
}

// loadWithAssuranceEntry loads the fixture bundle with entry appended to its
// assurance document and returns the load error.
func loadWithAssuranceEntry(t *testing.T, entry string) error {
	t.Helper()
	dir := writeV2Fixture(t, validManifest)
	path := filepath.Join(dir, "model", "assurance.yml")
	writeTestFile(t, path, readTestFile(t, path)+entry)
	_, err := LoadBundle(filepath.Join(dir, "engmod.yml"))
	return err
}

// TRLC-LINKS: REQ-EMG-045
// ENGMODEL-LINKS: DO-MODEL-AUTHORING-CONTRACT
func TestBuildAuthoringContractDescribesSchemaV2(t *testing.T) {
	dir := writeV2Fixture(t, validManifest)
	bundle, err := LoadBundle(filepath.Join(dir, "engmod.yml"))
	if err != nil {
		t.Fatal(err)
	}

	contract := BuildAuthoringContract(bundle)
	if contract.ContractVersion != AuthoringContractVersion || len(contract.Documents) != 9 {
		t.Fatalf("unexpected schema-v2 authoring contract: %+v", contract)
	}

	for _, document := range contract.Documents {
		requireCompleteDocumentContract(t, document)
	}
}

// requireCompleteDocumentContract fails unless the document is required, at
// the current schema version and names its files and schema path.
func requireCompleteDocumentContract(t *testing.T, document AuthoringDocument) {
	t.Helper()
	if !document.Required || document.SchemaVersion != CurrentSchemaVersion {
		t.Fatalf("incomplete document contract: %+v", document)
	}
	if len(document.Files) == 0 || document.SchemaPath == "" {
		t.Fatalf("incomplete document contract: %+v", document)
	}
}

// documentSchemaDefinitions names the CUE definition of each authored document kind.
var documentSchemaDefinitions = map[string]string{
	"manifest": "ManifestDocument", "catalog": "CatalogDocument", "requirements": "RequirementsDocument",
	"architecture": "ArchitectureInputDocument", "behavior": "BehaviorDocument", "assurance": "AssuranceDocument",
	"compliance": "ComplianceDocument", "views": "ViewsDocument", "decisions": "DecisionsDocument",
	"aviation": "AviationDocument", "reqLinks": "ReqLinksDocument", "workspace": "WorkspaceDocument",
}

// TRLC-LINKS: REQ-EMG-045
// ENGMODEL-LINKS: DO-MODEL-AUTHORING-CONTRACT
func TestAuthoringContractSchemaPathsHoldTheirDocumentDefinitions(t *testing.T) {
	// The two examples between them carry the optional aviation and reqLinks documents.
	for _, example := range []string{"dal-c-flight-control-sample", "coffee-fleet-ota-cloud-sample"} {
		bundle, err := LoadBundle(filepath.Join("..", "..", "examples", example, "engmod.yml"))
		if err != nil {
			t.Fatal(err)
		}
		contract := BuildAuthoringContract(bundle)
		for _, document := range contract.Documents {
			requireSchemaFileDefines(t, document.SchemaPath, documentSchemaDefinitions[document.Kind])
		}
		requireSchemaFileDefines(t, contract.Dependencies.WorkspaceSchemaPath, documentSchemaDefinitions["workspace"])
	}
}

// requireSchemaFileDefines fails unless the schema file at the repository
// relative path declares the top-level CUE definition #name.
func requireSchemaFileDefines(t *testing.T, path, name string) {
	t.Helper()
	source, err := os.ReadFile(filepath.Join("..", "..", filepath.FromSlash(path)))
	if err != nil {
		t.Fatalf("schema path %q: %v", path, err)
	}
	if name == "" || !strings.Contains("\n"+string(source), "\n#"+name+":") {
		t.Fatalf("schema path %q does not define #%s", path, name)
	}
}

// TRLC-LINKS: REQ-EMG-053, REQ-EMG-056
func TestLoadBundleIncludesOptionalAviationDocument(t *testing.T) {
	bundle, err := LoadBundle(filepath.Join("..", "..", "examples", "dal-c-flight-control-sample", "engmod.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if bundle.Aviation == nil || bundle.Aviation.Aviation.Profile.SoftwareLevel != "C" {
		t.Fatalf("aviation document was not loaded: %+v", bundle.Aviation)
	}
	contract := BuildAuthoringContract(bundle)
	if len(contract.Documents) != 10 {
		t.Fatalf("expected optional aviation authoring document, got %+v", contract.Documents)
	}
	requireLastOptionalDocument(t, contract, AuthoringDocument{Kind: "aviation", SchemaPath: "internal/model/schema/aviation.cue"})
}

// requireLastOptionalDocument fails unless the last document of the contract is
// an optional one with the kind and schema path of want.
func requireLastOptionalDocument(t *testing.T, contract AuthoringContract, want AuthoringDocument) {
	t.Helper()
	last := contract.Documents[len(contract.Documents)-1]
	if last.Kind != want.Kind || last.Required || last.SchemaPath != want.SchemaPath {
		t.Fatalf("unexpected %s authoring contract document: %+v", want.Kind, last)
	}
}

// TRLC-LINKS: REQ-EMG-044, REQ-EMG-046, REQ-EMG-051
func writeV2Fixture(t *testing.T, manifest string) string {
	t.Helper()
	dir, err := os.MkdirTemp(".", ".loader-test-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	files := map[string]string{
		"engmod.yml":             manifest,
		"model/catalog.yml":      "schemaVersion: 3\ncatalog: {}\n",
		"model/requirements.yml": "schemaVersion: 3\nlintRun: {}\nrequirements:\n  - id: REQ-A\n    title: Qualified requirement\n    text: The system shall provide an outcome.\n    category: functional\n    rationale: The outcome is required.\n    sourceRefs: [REF-DOC]\n    verificationMethods: [test]\n    verificationCriteria: The observable outcome is produced.\n    priority: high\n    criticality: high\n    status: approved\n    derived: true\n    derivedRationale: The implementation allocation introduces this requirement.\n    tags: [baseline]\n    appliesTo: [FU-A]\n",
		"model/architecture.yml": "schemaVersion: 3\narchitecture:\n  functionalUnits:\n    - id: FU-A\n      name: A\n  actors:\n    - id: ACT-A\n      name: Stakeholder A\n  referencedElements:\n    - id: REF-DOC\n      name: Source document\n      kind: document\n      layer: external\n      description: Source description\n      version: \"1.0\"\n      date: 2026-09-20\n      uri: https://example.com/source\n      publisher: Example publisher\n  dataObjects:\n    - id: DO-A\n      name: A\n",
		"model/behavior.yml":     "schemaVersion: 3\nbehavior:\n  machines:\n    - id: SM-A\n      owner: FU-A\n      initial: STATE-A\n      states:\n        - {id: STATE-A, name: A}\n        - {id: STATE-B, name: B}\n      transitions:\n        - {id: TR-A, from: STATE-A, to: STATE-B}\n  relationships:\n    - type: writes\n      from: FU-A\n      to: DO-A\n",
		"model/assurance.yml":    "schemaVersion: 3\nassurance:\n  controls:\n    - id: CTRL-A\n      name: A\n",
		"model/compliance.yml":   "schemaVersion: 3\ncompliance:\n  profiles:\n    - id: PROFILE-A\n      href: profile.json\n",
		"model/views.yml":        "schemaVersion: 3\nviews:\n  - id: VIEW-A\n    kind: architecture-intent\n    roots: [FU-A]\nnaf:\n  framework: NAF\n  version: \"4.1\"\n  architectureDescription: Test\n  stakeholders: []\n  concerns: []\n  products: []\ndesign:\n  id: DESIGN-A\n  title: Test\n  functionalUnits:\n    - id: FU-A\n      views:\n        intent:\n          narrative: Narrative\ndocuments:\n  - id: DOC-A\n    title: Formal document\n    kind: system-description\n    purpose: Describe the system.\n    audience: [engineering]\n    stakeholderRefs: [ACT-A]\n    referenceRefs: [REF-DOC]\n    contentRefs: [REQ-A, FU-A, VIEW-A]\n    sections:\n      - id: scope\n        title: Scope\n        narrative: Defines the document scope.\n        includeRefs: [FU-A]\n    control:\n      identifier: DOC-001\n      revision: \"1.0\"\n      status: draft\n      issuedBy: Example issuer\n      issueDate: 2026-09-20\n      language: en\n      documentType: specification\n      confidentiality: internal\n      securityClassification: unclassified\n      exportControlled: false\n      countryOfOrigin: Sweden\n      confidentialityStamp: false\n",
		"model/decisions.yml":    "schemaVersion: 3\ndecisions: []\n",
	}
	for name, content := range files {
		writeTestFile(t, filepath.Join(dir, name), content)
	}
	return dir
}

// TRLC-LINKS: REQ-EMG-044, REQ-EMG-046
func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TRLC-LINKS: REQ-EMG-044, REQ-EMG-046
func readTestFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

const canonicalSemanticsYAML = `
model:
  id: MODEL-A
semantics:
  imports:
    - namespace: MODEL-A
      imported: Systems
      visibility: private
      recursive: true
  elements:
    - id: PKG-DOMAIN
      kind: package_definition
      namespace: MODEL-A
    - id: PART-A
      kind: part_usage
      namespace: PKG-DOMAIN
      typeRef: PART-DEF
      multiplicity: {lower: 1, upper: 4}
      ordered: true
      unique: false
      specializes: [PART-BASE]
      subsets: [PART-SET]
      redefines: [PART-OLD]
      features:
        - name: command
          kind: port
          type: PORT-COMMAND
          conjugated: true
        - name: request
          kind: parameter
          type: ITEM-REQUEST
          direction: in
    - id: CONTROL-FORK
      kind: control_node
      namespace: PKG-DOMAIN
      controlKind: fork
  relationships:
    - id: TRANSITION-A
      kind: transition
      source: STATE-A
      target: STATE-B
      triggers: [EVENT-A]
      guard: {language: expression, value: ready}
      effect: {language: expression, value: notify}
`

const advancedSemanticsYAML = `
model:
  id: MODEL-A
semantics:
  elements:
    - id: REQ-A
      kind: requirement_definition
    - id: UNIT-M
      kind: unit_definition
    - id: CONSTRAINT-A
      kind: constraint_definition
      features:
        - name: maximum
          kind: attribute
          multiplicity: {lower: 1, upper: 1}
          value:
            kind: literal
            typedValue:
              kind: quantity
              quantity: {value: 12.5, unit: UNIT-M}
    - id: OCC-A
      kind: occurrence_usage
      occurrenceId: flight-42
      variation: true
      variants: [OCC-B]
    - id: OCC-B
      kind: snapshot
      occurrenceId: flight-42-at-t1
      portionOf: OCC-A
    - id: EXT-A
      kind: engineering_extension
      extensionNamespace: engineering
      extension: engineering.risk
      targets: [REQ-A]
      metadata:
        - namespace: engineering
          type: engineering.classification
          target: EXT-A
          properties: {level: high}
  relationships:
    - id: VERIFY-A
      kind: verification
      source: OCC-B
      target: REQ-A
`

// decodeStrictArchitecture decodes input as an architecture document with
// unknown fields refused.
func decodeStrictArchitecture(input []byte) (ArchitectureDocument, error) {
	var document ArchitectureDocument
	decoder := yaml.NewDecoder(bytes.NewReader(input))
	decoder.KnownFields(true)
	err := decoder.Decode(&document)
	return document, err
}

// TRLC-LINKS: REQ-EMG-035, REQ-EMG-036
// ENGMODEL-LINKS: DO-CANONICAL-SEMANTIC-MODEL
func TestArchitectureYAMLDecodesCanonicalStructuralAndBehavioralSemantics(t *testing.T) {
	document, err := decodeStrictArchitecture([]byte(canonicalSemanticsYAML))
	if err != nil {
		t.Fatalf("decode canonical semantics: %v", err)
	}

	semantics := document.Semantics
	if len(semantics.Imports) != 1 || len(semantics.Elements) != 3 || len(semantics.Relationships) != 1 {
		t.Fatalf("unexpected semantic content: %+v", semantics)
	}
	requireStructuralModifiers(t, semantics.Elements[1])
	requireBehavioralTransition(t, semantics.Relationships[0])
}

// requireStructuralModifiers fails unless the part decoded with multiplicity
// upper bound 4 and unique set to false.
func requireStructuralModifiers(t *testing.T, part SemanticElement) {
	t.Helper()
	if part.Multiplicity == nil || part.Multiplicity.Upper == nil || *part.Multiplicity.Upper != 4 {
		t.Fatalf("structural modifiers were not decoded: %+v", part)
	}
	if part.Unique == nil || *part.Unique {
		t.Fatalf("structural modifiers were not decoded: %+v", part)
	}
}

// requireBehavioralTransition fails unless the relationship decoded as a
// transition with one trigger, a guard and an effect.
func requireBehavioralTransition(t *testing.T, transition SemanticRelationship) {
	t.Helper()
	if transition.Kind != RelationshipTransition || len(transition.Triggers) != 1 {
		t.Fatalf("behavioral semantics were not decoded: %+v", transition)
	}
	if transition.Guard == nil || transition.Effect == nil {
		t.Fatalf("behavioral semantics were not decoded: %+v", transition)
	}
}

// TRLC-LINKS: REQ-EMG-035, REQ-EMG-036
// ENGMODEL-LINKS: DO-CANONICAL-SEMANTIC-MODEL
func TestArchitectureYAMLDecodesAdvancedCanonicalSemanticsStrictly(t *testing.T) {
	input := []byte(advancedSemanticsYAML)
	document, err := decodeStrictArchitecture(input)
	if err != nil {
		t.Fatalf("decode advanced semantics: %v", err)
	}

	if got := document.Semantics.Elements[2].Features[0].Value.TypedValue.Quantity.Unit; got != "UNIT-M" {
		t.Fatalf("unexpected quantity unit %q", got)
	}

	unknown := bytes.Replace(input, []byte("quantity: {value: 12.5, unit: UNIT-M}"), []byte("quantity: {value: 12.5, unit: UNIT-M, unknown: true}"), 1)
	if _, err := decodeStrictArchitecture(unknown); err == nil {
		t.Fatal("strict decoding accepted an unknown typed quantity field")
	}
}

// TRLC-LINKS: REQ-EMG-044, REQ-EMG-046, REQ-EMG-052
func TestLoadBundleAggregatesSchemaV2ArchitectureSemantics(t *testing.T) {
	bundle, err := LoadBundle(filepath.Join("..", "..", "examples", "coffee-appliance-six-view", "engmod.yml"))
	if err != nil {
		t.Fatalf("load semantic schema-v2 example: %v", err)
	}
	if len(bundle.Architecture.Semantics.Elements) < 20 {
		t.Fatalf("expected canonical semantic elements in aggregate architecture, got %d", len(bundle.Architecture.Semantics.Elements))
	}
	if len(bundle.Architecture.Semantics.Relationships) < 10 {
		t.Fatalf("expected canonical semantic relationships in aggregate architecture, got %d", len(bundle.Architecture.Semantics.Relationships))
	}
	if bundle.Architecture.Semantics.Relationships[4].ItemRef != "ITEM-BREW-SELECTION" {
		t.Fatalf("typed message was not preserved: %+v", bundle.Architecture.Semantics.Relationships[4])
	}
}
