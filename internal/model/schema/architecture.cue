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

#FunctionalUnit: {
	id?:    string
	name?:  string
	group?: string
	tags?:  #StringList
	prose?: string
}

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
}

#DataObject: {
	id?:              string
	name?:            string
	termRef?:         string
	schemaRef?:       string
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
}

#HardwareItem: {
	id?:          string
	name?:        string
	kind?:        string
	partNumber?:  string
	supplier?:    string
	safetyLevel?: string
	description?: string
	hosts?:       #StringList
}

#HardwareInterface: {
	id?:                   string
	name?:                 string
	busType?:              string
	from?:                 string
	to?:                   string
	direction?:            string
	softwareInterfaceRef?: string
	description?:          string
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

#Subsystem: {
	id?:          string
	name?:        string
	dependency?:  string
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

#Satisfaction: {
	need?: string
	by?:   string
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

#InputSubsystem: {
	id:          string & !=""
	name?:       string
	dependency:  string & !=""
	publication: string & !=""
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
