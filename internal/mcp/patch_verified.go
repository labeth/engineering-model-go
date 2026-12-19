// ENGMODEL-OWNER-UNIT: FU-MCP-SERVER
package mcp

// model.patch never records that a person verified a datasheet value: the
// verified record of a value source (ADR-EMG-337) is a person's claim that
// they checked the value against its page, which the person records in the
// model and the review of the change shows. A tool that writes it would let
// an agent verify its own extraction. Removing a record (unset) is allowed:
// it withdraws a claim, it never makes one.

import (
	"fmt"
	"slices"
	"strings"
)

// verifiedField is the field of a verification record.
const verifiedField = "verified"

// verificationWriteProblem returns why a model.patch request would record a
// verification, or nil: a set, append or remove under verified, or a value
// that carries a verified key at any depth.
// TRLC-LINKS: REQ-EMG-381
// ENGMODEL-LINKS: FU-MCP-SERVER, CTRL-ACCEPTANCE-RECORD-CHECK
func verificationWriteProblem(req patchRequest) error {
	for _, op := range req.ops {
		if op.kind != "unset" && writesVerification(op) {
			return fmt.Errorf("model.patch does not %s %s of %s: only a person verifies a datasheet value against its page and records it (source.verified) in the model themselves; a tool never writes one", op.kind, strings.Join(op.path, "."), req.id)
		}
	}
	return nil
}

// writesVerification reports whether an operation writes under verified or
// carries a verified key in its value.
// TRLC-LINKS: REQ-EMG-381
// ENGMODEL-LINKS: FU-MCP-SERVER
func writesVerification(op patchOp) bool {
	return slices.ContainsFunc(op.path, isVerifiedField) || anyEntry(op.value, func(key string, _ any) bool { return isVerifiedField(key) })
}

// isVerifiedField reports whether a field path segment or key is verified.
// TRLC-LINKS: REQ-EMG-381
// ENGMODEL-LINKS: FU-MCP-SERVER
func isVerifiedField(segment string) bool {
	return strings.EqualFold(segment, verifiedField)
}
