// manifest.cue validates the module manifest engmod.yml (#ManifestDocument)
// and holds the types only that document uses.
package model

#ModulePath: #NonEmpty & =~"@v[0-9]+$"

#ModuleIdentity: {
	path:         #ModulePath
	version:      #ExactVersion
	modelId:      #NonEmpty
	title:        #NonEmpty
	introduction: string
	kind:         #NonEmpty
}

// #DocumentFiles lists the files of one document: paths or globs (* ? [ ]
// within one path segment) relative to the manifest directory, read as one
// document. A document in one file is a list of one path.
#DocumentFiles: [#NonEmpty, ...#NonEmpty]

// #DocumentReferences lists the documents of a module. The catalog and the
// decisions are required of every module; #ManifestDocument requires the
// six system documents of a module of any kind but process and strategy,
// the process document of a module of kind process (ADR-EMG-264) and the
// strategy document of a module of kind strategy (ADR-EMG-292). The seven
// strategy documents are optional for every other kind.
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
}

// #SystemDocuments are the documents a module of any kind but process and
// strategy requires.
#SystemDocuments: {
	requirements: #DocumentFiles
	architecture: #DocumentFiles
	behavior:     #DocumentFiles
	assurance:    #DocumentFiles
	compliance:   #DocumentFiles
	views:        #DocumentFiles
	...
}

#ManifestDependency: {
	alias:        #NonEmpty & =~"^[a-z][a-z0-9-]*$"
	path:         #ModulePath
	version:      #ExactVersion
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
}

// #Tier is the life-cycle tier of a module, ascending rank 1..5 (ADR-EMG-031).
#Tier: "poc" | "prototype" | "mvp" | "product" | "operational"

// #Bundle is an assurance track; foundation always applies.
#Bundle: "foundation" | "safety" | "security"

// #ManifestLifecycle declares the project tier: the bar for the default
// branch and every release. Validation keys the severity of the tier rules
// on it (internal/validate.TierPolicy). The schema leaves lifecycle, bundles
// and tierDecision optional so that tools can load and report an incomplete
// model; internal/validate reports each absent one as an error with its
// remedy (lifecycle.missing, lifecycle.bundles_missing,
// lifecycle.tier_decision_missing).
#ManifestLifecycle: {
	tier:          #Tier
	bundles?:      [...#Bundle]    // required by validation; foundation always applies
	tierDecision?: #StableID       // required by validation: an accepted DEC-TIER-* whose Tier:/Bundles: lines agree
	raise?:        [...#NonEmpty]  // codes raised to error regardless of tier; never lowers
}

// #HealthThreshold is the warn and high limit of one code health smell.
// Value rules (warn >= 1, high >= warn, known codes) are reported by
// internal/validate with a path, not by the schema.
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
// that justifies it. The path rules and the acceptance of the decision are
// reported by internal/validate.
#HealthBaseline: {
	file:     #NonEmpty
	decision: #NonEmpty
}

// #ManifestHealth configures the optional code health report (ADR-EMG-051):
// without it nothing health related is computed or reported.
#ManifestHealth: {
	exclude?:    [...string]
	thresholds?: [string]: #HealthThreshold
	overrides?:  [...#HealthOverride]
	waivers?:    [...#HealthWaiver]
	baseline?:   #HealthBaseline
	// policyDecision is the accepted decision that records a weakening of
	// this block against the base revision (ADR-EMG-051, amended by the review).
	policyDecision?: #NonEmpty
	// floor is the lowest file score that needs no baseline cover (ADR-EMG-087);
	// the range 1.0 to 10.0 is reported by internal/validate with a path.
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
	if module.kind != "process" && module.kind != "strategy" {
		documents: #SystemDocuments
	}
	dependencies?: [...#ManifestDependency]
	publications?: [...#ManifestPublication]
	inferenceHints?: #InferenceHints
	requirementLinks?: "strict" | "guided"
	codeCoverage?: #CodeCoverage
	lifecycle?: #ManifestLifecycle
	health?: #ManifestHealth
}

#InferenceHints: {
	runtimeSources?:           #StringList
	// Removed: decoded only so validation reports model.code_sources_removed.
	codeSources?:              #StringList
	exclude?:                  #StringList
	expectedRuntimeKinds?:     #StringList
	ownershipResolutionOrder?: #StringList
}
