// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

// The matrix rules of the qualification document (ADR-EMG-338): an item
// that is suspect on the current configuration, a requirement under a
// basis with a test or analysis method and no item passed on the current
// configuration, and a condition of a profile that no item covers and that
// is not tailored out.

import (
	"fmt"
	"sort"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// checkSuspect reports each item whose last result is on a configuration
// that changed in its scope and that no accepted delta carries over
// (qualification.item_suspect), with what changed. The item keeps its runs:
// suspect is reported, never written.
// TRLC-LINKS: REQ-EMG-393
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *qualChecker) checkSuspect() {
	for _, r := range c.matrix.Rows {
		if r.State != model.QualSuspect {
			continue
		}
		texts := make([]string, 0, len(r.Changes))
		for _, ch := range r.Changes {
			texts = append(texts, ch.Text)
		}
		c.fail(codeQualItemSuspect, r.Path,
			fmt.Sprintf("qualification item %s was qualified on a configuration that is no longer the current one (%s); it is suspect until it runs on the current configuration or a person disposes of it in an accepted delta", r.Item, strings.Join(texts, "; ")))
	}
}

// checkUnqualified reports each requirement that a condition or an item of
// the document names, with the verification method test or analysis, none
// of whose items passes on the current configuration and none of which is
// suspect (qualification.requirement_unqualified): a suspect item is
// item_suspect, so a requirement that was qualified is not reported twice.
// TRLC-LINKS: REQ-EMG-394
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *qualChecker) checkUnqualified() {
	inScope := c.requirementsInScope()
	for i, req := range c.b.Requirements.Requirements {
		id := strings.TrimSpace(req.ID)
		if !inScope[id] || !needsQualification(req) {
			continue
		}
		states, settled := c.itemStates(id)
		if settled {
			continue
		}
		what := "no qualification item names it"
		if len(states) > 0 {
			what = "its items are " + strings.Join(states, ", ")
		}
		c.fail(codeQualRequirementUnqualified, indexedPath("requirements", i),
			fmt.Sprintf("requirement %s (%s) has no qualification item that passes on the current configuration: %s", id, strings.Join(req.VerificationMethods, ", "), what))
	}
}

// requirementsInScope are the requirements that an applicable condition or
// an item names.
// TRLC-LINKS: REQ-EMG-394
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *qualChecker) requirementsInScope() map[string]bool {
	out := map[string]bool{}
	for _, p := range c.q.Profiles {
		for _, cond := range p.Conditions {
			addApplicableRequirements(out, cond)
		}
	}
	for _, it := range c.q.Items {
		addRequirementIDs(out, it.Requirements)
	}
	return out
}

// addApplicableRequirements adds the requirements of an applicable
// condition to the set.
// TRLC-LINKS: REQ-EMG-394
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func addApplicableRequirements(set map[string]bool, cond model.Condition) {
	if cond.Applicable() {
		addRequirementIDs(set, cond.Requirements)
	}
}

// addRequirementIDs adds the trimmed IDs to the set.
// TRLC-LINKS: REQ-EMG-394
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func addRequirementIDs(set map[string]bool, ids []string) {
	for _, id := range ids {
		set[strings.TrimSpace(id)] = true
	}
}

// needsQualification reports whether a requirement is verified by test or
// analysis.
// TRLC-LINKS: REQ-EMG-394
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func needsQualification(req model.Requirement) bool {
	for _, m := range req.VerificationMethods {
		if m == "test" || m == "analysis" {
			return true
		}
	}
	return false
}

// itemStates are the items that name a requirement with their state on the
// current configuration (QI-X planned), and whether the requirement is
// settled: an item passes, or is suspect (reported by item_suspect).
// TRLC-LINKS: REQ-EMG-394
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *qualChecker) itemStates(req string) ([]string, bool) {
	var states []string
	for _, r := range c.matrix.Rows {
		if !contains(r.Requirements, req) {
			continue
		}
		if model.IsPass(r.State) || r.State == model.QualSuspect {
			return nil, true
		}
		states = append(states, r.Item+" "+r.State)
	}
	sort.Strings(states)
	return states, false
}

// contains reports whether the list holds the value.
// TRLC-LINKS: REQ-EMG-394
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func contains(list []string, value string) bool {
	for _, x := range list {
		if x == value {
			return true
		}
	}
	return false
}

// checkUncovered reports each applicable condition that no item names, and
// each condition tailored out (applicable: false) without a reason
// (qualification.condition_uncovered): cover it with an item, or tailor it
// out with a reason.
// TRLC-LINKS: REQ-EMG-395
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *qualChecker) checkUncovered() {
	covered := map[string]bool{}
	for _, r := range c.matrix.Rows {
		covered[r.Condition] = true
	}
	for i, p := range c.q.Profiles {
		c.checkProfileCovered(indexedPath("qualification.profiles", i), p, covered)
	}
}

// checkProfileCovered checks the conditions of one profile.
// TRLC-LINKS: REQ-EMG-395
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *qualChecker) checkProfileCovered(at string, p model.EnvironmentProfile, covered map[string]bool) {
	for j, cond := range p.Conditions {
		key, path := profileConditionKey(p, cond), indexedPath(at+".conditions", j)
		switch {
		case !cond.Applicable() && strings.TrimSpace(cond.Reason) == "":
			c.fail(codeQualConditionUncovered, path+".reason", fmt.Sprintf("condition %s is tailored out (applicable: false) without a reason", key))
		case cond.Applicable() && !covered[key]:
			c.fail(codeQualConditionUncovered, path, fmt.Sprintf("condition %s is neither covered by a qualification item nor tailored out", key))
		}
	}
}
