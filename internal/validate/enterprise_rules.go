// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

// The rules of the enterprise and governance records that their references
// do not cover (ADR-EMG-295, ADR-EMG-296): the accountable owner a kind or a
// level needs, set or inherited, and the fit of a link to a business
// capability. Each code is tier keyed (rowOwnership: a warning at poc and
// prototype, an error from mvp) and in rollout at warn first
// (engineRollouts), so a module of reference data converted from another
// system starts with a backlog, not a red build. The references themselves
// (an owner that names nothing, a parent of another prefix) are the strategy
// reference rules (strategy.go).

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// stableIDForm is the form of a stable ID (#StableID).
var stableIDForm = regexp.MustCompile(`^[A-Z][A-Z0-9-]*$`)

// The codes of the enterprise rules.
const (
	codeOwnerMissing    = "ownership.owner_missing"
	codeOwnerUnresolved = "ownership.owner_unresolved"
	codeFitMissing      = "capability.fit_missing"
)

// enterpriseRemedies are the remedies of the enterprise codes.
var enterpriseRemedies = map[string]string{
	codeOwnerMissing:    "name the one accountable owner (owner: a ROLE-, ORG-, TEAM-, ACT- or STK- record, local or alias::ID); a business capability below level 2 inherits the owner of its parent, so name the owner there",
	codeOwnerUnresolved: "write the owner as the ID of a role, org unit, team, actor or stakeholder record (add the record when none exists), not as a name or a text",
	codeFitMissing:      "say how well the link meets the business capability: fit: direct (it provides the capability) or partial (it contributes to it)",
}

// EnterpriseRemedy returns the remedy of an enterprise rule code
// (ADR-EMG-295, ADR-EMG-296), or "" for any other code.
// TRLC-LINKS: REQ-EMG-304, REQ-EMG-305
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func EnterpriseRemedy(code string) string {
	return enterpriseRemedies[code]
}

// ownedRecord is a record that may need an owner: its path, ID, owner text
// and, for a capability below level 2, the parent it inherits from.
type ownedRecord struct {
	path, id, owner, parent string
	inherits                bool
}

// enterpriseChecker runs the owner and fit rules of one bundle.
type enterpriseChecker struct {
	diagSink
	capabilities map[string]model.BusinessCapability
}

// EnterpriseDiagnostics reports the owners and fits of the enterprise and
// governance records and of the standards of origin organisation: a record
// whose kind or level needs an owner and has none, set or inherited
// (ownership.owner_missing), an owner written as text
// (ownership.owner_unresolved), and a trace link or application support to
// a business capability without fit (capability.fit_missing).
// TRLC-LINKS: REQ-EMG-304, REQ-EMG-305
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func EnterpriseDiagnostics(b model.Bundle) []Diagnostic {
	c := &enterpriseChecker{capabilities: map[string]model.BusinessCapability{}}
	for _, k := range b.Enterprise.BusinessCapabilities {
		c.capabilities[strings.TrimSpace(k.ID)] = k
	}
	for _, r := range ownedRecords(b) {
		c.checkOwner(r)
	}
	c.checkFits(b)
	for i := range c.diags {
		c.diags[i].Remedy = enterpriseRemedies[c.diags[i].Code]
	}
	return c.diags
}

// ownedRecords are the records that need an owner (ADR-EMG-295): business
// capabilities (level 1 and 2 their own, deeper ones inherited through
// parent), value streams, applications, obligations, principles, policies,
// guardrails and the standards of origin organisation.
// TRLC-LINKS: REQ-EMG-304
func ownedRecords(b model.Bundle) []ownedRecord {
	var out []ownedRecord
	for i, k := range b.Enterprise.BusinessCapabilities {
		out = append(out, ownedRecord{path: indexedPath("enterprise.businessCapabilities", i), id: k.ID, owner: k.Owner, parent: k.Parent, inherits: k.Level > 2})
	}
	add := func(list string, cores []model.RecordCore) {
		for i, core := range cores {
			out = append(out, ownedRecord{path: indexedPath(list, i), id: core.ID, owner: core.Owner})
		}
	}
	add("enterprise.valueStreams", cores(b.Enterprise.ValueStreams, func(v model.ValueStream) model.RecordCore { return v.RecordCore }))
	add("enterprise.applications", cores(b.Enterprise.Applications, func(v model.Application) model.RecordCore { return v.RecordCore }))
	add("governance.obligations", cores(b.Governance.Obligations, func(v model.Obligation) model.RecordCore { return v.RecordCore }))
	add("governance.principles", cores(b.Governance.Principles, func(v model.Principle) model.RecordCore { return v.RecordCore }))
	add("governance.policies", cores(b.Governance.Policies, func(v model.Policy) model.RecordCore { return v.RecordCore }))
	add("governance.guardrails", cores(b.Governance.Guardrails, func(v model.Guardrail) model.RecordCore { return v.RecordCore }))
	for i, s := range b.Process.Process.Standards {
		if strings.TrimSpace(s.Origin) == "organisation" {
			out = append(out, ownedRecord{path: indexedPath("process.standards", i), id: s.ID, owner: s.Owner})
		}
	}
	return out
}

// cores maps a list of records to their #RecordCore.
// TRLC-LINKS: REQ-EMG-304
func cores[T any](list []T, core func(T) model.RecordCore) []model.RecordCore {
	out := make([]model.RecordCore, len(list))
	for i, v := range list {
		out[i] = core(v)
	}
	return out
}

// checkOwner judges the owner of one record: an owner written as text is
// unresolved; no owner is missing unless the record inherits one.
// TRLC-LINKS: REQ-EMG-304
func (c *enterpriseChecker) checkOwner(r ownedRecord) {
	owner := strings.TrimSpace(r.owner)
	switch {
	case owner != "" && !ownerIsID(owner):
		c.fail(codeOwnerUnresolved, r.path+".owner", fmt.Sprintf("%s owner %q names no record: write the ID of a role, org unit, team, actor or stakeholder", r.id, owner))
	case owner != "":
	case !r.inherits:
		c.fail(codeOwnerMissing, r.path, fmt.Sprintf("%s has no owner; its kind needs one accountable owner", r.id))
	default:
		if missing := c.inheritanceGap(r); missing != "" {
			c.fail(codeOwnerMissing, r.path, fmt.Sprintf("%s has no owner and inherits none: %s", r.id, missing))
		}
	}
}

// ownerIsID reports whether an owner is written as an ID, local or
// alias::ID; the reference rules resolve it and judge its kind.
// TRLC-LINKS: REQ-EMG-304
func ownerIsID(owner string) bool {
	_, id := splitStrategyRef(owner)
	return stableIDForm.MatchString(id)
}

// inheritanceGap follows the parents of a business capability to the first
// one with an owner and says why none was found, or "": a parent of a
// dependency (alias::BCAP-) is judged in its own model, and an unknown
// parent or a cycle is the reference rules' or the schema's finding.
// TRLC-LINKS: REQ-EMG-304
func (c *enterpriseChecker) inheritanceGap(r ownedRecord) string {
	seen := map[string]bool{}
	id, parent := strings.TrimSpace(r.id), strings.TrimSpace(r.parent)
	for parent != "" && !seen[parent] && !strings.Contains(parent, "::") {
		k, ok := c.capabilities[parent]
		if !ok || strings.TrimSpace(k.Owner) != "" {
			return ""
		}
		seen[parent] = true
		id, parent = parent, strings.TrimSpace(k.Parent)
	}
	if parent != "" {
		return ""
	}
	return fmt.Sprintf("a business capability below level 2 inherits the owner of its parent, and %s has no parent with an owner", id)
}

// checkFits reports the links to a business capability that say no fit:
// trace links and the capabilities an application supports.
// TRLC-LINKS: REQ-EMG-305
func (c *enterpriseChecker) checkFits(b model.Bundle) {
	for i, l := range b.TraceLinks.TraceLinks {
		if namesBusinessCapability(l.To) && strings.TrimSpace(l.Fit) == "" {
			c.fail(codeFitMissing, indexedPath("traceLinks.traceLinks", i), fmt.Sprintf("link %s %s to the business capability %s says no fit", l.ID, l.Type, l.To))
		}
	}
	for i, a := range b.Enterprise.Applications {
		for j, s := range a.Supports {
			if namesBusinessCapability(s.Capability) && strings.TrimSpace(s.Fit) == "" {
				c.fail(codeFitMissing, indexedPath(indexedPath("enterprise.applications", i)+".supports", j), fmt.Sprintf("application %s supports the business capability %s with no fit", a.ID, s.Capability))
			}
		}
	}
}

// namesBusinessCapability reports whether a reference names a business
// capability, local or of a dependency.
// TRLC-LINKS: REQ-EMG-305
func namesBusinessCapability(ref string) bool {
	_, id := splitStrategyRef(ref)
	return strings.HasPrefix(id, "BCAP-")
}
