// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package engmodel_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	engmodel "github.com/labeth/engineering-model-go"
)

// The facade is the only public API: an external caller loads and validates a
// model with engmodel.* alone, without importing any internal package.
// TRLC-LINKS: REQ-EMG-001, REQ-EMG-044, REQ-EMG-194, REQ-EMG-195
func TestFacadeLoadsAndValidatesWithoutInternalImports(t *testing.T) {
	bundle, err := engmodel.LoadBundle(filepath.Join("examples", "payments-engineering-sample", "engmod.yml"))
	if err != nil {
		t.Fatalf("LoadBundle: %v", err)
	}
	if len(bundle.Requirements.Requirements) == 0 {
		t.Fatal("LoadBundle returned no requirements")
	}
	var diags []engmodel.Diagnostic = engmodel.ValidateBundle(bundle)
	if engmodel.HasErrors(diags) {
		t.Fatalf("sample model has validation errors: %+v", diags)
	}
	assertBrokenAppliesToRejected(t, bundle)
}

// assertBrokenAppliesToRejected checks that ValidateBundle reports a
// requirement that applies to an unknown ID as requirement.invalid_applies_to.
func assertBrokenAppliesToRejected(t *testing.T, bundle engmodel.Bundle) {
	t.Helper()
	broken := bundle
	broken.Requirements.Requirements = append([]engmodel.Requirement(nil), bundle.Requirements.Requirements...)
	broken.Requirements.Requirements[0].AppliesTo = []string{"FU-DOES-NOT-EXIST"}
	diags := engmodel.SortDiagnostics(engmodel.ValidateBundle(broken))
	if !engmodel.HasErrors(diags) {
		t.Fatal("ValidateBundle accepted a requirement that applies to an unknown ID")
	}
	for _, d := range diags {
		if d.Code == "requirement.invalid_applies_to" && d.Severity == engmodel.SeverityError {
			return
		}
	}
	t.Fatalf("expected requirement.invalid_applies_to error, got %+v", diags)
}

// implPackage is an internal package whose exported names the root facade re-exports.
type implPackage struct {
	dir          string
	rootName     map[string]string
	internalOnly []string
}

// facadePackages lists the internal packages the root facade covers and, for each, the names it renames or keeps internal.
func facadePackages() []implPackage {
	var all []implPackage
	for _, part := range [][]implPackage{
		facadePackages1(),
		facadePackages2(),
		facadePackages3(),
		facadePackages4(),
		facadePackages5(),
	} {
		all = append(all, part...)
	}
	return all
}

func facadePackages1() []implPackage {
	return []implPackage{
		{dir: filepath.Join("internal", "reqlint"), rootName: map[string]string{"TermUsage": "CatalogTermUsage"}, internalOnly: []string{
			// requirement lint passes run by internal/asciidoc and internal/reqdelta.
			"LintModelRequirementsEARS", "LintRequirementInternalLinks", "ValidateCatalogDescriptions",
		}},
		{dir: filepath.Join("internal", "reqdelta")},
		{dir: filepath.Join("internal", "generate")},
		{dir: filepath.Join("internal", "asciidoc"), rootName: map[string]string{
			"Options": "AsciiDocOptions", "Result": "AsciiDocResult",
			"Generate": "GenerateAsciiDoc", "GenerateFromFile": "GenerateAsciiDocFromFile",
			// the request struct of Generate.
			"Inputs": "AsciiDocInputs",
		}},
		{dir: filepath.Join("internal", "composition"), internalOnly: []string{
			// used by internal/asciidoc and internal/trace.
			"ComposeForGeneration", "EnrichBundleFromComposition",
			"PathWithin", "ResolutionCount",
			// the composed validation of internal/asciidoc, internal/generate and
			// internal/export/exportgate.
			"ComposeForValidation", "ValidationBundle", "ExcludeUnpublishedReferenceEchoes", "ValidateComposed",
			// the registry default of composition, engws stage and the engws
			// publication check (no public CUE registry by default).
			"CUERegistryNone", "CUERegistry", "WithNoPublicDefault", "HasDefaultRoute", "NewModuleResolver", "IsRegistryConfig",
		}, rootName: map[string]string{"LinkDiagnostics": "RequirementLinkDiagnostics", "TierDiagnostics": "CompositionTierDiagnostics"}},
		{dir: filepath.Join("internal", "reqlinks"), rootName: map[string]string{
			"Kind": "ContractItemKind", "KindCapability": "ContractItemCapability", "KindAssumption": "ContractItemAssumption",
			"Realizer": "ContractItemRealizer", "Item": "ContractItem", "State": "LinkState",
			"StateUnchanged": "LinkStateUnchanged", "StateLocal": "LinkStateLocal", "StateBroken": "LinkStateBroken",
			"StateVersionMismatch": "LinkStateVersionMismatch", "StateChildUnpublished": "LinkStateChildUnpublished",
			"StateUnresolved": "LinkStateUnresolved", "Dependency": "LinkDependency",
			"ItemMeaning": "ContractItemMeaning", "SameMeaning": "SameContractItemMeaning", "MeaningChanges": "ContractItemMeaningChanges",
			"ItemsFromBundle": "ContractItemsFromBundle", "RealizedItems": "RealizedContractItems",
			"PublishedItems": "PublishedContractItems", "EvaluateLinks": "EvaluateRequirementLinks",
			"SortedRealizers": "SortedContractItemRealizers",
			"Reason":          "LinkReason", "ReasonNone": "LinkReasonNone",
			"ReasonUndeclaredAlias": "LinkReasonUndeclaredAlias", "ReasonUnresolved": "LinkReasonUnresolved",
			"ReasonNotInPublication": "LinkReasonNotInPublication", "ReasonNotContractItem": "LinkReasonNotContractItem",
			"ReasonMissing": "LinkReasonMissing", "NonItemReason": "ContractNonItemReason",
		}},
	}
}

func facadePackages2() []implPackage {
	return []implPackage{
		{dir: filepath.Join("internal", "codescan"), rootName: map[string]string{"ListDeclarations": "ListCodeDeclarations"}, internalOnly: []string{
			// code, runtime and verification inference, used by internal/trace
			// and internal/asciidoc; none of it is public API.
			"CodeItem", "EvidenceFileKey", "EvidenceLabel", "EvidenceLabelLookup",
			"GroupedEvidenceLabels", "GroupedFileLabels", "InferCodeItems",
			"InferRuntimeItems", "InferVerificationChecks", "IsGeneratedSource", "IsHardwareItem", "IsVerificationCodeItem",
			// the generated contract files of the electronics document (ADR-EMG-328).
			"GeneratedBy", "GeneratedContracts", "IsContractSource",
			// the ENGMODEL-SIMULATES markers of the board simulators, read by
			// cmd/engkicad (ADR-EMG-331).
			"ParseSimulates", "SimulatorDiagnostics", "SimulatorMarkers",
			"ItemDisplayName", "ItemEvidenceElement", "ItemPath", "JoinLineNumbers",
			"LanguageFromPath", "ModelRootDir", "NormalizeResultStatus",
			"ParseLineNumberList", "RuntimeItem", "SanitizeNode", "SanitizeSourcePath",
			"SkipScanDir", "SplitEvidencePathLines", "SplitSourceLine",
			"UniqueExistingSources", "VerificationCheck", "VerificationResult",
			"VerificationScan", "WithCodeIndex", "WithDefaultCodeRoot",
			// the code scope the MCP tools share with the check (REQ-EMG-114).
			"CodeScopeSkip", "ScanCodeScope",
			// the one reader of formal (Quint) evidence, shared by internal/trace,
			// internal/export/gemara and internal/mcp (REQ-EMG-145..148).
			"FormalEntry", "FormalEvidenceFile", "FormalEvidenceFiles", "FormalFailed",
			"FormalGeneratedHeader", "FormalNotRun", "FormalPass", "FormalStale",
			"FormalStaleReason", "ReadFormalEvidence", "VerificationResultRoots",
			// the Kani harnesses of the verification inference, read by
			// internal/trace (REQ-EMG-253, REQ-EMG-255); the public form is
			// TraceProofRef.
			"ProofCheckKind", "ProofHarness", "ProofPass", "ProofFailed", "ProofStale", "ProofUnrecorded", "ProofVacuous",
		}},
		{dir: filepath.Join("internal", "trace"), rootName: map[string]string{
			"Matrix": "TraceMatrix", "Row": "TraceRow", "Provenance": "TraceProvenance",
			"DelegatedStatus": "TraceDelegatedStatus", "CodeRef": "TraceCodeRef",
			"Summary": "TraceSummary", "Options": "TraceOptions",
			"LinkRef":  "TraceLinkRef",
			"ProofRef": "TraceProofRef", "ProofCovers": "TraceProofCovers",
			"BuildFromFiles": "BuildTraceMatrixFromFiles", "BuildFromFilesWith": "BuildTraceMatrixFromFilesWith",
			"Delta": "TraceDelta", "DeltaOf": "DiffTraceMatrices", "StatusChange": "TraceStatusChange",
			"TierGapFromFiles": "TierGapFromFilesWith",
			// the request struct of BuildFromFilesWith and TierGapFromFiles.
			"FileRequest": "TraceFiles",
			// the interface rows of the matrix (REQ-EMG-319).
			"InterfaceRow": "TraceInterfaceRow", "InterfaceBoth": "TraceInterfaceBoth",
			"InterfaceHardware": "TraceInterfaceHardware", "InterfaceSoftware": "TraceInterfaceSoftware",
			"InterfaceNone": "TraceInterfaceNone",
			// the simulator rows of the matrix (REQ-EMG-343).
			"SimulatorRow": "TraceSimulatorRow", "SimulatorCovering": "TraceSimulatorCovering",
			"SimulatorNone": "TraceSimulatorNone",
		}, internalOnly: []string{
			// used by internal/asciidoc and internal/reqdelta.
			"EffectiveCodeRoots", "KnownModelIDs", "ScopeCodeToModel", "ValidateIntegrity",
			// the evidence parameter of ValidateIntegrity.
			"Evidence",
			// used by internal/asciidoc for the requirement link tree.
			"DependencyRequirementStatus",
		}},
	}
}

func facadePackages3() []implPackage {
	return []implPackage{
		{dir: filepath.Join("internal", "export", "gemara"), rootName: map[string]string{
			"Version": "GemaraVersion", "Options": "GemaraExportOptions",
			"Result": "GemaraExportResult", "EvaluationResult": "GemaraEvaluationResult",
			"CrossReferenceError": "GemaraCrossReferenceError", "Generate": "GenerateGemara",
			"GenerateFromFile":                        "GenerateGemaraFromFile",
			"GenerateEvaluationLog":                   "GenerateGemaraEvaluationLog",
			"GenerateEvaluationLogFromFiles":          "GenerateGemaraEvaluationLogFromFiles",
			"GenerateOSCALCatalog":                    "GenerateGemaraOSCALCatalog",
			"GenerateOSCALCatalogFromFile":            "GenerateGemaraOSCALCatalogFromFile",
			"GenerateOSCALAssessmentResults":          "GenerateGemaraOSCALAssessmentResults",
			"GenerateOSCALAssessmentResultsFromFiles": "GenerateGemaraOSCALAssessmentResultsFromFiles",
			"CheckCrossReferences":                    "CheckGemaraCrossReferences",
			"CheckModelConsistency":                   "CheckGemaraModelConsistency",
			// the request structs of the evaluation-log and OSCAL
			// assessment-results generators.
			"FileInputs": "GemaraFiles", "EvalRun": "GemaraEvalRun",
		}},
		{dir: filepath.Join("internal", "export", "oscal"), rootName: map[string]string{
			"SSPOptions": "OSCALSSPOptions", "SSPResult": "OSCALSSPResult",
			"SSPDocument": "OSCALSSPDocument", "APOptions": "OSCALAPOptions",
			"APResult": "OSCALAPResult", "APDocument": "OSCALAPDocument",
			"AROptions": "OSCALAROptions", "ARResult": "OSCALARResult",
			"ARDocument": "OSCALARDocument", "POAMOptions": "OSCALPOAMOptions",
			"POAMResult": "OSCALPOAMResult", "POAMDocument": "OSCALPOAMDocument",
			"ProfileOptions": "OSCALProfileOptions", "GenerateSSP": "GenerateOSCALSSP",
			"GenerateSSPFromFile":               "GenerateOSCALSSPFromFile",
			"GenerateAssessmentPlan":            "GenerateOSCALAssessmentPlan",
			"GenerateAssessmentPlanFromFile":    "GenerateOSCALAssessmentPlanFromFile",
			"GenerateAssessmentResults":         "GenerateOSCALAssessmentResults",
			"GenerateAssessmentResultsFromFile": "GenerateOSCALAssessmentResultsFromFile",
			"GeneratePOAM":                      "GenerateOSCALPOAM",
			"GeneratePOAMFromFile":              "GenerateOSCALPOAMFromFile",
			"GenerateProfile":                   "GenerateOSCALProfile",
			"GenerateProfileFromFile":           "GenerateOSCALProfileFromFile",
			"ErrNoCompliance":                   "ErrNoOSCALCompliance", "ErrNoProfiles": "ErrNoOSCALProfiles",
		}},
	}
}

func facadePackages4() []implPackage {
	return []implPackage{
		{dir: filepath.Join("internal", "export", "sysml"), rootName: map[string]string{
			"ExportResult": "SysMLExportResult", "RendererCoverage": "SysMLRendererCoverage",
			"RendererEvidence": "SysMLRendererEvidence", "RoundTripResult": "SysMLRoundTripResult",
			"CoverageManifest":  "SysMLCoverageManifest",
			"CoverageAuthority": "SysMLCoverageAuthority", "CoverageTotals": "SysMLCoverageTotals",
			"MetaclassCoverage":     "SysMLMetaclassCoverage",
			"PropertyCoverage":      "SysMLPropertyCoverage",
			"RelationshipCoverage":  "SysMLRelationshipCoverage",
			"ExtensionCoverage":     "SysMLExtensionCoverage",
			"CoverageCheckEvidence": "SysMLCoverageCheckEvidence", "GenerateV2": "GenerateSysMLV2",
			"GenerateV2FromFile":   "GenerateSysMLV2FromFile",
			"GenerateV2Projection": "GenerateSysMLV2Projection", "V2Coverage": "SysMLV2Coverage",
			"ValidateV2Coverage": "ValidateSysMLV2Coverage",
			"ExportV2Project":    "ExportSysMLV2Project", "ReopenV2Project": "ReopenSysMLV2Project",
			"VerifyV2RoundTrip":  "VerifySysMLV2RoundTrip",
			"ImportV2Project":    "ImportSysMLV2Project",
			"CompareV2RoundTrip": "CompareSysMLV2RoundTrip",
			// the path group of the export, reopen and verify functions.
			"InterchangePaths": "SysMLInterchangePaths",
		}},
		{dir: filepath.Join("internal", "export", "structurizr"), rootName: map[string]string{
			"Result": "StructurizrExportResult", "GenerateDSL": "GenerateStructurizrDSL",
			"GenerateDSLFromFile": "GenerateStructurizrDSLFromFile",
		}},
		{dir: filepath.Join("internal", "export", "threatmodel"), rootName: map[string]string{
			"Format":               "ThreatModelFormat",
			"FormatThreatDragonV2": "ThreatModelFormatThreatDragonV2",
			"FormatOpenOTM":        "ThreatModelFormatOpenOTM", "Options": "ThreatModelExportOptions",
			"Result": "ThreatModelExportResult", "Generate": "GenerateThreatModelExport",
			"GenerateFromFile": "GenerateThreatModelExportFromFile",
		}},
		{dir: filepath.Join("internal", "export", "naf"), rootName: map[string]string{
			"Result": "NAFExportResult", "GenerateV41": "GenerateNAFV41",
			"GenerateV41FromFile": "GenerateNAFV41FromFile",
		}},
	}
}

func facadePackages5() []implPackage {
	return []implPackage{
		{dir: filepath.Join("internal", "export", "trlc"), rootName: map[string]string{
			"Options": "TRLCExportOptions", "Result": "TRLCExportResult",
			"GenerateRequirements":         "GenerateTRLCRequirements",
			"GenerateRequirementsFromFile": "GenerateTRLCRequirementsFromFile",
		}, internalOnly: []string{
			// used by internal/export/lobster.
			"SanitizeIdentifier",
		}},
		{dir: filepath.Join("internal", "export", "lobster"), rootName: map[string]string{
			"Options": "LobsterActivityExportOptions", "Result": "LobsterActivityExportResult",
			"ErrNoActivities":              "ErrNoLobsterActivities",
			"GenerateActivityTraceFromDir": "GenerateLobsterActivityTraceFromDir",
		}},
		{dir: filepath.Join("internal", "export", "airborne"), rootName: map[string]string{
			"Disclaimer": "AirborneDisclaimer", "Options": "AirborneAssuranceOptions",
			"Result":           "AirborneAssuranceResult",
			"GenerateFromFile": "GenerateAirborneAssuranceFromFile",
		}},
		{dir: filepath.Join("internal", "export", "quint"), rootName: map[string]string{
			"Result": "QuintExportResult", "File": "QuintFile", "Invariant": "QuintInvariant",
			"Generate": "GenerateQuint", "GenerateFromFile": "GenerateQuintFromFile",
			"GeneratedHeader": "QuintGeneratedHeader", "RequirementCheck": "QuintRequirementCheck",
			"CheckKindDeadline": "QuintCheckKindDeadline", "CheckKindLiveness": "QuintCheckKindLiveness",
		}},
		{dir: filepath.Join("internal", "health", "scan"), rootName: map[string]string{
			"Options": "HealthScanOptions", "Scan": "ScanHealth", "ErrSetup": "ErrHealthSetup",
			"CheckOptions": "HealthCheckOptions", "Check": "CheckHealth",
		}, internalOnly: []string{
			// pipeline constants: the diagnostic codes of a file that was not
			// analysed and the size limit, read from the report.
			"CodeFileSkipped", "CodeFileFailed", "MaxFileBytes",
		}},
		{dir: filepath.Join("internal", "process"), rootName: processRootNames},
		{dir: filepath.Join("internal", "export", "exportutil"), internalOnly: []string{
			// generation timestamps shared by the Gemara and OSCAL exporters.
			"NormalizeGeneratedTimestamp", "ResolveGeneratedTimestamp",
			// external tool lookup shared by the exporters.
			"ResolveExternalTool",
		}},
	}
}

// Every exported top-level name of the implementation packages is
// re-exported at the root, so splitting the implementation kept the public API
// whole. A package's rootName maps a de-stuttered package name to its public
// root name (trace.Matrix is engmodel.TraceMatrix); other names keep their
// name. internalOnly lists the names a package exports only for its sibling
// internal packages; they are not public API.
// TRLC-LINKS: REQ-EMG-001, REQ-EMG-044, REQ-EMG-274
func TestFacadeReexportsEngine(t *testing.T) {
	root := exportedNames(t, ".")
	for _, pkg := range facadePackages() {
		impl := exportedNames(t, pkg.dir)
		if len(impl) == 0 {
			t.Fatalf("found no exported names in %s", pkg.dir)
		}
		view := facadeView{pkg: pkg, impl: impl, root: root}
		view.checkReexported(t, view.checkInternalOnly(t))
	}
}

// Every exported engine type reachable from the model roots, the strategy
// documents of Bundle included, has an alias at the root under its own name,
// so an external caller can name every value LoadBundle returns. The walk
// follows exported struct fields, pointers, slices, arrays, maps and function
// signatures; root exported names are read as TestFacadeReexportsEngine reads
// them.
// TRLC-LINKS: REQ-EMG-001, REQ-EMG-044, REQ-EMG-300
func TestFacadeAliasesEveryReachableModelType(t *testing.T) {
	root := exportedNames(t, ".")
	reached := reachableEngineTypes(
		reflect.TypeOf(engmodel.Bundle{}), reflect.TypeOf(engmodel.CanonicalBundle{}),
		reflect.TypeOf(engmodel.WorkspaceDocument{}), reflect.TypeOf(engmodel.ManifestDocument{}),
		reflect.TypeOf(engmodel.AuthoringContract{}), reflect.TypeOf(engmodel.SemanticModel{}),
	)
	if !reached["NeedsDocument"] || !reached["TraceLink"] {
		t.Fatalf("the walk from Bundle missed the strategy documents: %v", sortedNames(reached))
	}
	for _, name := range sortedNames(reached) {
		if !root[name] {
			t.Errorf("%s is reachable from the model roots but the root facade has no alias %s", name, name)
		}
	}
}

// enginePackagePrefix is the import path prefix of the engine's internal packages.
const enginePackagePrefix = "github.com/labeth/engineering-model-go/internal/"

// reachableEngineTypes returns the names of the exported named engine types
// reachable from the roots.
func reachableEngineTypes(roots ...reflect.Type) map[string]bool {
	w := typeWalk{seen: map[reflect.Type]bool{}, names: map[string]bool{}}
	for _, r := range roots {
		w.visit(r)
	}
	return w.names
}

// typeWalk is a walk over a type graph that visits each type once.
type typeWalk struct {
	seen  map[reflect.Type]bool
	names map[string]bool
}

// visit records an engine type and walks the types it is built from.
func (w typeWalk) visit(t reflect.Type) {
	if w.seen[t] {
		return
	}
	w.seen[t] = true
	if strings.HasPrefix(t.PkgPath(), enginePackagePrefix) && token.IsExported(t.Name()) {
		w.names[t.Name()] = true
	}
	for _, next := range componentTypes(t) {
		w.visit(next)
	}
}

// componentTypes returns the types a type is built from: the types of its
// exported fields, its element and key types and its signature.
func componentTypes(t reflect.Type) []reflect.Type {
	switch t.Kind() {
	case reflect.Struct:
		return exportedFieldTypes(t)
	case reflect.Pointer, reflect.Slice, reflect.Array:
		return []reflect.Type{t.Elem()}
	case reflect.Map:
		return []reflect.Type{t.Key(), t.Elem()}
	case reflect.Func:
		return signatureTypes(t)
	}
	return nil
}

// exportedFieldTypes returns the types of the exported fields of a struct.
func exportedFieldTypes(t reflect.Type) []reflect.Type {
	var out []reflect.Type
	for i := 0; i < t.NumField(); i++ {
		if f := t.Field(i); f.IsExported() {
			out = append(out, f.Type)
		}
	}
	return out
}

// signatureTypes returns the parameter and result types of a function type.
func signatureTypes(t reflect.Type) []reflect.Type {
	var out []reflect.Type
	for i := 0; i < t.NumIn(); i++ {
		out = append(out, t.In(i))
	}
	for i := 0; i < t.NumOut(); i++ {
		out = append(out, t.Out(i))
	}
	return out
}

// sortedNames returns the names of a set, sorted.
func sortedNames(set map[string]bool) []string {
	out := make([]string, 0, len(set))
	for name := range set {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// facadeView is an implementation package with the names it exports and the
// names the root facade exports.
type facadeView struct {
	pkg        implPackage
	impl, root map[string]bool
}

// checkInternalOnly reports the internalOnly names of the package that it does
// not export or that the root facade exports, and returns them as a set.
func (v facadeView) checkInternalOnly(t *testing.T) map[string]bool {
	t.Helper()
	internal := map[string]bool{}
	for _, name := range v.pkg.internalOnly {
		internal[name] = true
		if !v.impl[name] {
			t.Errorf("%s lists %s as internal-only but does not export it", v.pkg.dir, name)
		}
		if v.root[name] {
			t.Errorf("%s is listed as internal-only but the root facade exports it", name)
		}
	}
	return internal
}

// checkReexported reports every public name of the package that the root
// facade does not export under its public (possibly renamed) name.
func (v facadeView) checkReexported(t *testing.T, internal map[string]bool) {
	t.Helper()
	for name := range v.impl {
		if internal[name] {
			continue
		}
		public := name
		if renamed, ok := v.pkg.rootName[name]; ok {
			public = renamed
		}
		if !v.root[public] {
			t.Errorf("%s exports %s but the root facade does not export %s", v.pkg.dir, name, public)
		}
	}
}

func exportedNames(t *testing.T, dir string) map[string]bool {
	t.Helper()
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, func(fi os.FileInfo) bool { return !strings.HasSuffix(fi.Name(), "_test.go") }, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", dir, err)
	}
	names := map[string]bool{}
	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			addFileNames(names, file)
		}
	}
	return names
}

// addFileNames adds the exported top-level names of a file.
func addFileNames(names map[string]bool, file *ast.File) {
	for _, decl := range file.Decls {
		addDeclNames(names, decl)
	}
}

// addDeclNames adds the exported top-level names a declaration introduces.
func addDeclNames(names map[string]bool, decl ast.Decl) {
	switch d := decl.(type) {
	case *ast.FuncDecl:
		if d.Recv == nil && d.Name.IsExported() {
			names[d.Name.Name] = true
		}
	case *ast.GenDecl:
		for _, spec := range d.Specs {
			addSpecNames(names, spec)
		}
	}
}

// addSpecNames adds the exported names of a type or value spec.
func addSpecNames(names map[string]bool, spec ast.Spec) {
	switch s := spec.(type) {
	case *ast.TypeSpec:
		if s.Name.IsExported() {
			names[s.Name.Name] = true
		}
	case *ast.ValueSpec:
		addIdentNames(names, s.Names)
	}
}

// addIdentNames adds the exported identifiers.
func addIdentNames(names map[string]bool, idents []*ast.Ident) {
	for _, n := range idents {
		if n.IsExported() {
			names[n.Name] = true
		}
	}
}

// processRootNames are the facade names of internal/process.
var processRootNames = map[string]string{
	"Projection": "ProcessProjection", "Module": "ProcessProjectionModule", "Entity": "ProcessProjectionEntity",
	"Phase": "ProcessProjectionPhase", "Role": "ProcessProjectionRole", "Tool": "ProcessProjectionTool",
	"Link": "ProcessProjectionLink", "ArtifactType": "ProcessProjectionArtifactType", "Flow": "ProcessProjectionFlow",
	"Step": "ProcessProjectionStep", "Performer": "ProcessProjectionPerformer", "RAPID": "ProcessProjectionRAPID",
	"Criterion": "ProcessProjectionCriterion", "Check": "ProcessProjectionCheck", "Branch": "ProcessProjectionBranch",
	"Binding": "ProcessProjectionBinding", "Guidance": "ProcessProjectionGuidance", "Standard": "ProcessProjectionStandard",
	"Clause": "ProcessProjectionClause", "Applicability": "ProcessProjectionApplicability",
	"NotApplicable": "ProcessProjectionNotApplicable", "External": "ProcessProjectionExternal",
	"Mapping": "ProcessProjectionMapping", "Confirmation": "ProcessProjectionConfirmation",
	"CoverageOptions": "ProcessCoverageOptions", "StandardCoverage": "ProcessStandardCoverage",
	"CoverageCounts": "ProcessCoverageCounts", "ClauseCoverage": "ProcessClauseCoverage", "ClauseSource": "ProcessClauseSource",
	"Bump": "ProcessBump", "FlowChange": "ProcessFlowChange", "GemaraOptions": "ProcessGemaraOptions",
	"GemaraDocument": "ProcessGemaraDocument", "ProjectionSchema": "ProcessProjectionSchema",
	"LayerProcess": "ProcessLayerProcess", "LayerMethod": "ProcessLayerMethod",
	"CoverageCovered": "ProcessCoverageCovered", "CoveragePartly": "ProcessCoveragePartly", "CoverageGap": "ProcessCoverageGap",
	"CoverageNotApplicable": "ProcessCoverageNotApplicable", "CoverageExternal": "ProcessCoverageExternal",
	"BumpNone": "ProcessBumpNone", "BumpPatch": "ProcessBumpPatch", "BumpMinor": "ProcessBumpMinor", "BumpMajor": "ProcessBumpMajor",
	"LoadProjection": "LoadProcessProjection", "ProjectBundle": "ProjectProcessBundle", "Build": "BuildProcessProjection",
	"BuildBundle": "BuildProcessProjectionFromBundle", "EncodeProjection": "EncodeProcessProjection", "Coverage": "ProcessCoverage",
	"DiffFlow": "DiffProcessFlow", "DiffFlows": "DiffProcessFlows", "CheckFlowVersions": "CheckProcessFlowVersions",
	"LargestBump": "LargestProcessBump", "GemaraMappingDocuments": "ProcessGemaraMappingDocuments",
}
