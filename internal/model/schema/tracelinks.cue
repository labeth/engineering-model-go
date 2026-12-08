// tracelinks.cue validates the optional trace links document,
// documents.traceLinks in engmod.yml (#TraceLinksDocument): typed links from
// the records of this model to an entity of this model or to a published
// entity of a dependency (alias::CAP-*), claimed by whoever proposes them
// and accepted by a person (ADR-EMG-292). A link to a dependency is pinned
// to the dependency version it was reviewed at, like a requirement link.
package model

#TraceLinkType: "delivers" | "providedBy" | "advances" | "contributesTo" | "supports" | "evidences" | "implements" | "respondsTo"

#TraceLink: {
	id:          #StableID & =~"^LNK-"
	title?:      #NonEmpty
	type:        #TraceLinkType
	from:        #ModelRef
	to:          #ModelRef
	fit?:        "direct" | "partial"
	status:      "claimed" | "accepted"
	pinned?:     #ReqLinkPin
	rationale?:  #NonEmpty
	reviewedBy?: #NonEmpty
	reviewedOn?: #NonEmpty & =~"^[0-9]{4}-[0-9]{2}-[0-9]{2}$"
	infoClass?:  #InfoClass
	provenance?: #Provenance
}

#TraceLinksDocument: {
	schemaVersion: #SchemaVersion
	traceLinks?: [...#TraceLink]
}
