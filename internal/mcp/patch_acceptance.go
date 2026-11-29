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

	"github.com/labeth/engineering-model-go/internal/model"
)

// acceptanceField is the field of an acceptance record.
const acceptanceField = "acceptedBy"

// acceptingValues are the field values that record an entity as accepted:
// status accepted (risk, threat scenario, decision) and response accept (risk).
var acceptingValues = map[string]string{"status": "accepted", "response": "accept"}

// acceptanceWriteProblem returns why a model.patch request would record an
// acceptance for the entity id, or nil: a set, append or remove under
// acceptedBy, a value that carries an acceptedBy, and a set of status to
// accepted or response to accept on a risk, threat scenario or decision of the
// loaded model.
// TRLC-LINKS: REQ-EMG-242
// ENGMODEL-LINKS: FU-MCP-SERVER, CTRL-ACCEPTANCE-RECORD-CHECK, CTRL-STRICT-MCP-INPUT-SCHEMA
func (s *Server) acceptanceWriteProblem(req patchRequest) error {
	kind := s.acceptableKind(req.id)
	for _, op := range req.ops {
		if err := opAcceptanceProblem(op, kind, req.id); err != nil {
			return err
		}
	}
	return nil
}

// opAcceptanceProblem returns why one operation records an acceptance of the
// entity id of kind ("" for an entity that takes none), or nil.
// TRLC-LINKS: REQ-EMG-242
// ENGMODEL-LINKS: FU-MCP-SERVER, CTRL-ACCEPTANCE-RECORD-CHECK
func opAcceptanceProblem(op patchOp, kind, id string) error {
	if op.kind == "unset" {
		return nil
	}
	if writesRecord(op) {
		return fmt.Errorf("model.patch does not %s %s of %s: a person records an acceptance (acceptedBy) in the model themselves and the review of that change shows it; a tool never writes one", op.kind, strings.Join(op.path, "."), id)
	}
	if kind != "" && setsAccepted(op) {
		return fmt.Errorf("model.patch does not set %s of %s %s to %v: a person records an acceptance, with their acceptedBy, in the model themselves; a tool never accepts on their behalf", op.path[0], kind, id, op.value)
	}
	return nil
}

// writesRecord reports whether an operation writes under acceptedBy or
// carries an acceptedBy in its value.
// TRLC-LINKS: REQ-EMG-242
// ENGMODEL-LINKS: FU-MCP-SERVER, CTRL-ACCEPTANCE-RECORD-CHECK
func writesRecord(op patchOp) bool {
	return strings.EqualFold(op.path[0], acceptanceField) || carriesAcceptance(op.value)
}

// setsAccepted reports whether an operation sets status to accepted or
// response to accept.
// TRLC-LINKS: REQ-EMG-242
// ENGMODEL-LINKS: FU-MCP-SERVER, CTRL-ACCEPTANCE-RECORD-CHECK
func setsAccepted(op patchOp) bool {
	return op.kind == "set" && len(op.path) == 1 && isAcceptingValue(op.path[0], op.value)
}

// acceptableKind returns the kind of the entity id of the loaded model that
// takes an acceptance (risk, threat scenario or decision), or "".
// TRLC-LINKS: REQ-EMG-242
// ENGMODEL-LINKS: FU-MCP-SERVER, CTRL-ACCEPTANCE-RECORD-CHECK
func (s *Server) acceptableKind(id string) string {
	if s.bundle == nil {
		return ""
	}
	a := s.bundle.Architecture.AuthoredArchitecture
	ids := map[string][]string{
		"risk":            idsOf(a.Risks, func(r model.Risk) string { return r.ID }),
		"threat scenario": idsOf(a.ThreatScenarios, func(ts model.ThreatScenario) string { return ts.ID }),
		"decision":        idsOf(s.bundle.Architecture.Decisions, func(d model.Decision) string { return d.ID }),
	}
	for _, kind := range []string{"risk", "threat scenario", "decision"} {
		if slices.Contains(ids[kind], id) {
			return kind
		}
	}
	return ""
}

// idsOf returns the trimmed IDs of items.
// TRLC-LINKS: REQ-EMG-242
func idsOf[T any](items []T, id func(T) string) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, strings.TrimSpace(id(item)))
	}
	return out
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
	switch v := value.(type) {
	case map[string]any:
		return mapCarriesAcceptance(v)
	case []any:
		return slices.ContainsFunc(v, carriesAcceptance)
	}
	return false
}

// mapCarriesAcceptance reports whether an object has an acceptedBy key or a
// value that carries one.
// TRLC-LINKS: REQ-EMG-242
func mapCarriesAcceptance(v map[string]any) bool {
	for key, item := range v {
		if strings.EqualFold(key, acceptanceField) || carriesAcceptance(item) {
			return true
		}
	}
	return false
}
