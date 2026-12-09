// behavior.cue validates the behavior document, documents.behavior in engmod.yml
// (#BehaviorDocument), and holds the types only that document uses.
package model

#Event: {
	#Actor
	requirements?: #StringList
}

// #FlowStep is one ordered step of a flow: id, ref, kind and action, the data
// it takes and gives (dataIn, dataOut), the steps that follow (next) or
// handle its failure (onError), and whether it is async or optional. A step
// with boundaryCrossing and no onError is behavior.flow_step_no_onerror.
#FlowStep: {
	id?:                  string
	ref?:                 string
	kind?:                string
	flowType?:            string
	direction?:           string
	frequency?:           string
	sourceRef?:           string
	destinationRef?:      string
	action?:              string
	channel?:             string
	protocol?:            string
	dataIn?:              #StringList
	dataOut?:             #StringList
	dataRefs?:            #StringList
	interfaceRef?:        string
	trustBoundaryRef?:    string
	boundaryCrossing?:    bool
	authentication?:      string
	encryptionInTransit?: string
	integrityProtection?: string
	next?:                #StringList
	onError?:             #StringList
	async?:               bool
	optional?:            bool
}

#Flow: {
	id?:                  string
	title?:               string
	kind?:                string
	methodology?:         string
	direction?:           string
	frequency?:           string
	sourceRef?:           string
	destinationRef?:      string
	protocol?:            string
	channel?:             string
	authentication?:      string
	encryptionInTransit?: string
	integrityProtection?: string
	dataRefs?:            #StringList
	description?:         string
	criticality?:         string
	threats?:             #StringList
	entry?:               #StringList
	exits?:               #StringList
	steps?: [...#FlowStep]
	properties?: [string]: string
}

#SupportedMappingKind: "contains" | "calls" | "publishes" | "subscribes" |
	"reads" | "writes" | "streams" | "allocated_to" |
	"deployed_to" | "satisfies" | "verified_by" | "depends_on" |
	"interacts_with" | "targets" | "implements" |
	"guarded_by" | "mitigated_by" | "bounded_by"

// #TypedMapping is a typed relationship between two model elements. The
// base types are contains, depends_on, interacts_with and targets;
// communication and data: calls, publishes, subscribes, reads, writes,
// streams; traceability and deployment: implements, satisfies, allocated_to,
// verified_by, deployed_to; security and guards: mitigated_by, bounded_by and
// guarded_by (a machine or machine state protected by a control, trust
// boundary or referenced element). bounded_by links a functional unit,
// deployment target, interface, actor, hardware item or data object to a
// trust boundary; default security views keep these member kinds. Membership
// describes the modeled boundary; it does not establish authentication or
// enforcement, so author an explicit relationship when it should appear in
// the projected view. The retired types transitions_to and triggered_by are
// model.unknown_mapping_type.
#TypedMapping: {
	type:        #SupportedMappingKind
	from:        string & !=""
	to:          string & !=""
	description?: string
}

#BehaviorModel: {
	events?:        [...#Event]
	flows?:         [...#Flow]
	relationships?: [...#TypedMapping]
	machines?:      [...#Machine]
}

// #Machine is a first-class state machine: one initial state, typed
// variables, guarded transitions and invariants. Guards, effects and invariant
// expressions are source strings parsed during semantic projection. State
// behavior is modeled with behavior.machines only (v0.11.0, ADR-EMG-037,
// ADR-EMG-038): every state belongs to one machine and keeps its STATE-* ID,
// and a behavior.states list is refused by the schema. A missing or unresolved
// initial state and an expression syntax error are reported by projection as
// semantic.invalid_machine and semantic.invalid_expression.
// examples/payments-engineering-sample/model/behavior.yml has a machine with
// variables, guarded transitions with effects, a final state and an
// invariant linked to its requirement.
#Machine: {
	id:           #NonEmpty & =~"^SM-[A-Z0-9][A-Z0-9-]*$"
	name?:        string
	description?: string
	owner?:       string
	initial?:     string
	variables?: [...#MachineVariable]
	states?: [...#MachineState]
	transitions?: [...#MachineTransition]
	invariants?: [...#MachineInvariant]
}

#MachineVariable: {
	name:    #NonEmpty & =~"^[A-Za-z_][A-Za-z0-9_]*$"
	type:    "Integer" | "Boolean" | "String"
	initial: int | bool | string
}

#MachineState: {
	id:            #StableID
	name?:         string
	description?:  string
	final?:        bool
	requirements?: #StringList
}

#MachineTransition: {
	id:            #StableID
	from:          #NonEmpty
	to:            #NonEmpty
	on?:           #NonEmpty
	guard?:        #NonEmpty
	effect?:       #NonEmpty
	description?:  string
	requirements?: #StringList
}

#MachineInvariant: {
	id:            #StableID
	requirements?: #StringList
	expr:          #NonEmpty
	description?:  string
}

#BehaviorDocument: {
	schemaVersion: #SchemaVersion
	behavior:      #BehaviorModel
}
