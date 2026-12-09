// enterprise.cue validates the optional enterprise document,
// documents.enterprise in engmod.yml (#EnterpriseDocument): the enterprise
// architecture of an organisation as records (ADR-EMG-294): business
// capability maps and business capabilities (BIZBOK), value streams with
// their stages (BIZBOK, UAF), data domains, organisational units and
// applications. Every record embeds #RecordCore; the record kinds and their
// prefixes are in the prefix registry: BCM- BCAP- VS- DD- ORG- APP-.
//
// A business capability (BCAP-) is what the organisation must be able to
// do, at a level of a capability map; a capability of a system contract
// (CAP-) is what a system provides. They are two kinds (ADR-EMG-296): a
// system capability, a process flow or an application supports a business
// capability through a trace link the more concrete side holds (the consumer
// names the library, never the reverse), with a fit (capability.fit_missing
// when it has none). A module of kind library holds such records as
// reference data that other modules depend on and link to.
//
// The owners: a capability of level 1 or 2, a value stream and an
// application need an owner; a capability of level 3 and deeper inherits the
// owner of its parent (ownership.owner_missing, ownership.owner_unresolved,
// ADR-EMG-295). The status of every record is a #DefinitionStatus.
package model

// #CapabilityMap is a business capability map (a BIZBOK reference model):
// the capabilities that name it in map are its content. category is the
// organisation's own grouping of maps (strategic, core, supporting).
#CapabilityMap: {
	#RecordCore
	id:        =~"^BCM-"
	title:     #NonEmpty
	category?: #NonEmpty
	status?:   #DefinitionStatus
}

// #BusinessCapability is what the organisation must be able to do, at level
// 1 (the top) to 6 of a capability map. statement is its definition. A
// capability below level 1 names its parent, of the same map and one level
// up. capabilityType is the organisation's own classification (core,
// enabling, strategic) and operatingModel the default way it is run.
#BusinessCapability: {
	#RecordCore
	id:                       =~"^BCAP-"
	title:                    #NonEmpty
	statement:                #NonEmpty
	map:                      #ModelRef
	level:                    int & >=1 & <=6
	parent?:                  #ModelRef
	capabilityType?:          #NonEmpty
	operatingModel?:          "centralized" | "federated" | "decentralized"
	operatingModelRationale?: #NonEmpty
	collaborators?:           [...#OwnerRef]
	status?:                  #DefinitionStatus
}

// #ValueStage is a stage of a value stream, with an ID local to the stream
// (VS-X/STAGE names it): the business capabilities that enable it and,
// optionally, its entry and exit conditions and the value it adds.
#ValueStage: {
	id:           #PartID
	title:        #NonEmpty
	description?: #NonEmpty
	enabledBy?:   [...#ModelRef]
	entry?:       #NonEmpty | [...#NonEmpty]
	exit?:        #NonEmpty | [...#NonEmpty]
	value?:       #NonEmpty | [...#NonEmpty]
}

// #ValueStream is an end-to-end series of stages that creates a result of
// value for a stakeholder (BIZBOK, UAF): what value flows, not how a team
// works (a process flow, PROC-, may realise a stage through a trace link).
// statement says the value it delivers; specialises names the streams it is
// a variant of.
#ValueStream: {
	#RecordCore
	id:           =~"^VS-"
	title:        #NonEmpty
	statement:    #NonEmpty
	stages:       [#ValueStage, ...#ValueStage]
	specialises?: [...#ModelRef]
	status?:      #DefinitionStatus
}

// #DataDomain is an enterprise subject area of data with its definition
// (statement). A data object of a system model names its domain
// (architecture dataObjects[].domain): the system data object and its schema
// are the lower level, the domain the enterprise level.
#DataDomain: {
	#RecordCore
	id:        =~"^DD-"
	title:     #NonEmpty
	statement: #NonEmpty
	status?:   #DefinitionStatus
}

// #OrgUnit is an organisational unit: its parent unit, the organisation's
// own code for it and its level in the tree (0 at the top). An owner may be
// an org unit; a team (TEAM-) may name its org unit as parent.
#OrgUnit: {
	#RecordCore
	id:      =~"^ORG-"
	title:   #NonEmpty
	parent?: #ModelRef
	code?:   #NonEmpty
	level?:  int & >=0
	status?: #DefinitionStatus
}

// #CapabilitySupport is a business capability an application supports, how
// well (fit, asked by capability.fit_missing) and whether a person accepted
// the claim.
#CapabilitySupport: {
	capability: #ModelRef
	fit?:       "direct" | "partial"
	status:     "claimed" | "accepted"
}

// #Application is an application of the application portfolio: its type in
// the organisation's own classification, the org units that use it and the
// business capabilities it supports. A functional unit or a repository
// module may implement an application through a trace link.
#Application: {
	#RecordCore
	id:               =~"^APP-"
	title:            #NonEmpty
	applicationType?: #NonEmpty
	usedBy?:          [...#ModelRef]
	supports?:        [...#CapabilitySupport]
	status?:          #DefinitionStatus
}

#EnterpriseDocument: {
	schemaVersion:         #SchemaVersion
	capabilityMaps?:       [...#CapabilityMap]
	businessCapabilities?: [...#BusinessCapability]
	valueStreams?:         [...#ValueStream]
	dataDomains?:          [...#DataDomain]
	orgUnits?:             [...#OrgUnit]
	applications?:         [...#Application]
}
