// common.cue validates no model file on its own: it holds the types that two
// or more model files use (schema version, string lists, IDs, evidence, actors,
// acceptance records).
package model

#SchemaVersion: 3

#StringList: [...string]

#Evidence: {
	path?:        string
	description?: string
}

#Actor: {
	id?:          string
	name?:        string
	description?: string
}

#NonEmpty: string & !=""

#StableID: #NonEmpty & =~"^[A-Z][A-Z0-9-]*$"

#ExactVersion: #NonEmpty & =~"^v(0|[1-9][0-9]*)\\.(0|[1-9][0-9]*)\\.(0|[1-9][0-9]*)(-[0-9A-Za-z.-]+)?(\\+[0-9A-Za-z.-]+)?$"

// #AcceptanceRecord is the evidence that a person accepted a decision, a risk
// or a threat scenario (REQ-EMG-230). independence is author or other-person
// (REQ-EMG-239); revision is the full git tree or commit SHA
// the acceptance applies to. The validator checks the values.
// The rules of the record are in the comment of #Risk.
#AcceptanceRecord: {
	actor?:        string
	date?:         string
	statement?:    string
	decisionRef?:  string
	role?:         string
	revision?:     string
	independence?: string
}
