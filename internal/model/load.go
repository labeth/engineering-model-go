// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// CurrentSchemaVersion is the model schema version this release reads and
// writes: the one place Go names the number (the CUE constant #SchemaVersion in
// schema/common.cue must equal it). A breaking release raises it and
// engws release-check reports release.schema_version_not_bumped when it does
// not (ADR-EMG-077, REQ-EMG-186).
const CurrentSchemaVersion = 3

// SchemaVersionLine is the top-level manifest or document line that declares
// the current schema version, for code that writes a document.
var SchemaVersionLine = fmt.Sprintf("schemaVersion: %d", CurrentSchemaVersion)

// SchemaVersionRemedy is the fix for a document whose schemaVersion is
// missing or not the current one (ADR-EMG-061). It names only what exists
// today: the manual edit. The upgrade command of engineering-flow is
// planned and not built yet, so no text may tell a user to run it.
var SchemaVersionRemedy = "set " + SchemaVersionLine + " at the top of the file (edit the file; an upgrade command is planned in engineering-flow and does not exist yet)"

// SchemaVersionError reports a schemaVersion that is missing (0) or not the
// current one. Problem is the message without the remedy; Error appends it.
// TRLC-LINKS: REQ-EMG-044, REQ-EMG-046, REQ-EMG-125, REQ-EMG-166
// ENGMODEL-LINKS: FU-MODEL-LOADER
type SchemaVersionError struct {
	Version int
}

// Problem returns what is wrong, without the remedy.
// TRLC-LINKS: REQ-EMG-044, REQ-EMG-046, REQ-EMG-125, REQ-EMG-166
func (e *SchemaVersionError) Problem() string {
	return fmt.Sprintf("unsupported schemaVersion %d; supported version is %d", e.Version, CurrentSchemaVersion)
}

// Error returns the problem and the fix.
// TRLC-LINKS: REQ-EMG-044, REQ-EMG-046, REQ-EMG-125, REQ-EMG-166
func (e *SchemaVersionError) Error() string {
	return e.Problem() + "; fix: " + SchemaVersionRemedy
}

// EffectiveSchemaVersion returns the version when it is the current schema
// version and a *SchemaVersionError (naming its remedy) otherwise.
// TRLC-LINKS: REQ-EMG-044, REQ-EMG-046, REQ-EMG-125, REQ-EMG-166
func EffectiveSchemaVersion(version int) (int, error) {
	if version != CurrentSchemaVersion {
		return 0, &SchemaVersionError{Version: version}
	}
	return version, nil
}

// LoadBundle reads the engmod.yml manifest at manifestPath and every document
// it names, each merged from the files of its documents entry.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL, IF-GO-PKG-MODEL, FLOW-ENGINE-INTEGRATIONS
// TRLC-LINKS: REQ-EMG-001, REQ-EMG-044, REQ-EMG-046, REQ-EMG-049, REQ-EMG-051, REQ-EMG-053, REQ-EMG-054, REQ-EMG-094, REQ-EMG-132, REQ-EMG-212, REQ-EMG-213, REQ-EMG-358
func LoadBundle(manifestPath string) (Bundle, error) {
	return loadBundle(manifestPath, false)
}

// LoadPublishedBundle is LoadBundle for the model of a published dependency
// (a module cache entry or a workspace checkout a composition resolves): a
// published version is immutable, so a manifest released before documents
// were lists, with one path per kind, reads as a list of that path
// (DocumentListManifest), permanently. The project's own manifest is read by
// LoadBundle, which refuses that form.
// ENGMODEL-LINKS: FU-MODEL-LOADER, FU-SYSTEM-COMPOSITION
// TRLC-LINKS: REQ-EMG-212, REQ-EMG-243
func LoadPublishedBundle(manifestPath string) (Bundle, error) {
	return loadBundle(manifestPath, true)
}

// loadBundle loads a model; published reads a one-path documents entry as a
// list.
// TRLC-LINKS: REQ-EMG-212, REQ-EMG-213, REQ-EMG-243
func loadBundle(manifestPath string, published bool) (Bundle, error) {
	manifestPath, manifest, err := loadManifest(manifestPath, published)
	if err != nil {
		return Bundle{}, err
	}
	baseDir := filepath.Dir(manifestPath)
	files, err := ResolveDocumentFiles(manifest.Documents, manifest.Module.Kind, DirMatcher(baseDir))
	if err != nil {
		return Bundle{}, fmt.Errorf("%s: %w", manifestPath, err)
	}
	bundle := Bundle{ManifestPath: manifestPath, Manifest: manifest, Sources: DocumentSources{}}
	loader := documentLoader{baseDir: baseDir, files: files, sources: bundle.Sources}
	architectureInput, err := loader.loadCore(&bundle)
	if err != nil {
		return Bundle{}, err
	}
	if err := loader.loadAviation(&bundle, architectureInput); err != nil {
		return Bundle{}, err
	}
	for _, slot := range optionalSlots(&bundle) {
		if err := loader.loadOptional(slot.kind, slot.out); err != nil {
			return Bundle{}, err
		}
	}
	bundle.Extensions.normalize()
	bundle.Architecture = assembleArchitecture(manifest, architectureInput, bundle)
	bundle.Design = DesignDocument{SchemaVersion: CurrentSchemaVersion, Design: bundle.Views.Design}
	return bundle, nil
}

// optionalSlots are the optional documents a bundle decodes when the
// manifest names them: electronics (ADR-EMG-310), requirement links, process
// and method (ADR-EMG-264), the strategy documents (ADR-EMG-293), the
// enterprise and governance documents (ADR-EMG-294) and the extension
// document (ADR-EMG-300).
// TRLC-LINKS: REQ-EMG-053, REQ-EMG-263, REQ-EMG-293, REQ-EMG-310, REQ-EMG-344, REQ-EMG-358
func optionalSlots(b *Bundle) []documentSlot {
	return []documentSlot{
		{"electronics", &b.Electronics}, {"qualification", &b.Qualification}, {"reqLinks", &b.ReqLinks}, {"process", &b.Process}, {"method", &b.Method},
		{"needs", &b.Needs}, {"intelligence", &b.Intelligence}, {"strategy", &b.Strategy},
		{"measures", &b.Measures}, {"roadmap", &b.Roadmap}, {"capacity", &b.Capacity},
		{"traceLinks", &b.TraceLinks},
		{"enterprise", &b.Enterprise}, {"governance", &b.Governance},
		{ExtensionDocumentKind, &b.Extensions},
	}
}

// loadManifest resolves the manifest path and decodes the manifest at the
// current schema version; a published manifest is read through
// DocumentListManifest first.
// TRLC-LINKS: REQ-EMG-001, REQ-EMG-044, REQ-EMG-046, REQ-EMG-212, REQ-EMG-243
func loadManifest(manifestPath string, published bool) (string, ManifestDocument, error) {
	if filepath.Base(filepath.Clean(manifestPath)) != "engmod.yml" {
		return "", ManifestDocument{}, fmt.Errorf("engmod.yml is the only supported model entry point")
	}
	manifestPath, err := filepath.Abs(manifestPath)
	if err != nil {
		return "", ManifestDocument{}, fmt.Errorf("resolve manifest path: %w", err)
	}
	data, err := readManifest(manifestPath, published)
	if err != nil {
		return "", ManifestDocument{}, err
	}
	if err := checkDocumentLists(manifestPath, data); err != nil {
		return "", ManifestDocument{}, fmt.Errorf("decode manifest file: %w", err)
	}
	var manifest ManifestDocument
	if _, err := DecodeDocument("manifest", []DocumentPart{{Path: manifestPath, Data: data}}, &manifest); err != nil {
		return "", ManifestDocument{}, fmt.Errorf("decode manifest file: %w", err)
	}
	manifest.SchemaVersion, err = EffectiveSchemaVersion(manifest.SchemaVersion)
	if err != nil {
		return "", ManifestDocument{}, fmt.Errorf("manifest schema: %w", err)
	}
	return manifestPath, manifest, nil
}

// readManifest reads the manifest file; a published one is read through
// DocumentListManifest.
// TRLC-LINKS: REQ-EMG-001, REQ-EMG-243
func readManifest(manifestPath string, published bool) ([]byte, error) {
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, fmt.Errorf("decode manifest file: read %s: %w", manifestPath, err)
	}
	if !published {
		return data, nil
	}
	if data, err = DocumentListManifest(data); err != nil {
		return nil, fmt.Errorf("decode manifest file: %s: %w", manifestPath, err)
	}
	return data, nil
}

// documentLoader decodes the documents of a manifest from their files,
// relative to the manifest directory, and records their sources.
type documentLoader struct {
	baseDir string
	files   DocumentFiles
	sources DocumentSources
}

// documentSlot is one document of the manifest: its kind and where it
// decodes to.
type documentSlot struct {
	kind string
	out  any
}

// decode reads the files of one document, merges and decodes them, and
// records the sources of the document.
// TRLC-LINKS: REQ-EMG-001, REQ-EMG-044, REQ-EMG-046, REQ-EMG-053, REQ-EMG-212, REQ-EMG-213
func (l documentLoader) decode(slot documentSlot) error {
	rels := l.files[slot.kind]
	files := make([]string, 0, len(rels))
	for _, rel := range rels {
		files = append(files, filepath.Join(l.baseDir, filepath.FromSlash(rel)))
	}
	parts, err := ReadDocumentParts(files)
	if err != nil {
		return fmt.Errorf("decode %s file: %w", slot.kind, err)
	}
	source, err := DecodeDocument(slot.kind, parts, slot.out)
	if err != nil {
		return fmt.Errorf("decode %s file: %w", slot.kind, err)
	}
	l.sources[slot.kind] = source
	return nil
}

// loadCore decodes the required documents in manifest order into the bundle
// and returns the architecture input, which the bundle keeps only in
// assembled form.
// TRLC-LINKS: REQ-EMG-001, REQ-EMG-044, REQ-EMG-046, REQ-EMG-053, REQ-EMG-212
func (l documentLoader) loadCore(b *Bundle) (ArchitectureInputDocument, error) {
	var architectureInput ArchitectureInputDocument
	slots := []documentSlot{
		{"catalog", &b.Catalog}, {"decisions", &b.Decisions}, {"requirements", &b.Requirements},
		{"architecture", &architectureInput}, {"behavior", &b.Behavior}, {"assurance", &b.Assurance},
		{"compliance", &b.Compliance}, {"views", &b.Views},
	}
	for _, slot := range slots {
		if err := l.decodeCore(slot); err != nil {
			return ArchitectureInputDocument{}, err
		}
	}
	return architectureInput, nil
}

// decodeCore decodes a core document; a system document that a module of
// kind process or strategy leaves out stays empty (ADR-EMG-264, ADR-EMG-293).
// TRLC-LINKS: REQ-EMG-001, REQ-EMG-263, REQ-EMG-293
func (l documentLoader) decodeCore(slot documentSlot) error {
	if len(l.files[slot.kind]) == 0 && IsSystemDocumentKind(slot.kind) {
		return nil
	}
	return l.decode(slot)
}

// loadOptional decodes an optional document when the manifest names it.
// TRLC-LINKS: REQ-EMG-053, REQ-EMG-132, REQ-EMG-212
func (l documentLoader) loadOptional(kind string, out any) error {
	if len(l.files[kind]) == 0 {
		return nil
	}
	return l.decode(documentSlot{kind, out})
}

// loadAviation decodes and validates the optional aviation document.
// TRLC-LINKS: REQ-EMG-053, REQ-EMG-054, REQ-EMG-094
func (l documentLoader) loadAviation(b *Bundle, architectureInput ArchitectureInputDocument) error {
	if len(l.files["aviation"]) == 0 {
		return nil
	}
	var document AviationDocument
	if err := l.decode(documentSlot{"aviation", &document}); err != nil {
		return err
	}
	diagnostics := ValidateAviation(document, b.Requirements, architectureInput)
	if b.Manifest.Lifecycle != nil {
		// With lifecycle the state and completeness codes are tier keyed
		// (validate reports them); structural codes stay fatal.
		diagnostics, _ = SplitAviationDiagnostics(diagnostics)
	}
	if len(diagnostics) > 0 {
		return &AviationValidationError{Diagnostics: diagnostics}
	}
	b.Aviation = &document
	return nil
}

// authoredFromDocuments gathers the authored architecture from the
// architecture, behavior and assurance documents.
// TRLC-LINKS: REQ-EMG-049, REQ-EMG-051
func authoredFromDocuments(input ArchitectureInput, behavior BehaviorDocument, assurance AssuranceDocument) AuthoredArchitecture {
	return AuthoredArchitecture{
		FunctionalGroups: input.FunctionalGroups, FunctionalUnits: input.FunctionalUnits,
		Actors: input.Actors, ReferencedElements: input.ReferencedElements,
		Interfaces: input.Interfaces, DataObjects: input.DataObjects,
		DeploymentTargets: input.DeploymentTargets, HardwareItems: input.HardwareItems,
		HardwareInterfaces: input.HardwareInterfaces,
		Deployment:         input.Deployment,
		Events:             behavior.Behavior.Events,
		Flows:              behavior.Behavior.Flows, Mappings: behavior.Behavior.Relationships,
		Machines:      behavior.Behavior.Machines,
		AttackVectors: assurance.Assurance.AttackVectors, Controls: assurance.Assurance.Controls,
		Risks: assurance.Assurance.Risks, POAMItems: assurance.Assurance.POAMItems,
		TrustBoundaries:      assurance.Assurance.TrustBoundaries,
		ThreatScenarios:      assurance.Assurance.ThreatScenarios,
		ThreatAssumptions:    assurance.Assurance.ThreatAssumptions,
		ThreatOutOfScope:     assurance.Assurance.ThreatOutOfScope,
		ThreatMitigations:    assurance.Assurance.ThreatMitigations,
		ControlVerifications: assurance.Assurance.ControlVerifications,
	}
}

// assembleArchitecture builds the architecture document from the manifest,
// the architecture input and the other decoded documents of the bundle.
// TRLC-LINKS: REQ-EMG-049, REQ-EMG-051
func assembleArchitecture(manifest ManifestDocument, architectureInput ArchitectureInputDocument, b Bundle) ArchitectureDocument {
	input := architectureInput.Architecture
	return ArchitectureDocument{
		SchemaVersion: CurrentSchemaVersion,
		Model: ModelMeta{
			ID: manifest.Module.ModelID, Title: manifest.Module.Title,
			Introduction: manifest.Module.Introduction, Documents: manifest.Documents,
		},
		Decisions: b.Decisions.Decisions, AuthoredArchitecture: authoredFromDocuments(input, b.Behavior, b.Assurance),
		Semantics:  input.Semantics,
		Compliance: b.Compliance.Compliance, Contract: input.Contract,
		Composition: aggregateComposition(input.Composition), InferenceHints: manifest.InferenceHints,
		NAF: b.Views.NAF, Views: b.Views.Views,
	}
}

// TRLC-LINKS: REQ-EMG-047, REQ-EMG-049, REQ-EMG-051
func aggregateComposition(input InputComposition) CompositionModel {
	out := CompositionModel{Satisfactions: input.Satisfactions}
	for _, subsystem := range input.Subsystems {
		out.Subsystems = append(out.Subsystems, Subsystem{
			ID: subsystem.ID, Name: subsystem.Name, Dependency: subsystem.Dependency,
			Publication: subsystem.Publication, Description: subsystem.Description,
		})
	}
	return out
}

// decodeYAMLFile reads and decodes one single-file document (the workspace
// file) like the documents of a manifest.
// TRLC-LINKS: REQ-EMG-001, REQ-EMG-139
func decodeYAMLFile(path string, out any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	_, err = DecodeDocument(filepath.Base(path), []DocumentPart{{Path: path, Data: b}}, out)
	return err
}

// checkSchemaVersion rejects a document whose top-level schemaVersion is
// absent, 0, 1, 3 or anything but the current version, with a
// *SchemaVersionError that carries the fix. It runs before the CUE schema
// check: the CUE schema value is the constant 2, so it would fill in a missing
// version and word a wrong one as an unreadable unification failure. A
// document that does not parse, or whose schemaVersion is not a number, is
// left to the later checks, which report it.
// TRLC-LINKS: REQ-EMG-044, REQ-EMG-046, REQ-EMG-125, REQ-EMG-166
// ENGMODEL-LINKS: FU-MODEL-LOADER
func checkSchemaVersion(path string, source []byte, out any) error {
	if _, err := cueSchemaName(out); err != nil {
		return nil
	}
	var head struct {
		SchemaVersion int `yaml:"schemaVersion"`
	}
	if err := yaml.Unmarshal(source, &head); err != nil {
		return nil
	}
	if _, err := EffectiveSchemaVersion(head.SchemaVersion); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// TRLC-LINKS: REQ-EMG-001
func ensureSingleYAMLDocument(dec *yaml.Decoder) error {
	var extra any
	err := dec.Decode(&extra)
	if err == io.EOF {
		return nil
	}
	if err != nil {
		return err
	}
	return fmt.Errorf("multiple YAML documents are not supported")
}
