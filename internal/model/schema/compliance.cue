// compliance.cue validates the compliance document, documents.compliance in engmod.yml
// (#ComplianceDocument), and holds the types only that document uses.
package model

// #ComplianceProfile is an OSCAL profile and its catalog, the selected
// baseline (href and catalogHref).
#ComplianceProfile: {
	id?:          string
	href?:        string
	catalogHref?: string
}

// #ComplianceMapping maps a local CTRL-* implementation control
// (modelControlRef) to the selected OSCAL controlIds and the architecture
// entities it appliesTo. A control without a mapping stays a local model
// control and is not exported as an OSCAL implementation.
#ComplianceMapping: {
	id?:                   string
	profileRef?:           string
	controlIds?:           #StringList
	modelControlRef?:      string
	appliesTo?:            #StringList
	implementationType?:   string
	implementationStatus?: string
	status?:               string
	narrative?:            string
	rationale?:            string
	evidence?: [...#Evidence]
	inheritedFrom?:    #StringList
	responsibleRoles?: #StringList
}

#ComplianceModel: {
	profiles?: [...#ComplianceProfile]
	mappings?: [...#ComplianceMapping]
}

#ComplianceDocument: {
	schemaVersion: #SchemaVersion
	compliance:    #ComplianceModel
}
