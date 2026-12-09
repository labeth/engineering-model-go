// ENGMODEL-OWNER-UNIT: FU-CLI-ORCHESTRATION

// Package engmodel is the public Go API of engineering-model-go. Every other
// package of the module is internal; the types and functions listed here are
// the supported surface.
//
// The API areas are:
//
//   - Model: LoadBundle reads an engmod.yml manifest and its domain documents
//     into a Bundle (Requirement, FunctionalUnit, Interface, Decision,
//     CatalogEntry and the other document and entity types are aliases of the
//     loader's types). LoadCanonicalBundle, NewCanonicalBundle and
//     ProjectSemanticModel give the canonical semantic model;
//     BuildAuthoringContract describes how to author it. LoadWorkspace,
//     FindWorkspace and FindWorkspaceWith resolve engmod.work.yml workspaces.
//   - Validation: ValidateBundle returns Diagnostic values; HasErrors,
//     SortDiagnostics, DedupeDiagnostics and AuthoringRules work on them.
//   - Composition: ResolveCompositionProjection and the Generate*Composition*
//     functions resolve and render systems of systems across model modules.
//   - Views and documents: Generate and GenerateFromFile project one view to
//     Mermaid; GenerateAsciiDoc* renders the architecture document.
//   - Trace: BuildTraceMatrixFromFiles links requirements, code and tests.
//   - Exports: Structurizr DSL, SysML v2, NAF, TRLC, LOBSTER, Threat Dragon
//     and Open Threat Model, Gemara, OSCAL and airborne assurance packages
//     (the Generate*, Export* and Validate* functions named after each format).
//   - Model comparison: DiffModels(ModelDiffRequest{Repo, From, To, Trace})
//     compares the model at two git revisions (what engws model-diff prints),
//     and BuildEntityIndex(bundle) lists every entity with its kind, documents,
//     parent and fields and every reference between entities (a field holding
//     another ID, an ID in prose, containment, a typed relationship), in a
//     deterministic order, for tools that show or compare a model
//     (ADR-EMG-079).
//   - Code and catalog reading: ListCodeDeclarations lists every named
//     declaration of the code scope, marked or not, with kind, language, path
//     and lines; FindCodeDefinitions returns the candidates a use of a name may
//     refer to, best first (names are matched exactly, scopes and imports are
//     not resolved); CatalogUsage gives each catalog term with the
//     requirements that name it and the entities that reference it
//     (ADR-EMG-080).
//
// The implementation lives in internal/... packages (internal/asciidoc for the
// publication, internal/export/<format> for the exporters, internal/trace,
// internal/composition and others); the files of this package are type
// aliases, constants and thin wrappers over them, grouped by area
// (model_api.go, validate_api.go, api_<area>.go).
//
// The command-line tools under cmd/ are thin wrappers over this API.
//
// # Scope
//
// The engine models development-state architecture inputs from YAML and
// produces deterministic documentation and view artifacts. It is not a
// runtime observability, incident or compliance runtime system. YAML is the
// canonical authored and persistence format, with CUE (internal/model/schema)
// as the authoritative schema and cross-field constraint layer: closed-schema
// loading followed by strict Go decoding. Every authored YAML document is
// validated against the embedded modular schemas before decoding: CUE owns
// document shape and cross-field constraints, gives path-aware diagnostics
// and rejects unknown fields recursively, and a reflection-based contract test
// detects drift between the CUE fields and the Go types. The loader
// aggregates the domain documents into one canonical semantic graph for
// validation and projection. The canonical model is a semantic
// superset of the pinned formal SysML 2.0/KerML 1.0 abstract syntax with typed
// Engineering:: extensions (ADR-EMG-015, ADR-EMG-017); SysML textual DSL is
// generated output, not another source model, and execution or simulation
// semantics and graphical concrete syntax are not claimed.
//
// Beyond the exports above, the engine lints requirements in the EARS style
// (github.com/labeth/ears-lint-go; lintRun.mode strict is the project mode
// from tier mvp, guided only below it), extracts deployment views from
// Terraform (HCL), Flux resources (GitRepository, Kustomization, HelmRelease)
// and Helm chart metadata, renders Mermaid views, and maps code to the model
// with tree-sitter (package internal/codemap says which declarations of Go,
// TypeScript, JavaScript, Python, Rust, C, C++ and Verilog it reads). The
// optional DO-178C/ED-12C evidence-readiness package
// (GenerateAirborneAssuranceFromFile, cmd/engair) is visibly marked DRAFT /
// NOT A COMPLIANCE OR CERTIFICATION DETERMINATION, identifies exact authored
// baselines and open gaps and uses only customer-supplied opaque objective
// references (examples/dal-c-flight-control-sample).
//
// # Installation
//
//	go get github.com/labeth/engineering-model-go
//
// The code scanner parses source with tree-sitter, so building the library or
// its commands needs cgo and a C compiler: CGO_ENABLED=0 does not build. For a
// static binary (for example a distroless/static image), link externally:
//
//	CGO_ENABLED=1 go build -tags netgo,osusergo \
//	  -ldflags '-linkmode external -extldflags -static' ./cmd/engdoc
//
// # Use
//
// Load and validate a model:
//
//	bundle, err := engmodel.LoadBundle("engmod.yml")
//	if err != nil {
//		return err
//	}
//	diags := engmodel.SortDiagnostics(engmodel.ValidateBundle(bundle))
//	if engmodel.HasErrors(diags) {
//		// report the []engmodel.Diagnostic
//	}
//
// Project one view to Mermaid:
//
//	res, err := engmodel.GenerateFromFile("examples/payments-engineering-sample/engmod.yml", "VIEW-ARCHITECTURE-INTENT")
//	if err != nil {
//		return err
//	}
//	fmt.Println(res.Mermaid)
//	for _, d := range res.Diagnostics {
//		fmt.Printf("%s [%s] %s\n", d.Code, d.Severity, d.Message)
//	}
//
// The other entry points: GenerateAsciiDocFromFile(manifestPath, options),
// GenerateStructurizrDSLFromFile, ProjectSemanticModel(bundle),
// GenerateSysMLV2FromFile, GenerateSysMLV2, GenerateSysMLV2Projection,
// SysMLV2Coverage, GenerateAirborneAssuranceFromFile,
// GenerateThreatModelExportFromFile, GenerateTRLCRequirementsFromFile,
// GenerateLobsterActivityTraceFromDir and BuildTraceMatrixFromFiles. The
// fields of every model document, with their meaning and rules, are in the
// generated docs/data-model.md.
package engmodel
