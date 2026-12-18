// architecture.cue validates the architecture document, documents.architecture in engmod.yml
// (#ArchitectureInputDocument), and the #ArchitectureDocument the loader assembles.
package model

#ModelMeta: {
	id:            string & !=""
	title?:        string
	introduction?: string
}

#FunctionalGroup: {
	id?:          string
	name?:        string
	description?: string
	prose?:       string
	tags?:        #StringList
}

// #FunctionalUnit is a unit of the system. What is intrinsic to the product
// is on the unit (ADR-EMG-335): stackLayer is its layer, bottom to top
// hardware, hal, os, middleware or application (the cloud side reads them
// as hardware, infrastructure (IaaS), platform (PaaS), services and
// applications (SaaS)); a driver is hal wherever it runs. deployableTo are
// the continuum tiers the unit can run on and defaultContinuum the one it
// runs on when no placement puts it on a host (#ContinuumTier). A product
// never states where a unit is deployed: that is the deployment of the
// project (#DeploymentModel). An unknown layer or tier is
// model.invalid_stack_layer or model.invalid_continuum.
#FunctionalUnit: {
	id?:               string
	name?:             string
	group?:            string
	tags?:             #StringList
	prose?:            string
	stackLayer?:       #NonEmpty
	deployableTo?:     [...#NonEmpty]
	defaultContinuum?: #NonEmpty
}

// #ContinuumTier names a tier of the LF Edge continuum (2020), from the
// device to the centralized data center: constrained-device, smart-device
// and on-prem-dc (the user side of the last mile), access-edge and
// regional-edge (the service provider side, up to the internet edge) and
// central-dc. The value is checked by validation (model.invalid_continuum),
// so an unknown one is a finding at its path.
#ContinuumTier: #NonEmpty

#ReferencedElement: {
	id?:          string
	kind?:        string
	layer?:       string
	name?:        string
	description?: string
	version?:     string
	date?:        string
	uri?:         string
	publisher?:   string
	// continuum is the continuum tier the external element runs on, or
	// with-users for one that runs where its users run, such as a library
	// or SDK (ADR-EMG-335).
	continuum?: #ContinuumTier
}

#Mapping: {
	type?:        string
	from?:        string
	to?:          string
	description?: string
}

#Interface: {
	id?:        string
	name?:      string
	protocol?:  string
	endpoint?:  string
	schemaRef?: string
	owner?:     string
	// carriedBy names the hardware interfaces (HWIF-) that carry the
	// interface, a bus or a network link (a hardware interface with a
	// network busType such as ethernet or cellular), in order from its
	// source; one that names no hardware interface is
	// model.invalid_interface_carrier (ADR-EMG-335).
	carriedBy?: [...#NonEmpty]
}

// #DataObject is a data object of the system. domain names the enterprise
// data domain it belongs to (DD-, the enterprise document, local or
// alias::DD-; ADR-EMG-294).
#DataObject: {
	id?:              string
	name?:            string
	termRef?:         string
	schemaRef?:       string
	domain?:          #ModelRef
	sensitivity?:     string
	classification?:  string
	regulatoryTags?:  #StringList
	retention?:       string
	confidentiality?: string
	integrity?:       string
	availability?:    string
}

#DeploymentTarget: {
	id?:          string
	name?:        string
	environment?: string
	region?:      string
	account?:     string
	cluster?:     string
	namespace?:   string
	trustZone?:   string
	// continuum is the continuum tier of the target (ADR-EMG-335): where a
	// unit a placement puts on it runs.
	continuum?: #ContinuumTier
}

// #HardwareItem is a physical item: its kind (board, processor, lru for a
// line replaceable unit that a certification basis qualifies, ADR-EMG-338,
// and others), part number, supplier, DO-254 design assurance level
// (safetyLevel) and the software it hosts. engdoc
// renders HW/SW interface views from hardware items and interfaces.
#HardwareItem: {
	id?:          string
	name?:        string
	kind?:        string
	partNumber?:  string
	supplier?:    string
	safetyLevel?: string
	description?: string
	hosts?:       #StringList
	// continuum is the continuum tier of the item; stackLayer its stack
	// layer, hardware or hal (one above hal is
	// architecture.hardware_item_above_hal; ADR-EMG-335).
	continuum?:  #ContinuumTier
	stackLayer?: #NonEmpty
}

// #DeploymentModel is where a project deploys the units (ADR-EMG-335): the
// placements outside a variant hold in every variant, and each named
// variant (on-prem, cloud) adds its own, which win for the units they name.
// The deployed_to relationships and the hosts of the hardware items are
// placements outside a variant too. A composing project places the units of
// the products it composes, alias::FU-* or alias::FG-*, on its own hosts.
#DeploymentModel: {
	placements?: [...#Placement]
	variants?: [...#DeploymentVariant]
}

// #DeploymentVariant is a named deployment of the project; default marks
// the one a reader gets when it names none (one at most:
// architecture.variant_default_multiple; an ID given twice is
// architecture.variant_duplicate).
#DeploymentVariant: {
	id:           #NonEmpty & =~"^[a-z][a-z0-9-]*$"
	title?:       string
	description?: string
	default?:     bool
	placements?: [...#Placement]
}

// #Placement puts units on hosts: place names functional units or
// functional groups (a group places every unit of the group, a unit named
// itself wins over its group), on deployment targets or hardware items;
// each takes one ID or a list. A unit or group the model or its composition
// does not have is architecture.placement_unknown, a host it does not have
// architecture.placement_host_unknown, and a host whose continuum is not in
// the deployableTo of a unit architecture.placement_not_deployable.
#Placement: {
	place: #NonEmpty | [#NonEmpty, ...#NonEmpty]
	on:    #NonEmpty | [#NonEmpty, ...#NonEmpty]
}

// #HardwareInterface is a HW/SW interface contract (ICD/IRS) between two
// hardware items over a bus (busType, for example arinc429, can, spi, i2c,
// ethernet or cellular), optionally realizing a software interface.
#HardwareInterface: {
	id?:                   string
	name?:                 string
	busType?:              string
	from?:                 string
	to?:                   string
	direction?:            string
	softwareInterfaceRef?: string
	description?:          string
	// speedHz is the bus speed; signals are the signals of the interface
	// and the KiCad net each is on (ADR-EMG-310). The ports of the
	// electronics document place them on connector pins.
	speedHz?: int & >0
	signals?: [...#HardwareSignal]
	// dataObjects are the data objects the interface carries (ADR-EMG-328).
	dataObjects?: #StringList
	// external marks an interface that leaves the product (a port of the
	// line replaceable unit), to which the EMC and power conditions of a
	// qualification profile apply (ADR-EMG-338).
	external?: bool
}

// #HardwareSignal is one signal of a hardware interface (SDA, TX, CS) and
// the KiCad net name that carries it, as the netlist names it. openDrain
// marks a signal that needs a pull-up resistor (electronics.pullup_missing;
// the SDA and SCL signals of an I2C interface need one without it).
#HardwareSignal: {
	name:       string & !=""
	net?:       string & !=""
	openDrain?: bool
}

// #ArchitectureActor is an actor of the architecture; kind says whether it is a
// person (or a role people hold), an AI agent or bot, or a system such as a
// pipeline (REQ-EMG-240).
#ArchitectureActor: {
	#Actor
	kind?: "person" | "agent" | "system"
}

#AuthoredArchitecture: {
	functionalGroups?: [...#FunctionalGroup]
	functionalUnits?: [...#FunctionalUnit]
	actors?: [...#ArchitectureActor]
	attackVectors?: [...#AttackVector]
	referencedElements?: [...#ReferencedElement]
	interfaces?: [...#Interface]
	dataObjects?: [...#DataObject]
	deploymentTargets?: [...#DeploymentTarget]
	hardwareItems?: [...#HardwareItem]
	hardwareInterfaces?: [...#HardwareInterface]
	controls?: [...#Control]
	risks?: [...#Risk]
	poamItems?: [...#POAMItem]
	trustBoundaries?: [...#TrustBoundary]
	deployment?:      #DeploymentModel
	events?: [...#Event]
	flows?: [...#Flow]
	threatScenarios?: [...#ThreatScenario]
	threatAssumptions?: [...#ThreatAssumption]
	threatOutOfScope?: [...#ThreatOutOfScope]
	threatMitigations?: [...#ThreatMitigation]
	controlVerifications?: [...#ControlVerification]
	mappings?: [...#Mapping]
}

// #ContractEntry is an item a module provides to its users or requires of
// its dependencies.
#ContractEntry: {
	id?: string
	// capability (CAP-*), the only provided kind a requirement link can name
	// (ADR-EMG-022), or interface, which wires architecture.
	kind?: string
	// The text of a capability: changing it is a contract change every user
	// reviews.
	note?: string
}

// #ContractAssumption is an assumption of use: a condition every user of the
// module must show holds, by a requirement link with evidence
// (link.aou_unverified).
#ContractAssumption: {
	id:                    #NonEmpty & =~"^AOU-[A-Z0-9][A-Z0-9-]*$"
	text:                  #NonEmpty
	verificationCriteria?: string
}

#ContractModel: {
	// The provided items. A published capability that no requirement
	// realizes is contract.unrealized; a requirement that realizes a
	// published item must be in that publication
	// (contract.realizer_unpublished).
	provides?: [...#ContractEntry]
	requires?: [...#ContractEntry]
	// The assumptions of use; adding one is a major contract change, removing
	// one minor (engws contract-diff).
	assumptions?: [...#ContractAssumption]
}

// #Subsystem composes one publication of a dependency into this system
// (architecture.composition.subsystems).
#Subsystem: {
	id?:   string
	name?: string
	// dependency is the alias of an engmod.yml dependency.
	dependency?: string
	// publication is the publication of that dependency the subsystem
	// composes; it must be one the dependency entry lists.
	publication?: string
	source?:      #SubsystemSource
	ref?:         string
	git?:         string
	rev?:         string
	path?:        string
	description?: string
}

#SubsystemSource: {
	local?:  #LocalSubsystemSource
	git?:    #GitSubsystemSource
	module?: #ModuleSubsystemSource
}

#LocalSubsystemSource: {
	path: string & !=""
}

#GitSubsystemSource: {
	url:       string & !=""
	revision?: string
	path?:     string
}

#ModuleSubsystemSource: {
	path:       string & !=""
	version:    string & !=""
	directory?: string
}

// #Satisfaction records that a published capability meets a required item
// of another subsystem; composition reports a required item that nothing
// satisfies.
#Satisfaction: {
	// need is the required item, alias::ID (ota-agent::NEED-TELEMETRY-FEED).
	need?: string
	// by is the provided capability or hardware item that meets it, alias::ID
	// (telemetry::CAP-TELEM-REPORT).
	by?: string
}

#CompositionModel: {
	subsystems?: [...#Subsystem]
	satisfactions?: [...#Satisfaction]
}

#ArchitectureDocument: {
	schemaVersion:         #SchemaVersion
	model:                 #ModelMeta
	semantics?:            #SemanticContent
	authoredArchitecture?: #AuthoredArchitecture
	compliance?:           #ComplianceModel
	contract?:             #ContractModel
	composition?:          #CompositionModel
	inferenceHints?:       #InferenceHints
	naf?:                  #NAFProfile
	views?: [...#View]
}

// #InputSubsystem composes one publication of a dependency into this
// system (architecture.composition.subsystems).
#InputSubsystem: {
	id:    string & !=""
	name?: string
	// dependency is the alias of an engmod.yml dependency.
	dependency: string & !=""
	// publication is the publication of that dependency the subsystem
	// composes; it must be one the dependency entry lists.
	publication:  string & !=""
	description?: string
}

#InputComposition: {
	subsystems?:    [...#InputSubsystem]
	satisfactions?: [...#Satisfaction]
}

#ArchitectureInput: {
	functionalGroups?:   [...#FunctionalGroup]
	functionalUnits?:    [...#FunctionalUnit]
	actors?:             [...#ArchitectureActor]
	referencedElements?: [...#ReferencedElement]
	interfaces?:         [...#Interface]
	dataObjects?:        [...#DataObject]
	deploymentTargets?:  [...#DeploymentTarget]
	hardwareItems?:      [...#HardwareItem]
	hardwareInterfaces?: [...#HardwareInterface]
	contract?:            #ContractModel
	composition?:         #InputComposition
	semantics?:           #SemanticContent
	deployment?:          #DeploymentModel
}

#ArchitectureInputDocument: {
	schemaVersion: #SchemaVersion
	architecture:  #ArchitectureInput
}

#Multiplicity: {
	lower?: int & >=0
	upper?: int & >=-1
	if lower != _|_ && upper != _|_ && upper >= 0 {
		upper: >=lower
	}
}

#SemanticQuantity: {
	value: number
	unit:  #MetamodelString & !=""
}

#SemanticValue: {
	kind:       #MetamodelString
	string?:    #MetamodelString
	integer?:   #MetamodelInteger
	real?:      #MetamodelReal
	boolean?:   #MetamodelBoolean
	reference?: #MetamodelString
	quantity?:  #SemanticQuantity
	if kind == "quantity" {
		quantity: #SemanticQuantity
	}
}

#SemanticExpression: {
	kind?:       #MetamodelString
	language?:   #MetamodelString
	operator?:   #MetamodelString
	value?:      #MetamodelString
	typedValue?: #SemanticValue
	operands?: [...#SemanticExpression]
}

#SemanticFeature: {
	name:          #MetamodelString
	kind?:         "attribute" | "port" | "parameter"
	type?:         #MetamodelString
	direction?:    #MetamodelString
	multiplicity?: #Multiplicity
	ordered?:      bool
	unique?:       bool
	conjugated?:   bool
	specializes?:  #StringList
	subsets?:      #StringList
	redefines?:    #StringList
	value?:        #SemanticExpression
	references?:   #StringList
}

#SemanticMetadata: {
	namespace: #MetamodelString
	type:      #MetamodelString
	target:    #MetamodelString
	properties?: [string]: #MetamodelValue
}

#SemanticElementBase: {
	id:            #MetamodelString & !=""
	name?:         #MetamodelString
	kind:          #MetamodelString & !=""
	metaclass?:    #MetamodelString & !=""
	properties?:   #ExtensionProperties
	namespace?:    #MetamodelString
	owner?:        #MetamodelString
	typeRef?:      #MetamodelString
	multiplicity?: #Multiplicity
	ordered?:      bool
	unique?:       bool
	conjugated?:   bool
	specializes?:  #StringList
	subsets?:      #StringList
	redefines?:    #StringList
	controlKind?:  #MetamodelString
	occurrenceId?: #MetamodelString
	portionOf?:    #MetamodelString
	variation?:    bool
	variants?:     #StringList
	references?:   #StringList
	features?: [...#SemanticFeature]
	metadata?: [...#SemanticMetadata]
	extensionNamespace?: #MetamodelString
	extension?:          #MetamodelString
	targets?:            #StringList
	if kind == "engineering_extension" {
		extensionNamespace: #MetamodelString & !=""
		extension:          #MetamodelString & !=""
		targets: [#MetamodelString, ...#MetamodelString]
	}
}

#SemanticElement: #SemanticElementBase & #OfficialMetamodelBinding

#SemanticRelationshipBase: {
	id:          #MetamodelString & !=""
	kind:        #MetamodelString & !=""
	metaclass?:  #MetamodelString & !=""
	properties?: #ExtensionProperties
	source:      #MetamodelString & !=""
	target:      #MetamodelString & !=""
	owner?:      #MetamodelString
	sourceType?: #MetamodelString
	itemRef?:    #MetamodelString
	triggers?:   #StringList
	guard?:      #SemanticExpression
	effect?:     #SemanticExpression
	metadata?: [...#SemanticMetadata]
}

#SemanticRelationship: #SemanticRelationshipBase & #OfficialMetamodelBinding

#SemanticImport: {
	namespace:   #MetamodelString
	imported:    #MetamodelString
	visibility?: #MetamodelString
	recursive?:  bool
}

#SemanticContent: {
	imports?: [...#SemanticImport]
	elements?: [...#SemanticElement]
	relationships?: [...#SemanticRelationship]
}
