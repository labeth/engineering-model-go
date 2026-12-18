// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

// The references of the qualification document (ADR-EMG-338): each field
// that names a record of the model names one of a kind the field takes
// (qualification.reference_unknown, an error at every tier). An alias::ID
// names a record of a dependency, which the composition resolves.

import (
	"fmt"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// checkReferences reports each reference of the document that names no
// record of a kind its field takes, a condition or clause that does not
// resolve and a port that is no external hardware interface.
// TRLC-LINKS: REQ-EMG-390
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *qualChecker) checkReferences() {
	var refs []electronicsRef
	for i, x := range c.q.Bases {
		refs = append(refs, basisRefs(indexedPath("qualification.bases", i), x)...)
	}
	for i, x := range c.q.Profiles {
		refs = append(refs, c.profileRefs(indexedPath("qualification.profiles", i), x)...)
	}
	for i, x := range c.q.Items {
		refs = append(refs, c.itemRefs(indexedPath("qualification.items", i), x)...)
	}
	for i, x := range c.q.Deltas {
		refs = append(refs, deltaRefs(indexedPath("qualification.deltas", i), x)...)
	}
	for _, r := range refs {
		c.checkRef(r)
	}
}

// checkRef checks each ID of one reference field.
// TRLC-LINKS: REQ-EMG-390
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *qualChecker) checkRef(r electronicsRef) {
	for j, id := range r.ids {
		c.checkReference(r, j, strings.TrimSpace(id))
	}
}

// profileRefs are the references of a profile and its conditions.
// TRLC-LINKS: REQ-EMG-390
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *qualChecker) profileRefs(at string, x model.EnvironmentProfile) []electronicsRef {
	refs := []electronicsRef{oneRef(at+".basis", x.Basis, "certification_basis"), manyRef(at+".appliesTo", x.AppliesTo, "hardware_item", "board", "hardware_interface")}
	for j, cond := range x.Conditions {
		refs = append(refs, c.conditionRefs(indexedPath(at+".conditions", j), cond)...)
	}
	return refs
}

// deltaRefs are the references of a delta: its configuration and the
// items it disposes of.
// TRLC-LINKS: REQ-EMG-390
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func deltaRefs(at string, x model.QualificationDelta) []electronicsRef {
	refs := configurationRefs(at+".configuration", x.Configuration)
	for j, d := range x.Dispositions {
		refs = append(refs, oneRef(fmt.Sprintf("%s.dispositions[%d].item", at, j), d.Item, "qualification_item"))
	}
	return refs
}

// basisRefs are the references of a certification basis.
// TRLC-LINKS: REQ-EMG-390
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func basisRefs(at string, x model.CertificationBasis) []electronicsRef {
	refs := []electronicsRef{oneRef(at+".product", x.Product, "hardware_item")}
	refs = append(refs, optionalRef(at+".obligation", x.Obligation, "obligation")...)
	refs = append(refs, optionalRef(at+".derating", x.Derating, "decision")...)
	for j, s := range x.Standards {
		refs = append(refs, oneRef(fmt.Sprintf("%s.standards[%d].standard", at, j), s.Standard, "standard"))
		refs = append(refs, optionalRef(fmt.Sprintf("%s.standards[%d].profile", at, j), s.Profile, "environment_profile")...)
	}
	if x.Safety != nil {
		refs = append(refs, optionalRef(at+".safety.standard", x.Safety.Standard, "standard")...)
	}
	if x.PartsPolicy != nil {
		refs = append(refs, optionalRef(at+".partsPolicy.decision", x.PartsPolicy.Decision, "decision")...)
	}
	if x.Baseline != nil {
		for j, f := range x.Baseline.Firmware {
			refs = append(refs, oneRef(fmt.Sprintf("%s.baseline.firmware[%d].unit", at, j), f.Unit, "functional_unit"))
		}
	}
	return refs
}

// conditionRefs are the references of a condition: its requirements and
// decision, and its clauses and ports, which it checks itself.
// TRLC-LINKS: REQ-EMG-390
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *qualChecker) conditionRefs(at string, x model.Condition) []electronicsRef {
	refs := []electronicsRef{manyRef(at+".requirements", x.Requirements, "requirement")}
	refs = append(refs, optionalRef(at+".decision", x.Decision, "decision")...)
	for j, clause := range x.Clauses {
		c.checkClause(indexedPath(at+".clauses", j), clause)
	}
	for j, port := range x.Ports {
		c.checkPort(indexedPath(at+".ports", j), strings.TrimSpace(port))
	}
	return refs
}

// itemRefs are the references of a qualification item: its requirements,
// board, the item it is similar to and the configurations of its runs, and
// its condition, clause and port, which it checks itself.
// TRLC-LINKS: REQ-EMG-390
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *qualChecker) itemRefs(at string, x model.QualificationItem) []electronicsRef {
	refs := []electronicsRef{manyRef(at+".requirements", x.Requirements, "requirement")}
	refs = append(refs, optionalRef(at+".similarTo", x.SimilarTo, "qualification_item")...)
	refs = append(refs, optionalRef(at+".board", x.Board, "board")...)
	if cond := strings.TrimSpace(x.Condition); cond != "" && c.matrix.condition(cond) == nil {
		c.fail(codeQualReference, at+".condition", fmt.Sprintf("%q names no condition of a profile; the field takes ENV-ID/CONDITION-ID", cond))
	}
	c.checkClause(at+".clause", x.Clause)
	if port := strings.TrimSpace(x.Port); port != "" {
		c.checkPort(at+".port", port)
	}
	for k, run := range x.Runs {
		refs = append(refs, configurationRefs(indexedPath(at+".runs", k)+".configuration", run.Configuration)...)
	}
	return refs
}

// configurationRefs are the references of a configuration: the product,
// its boards and the units of its firmware.
// TRLC-LINKS: REQ-EMG-390
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func configurationRefs(at string, cfg *model.QualifiedConfiguration) []electronicsRef {
	if cfg == nil {
		return nil
	}
	refs := []electronicsRef{oneRef(at+".item", cfg.Item, "hardware_item")}
	for j, bd := range cfg.Boards {
		refs = append(refs, oneRef(fmt.Sprintf("%s.boards[%d].board", at, j), bd.Board, "board"))
	}
	for j, f := range cfg.Firmware {
		refs = append(refs, oneRef(fmt.Sprintf("%s.firmware[%d].unit", at, j), f.Unit, "functional_unit"))
	}
	return refs
}

// checkReference reports one ID of a reference field that names no record
// of a kind the field takes; an alias::ID is left to the composition.
// TRLC-LINKS: REQ-EMG-390
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *qualChecker) checkReference(r electronicsRef, j int, id string) {
	if strings.Contains(id, "::") {
		return
	}
	kind := c.kinds[id]
	for _, k := range r.kinds {
		if k == kind {
			return
		}
	}
	path := r.path
	if r.list {
		path = indexedPath(r.path, j)
	}
	what := "names nothing the model defines"
	if kind != "" {
		what = "is a " + kind
	}
	c.fail(codeQualReference, path, fmt.Sprintf("%q %s; the field takes a %s", id, what, strings.Join(r.kinds, " or ")))
}

// checkClause reports a clause (STD-X/CLAUSE, or a clause one local
// standard defines) that no local standard defines; an alias:: clause is
// left to the composition.
// TRLC-LINKS: REQ-EMG-390
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *qualChecker) checkClause(at, clause string) {
	clause = strings.TrimSpace(clause)
	if clause == "" || strings.Contains(clause, "::") || c.clauseDefined(clause) {
		return
	}
	c.fail(codeQualReference, at, fmt.Sprintf("%q names no clause of a standard of the model; the field takes STD-ID/CLAUSE, or alias::STD-ID/CLAUSE of a dependency", clause))
}

// clauseDefined reports whether a standard of the model defines the
// clause: the standard it names, or any for a clause without STD-ID/.
// TRLC-LINKS: REQ-EMG-390
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *qualChecker) clauseDefined(clause string) bool {
	std, id, scoped := strings.Cut(clause, "/")
	if !scoped {
		std, id = "", clause
	}
	for _, s := range c.b.Process.Process.Standards {
		if (std == "" || strings.TrimSpace(s.ID) == std) && standardHasClause(s, id) {
			return true
		}
	}
	return false
}

// standardHasClause reports whether the standard defines the clause.
// TRLC-LINKS: REQ-EMG-390
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func standardHasClause(s model.Standard, id string) bool {
	for _, cl := range s.Clauses {
		if strings.TrimSpace(cl.ID) == id {
			return true
		}
	}
	return false
}

// checkPort reports a port of a condition that is no hardware interface
// marked external.
// TRLC-LINKS: REQ-EMG-390
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *qualChecker) checkPort(at, id string) {
	if strings.Contains(id, "::") {
		return
	}
	hwif, ok := hardwareInterfaces(c.b)[id]
	switch {
	case !ok:
		c.fail(codeQualReference, at, fmt.Sprintf("%q names no hardware interface; the field takes an HWIF-* with external: true", id))
	case !hwif.External:
		c.fail(codeQualReference, at, fmt.Sprintf("%q is a hardware interface without external: true; an EMC or power condition applies to a port that leaves the product", id))
	}
}
