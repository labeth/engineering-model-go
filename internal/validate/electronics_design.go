// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

// The model rules of the design package of the electronics document
// (ADR-EMG-323): the references of the design fields, the reasons of the
// layout constraints, the parts a layout needs, the end-of-life parts, the
// variants of each board and the mates between boards. The power tree is in
// electronics_power.go; the rules that read KiCad files are in
// internal/electronics.

import (
	"fmt"
	"sort"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// The codes of the design model rules.
const (
	codeConstraintUnreasoned = "electronics.constraint_unreasoned"
	codePartEOL              = "electronics.part_eol"
	codeVariantMismatch      = "electronics.variant_mismatch"
	codeMatePinMismatch      = "electronics.mate_pin_mismatch"
)

// designRefs are the references of the design package fields: the board
// of a port and of a rail, the regulator of a rail, the decision of a part,
// the parts of the variant substitutions and the ends of the mates.
// TRLC-LINKS: REQ-EMG-310, REQ-EMG-326, REQ-EMG-328, REQ-EMG-331, REQ-EMG-334, REQ-EMG-391
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) designRefs() []electronicsRef {
	var refs []electronicsRef
	for i, x := range c.e.Ports {
		refs = append(refs, optionalRef(indexedPath("electronics.ports", i)+".board", x.Board, "board")...)
	}
	for i, x := range c.e.Rails {
		refs = append(refs, railDesignRefs(indexedPath("electronics.rails", i), x)...)
	}
	for i, x := range c.e.Parts {
		refs = append(refs, partDecisionRefs(indexedPath("electronics.parts", i), x)...)
	}
	for i, x := range c.e.Boards {
		refs = append(refs, variantRefs(indexedPath("electronics.boards", i), x)...)
	}
	for i, x := range c.e.Mates {
		at := indexedPath("electronics.mates", i)
		refs = append(refs, oneRef(at+".a.board", x.A.Board, "board"), oneRef(at+".b.board", x.B.Board, "board"))
		refs = append(refs, optionalRef(at+".interface", x.Interface, "hardware_interface")...)
	}
	return refs
}

// partDecisionRefs are the decisions of a part: the one that keeps an
// end-of-life part and the one that approves it (ADR-EMG-338).
// TRLC-LINKS: REQ-EMG-326, REQ-EMG-391
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func partDecisionRefs(at string, p model.Part) []electronicsRef {
	refs := optionalRef(at+".lifecycleDecision", p.LifecycleDecision, "decision")
	if a := approvalOf(p); a != nil {
		refs = append(refs, optionalRef(at+".qualification.approval.decision", a.Decision, "decision")...)
	}
	return refs
}

// railDesignRefs are the board and the supply references of one rail.
// TRLC-LINKS: REQ-EMG-331, REQ-EMG-334
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func railDesignRefs(at string, r model.Rail) []electronicsRef {
	refs := optionalRef(at+".board", r.Board, "board")
	if r.Supply != nil {
		refs = append(refs, oneRef(at+".supply.from", r.Supply.From, "rail"))
		refs = append(refs, optionalRef(at+".supply.part", r.Supply.Part, "part")...)
	}
	return refs
}

// variantRefs are the parts of the substitutions of a board's variants.
// TRLC-LINKS: REQ-EMG-328
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func variantRefs(at string, b model.Board) []electronicsRef {
	var refs []electronicsRef
	for j, v := range b.Variants {
		for k, s := range v.Substitutions {
			refs = append(refs, oneRef(fmt.Sprintf("%s.variants[%d].substitutions[%d].part", at, j, k), s.Part, "part"))
		}
	}
	return refs
}

// checkConstraintReasons reports a layout constraint that names no reason:
// each constraint is traced to the requirement or decision it exists for.
// TRLC-LINKS: REQ-EMG-335
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) checkConstraintReasons() {
	for i, x := range c.e.Constraints {
		if len(nonEmpty(x.Reasons)) == 0 {
			c.add(Diagnostic{Code: codeConstraintUnreasoned, Severity: SeverityError, Path: indexedPath("electronics.constraints", i) + ".reasons",
				Message: fmt.Sprintf("layout constraint %q on net class %q names no requirement or decision it exists for", x.ID, x.NetClass)})
		}
	}
}

// nonEmpty are the values that are not blank.
// TRLC-LINKS: REQ-EMG-335
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func nonEmpty(values []string) []string {
	var out []string
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			out = append(out, v)
		}
	}
	return out
}

// hasLayout reports whether a board of the document names a board file,
// from which on a part needs its footprint and value.
// TRLC-LINKS: REQ-EMG-326
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) hasLayout() bool {
	for _, b := range c.e.Boards {
		if strings.TrimSpace(b.PCB) != "" {
			return true
		}
	}
	return false
}

// checkPartLifecycle reports each eol or obsolete part that no accepted
// decision keeps.
// TRLC-LINKS: REQ-EMG-326
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) checkPartLifecycle() {
	accepted := map[string]bool{}
	for _, d := range c.b.Architecture.Decisions {
		accepted[strings.TrimSpace(d.ID)] = strings.EqualFold(strings.TrimSpace(d.Status), "accepted")
	}
	for i, p := range c.e.Parts {
		decision := strings.TrimSpace(p.LifecycleDecision)
		if p.EndOfLife() && !accepted[decision] {
			c.add(Diagnostic{Code: codePartEOL, Severity: SeverityError, Path: indexedPath("electronics.parts", i) + ".lifecycle",
				Message: fmt.Sprintf("part %q (%s) is %s and no accepted decision keeps it (lifecycleDecision %q)", p.ID, p.MPN, p.Lifecycle, decision)})
		}
	}
}

// checkVariants reports a board whose variants do not have exactly one
// default or repeat a name.
// TRLC-LINKS: REQ-EMG-328
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) checkVariants() {
	for i, b := range c.e.Boards {
		if len(b.Variants) == 0 {
			continue
		}
		at := indexedPath("electronics.boards", i) + ".variants"
		if n := defaultVariants(b); n != 1 {
			c.add(Diagnostic{Code: codeVariantMismatch, Severity: SeverityError, Path: at,
				Message: fmt.Sprintf("board %q has %d default variants; exactly one variant is KiCad's default", b.ID, n)})
		}
		c.checkVariantNames(at, b)
	}
}

// defaultVariants counts the default variants of a board.
// TRLC-LINKS: REQ-EMG-328
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func defaultVariants(b model.Board) int {
	n := 0
	for _, v := range b.Variants {
		if v.Default {
			n++
		}
	}
	return n
}

// checkVariantNames reports a variant name a board uses twice.
// TRLC-LINKS: REQ-EMG-328
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) checkVariantNames(at string, b model.Board) {
	seen := map[string]bool{}
	for j, v := range b.Variants {
		name := strings.TrimSpace(v.Name)
		if seen[name] {
			c.add(Diagnostic{Code: codeVariantMismatch, Severity: SeverityError, Path: indexedPath(at, j) + ".name",
				Message: fmt.Sprintf("board %q has two variants named %q", b.ID, name)})
		}
		seen[name] = true
	}
}

// matePorts indexes the ports on one connector of one board by pin; a
// port without a board is on the connector of every board.
// TRLC-LINKS: REQ-EMG-334
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) matePorts(m model.BoardMate, end model.MateEnd) map[string]model.Port {
	out := map[string]model.Port{}
	for _, p := range c.e.Ports {
		board := strings.TrimSpace(p.Board)
		onEnd := strings.TrimSpace(p.Connector) == strings.TrimSpace(end.Connector) && (board == "" || board == strings.TrimSpace(end.Board))
		if onEnd && (m.Interface == "" || strings.TrimSpace(p.Interface) == strings.TrimSpace(m.Interface)) {
			out[strings.TrimSpace(p.Pin)] = p
		}
	}
	return out
}

// checkMates reports each mate whose pins do not carry the same interface
// signal on both boards.
// TRLC-LINKS: REQ-EMG-334
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) checkMates() {
	for i, m := range c.e.Mates {
		c.checkMate(indexedPath("electronics.mates", i), m)
	}
}

// checkMate reports the pins of one mate whose mated pin carries another
// signal or none.
// TRLC-LINKS: REQ-EMG-334
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) checkMate(at string, m model.BoardMate) {
	a, b := c.matePorts(m, m.A), c.matePorts(m, m.B)
	matched := map[string]bool{}
	for _, pin := range sortedPins(a) {
		pa, other := a[pin], m.MatedPin(pin)
		pb, ok := b[other]
		matched[other] = ok
		if problem := mateProblem(pa, pb, ok); problem != "" {
			c.addMate(at, m, fmt.Sprintf("pin %s of %s on %s carries %s, but the mated pin %s of %s on %s %s", pin, m.A.Connector, m.A.Board, signalOf(pa), orNone(other), m.B.Connector, m.B.Board, problem))
		}
	}
	c.checkUnmated(at, m, unmatched(b, matched))
}

// unmatched are the ports of end b no pin of end a mates with.
// TRLC-LINKS: REQ-EMG-334
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func unmatched(b map[string]model.Port, matched map[string]bool) map[string]model.Port {
	out := map[string]model.Port{}
	for pin, p := range b {
		if !matched[pin] {
			out[pin] = p
		}
	}
	return out
}

// checkUnmated reports each port of end b no pin of end a mates with.
// TRLC-LINKS: REQ-EMG-334
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) checkUnmated(at string, m model.BoardMate, ports map[string]model.Port) {
	for _, pin := range sortedPins(ports) {
		c.addMate(at, m, fmt.Sprintf("pin %s of %s on %s carries %s, but no pin of %s on %s mates with it", pin, m.B.Connector, m.B.Board, signalOf(ports[pin]), m.A.Connector, m.A.Board))
	}
}

// sortedPins are the pins of a port index in order.
// TRLC-LINKS: REQ-EMG-334
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func sortedPins(ports map[string]model.Port) []string {
	out := make([]string, 0, len(ports))
	for pin := range ports {
		out = append(out, pin)
	}
	sort.Strings(out)
	return out
}

// mateProblem says what is wrong with the port mated with pa, or "".
// TRLC-LINKS: REQ-EMG-334
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func mateProblem(pa, pb model.Port, ok bool) string {
	switch {
	case !ok:
		return "has no port"
	case !strings.EqualFold(strings.TrimSpace(pa.Signal), strings.TrimSpace(pb.Signal)) || strings.TrimSpace(pa.Interface) != strings.TrimSpace(pb.Interface):
		return "carries " + signalOf(pb)
	}
	return ""
}

// signalOf names the interface signal of a port.
// TRLC-LINKS: REQ-EMG-334
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func signalOf(p model.Port) string {
	return fmt.Sprintf("%s %s (%s)", strings.TrimSpace(p.Interface), strings.TrimSpace(p.Signal), p.ID)
}

// orNone is the value, or "none".
// TRLC-LINKS: REQ-EMG-334
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func orNone(v string) string {
	if strings.TrimSpace(v) == "" {
		return "none"
	}
	return v
}

// addMate records a mate finding.
// TRLC-LINKS: REQ-EMG-334
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) addMate(at string, m model.BoardMate, message string) {
	c.add(Diagnostic{Code: codeMatePinMismatch, Severity: SeverityError, Path: at, Message: fmt.Sprintf("mate %q: %s", m.ID, message)})
}
