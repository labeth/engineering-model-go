// ENGMODEL-OWNER-UNIT: FU-MCP-SERVER
package mcp

// model.patch never records an acceptance: an acceptedBy record and the
// accepted status of a risk, a threat scenario or a decision are the words
// of a person, which the person records in the model and the review of the
// change shows (ADR-EMG-238). A tool that writes them would let an agent
// accept on the owner's behalf. Removing a record (unset) is allowed: it
// withdraws a claim, it never makes one.

import (
	"fmt"
	"slices"
	"strings"
)

// acceptanceField is the field of an acceptance record.
const acceptanceField = "acceptedBy"

// acceptingValues are the field values that record an entity as accepted:
// status accepted (risk, threat scenario, decision) and response accept (risk).
var acceptingValues = map[string]string{"status": "accepted", "response": "accept"}

// acceptanceWriteProblem returns why a model.patch request would record an
// acceptance, or nil: a set, append or remove under acceptedBy, a value that
// carries an acceptedBy, a set of a status field to accepted or of a response
// field to accept at any depth, and a value that carries such a field. It
// does not depend on the kind of the entity: the loaded model may predate the
// document on disk, and a value may hold a nested item, so no entity is exempt.
// A person's verification of a datasheet value is refused the same way
// (verificationWriteProblem, ADR-EMG-337).
// TRLC-LINKS: REQ-EMG-242, REQ-EMG-381
// ENGMODEL-LINKS: FU-MCP-SERVER, CTRL-ACCEPTANCE-RECORD-CHECK, CTRL-STRICT-MCP-INPUT-SCHEMA
func acceptanceWriteProblem(req patchRequest) error {
	for _, op := range req.ops {
		if err := opAcceptanceProblem(op, req.id); err != nil {
			return err
		}
	}
	return verificationWriteProblem(req)
}

// opAcceptanceProblem returns why one operation on the entity id records an
// acceptance, or nil.
// TRLC-LINKS: REQ-EMG-242
// ENGMODEL-LINKS: FU-MCP-SERVER, CTRL-ACCEPTANCE-RECORD-CHECK
func opAcceptanceProblem(op patchOp, id string) error {
	if op.kind == "unset" || len(op.path) == 0 {
		return nil
	}
	if writesRecord(op) {
		return fmt.Errorf("model.patch does not %s %s of %s: a person records an acceptance (acceptedBy) in the model themselves and the review of that change shows it; a tool never writes one", op.kind, strings.Join(op.path, "."), id)
	}
	if setsAccepted(op) || carriesAcceptingValue(op.value) {
		return fmt.Errorf("model.patch does not %s %s of %s to an accepted status or response (%v): a person records an acceptance, with their acceptedBy, in the model themselves; a tool never accepts on their behalf", op.kind, strings.Join(op.path, "."), id, op.value)
	}
	return nil
}

// writesRecord reports whether an operation writes under acceptedBy or
// carries an acceptedBy in its value.
// TRLC-LINKS: REQ-EMG-242
// ENGMODEL-LINKS: FU-MCP-SERVER, CTRL-ACCEPTANCE-RECORD-CHECK
func writesRecord(op patchOp) bool {
	return slices.ContainsFunc(op.path, isAcceptanceField) || carriesAcceptance(op.value)
}

// isAcceptanceField reports whether a field path segment is acceptedBy.
// TRLC-LINKS: REQ-EMG-242
func isAcceptanceField(segment string) bool {
	return strings.EqualFold(segment, acceptanceField)
}

// setsAccepted reports whether an operation sets a status field to accepted
// or a response field to accept, at any depth of its path.
// TRLC-LINKS: REQ-EMG-242
// ENGMODEL-LINKS: FU-MCP-SERVER, CTRL-ACCEPTANCE-RECORD-CHECK
func setsAccepted(op patchOp) bool {
	return op.kind == "set" && isAcceptingValue(op.path[len(op.path)-1], op.value)
}

// isAcceptingValue reports whether setting field to value records an
// acceptance: status accepted or response accept, compared trimmed and
// case-insensitively.
// TRLC-LINKS: REQ-EMG-242
// ENGMODEL-LINKS: FU-MCP-SERVER, CTRL-ACCEPTANCE-RECORD-CHECK
func isAcceptingValue(field string, value any) bool {
	want, ok := acceptingValues[field]
	text, isString := value.(string)
	return ok && isString && strings.EqualFold(strings.TrimSpace(text), want)
}

// carriesAcceptance reports whether a value holds an acceptedBy key at any
// depth: an object set, appended or removed with an acceptance record in it.
// TRLC-LINKS: REQ-EMG-242
// ENGMODEL-LINKS: FU-MCP-SERVER, CTRL-ACCEPTANCE-RECORD-CHECK
func carriesAcceptance(value any) bool {
	return anyEntry(value, func(key string, _ any) bool { return isAcceptanceField(key) })
}

// carriesAcceptingValue reports whether a value holds, at any depth, a status
// accepted or a response accept: an object that would record an item as
// accepted.
// TRLC-LINKS: REQ-EMG-242
// ENGMODEL-LINKS: FU-MCP-SERVER, CTRL-ACCEPTANCE-RECORD-CHECK
func carriesAcceptingValue(value any) bool {
	return anyEntry(value, isAcceptingValue)
}

// anyEntry reports whether an object in value, at any depth (in objects and
// lists), has an entry for which match holds.
// TRLC-LINKS: REQ-EMG-242
func anyEntry(value any, match func(key string, item any) bool) bool {
	switch v := value.(type) {
	case map[string]any:
		return mapHasEntry(v, match)
	case []any:
		return slices.ContainsFunc(v, func(item any) bool { return anyEntry(item, match) })
	}
	return false
}

// mapHasEntry reports whether an object has an entry for which match holds,
// or a value that has one at any depth.
// TRLC-LINKS: REQ-EMG-242
func mapHasEntry(v map[string]any, match func(key string, item any) bool) bool {
	for key, item := range v {
		if match(key, item) || anyEntry(item, match) {
			return true
		}
	}
	return false
}
