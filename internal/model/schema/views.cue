// views.cue validates the views document, documents.views in engmod.yml (#ViewsDocument),
// and the #DesignDocument the loader builds from its design section.
package model

// #View is one projected view of the model. View IDs are free-form.
#View: {
	id?: string
	// kind is architecture-intent, communication, deployment, security,
	// traceability, or the optional state-lifecycle and interaction-flow. A
	// state-lifecycle view is driven by machines: a machine ID as root selects
	// all of its states, its transitions are transition edges (label
	// "TR-ID on EVT [guard] / effect") and the events they wait for on_event
	// edges. Flow views draw flow_next, flow_error, flow_async and flow_ref
	// edges; these and the state edges are view-only relation types.
	kind?:  string
	roots?: #StringList
	// authoredStatus is the publication status of the view (for example
	// draft, in-review, stable), with authoredStatusExplanation, a short
	// rationale shown in the Document Health Snapshot.
	authoredStatus?:            string
	authoredStatusExplanation?: string
	// includeKinds and excludeKinds filter the nodes by kind.
	includeKinds?: #StringList
	excludeKinds?: #StringList
	// includeMappings and excludeMappings filter the relations by type.
	includeMappings?: #StringList
	excludeMappings?: #StringList
	// maxDepth bounds the traversal from the roots; 0 means unlimited.
	maxDepth?: int
	// audience and abstraction are optional publication metadata.
	audience?:    string
	abstraction?: string
}

// #NAFStakeholder is a stakeholder of the NAF architecture description.
#NAFStakeholder: {
	// actorRef is an existing architecture actor (ACT-*).
	actorRef: string & !=""
	// role says what the stakeholder owns or needs.
	role: string & !=""
}

// #NAFConcern is a concern stakeholders hold, answered by NAF products.
#NAFConcern: {
	id:              string & !=""
	name:            string & !=""
	description?:    string
	stakeholderRefs: [...string & !=""]
}

#NAFViewpoint: "C1" | "C2" | "C3" | "C4" | "C5" | "C7" | "C8" | "Cr" |
	"S1" | "S2" | "S3" | "S4" | "S5" | "S6" | "S7" | "S8" | "Sr" | "C1-S1" |
	"L1" | "L2" | "L2-L3" | "L3" | "L4" | "L5" | "L6" | "L7" | "L8" | "Lr" |
	"P1" | "P2" | "P3" | "P4" | "L4-P4" | "P5" | "P6" | "P7" | "P8" | "Pr" |
	"A1" | "A2" | "A3" | "A4" | "A5" | "A6" | "A7" | "A8" | "Ar"

// #NAFProduct is one NAF product: a viewpoint rendered from an existing
// engmod view, so capability, service, logical, resource, interface,
// behavior and requirement concepts stay represented once in the canonical
// model.
#NAFProduct: {
	id: string & !=""
	// viewpoint is an official NAF 4.1 viewpoint code (C*, S*, L*, P*, A*,
	// including the roadmap and cross-domain viewpoints); CUE rejects any
	// other code.
	viewpoint: #NAFViewpoint
	title:     string & !=""
	// viewRef is the engmod view (VIEW-*) the product renders.
	viewRef: string & !=""
	// concernRefs are the concerns the product answers.
	concernRefs: [...string & !=""]
}

// #NAFProfile is the optional naf block of the views document: NATO
// Architecture Framework 4.1 metadata that references the canonical
// architecture instead of duplicating it. engnaf renders it as a
// deterministic AsciiDoc architecture description, which is
// framework-aligned and not a claim of NATO certification. Validation checks
// the actor, stakeholder, concern and view references.
#NAFProfile: {
	// framework is NAF and version 4.1; CUE rejects any other version.
	framework:               "NAF"
	version:                 "4.1"
	architectureDescription: string & !=""
	stakeholders:            [...#NAFStakeholder]
	concerns:                [...#NAFConcern]
	products:                [...#NAFProduct]
}

#DesignView: {
	title?:     string
	narrative?: string
}

#DesignFunctionalGroup: {
	id?: string
	views?: [string]: #DesignView
}

#DesignFunctionalUnit: {
	id?:    string
	group?: string
	views?: [string]: #DesignView
}

#DesignModel: {
	id?:    string
	title?: string
	functionalGroups?: [...#DesignFunctionalGroup]
	functionalUnits?: [...#DesignFunctionalUnit]
}

#DesignDocument: {
	schemaVersion: #SchemaVersion
	design: #DesignModel
}

#DocumentControl: {
	identifier:             #NonEmpty
	revision:               #NonEmpty
	status:                 "draft" | "in-review" | "approved" | "released" | "superseded" | "withdrawn"
	issuedBy:               #NonEmpty
	issueDate:              #NonEmpty & =~"^[0-9]{4}-[0-9]{2}-[0-9]{2}$"
	language:               #NonEmpty
	documentType:           #NonEmpty
	confidentiality:        #NonEmpty
	securityClassification: #NonEmpty
	exportControlled:       bool
	countryOfOrigin:        #NonEmpty
	confidentialityStamp:   bool
}

#DocumentSection: {
	id:           #NonEmpty
	title:        #NonEmpty
	narrative:    string
	includeRefs?: #StringList
}

// #DocumentDefinition is a format-neutral formal document: a downstream
// formal-document generator selects canonical model content through
// contentRefs and the includeRefs of its sections, with document-control
// metadata, without format-specific payloads.
#DocumentDefinition: {
	id:               #StableID
	title:            #NonEmpty
	kind:             #NonEmpty
	purpose:          #NonEmpty
	audience?:        #StringList
	stakeholderRefs?: #StringList
	referenceRefs?:   #StringList
	contentRefs?:     #StringList
	sections?:        [...#DocumentSection]
	control:          #DocumentControl
}

#ViewsDocument: {
	schemaVersion: #SchemaVersion
	views:         [...#View]
	naf?:          #NAFProfile
	design?:       #DesignModel
	documents?:    [...#DocumentDefinition]
}
