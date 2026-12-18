// manifest.cue validates the module manifest engmod.yml (#ManifestDocument)
// and holds the types only that document uses.
package model

#ModulePath: #NonEmpty & =~"@v[0-9]+$"

// #ModuleIdentity names the module: the CUE-style module path, its exact
// version, the stable model identifier and how readers see it.
#ModuleIdentity: {
	// path is the module path, ending in its major version (@v0).
	path: #ModulePath
	// version is the exact semantic version of this release of the module.
	version: #ExactVersion
	// modelId is the stable identifier of the model (for example MY-SYSTEM);
	// a manifest without it is model.id_missing.
	modelId: #NonEmpty
	title:   #NonEmpty
	// introduction is the opening text of the generated architecture document.
	introduction: string
	// kind is system for a system model, process for a module that only
	// describes a process: it needs only the catalog, decisions and process
	// documents (ADR-EMG-264), strategy for the strategy of an organisation
	// (ADR-EMG-293), or library for reference data that other modules
	// depend on and link to (capability maps, value streams, obligations,
	// policies, roles, standards catalogs): it needs only the catalog and
	// decisions (ADR-EMG-294).
	kind: #NonEmpty
}

// #DocumentFiles lists the files of one document: paths or globs relative to
// the manifest directory, read as one document (ADR-EMG-212). A document in
// one file is a list of one path, the only shape: a single path is refused
// with the fix `write <kind>: [<path>]`. A document may be split over several
// files, for example one file per unit (`requirements:
// [model/requirements/*.yml]`). A glob uses `*`, `?` and `[...]` within one
// path segment; `**` is refused. The files are read in list order, sorted
// within one glob. An entry that is absolute, leaves the model directory or
// matches no file, and a file that two entries list, are load errors.
//
// Every file declares schemaVersion. The top-level mappings of the files
// merge key by key and their lists concatenate. A key whose value is not a
// mapping or a list in both files (lintRun.mode) is set in one file only, and
// an id is defined in one file only: both are load errors that name
// file:line:column of both places. The merged document is validated against
// the CUE schema once, and a schema error names the file and line.
// Bundle.Sources holds the files of each document and the file and line of
// every stable ID, key and list item. The MCP tool model.diagnose takes the
// path of one file of a split document and reports the diagnostics that file
// writes; the authoring contract lists the files of each document.
//
// An edit goes to the file that defines the stable ID (model.patch,
// engchange, engws review-links, engws bump). A new requirement goes into the
// file a delta names in file:, else into the first file that has a
// requirement of its first appliesTo unit; a new link goes into the file of
// the unit of its parent requirement; a document of one file takes it there.
// A split document with no entity of the unit asks for the file.
// `engws normalize --ref <revision before the split>` proves the split lost
// nothing: it compares the canonical form (the manifest without documents and
// every document merged, as plain data, the lists sorted by id) of the
// working tree with that of the revision, and prints the difference with exit
// 1. `--against <engmod.yml>` compares with another model and
// `--merged-out DIR` writes the model with one file per document.
#DocumentFiles: [#NonEmpty, ...#NonEmpty]

// #DocumentReferences lists the documents of a module. The catalog and the
// decisions are required of every module; #ManifestDocument requires the
// six system documents of a module of any kind but process, strategy and
// library, the process document of a module of kind process (ADR-EMG-264)
// and the strategy document of a module of kind strategy (ADR-EMG-293); a
// module of kind library needs no other document (ADR-EMG-294). The seven
// strategy documents and the enterprise and governance documents are
// optional for every other kind; the extension document (ADR-EMG-300) is
// optional for every kind.
#DocumentReferences: {
	catalog:       #DocumentFiles
	requirements?: #DocumentFiles
	architecture?: #DocumentFiles
	behavior?:     #DocumentFiles
	assurance?:    #DocumentFiles
	compliance?:   #DocumentFiles
	views?:        #DocumentFiles
	decisions:     #DocumentFiles
	aviation?:     #DocumentFiles
	electronics?:  #DocumentFiles
	qualification?: #DocumentFiles
	reqLinks?:     #DocumentFiles
	process?:      #DocumentFiles
	method?:       #DocumentFiles
	needs?:        #DocumentFiles
	intelligence?: #DocumentFiles
	strategy?:     #DocumentFiles
	measures?:     #DocumentFiles
	roadmap?:      #DocumentFiles
	capacity?:     #DocumentFiles
	traceLinks?:   #DocumentFiles
	enterprise?:   #DocumentFiles
	governance?:   #DocumentFiles
	extensions?:   #DocumentFiles
}

// #SystemDocuments are the documents a module of any kind but process,
// strategy and library requires.
#SystemDocuments: {
	requirements: #DocumentFiles
	architecture: #DocumentFiles
	behavior:     #DocumentFiles
	assurance:    #DocumentFiles
	compliance:   #DocumentFiles
	views:        #DocumentFiles
	...
}

// #ManifestDependency is an exact dependency on another model module: a
// standard CUE module fetched from the OCI registry CUE_REGISTRY selects and
// materialized under .engmod/modules (see go doc ./internal/composition).
// Composition rejects floating or invalid versions, path escapes, cycles,
// missing manifests and unpublished targets. A local engmod.work.yml can
// resolve the module from a sibling checkout without changing these
// coordinates.
#ManifestDependency: {
	// alias is the local name of the dependency; a qualified reference
	// alias::ID names an entity it publishes.
	alias: #NonEmpty & =~"^[a-z][a-z0-9-]*$"
	// path is the module path of the dependency, ending in its major version
	// (models.example/coffee-fleet/telemetry@v0).
	path: #ModulePath
	// version is the exact released version composed; it is never a range.
	version: #ExactVersion
	// publications are the publication IDs of the dependency this model
	// composes; only the entities they list can be referenced.
	publications: [#NonEmpty, ...#NonEmpty]
}

#ManifestPublication: {
	id:           #NonEmpty
	architecture?: [...#StableID]
	behavior?:     [...#StableID]
	assurance?:    [...#StableID]
	compliance?:   [...#StableID]
	requirements?: [...#StableID]
	views?:        [...#StableID]
	// process lists flows, roles, tools, artifact types, standards and
	// phases of the process document; a flow publishes its steps and a
	// standard its clauses. method lists method bindings.
	process?: [...#StableID]
	method?:  [...#StableID]
	// strategy lists records of the strategy documents (needs, intelligence,
	// strategy, measures, roadmap, capacity) that a model above may link to.
	strategy?: [...#StableID]
	// enterprise and governance list records of the enterprise and
	// governance documents (ADR-EMG-294); a value stream publishes its
	// stages and a policy its clauses.
	enterprise?: [...#StableID]
	governance?: [...#StableID]
}

// #Tier is the life-cycle tier of a module, ascending rank 1..5 (ADR-EMG-031).
#Tier: "poc" | "prototype" | "mvp" | "product" | "operational"

// #Bundle is an assurance track; foundation always applies.
#Bundle: "foundation" | "safety" | "security"

// #ManifestLifecycle declares the project tier: the bar for the default
// branch and every release (required since v0.11.0, ADR-EMG-031,
// ADR-EMG-061); work below it happens only in experiments, which the engine
// does not model. Validation keys the severity of the tier rules
// on it (internal/validate.TierPolicy). The schema leaves lifecycle, bundles
// and tierDecision optional so that tools can load and report an incomplete
// model; internal/validate reports each absent one as an error with its
// remedy (lifecycle.missing, lifecycle.bundles_missing,
// lifecycle.tier_decision_missing).
#ManifestLifecycle: {
	// tier is poc < prototype < mvp < product < operational
	// (lifecycle.invalid_tier). The severity of every tier-keyed code follows
	// the row of internal/validate.TierPolicy at this tier.
	tier: #Tier
	// bundles is required by validation, with no default
	// (lifecycle.bundles_missing, lifecycle.invalid_bundle); foundation always
	// applies, safety adds the DO-178C rules and security the security rules.
	bundles?: [...#Bundle]
	// tierDecision is required by validation: an accepted decision
	// (DEC-TIER-*) with a "Tier: <tier>" line and a "Bundles: <bundles>" line
	// that agree with this block (lifecycle.tier_decision_missing,
	// lifecycle.tier_decision_mismatch). A decision without a Bundles: line no
	// longer means foundation.
	tierDecision?: #StableID
	// raise lists codes, or family.* patterns, raised to error regardless of
	// tier; it never lowers a severity, and it lifts the warn cap of a rule in
	// rollout. raise: [health.*] makes the code health codes errors below
	// product.
	raise?: [...#NonEmpty]
}

// #HealthThreshold is the warn and high limit of one code health smell; the
// value rules are in the comment of #ManifestHealth.
#HealthThreshold: {
	warn: int
	high: int
}

// #HealthOverride replaces thresholds for the paths it names (the exclude
// pattern dialect of inferenceHints.exclude).
#HealthOverride: {
	path:        #NonEmpty
	thresholds?: [string]: #HealthThreshold
}

// #HealthWaiver waives one finding (code, path, function) on the strength
// of an accepted decision.
#HealthWaiver: {
	code:     #NonEmpty
	path:     #NonEmpty
	function: #NonEmpty
	decision: #NonEmpty
}

// #HealthBaseline names the committed baseline of accepted existing findings
// (ADR-EMG-059): a path relative to the manifest directory and the decision
// that justifies it; the rules are in the comment of #ManifestHealth.
#HealthBaseline: {
	file:     #NonEmpty
	decision: #NonEmpty
}

// #ManifestHealth configures the code health report (ADR-EMG-051,
// ADR-EMG-052). It is required from tier product (health.block_missing; an
// empty block `health: {}` is complete when the project has no debt); below
// product a manifest without one reports nothing about health. Every key is
// optional, and the block is checked on load and by ValidateBundle. The
// scores are this project's own heuristics (cyclomatic complexity, lines,
// nesting depth and similar), not CodeScene's Code Health.
//
// Severity follows the tier policy. The bar is highest and the same at
// product and operational, because AI-assisted work needs cleaner code than
// human-only work to stay free of bugs (ADR-EMG-057): every smell code and
// health.waiver_unused is a warning up to mvp and an error at product and
// operational (from mvp with the safety bundle), and the scan applies the
// stricter threshold set at both. health.regression, a new or worsened high
// finding against the base revision, follows the same rows.
// `lifecycle.raise: [health.*]` makes the debt codes errors at a lower tier.
//
// Thresholds: thresholds and overrides[].thresholds accept only the smell
// codes with numeric limits (health.complex_method, health.large_method,
// health.deep_nesting, health.bumpy_road, health.complex_conditional,
// health.excess_arguments and health.large_assertion_block), with warn at
// least 1 and high at least warn (model.invalid_health_threshold);
// health.primitive_obsession, health.brain_method and
// health.duplicated_assertion_block take no limits. An invalid override is
// model.invalid_health_override.
//
// Waivers: a waiver names a smell code, a file (a path or a pattern of the
// exclude dialect), a function and a decision (model.invalid_health_waiver
// when malformed). A decision that does not exist or is not accepted makes it
// health.waiver_unjustified, an untiered error that no tier or POA&M item
// changes or defers, and it waives nothing. A waiver that matches no finding
// is health.waiver_unused. A waived finding is removed before scoring, so a
// file whose every finding is waived scores 10.0.
//
// Baseline: a project with debt cannot raise its tier to product, where every
// finding is an error, unless it accepts that debt as a whole (ADR-EMG-059).
// baseline names a JSON file relative to the manifest directory (no absolute
// path, no ..) and an accepted decision. The file,
// `{"schema": "engmod-health-baseline/1", "entries": [{"path", "function", "code", "value"}]}`,
// lists the accepted findings by path, qualified function name and smell code
// with the metric value each had when it was written (at least 1), sorted,
// without timestamps; `enghealth baseline write` creates it and `--check`
// compares it. A finding is baselined while its current value is at most the
// recorded one: the report lists it under baselined, it still counts toward
// the score, and it is neither an error nor a warning of the summary, so
// `enghealth scan --fail-on-error` ignores it. A finding whose value grew past
// the recorded one counts at the level of its code and its message says what
// the baseline accepted, so small increases cannot ratchet in silently; one
// that shrank stays baselined and --check asks for a rewrite. An entry that
// matches no finding is health.baseline_stale (row WWWEE), so the baseline
// only shrinks; a scan restricted to some paths does not report entries of
// files outside them. A regression is never baselined: the delta check
// compares with a base revision and does not read the baseline. A baseline
// whose decision is missing or not accepted suppresses nothing: the scan does
// not read the file and reports health.waiver_unjustified naming the
// baseline. A file that is missing, not valid JSON, not
// engmod-health-baseline/1 or holds an invalid entry is
// health.baseline_unreadable (untiered; a setup error, exit 2, for
// enghealth); an empty or unclean path or no decision is
// model.invalid_health_baseline.
//
// The floor: every file scores 10.0 at the two highest tiers (ADR-EMG-087).
// health.file_below_floor is reported for each file, tests included, whose
// score is below the floor and that no baseline entry covers (row WWWEE,
// WWEEE with the safety bundle, a warning without a tier); no POA&M item can
// defer it. The baseline is the explicit, shrinking list of exceptions: a new
// file, or one with no baseline entry, has to be clean at once. A file is
// covered when a baseline entry names a finding of it that the scan found,
// whatever its value. The message names the file, its score, the floor, the
// three largest deductions with function and line and the fix; the report
// (floor, summary.belowFloor, summary.floorCovered) says how many files are
// below the floor and how many of them the baseline covers. enghealth check
// applies the floor to the changed files too, where a new or worsened warn
// finding is no regression.
//
// The policy is defined by the pull request: a change can raise a threshold,
// widen exclude or an override, or lower the tier, and the weakened
// configuration then applies to both sides of a delta. So enghealth check
// reads the manifest of the base revision (one that is not there has the
// default limits of the tier) and reports health.policy_weakened (row WWWEE,
// WWEEE with safety, evaluated at the stricter of the base and the head tier,
// so lowering the tier does not lower the level of its own weakening) when the
// head has a limit above the effective limit of the base for any code, a new
// exclude pattern, an override that raises a limit, a lower tier or a lower
// floor. The authoring contract documents the block in its health section and
// the field sets health, healthThreshold, healthOverride, healthWaiver and
// healthBaseline.
#ManifestHealth: {
	// exclude lists paths left out of the scan, in the dialect of
	// inferenceHints.exclude: relative to the module root, `*`, `?` and
	// `[...]` within one path segment, `**` only as a trailing `/**`, no
	// negation (model.invalid_health_exclude).
	exclude?:    [...string]
	thresholds?: [string]: #HealthThreshold
	overrides?:  [...#HealthOverride]
	waivers?:    [...#HealthWaiver]
	baseline?:   #HealthBaseline
	// policyDecision is the accepted decision that records a weakening of
	// this block against the base revision (ADR-EMG-051, amended by the
	// review); it records the weakening only when the base manifest did not
	// already name it, and one that does not exist or is not accepted is
	// health.waiver_unjustified and records nothing.
	policyDecision?: #NonEmpty
	// floor is the lowest file score that needs no baseline cover (default
	// 10.0, ADR-EMG-087); outside 1.0 to 10.0 it is model.invalid_health_floor.
	// Lowering it is a policy weakening like a raised limit.
	floor?: number
}

// #CodeExemption exempts one model element from the element to code coverage
// checks (ADR-EMG-069): the reason is at least 20 characters and the decision
// must be accepted (reported by internal/trace as code.exemption_unjustified).
#CodeExemption: {
	id:       #NonEmpty
	reason:   #NonEmpty & =~"(?s)^.{20,}$"
	decision: #NonEmpty
}

// #CodeCoverage configures the element to code coverage checks.
#CodeCoverage: {
	exempt?: [...#CodeExemption]
}

// #ManifestDocument is engmod.yml, the only model entry point: the module
// identity, the documents, dependencies, publications, inference hints, the
// requirement link mode, the life-cycle tier and the code health policy
// (examples/payments-engineering-sample/engmod.yml is a complete one). Every
// manifest and domain document uses schemaVersion 3; paths are explicit and
// no companion filename is inferred. A manifest without lifecycle,
// requirementLinks and a lintRun.mode in the requirements document is an
// error that names its remedy (internal/validate.RequiredSwitches); from tier
// product it also needs a health block. LoadBundle stays lenient so that
// tools which embed the engine can load an incomplete model and report it;
// ValidateBundle and every CLI report the errors.
//
// AI agents call the MCP tool model.authoringContract first: it returns the
// resolved document set, schema files, top-level YAML fields, stable-ID
// conventions, dependency and source rules and the editing order, plus rules:
// enum values, relationship pairs, field rules, the fields each entity kind
// accepts (fieldSets) and their YAML types (fieldTypes, for example
// threatScenario.stride: string, flow.steps: list<object> of flowStep).
// model.diagnose validates one edited document and model.patch edits one
// entity.
#ManifestDocument: {
	schemaVersion: #SchemaVersion
	module:        #ModuleIdentity
	documents:     #DocumentReferences
	if module.kind == "process" {
		documents: process: #DocumentFiles
	}
	if module.kind == "strategy" {
		documents: strategy: #DocumentFiles
	}
	if module.kind != "process" && module.kind != "strategy" && module.kind != "library" {
		documents: #SystemDocuments
	}
	dependencies?: [...#ManifestDependency]
	publications?: [...#ManifestPublication]
	inferenceHints?: #InferenceHints
	// requirementLinks is required by validation
	// (model.requirement_links_missing): strict is the project mode; guided is
	// allowed only below mvp (lifecycle.requirement_links_conflict), and from
	// mvp requirement links are strict whatever it says.
	requirementLinks?: "strict" | "guided"
	codeCoverage?: #CodeCoverage
	lifecycle?: #ManifestLifecycle
	health?: #ManifestHealth
}

#InferenceHints: {
	runtimeSources?:           #StringList
	// Removed: decoded only so validation reports model.code_sources_removed.
	codeSources?:              #StringList
	// exclude takes paths and globs relative to the module root to leave out
	// of the code scan: `dir`, `dir/`, `dir/*` and `dir/**` each leave the
	// whole directory out, `*.gen.go` matches within one path segment; any
	// other form (absolute, `..`, `**` not at the end) is
	// model.invalid_exclude_pattern.
	// Git-ignored files are left out too; the MCP code tools use the same
	// scope.
	exclude?:                  #StringList
	expectedRuntimeKinds?:     #StringList
	ownershipResolutionOrder?: #StringList
}
