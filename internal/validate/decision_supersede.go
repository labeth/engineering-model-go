// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

// The supersede chain of the decisions (ADR-EMG-298): a decision with status
// superseded names the decision that replaced it in supersededBy, and that
// decision lists it in supersedes, so the chain is data, not prose. Both
// codes are tier keyed (rowDecisionChain) and were in rollout
// (engineRollouts), because released models already hold superseded
// decisions whose successor only the text names: a warning in v0.20, at
// enforce-new in v0.21 and enforced since v0.22.

import (
	"fmt"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// The codes of the supersede chain.
const (
	codeSupersededByMissing = "decision.superseded_by_missing"
	codeSupersedeUnlinked   = "decision.supersede_unlinked"
)

// supersedeRemedies are the remedies of the supersede codes.
var supersedeRemedies = map[string]string{
	codeSupersededByMissing: "name the decision that replaced this one in supersededBy, and list this one in that decision's supersedes",
	codeSupersedeUnlinked:   "let supersededBy name a decision of this model whose supersedes lists this decision, or correct the ID",
}

// SupersedeDiagnostics reports the superseded decisions that name no
// successor (decision.superseded_by_missing) and a supersededBy that names no
// decision of the model or one that does not list the decision in its
// supersedes (decision.supersede_unlinked). A successor of a dependency
// (alias::DEC-) is judged in its own model.
// TRLC-LINKS: REQ-EMG-352
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func SupersedeDiagnostics(b model.Bundle) []Diagnostic {
	byID := map[string]model.Decision{}
	for _, d := range b.Decisions.Decisions {
		byID[strings.TrimSpace(d.ID)] = d
	}
	c := supersedeChecker{byID: byID}
	for i, d := range b.Decisions.Decisions {
		c.check(indexedPath("decisions", i), d)
	}
	for i := range c.diags {
		c.diags[i].Remedy = supersedeRemedies[c.diags[i].Code]
	}
	return c.diags
}

// supersedeChecker holds the decisions of a model by ID and the findings.
type supersedeChecker struct {
	diagSink
	byID map[string]model.Decision
}

// check judges the successor of one decision.
// TRLC-LINKS: REQ-EMG-352
func (s *supersedeChecker) check(path string, d model.Decision) {
	next := strings.TrimSpace(d.SupersededBy)
	switch {
	case next == "" && strings.TrimSpace(d.Status) == "superseded":
		s.fail(codeSupersededByMissing, path, fmt.Sprintf("decision %s is superseded but names no supersededBy", d.ID))
	case next == "", strings.Contains(next, "::"):
	default:
		successor, ok := s.byID[next]
		if !ok {
			s.fail(codeSupersedeUnlinked, path+".supersededBy", fmt.Sprintf("decision %s supersededBy %s names no decision of this model", d.ID, next))
		} else if !containsTrimmed(successor.Supersedes, strings.TrimSpace(d.ID)) {
			s.fail(codeSupersedeUnlinked, path+".supersededBy", fmt.Sprintf("decision %s supersededBy %s, whose supersedes does not list %s", d.ID, next, d.ID))
		}
	}
}

// SupersedeRemedy returns the remedy of a supersede code, or "".
// TRLC-LINKS: REQ-EMG-352
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func SupersedeRemedy(code string) string {
	return supersedeRemedies[code]
}
