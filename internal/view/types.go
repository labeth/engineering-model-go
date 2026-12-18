// ENGMODEL-OWNER-UNIT: FU-VIEW-PROJECTION
package view

// TRLC-LINKS: REQ-EMG-003
// ENGMODEL-LINKS: FU-VIEW-PROJECTION
type Node struct {
	ID       string
	Label    string
	Kind     string
	TypeRef  string
	Features []string
}

// TRLC-LINKS: REQ-EMG-003
// ENGMODEL-LINKS: FU-VIEW-PROJECTION
type Edge struct {
	ID       string
	From     string
	To       string
	Type     string
	Label    string
	ItemRef  string
	Sequence int
	// Condition is the condition of the way out of a flow step the edge
	// shows: its when, otherwise, or "" (ADR-EMG-334).
	Condition string
}

// TRLC-LINKS: REQ-EMG-003
// ENGMODEL-LINKS: FU-VIEW-PROJECTION
type ProjectedView struct {
	ID    string
	Kind  string
	Title string
	Nodes []Node
	Edges []Edge
}
