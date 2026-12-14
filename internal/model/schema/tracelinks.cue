// tracelinks.cue validates the optional trace links document,
// documents.traceLinks in engmod.yml (#TraceLinksDocument): typed links from
// the records of this model to an entity of this model or to a published
// entity of a dependency (alias::CAP-*), claimed by whoever proposes them
// and accepted by a person (ADR-EMG-293). A link to a dependency is pinned
// to the dependency version it was reviewed at, like a requirement link.
//
// The rules of internal/validate: delivers goes from an initiative or bet
// (INI-, BET-) to a capability (CAP-) and providedBy from a need (SN-) to a
// capability, else strategy.link_type_mismatch; a pinned link to a
// dependency names the version engmod.yml pins, else
// strategy.link_version_mismatch; an accepted link records reviewedBy (an
// actor or stakeholder of this model) and reviewedOn, else
// strategy.link_review_unrecorded; a claimed link is the warning
// strategy.link_claimed_only. A link of any type to a business capability
// (BCAP-, alias::BCAP-) says how well it fits, else capability.fit_missing
// (ADR-EMG-296): a system capability, a process flow or an application
// supports a business capability; a functional unit implements an
// application, a flow implements a guardrail. The entity index and the MCP graph show every
// link as a trace_link edge, with its type as via.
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
