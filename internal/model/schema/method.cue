// method.cue validates the method document, documents.method in engmod.yml
// (#MethodDocument): the bindings of process steps to the skills, agents,
// checks and CI jobs that perform them today, with the coverage of each step
// and the standards mappings that belong to the method (ADR-EMG-264). The
// mapping type is #StandardMapping of process.cue.
package model

#MethodCoverage: "handled" | "partial" | "model-only" | "not-handled" | "out-of-scope"

#GuidanceLink: {
	tool:  #ProcessRef
	type?: #ProcessRef
	ref:   #NonEmpty
}

#MethodBinding: {
	id:         #StableID & =~"^MB-"
	title?:     string
	step:       #StepRef & =~"/"
	skills?:    [...#NonEmpty]
	agents?:    [...#NonEmpty]
	checks?:    [...#NonEmpty]
	ciJobs?:    [...#NonEmpty]
	guidance?:  #GuidanceLink
	coverage:   #MethodCoverage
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
