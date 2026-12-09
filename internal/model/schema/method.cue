// method.cue validates the method document, documents.method in engmod.yml
// (#MethodDocument): the bindings of process steps to the skills, agents,
// checks and CI jobs that perform them today, with the coverage of each step
// and the standards mappings that belong to the method (ADR-EMG-264). The
// mapping type is #StandardMapping of process.cue.
package model

// #MethodCoverage says how far the method handles the step today.
#MethodCoverage: "handled" | "partial" | "model-only" | "not-handled" | "out-of-scope"

// #GuidanceLink links the guidance of a step in a tool; a link, never a copy.
#GuidanceLink: {
	tool:  #ProcessRef
	type?: #ProcessRef
	ref:   #NonEmpty
}

// #MethodBinding binds a process step to the skills, agents, checks and CI
// jobs that perform it today. A step no binding names is an unbound step of
// the projection, a gap and not an error.
#MethodBinding: {
	id:     #StableID & =~"^MB-"
	title?: string
	// step is FLOW/STEP, or alias::FLOW/STEP of a published flow
	// (method.step_unknown).
	step:       #StepRef & =~"/"
	skills?:    [...#NonEmpty]
	agents?:    [...#NonEmpty]
	checks?:    [...#NonEmpty]
	ciJobs?:    [...#NonEmpty]
	guidance?:  #GuidanceLink
	coverage:   #MethodCoverage
	// gap says what is not handled.
	gap?:       string
	standards?: [...#StandardMapping]
}

#MethodModel: {
	bindings?: [...#MethodBinding]
}

#MethodDocument: {
	schemaVersion: #SchemaVersion
	method:        #MethodModel
}
