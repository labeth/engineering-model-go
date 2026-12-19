// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

import (
	"path/filepath"
	"reflect"
	"strings"
)

// AuthoringContractVersion identifies the contract shape. v3 added the
// machines guide (expression grammar, operator table, Quint workflow and
// formal evidence semantics) and the SM, TR and INV identifier prefixes. v4
// adds the health guide, the manifest health block and the health field sets.
// v5 adds health.baseline (the committed baseline of accepted debt), the
// healthBaseline field set and the codes health.baseline_stale and
// health.baseline_unreadable. v6 adds health.policyDecision, the code
// health.policy_weakened and the metric value of a baseline entry. v7 adds
// the required switches (ADR-EMG-061): the rules carry a required section
// (switch, code, remedy), and lifecycle with bundles and tierDecision,
// requirementLinks, lintRun.mode, the health block from tier product,
// schemaVersion and the model id are errors when absent. v8 (ADR-EMG-076) adds
// codeCoverage.exempt, the requirements list of machine states, transitions
// and events, the non-deferrable gate codes, the POA&M ref and overdue date,
// the removed-field errors and the lock, check template and engine pin errors,
// and removes the compatibility field. v9 (ADR-EMG-212, ADR-EMG-218,
// ADR-EMG-095) replaces the path of each document by its files (a document may
// be split over several files), refuses the removed decode-only fields, and
// adds rules.ruleRollouts (the maturity of the rules in rollout), the maturity
// and location of a diagnostic in rollout, the stable-location path and
// any-entity ref of a POA&M defers entry (exact code and a location, no
// pattern), the POA&M reason, and lifecycle.poam_defers_undated and
// lifecycle.poam_defers_unreasoned; and (ADR-EMG-230) adds the independence,
// role and revision of acceptedBy, acceptedBy of a decision, acceptsFindings
// of a risk, decision.acceptance_unrecorded and acceptance.actor_not_person.
// v10 (ADR-EMG-264) adds the optional process and method documents, module
// kind process (which requires only the catalog, decisions and process
// documents), the process and method publication facets and the PROC, ROLE,
// ATY, TOOL, MB, STD and PH prefixes. v11 (ADR-EMG-275) adds the requirement
// kind fields kind, forEach, deadline (the requirementDeadline field set),
// until, after and evidence, the enums requirement.kind and
// requirement.evidence and the requirement.* kind codes. v12 (ADR-EMG-293)
// adds the optional strategy documents needs, intelligence, strategy,
// measures, roadmap, capacity and traceLinks, module kind strategy (which
// requires only the catalog, decisions and strategy documents), the strategy
// publication facet, the prefixes of their records and the prefix registry
// (model.prefix_reserved).
const AuthoringContractVersion = "engineering-model.authoring.v12"

// AuthoringContract is compact machine context for editing the canonical YAML set.
type AuthoringContract struct {
	ContractVersion   string                `json:"contractVersion"`
	CanonicalFormat   string                `json:"canonicalFormat"`
	SchemaAuthority   string                `json:"schemaAuthority"`
	Documents         []AuthoringDocument   `json:"documents"`
	StableIdentifiers StableIdentifierGuide `json:"stableIdentifiers"`
	Dependencies      DependencyGuide       `json:"dependencies"`
	Machines          MachineGuide          `json:"machines"`
	Health            HealthGuide           `json:"health"`
	AuthoringOrder    []string              `json:"authoringOrder"`
	Invariants        []string              `json:"invariants"`
}

type AuthoringDocument struct {
	Kind string `json:"kind"`
	// Files are the files the document is read from, merged in this order
	// (one file for the manifest).
	Files          []string `json:"files"`
	SchemaVersion  int      `json:"schemaVersion"`
	SchemaPath     string   `json:"schemaPath"`
	Required       bool     `json:"required"`
	TopLevelFields []string `json:"topLevelFields"`
}

type StableIdentifierGuide struct {
	Pattern  string            `json:"pattern"`
	Prefixes map[string]string `json:"prefixes"`
	// Registry is the prefix registry of the strategy documents: each
	// prefix, the kind of record it names and the documents that may define
	// an ID with it; a reserved prefix no document may use yet
	// (model.prefix_reserved).
	Registry []PrefixRule `json:"registry"`
}

// MachineGuide is the authoring contract of behavior.machines beyond the
// field sets and diagnostics that the validation rules list: the expression
// grammar and operator table (derived from the table the parser, validator and
// Quint generator share), the Quint workflow and the formal evidence
// semantics.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-MODEL-AUTHORING-CONTRACT
type MachineGuide struct {
	Grammar   []string             `json:"grammar"`
	Types     []string             `json:"types"`
	Operators []MachineOperatorDoc `json:"operators"`
	Workflow  []string             `json:"workflow"`
	Evidence  []string             `json:"evidence"`
}

// MachineOperatorDoc is one row of the machine expression operator table.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-MODEL-AUTHORING-CONTRACT
type MachineOperatorDoc struct {
	Operator         string   `json:"operator"`
	Syntax           string   `json:"syntax,omitempty"`
	Form             string   `json:"form"`
	Operands         []string `json:"operands"`
	Variadic         bool     `json:"variadic,omitempty"`
	SameType         bool     `json:"sameType,omitempty"`
	Result           string   `json:"result"`
	Precedence       int      `json:"precedence,omitempty"`
	RightAssociative bool     `json:"rightAssociative,omitempty"`
}

// HealthGuide is the authoring contract of the engmod.yml health
// block (ADR-EMG-051): the shape of the block, the health codes and the
// rules that validate it. The field sets healthThreshold, healthOverride and
// healthWaiver in the validation rules list the accepted keys.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-MODEL-AUTHORING-CONTRACT
type HealthGuide struct {
	Config []string        `json:"config"`
	Codes  []HealthCodeDoc `json:"codes"`
	Rules  []string        `json:"rules"`
}

// HealthCodeDoc is one health diagnostic code. Threshold is true for the
// smell codes that take numeric warn and high limits.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-MODEL-AUTHORING-CONTRACT
type HealthCodeDoc struct {
	Code      string `json:"code"`
	Meaning   string `json:"meaning"`
	Threshold bool   `json:"threshold,omitempty"`
}

type DependencyGuide struct {
	PreferredSourceField string   `json:"preferredSourceField"`
	SourceKinds          []string `json:"sourceKinds"`
	WorkspaceFile        string   `json:"workspaceFile"`
	WorkspaceSchemaPath  string   `json:"workspaceSchemaPath"`
	RegistryEnvironment  string   `json:"registryEnvironment"`
	CacheDirectory       string   `json:"cacheDirectory"`
	Rules                []string `json:"rules"`
}

// documentContract is the CUE schema file and the Go document type of a
// document kind.
type documentContract struct {
	schema string
	doc    any
}

// documentContracts are the contracts of the manifest and its document kinds.
var documentContracts = map[string]documentContract{
	"manifest": {"manifest.cue", ManifestDocument{}}, "catalog": {"catalog.cue", CatalogDocument{}},
	"requirements": {"requirements.cue", RequirementsDocument{}}, "architecture": {"architecture.cue", ArchitectureInputDocument{}},
	"behavior": {"behavior.cue", BehaviorDocument{}}, "assurance": {"assurance.cue", AssuranceDocument{}},
	"compliance": {"compliance.cue", ComplianceDocument{}}, "views": {"views.cue", ViewsDocument{}},
	"decisions": {"decisions.cue", DecisionsDocument{}}, "aviation": {"aviation.cue", AviationDocument{}},
	"electronics": {"electronics.cue", ElectronicsDocument{}}, "qualification": {"qualification.cue", QualificationDocument{}},
	"reqLinks": {"reqlinks.cue", ReqLinksDocument{}}, "process": {"process.cue", ProcessDocument{}},
	"method": {"method.cue", MethodDocument{}},
	"needs":  {"needs.cue", NeedsDocument{}}, "intelligence": {"intelligence.cue", IntelligenceDocument{}},
	"strategy": {"strategy.cue", StrategyDocument{}}, "measures": {"measures.cue", MeasuresDocument{}},
	"roadmap": {"roadmap.cue", RoadmapDocument{}}, "capacity": {"capacity.cue", CapacityDocument{}},
	"traceLinks": {"tracelinks.cue", TraceLinksDocument{}},
	"enterprise": {"enterprise.cue", EnterpriseDocument{}}, "governance": {"governance.cue", GovernanceDocument{}},
	ExtensionDocumentKind: {"extensions.cue", ExtensionDocument{}},
}

// authoringDocuments lists the manifest and the documents of the loaded
// bundle in manifest order, each with the files it is read from.
// TRLC-LINKS: REQ-EMG-044, REQ-EMG-045, REQ-EMG-047, REQ-EMG-048, REQ-EMG-049, REQ-EMG-053, REQ-EMG-094, REQ-EMG-148, REQ-EMG-214
// ENGMODEL-LINKS: FU-MODEL-LOADER, FU-MCP-SERVER, DO-MODEL-AUTHORING-CONTRACT
func authoringDocuments(bundle Bundle) []AuthoringDocument {
	baseDir := filepath.Dir(bundle.ManifestPath)
	moduleKind := bundle.Manifest.Module.Kind
	documents := []AuthoringDocument{authoringDocument("manifest", relativeFiles(baseDir, []string{bundle.ManifestPath}), bundle.Manifest.SchemaVersion)}
	for _, kind := range DocumentKinds {
		if bundle.Sources.Has(kind) {
			doc := authoringDocument(kind, relativeFiles(baseDir, bundle.Sources.Files(kind)), CurrentSchemaVersion)
			doc.Required = DocumentRequired(moduleKind, kind)
			documents = append(documents, doc)
		}
	}
	return documents
}

// authoringDocument is the contract entry of one document kind; the caller
// sets Required for a document by the module kind (DocumentRequired).
// TRLC-LINKS: REQ-EMG-044, REQ-EMG-045, REQ-EMG-214, REQ-EMG-263
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-MODEL-AUTHORING-CONTRACT
func authoringDocument(kind string, files []string, version int) AuthoringDocument {
	contract := documentContracts[kind]
	return AuthoringDocument{Kind: kind, Files: files, SchemaVersion: contractSchemaVersion(version),
		SchemaPath: "internal/model/schema/" + contract.schema, Required: true,
		TopLevelFields: yamlTopLevelFields(contract.doc)}
}

// relativeFiles returns files as slash paths relative to baseDir.
// TRLC-LINKS: REQ-EMG-214
func relativeFiles(baseDir string, files []string) []string {
	out := make([]string, 0, len(files))
	for _, file := range files {
		if rel, err := filepath.Rel(baseDir, file); err == nil {
			file = rel
		}
		out = append(out, filepath.ToSlash(file))
	}
	return out
}

// BuildAuthoringContract describes the loaded input model without copying its domain graph.
// TRLC-LINKS: REQ-EMG-044, REQ-EMG-045, REQ-EMG-047, REQ-EMG-048, REQ-EMG-049, REQ-EMG-053, REQ-EMG-094, REQ-EMG-148
// ENGMODEL-LINKS: FU-MODEL-LOADER, FU-MCP-SERVER, DO-MODEL-AUTHORING-CONTRACT
func BuildAuthoringContract(bundle Bundle) AuthoringContract {
	documents := authoringDocuments(bundle)
	return AuthoringContract{
		ContractVersion: AuthoringContractVersion,
		CanonicalFormat: "YAML",
		SchemaAuthority: "CUE",
		Documents:       documents,
		StableIdentifiers: StableIdentifierGuide{
			Pattern:  "^[A-Z][A-Z0-9-]*$",
			Prefixes: authoringPrefixes(),
			Registry: StrategyPrefixes(),
		},
		Dependencies: DependencyGuide{
			PreferredSourceField: "dependencies[]",
			SourceKinds:          []string{"cue-module"},
			WorkspaceFile:        WorkspaceFileName,
			WorkspaceSchemaPath:  "internal/model/schema/workspace.cue",
			RegistryEnvironment:  "CUE_REGISTRY",
			CacheDirectory:       ".engmod/modules",
			Rules: []string{
				"Declare dependencies only in engmod.yml with a unique alias.",
				"Use a major-qualified CUE module path, exact semantic version, and at least one selected publication.",
				"Use engmod.work.yml only for local module-to-repository replacements.",
				"Reference imported stable identifiers as alias::ID; a step of another module as alias::PROC-ID/STEP and a clause as alias::CLAUSE or alias::STD-ID/CLAUSE (clause IDs keep the standard's own form).",
				"A process or method reference to a dependency resolves the dependency (no subsystem needed); only the flows, roles, tools, artifact types, standards, phases and method bindings its selected publications list (process: and method: facets) are visible.",
				"Only identifiers selected through dependency publications are visible.",
				"A strategy reference to a dependency (alias::CAP-...) resolves the dependency like a process reference; a module of kind strategy resolves every dependency it declares. A trace link to a dependency is pinned to its version (pinned.version).",
				"A dependency version is a release tag (v1.2.3) or a Go-style pseudo-version carrying the commit (v1.2.4-0.20261102103400-abcdef123456); a reqLinks pinned.version must equal it.",
			},
		},
		Machines:       machineGuide(),
		Health:         healthGuide(),
		AuthoringOrder: []string{"manifest", "catalog", "requirements", "architecture", "behavior", "assurance", "compliance", "aviation", "electronics", "qualification", "views", "decisions", "reqLinks", "process", "method"},
		Invariants: []string{
			"Define controlled vocabulary and stable IDs before referencing them.",
			"Represent each semantic concept once; outputs are projections of the canonical graph.",
			"Use the requirements delta tools (engws and the MCP requirements delta tools) instead of rewriting requirements.yml directly.",
			"Run CUE validation before strict Go decoding and cross-document validation.",
			"A module of kind process names the catalog, decisions and process documents and no system document is required; process and method documents hold definitions only (flows, steps, roles, tools, artifact types, standards, bindings): no run of a flow, no measurement and no product identifier.",
			"Write every required switch (rules.required): a missing lifecycle, tierDecision, bundles, requirementLinks, lintRun.mode, health block (from product), schemaVersion or model id is an error whose remedy names the skill or command that fixes it; there is no backwards compatibility.",
		},
	}
}

// TRLC-LINKS: REQ-EMG-044, REQ-EMG-045
func contractSchemaVersion(version int) int {
	return version
}

// TRLC-LINKS: REQ-EMG-045
func yamlTopLevelFields(value any) []string {
	t := reflect.TypeOf(value)
	fields := make([]string, 0, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		name := strings.Split(t.Field(i).Tag.Get("yaml"), ",")[0]
		if name != "" && name != "-" {
			fields = append(fields, name)
		}
	}
	return fields
}

// machineGuide builds the machines section of the authoring contract. The
// operator rows come from MachineOperators, so they cannot drift from the
// parser, the validator and the Quint generator.
// TRLC-LINKS: REQ-EMG-148
// ENGMODEL-LINKS: FU-MODEL-LOADER, FU-MCP-SERVER, DO-MODEL-AUTHORING-CONTRACT
func machineGuide() MachineGuide {
	operators := []MachineOperatorDoc{}
	for _, op := range MachineOperators() {
		operands := make([]string, len(op.Operands))
		for i, t := range op.Operands {
			operands[i] = string(t)
		}
		operators = append(operators, MachineOperatorDoc{Operator: op.Name, Syntax: op.Syntax, Form: string(op.Form), Operands: operands,
			Variadic: op.Variadic, SameType: op.SameType, Result: string(op.Result), Precedence: op.Precedence, RightAssociative: op.RightAssociative})
	}
	return MachineGuide{
		Grammar: []string{
			"A guard and an invariant (expr) are Boolean expressions; an effect is a list of assignments 'variable := expression' separated by semicolons (an optional trailing semicolon; each variable at most once per effect).",
			"Precedence from loosest to tightest: implies (right associative), or, and, not (prefix), comparison (== != < <= > >=, non-associative), + and - (left), * (left), unary minus, primary.",
			"A primary is an integer literal, true, false, a double-quoted string, a variable name, in_state(STATE-ID) or a parenthesized expression. Whitespace is insignificant.",
			"The words and, or, not, implies, true, false and in_state are reserved: a variable cannot use them. An empty string literal is rejected; a string literal has no escapes in the generated Quint, so it must not contain a double quote or a line break.",
			"Types are Integer, Boolean and String. Arithmetic and ordering need Integer operands; == and != need two operands of one type; := needs the variable's type; in_state names a state of the same machine.",
		},
		Types:     []string{string(MachineTypeInteger), string(MachineTypeBoolean), string(MachineTypeString)},
		Operators: operators,
		Workflow: []string{
			"Author the machine in behavior.machines (see rules.fieldSets: machine, machineVariable, machineState, machineTransition, machineInvariant), link each invariant to the requirements it protects, and list in requirements the REQ-* each state, transition and event realizes (ef-behavior skill).",
			"engquint generate --model engmod.yml [--out dir] writes one deterministic Quint module per machine to generated/quint/ (sm_<id>.qnt); regenerate after every machine change, the artifact freshness gate fails on drift.",
			"engquint check --model engmod.yml [--mode run|verify|both] regenerates and compares the committed modules (drift is reported as stale and runs nothing), runs quint run on each invariant (mode run; verify or both adds quint verify with Apalache) and writes generated/quint/results.json and test-results/quint-formal.json.",
			"Quint is called with --backend=typescript; engquint never downloads a tool. Set ENGMOD_QUINT (and QUINT_HOME for verify) or put quint on PATH.",
			"A violated invariant fails the check and prints a counterexample as the ordered transition IDs; fix the model or the invariant, regenerate and check again.",
		},
		Evidence: []string{
			"test-results/quint-formal.json holds one entry per requirement an invariant is linked to: requirement, status pass or fail, machine, invariant, mode (run, verify or run+verify), qntFile and qntSha256 of the module the result was produced from.",
			"A passing result whose qntSha256 still matches the committed module is analysis evidence for the linked requirement: the trace matrix row records the method analysis and the result passed.",
			"A failing result makes the requirement failed (verification.failed with a lifecycle tier), never unverified.",
			"A result whose qntSha256 differs from the module (or whose module is missing) is stale: it is no evidence, reported as verification.formal_stale (warning), and it does not downgrade a requirement that other passing evidence verifies. Rerun engquint check.",
			"An invariant linked to no requirement produces no evidence. The Gemara evaluation log holds one requirement-keyed entry per formal result, and verification.status and verification.gaps report pass, failed or stale per requirement.",
		},
	}
}

// healthGuide builds the health section of the authoring contract. The code
// rows come from the code vocabulary of this package, so a smell code cannot
// be documented without being valid in the block.
// TRLC-LINKS: REQ-EMG-153, REQ-EMG-154, REQ-EMG-155, REQ-EMG-160
// ENGMODEL-LINKS: FU-MODEL-LOADER, FU-MCP-SERVER, DO-MODEL-AUTHORING-CONTRACT
func healthGuide() HealthGuide {
	meaning := map[string]string{
		"health.complex_method":             "a function whose cyclomatic complexity reaches the limit",
		"health.large_method":               "a function with too many lines",
		"health.deep_nesting":               "a function nested too deeply",
		"health.bumpy_road":                 "a function with several separate nested-conditional bumps",
		"health.complex_conditional":        "a condition combining too many logical operators",
		"health.excess_arguments":           "a function with too many parameters",
		"health.primitive_obsession":        "a function whose parameters are mostly primitive types",
		"health.brain_method":               "a function that is large, complex, deeply nested and takes many arguments at once",
		"health.large_assertion_block":      "a test with too many consecutive assertions",
		"health.duplicated_assertion_block": "a test whose assertion block repeats in another test",
	}
	codes := []HealthCodeDoc{}
	for _, code := range HealthSmellCodes() {
		codes = append(codes, HealthCodeDoc{Code: code, Meaning: meaning[code], Threshold: IsHealthThresholdCode(code)})
	}
	codes = append(codes,
		HealthCodeDoc{Code: HealthRegressionCode, Meaning: "a new or worsened high finding against the compared baseline"},
		HealthCodeDoc{Code: HealthWaiverUnusedCode, Meaning: "a waiver that matches no finding (emitted by the health report)"},
		HealthCodeDoc{Code: HealthWaiverUnjustifiedCode, Meaning: "a waiver or a baseline whose decision does not exist or is not accepted (error, untiered)"},
		HealthCodeDoc{Code: HealthBaselineStaleCode, Meaning: "a baseline entry that matches no finding, so it can be removed (emitted by the health report)"},
		HealthCodeDoc{Code: HealthBaselineUnreadableCode, Meaning: "a baseline file that is missing, not valid JSON or not engmod-health-baseline/1 (error, untiered)"},
		HealthCodeDoc{Code: HealthFileBelowFloorCode, Meaning: "a source file whose score is below the floor (10.0, health.floor) and that no baseline entry covers (emitted by the health report and by enghealth check; a warning at poc, prototype and mvp, an error at product and operational)"},
		HealthCodeDoc{Code: HealthPolicyWeakenedCode, Meaning: "a change that raises a health limit, widens health.exclude or an override or lowers the tier against the base revision, without an accepted policyDecision (reported by enghealth check)"},
	)
	return HealthGuide{
		Config: []string{
			"health is a block of engmod.yml, required from tier product (health.block_missing): health: {exclude: [pattern], thresholds: {<code>: {warn: int, high: int}}, overrides: [{path: pattern, thresholds: {<code>: {warn, high}}}], waivers: [{code, path, function, decision}], baseline: {file, decision}, policyDecision: <decision id>, floor: <1.0 to 10.0>}. Every key is optional; below product, without the block nothing about code health is validated, computed or reported, and from product its absence is the error health.block_missing.",
			"exclude entries and overrides[].path use the pattern dialect of inferenceHints.exclude (relative to the module root; * ? [...] within one path segment; ** only as a trailing /**; no negation).",
			"thresholds and overrides[].thresholds are keyed by a smell code that takes numeric limits (the codes with threshold: true); warn is at least 1 and high is at least warn. A threshold replaces the built-in default of the code for the whole module, an override for the paths it matches.",
			"A waiver waives the finding of code in function of the file path (a file path or a pattern of the exclude dialect, relative to the module root) and names the decision that justifies it. There is no history key.",
			"baseline {file, decision} accepts existing debt: file is a path relative to the manifest directory (no absolute path, no ..) of a JSON file {schema: engmod-health-baseline/1, entries: [{path, function, code, value}]} sorted by path, function and code, written by enghealth baseline write and never edited by hand (value is the metric value of the finding when it was written, at least 1); decision is an accepted decision. A finding listed in the baseline is reported as baselined while its current value is at most the recorded value: it still counts toward the score but is neither an error nor counted by the gate. A finding whose value grew past the recorded one is no longer baselined and counts at the level of its code. A regression (a new or worsened high finding) is never baselined. A baseline whose decision is missing or not accepted suppresses nothing.",
			"floor is the lowest file score that needs no baseline cover (ADR-EMG-087), a number from 1.0 to 10.0 (model.invalid_health_floor outside it) that defaults to 10.0, the highest score: every source file, tests included, has to score the floor, and health.file_below_floor reports a file below it that no baseline entry covers. A file is covered when a baseline entry names a finding of it that the scan found; a file whose every finding is waived scores 10.0. Lowering the floor against the base revision is a policy weakening (health.policy_weakened).",
			"policyDecision is an accepted decision that records a weakening of this block against the base revision (a higher limit, a new exclude, an override that raises a limit, a lower tier). enghealth check reads the manifest of the base revision and reports such a change as health.policy_weakened unless the head names a policyDecision that the base did not already name; the decision is the reviewable record (decisions.yml is code-owned).",
		},
		Codes: codes,
		Rules: []string{
			"A threshold key that is no smell code with numeric limits, a threshold whose warn is below 1 or whose high is below warn, an exclude or override path the pattern dialect rejects, and a waiver without code, path, function or decision, with a code that is no smell code or with a path that is no module-relative path are model.invalid_health_threshold, model.invalid_health_exclude, model.invalid_health_override and model.invalid_health_waiver, and a floor outside 1.0 to 10.0 is model.invalid_health_floor (errors at every tier, never deferred).",
			"health.waiver_unjustified (error, untiered: never changed or deferred by the tier policy) is reported at a waiver whose decision does not exist or whose status is not accepted; the message names the waiver and the decision. A waiver without an accepted decision waives nothing. The same code is reported for health.baseline.decision (the message names the baseline) and for health.policyDecision (the message names the policy decision).",
			"health.baseline_unreadable (error, untiered) is reported when the baseline file is missing, is not valid JSON, is not engmod-health-baseline/1 or holds an invalid entry. An empty or unclean baseline file path, or an empty decision, is model.invalid_health_baseline (error at every tier, never deferred).",
			"health.baseline_stale (a baseline entry that matches no finding) is a warning at poc to mvp and an error at product and operational, so the baseline can only shrink; it is emitted by the health report and not reported for a file outside a path-restricted scan.",
			"Tier policy: every smell code and health.waiver_unused is a warning up to mvp and an error at product and operational (from mvp with the safety bundle); health.regression, health.policy_weakened and health.file_below_floor are warnings at poc, prototype and mvp and errors from product, and with the safety bundle errors from mvp (a source file that enghealth skipped or failed to analyse has the level of health.regression). lifecycle.raise: [health.*] makes the debt codes errors.",
			"Scores are this project's own heuristics over the scanned source; they are not CodeScene's Code Health and do not claim to match it.",
		},
	}
}

// authoringPrefixes are the ID prefixes of the contract: the system and
// process documents and the records of the strategy registry.
// TRLC-LINKS: REQ-EMG-044, REQ-EMG-296
func authoringPrefixes() map[string]string {
	out := map[string]string{
		"REQ": "requirement", "FU": "functional unit", "FG": "functional group",
		"IF": "interface", "DO": "data object", "FLOW": "flow", "ACT": "actor",
		"CTRL": "control", "STATE": "state", "EVT": "event", "ADR": "decision",
		"CAP": "contract capability", "AOU": "assumption of use", "LNK": "requirement link or trace link",
		"SM": "state machine", "TR": "machine transition", "INV": "machine invariant",
		"PROC": "process flow", "ROLE": "process role", "ATY": "artifact type", "TOOL": "tool",
		"MB": "method binding", "STD": "standards catalog", "PH": "life-cycle phase",
	}
	for _, rule := range strategyPrefixes {
		if key := strings.TrimSuffix(rule.Prefix, "-"); !rule.Reserved && out[key] == "" {
			out[key] = strings.ReplaceAll(rule.Kind, "_", " ")
		}
	}
	return out
}
