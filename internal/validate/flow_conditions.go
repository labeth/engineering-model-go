// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

// The rules of the conditions on the ways out of a flow step (ADR-EMG-334).
// A way out is a next entry: a step ID, or {to, when} with the condition
// under which it is taken, or {to, otherwise: true}, the way taken when no
// other condition holds. The rules ask only for what makes a fork readable:
// a condition on the one way out says nothing
// (behavior.flow_condition_single_way), two ways with the same condition
// leave the fork undecided (behavior.flow_condition_duplicate), and a fork
// whose ways are partly conditioned leaves a reader guessing when the
// unconditioned way is taken (behavior.flow_condition_partial). Each fires
// only on a when or otherwise, so a model without conditions reports none.

import (
	"fmt"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// The codes of the flow condition rules.
const (
	codeFlowConditionSingleWay = "behavior.flow_condition_single_way"
	codeFlowConditionDuplicate = "behavior.flow_condition_duplicate"
	codeFlowConditionPartial   = "behavior.flow_condition_partial"
)

// flowConditionRemedies are the remedies of the flow condition codes.
var flowConditionRemedies = map[string]string{
	codeFlowConditionSingleWay: "write the next entry as the step ID: a step with one way out has no fork to label; or add the other ways out of the step with their conditions",
	codeFlowConditionDuplicate: "give each way out of the step its own condition in when, or merge the ways; mark at most one way otherwise: true",
	codeFlowConditionPartial:   "give every way out of the step a condition in when, and mark at most one of them otherwise: true instead, the way taken when no other condition holds",
}

// FlowConditionRemedy returns the remedy of a flow condition code
// (ADR-EMG-334), or "" for any other code.
// TRLC-LINKS: REQ-EMG-363
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func FlowConditionRemedy(code string) string {
	return flowConditionRemedies[code]
}

// flowConditionRuleDocs describe the flow condition codes for the
// generated reference.
var flowConditionRuleDocs = []RuleDoc{
	{Code: codeFlowConditionSingleWay, Severity: "warning, every tier", At: "`authoredArchitecture.flows[i].steps[j].next[k]`",
		Rule: "a `when` or `otherwise: true` on the one way out of a flow step: there is no fork whose ways the condition tells apart (ADR-EMG-334)"},
	{Code: codeFlowConditionDuplicate, Severity: "error, every tier", At: "`authoredArchitecture.flows[i].steps[j].next[k]`",
		Rule: "a way out of a flow step whose `when` an earlier way of the step states already (compared trimmed, without case and with runs of spaces as one), or a second way with `otherwise: true`: the fork does not say which way is taken (ADR-EMG-334)"},
	{Code: codeFlowConditionPartial, Severity: "warning, every tier", At: "`authoredArchitecture.flows[i].steps[j].next[k]`",
		Rule: "a way out without `when` or `otherwise: true`, at a flow step with several ways out of which another has a `when` or `otherwise: true`: a fork whose ways are partly conditioned is fine only when every way has a `when` and at most one is the `otherwise` way instead (ADR-EMG-334)"},
}

// flowConditionDiagnostics reports the conditions of the ways out of the
// steps of the local flows; a composed alias:: flow is checked in its own
// model.
// TRLC-LINKS: REQ-EMG-363
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func flowConditionDiagnostics(a model.AuthoredArchitecture) []Diagnostic {
	var diags []Diagnostic
	for i, f := range a.Flows {
		if strings.Contains(f.ID, "::") {
			continue
		}
		for j, s := range f.Steps {
			at := fmt.Sprintf("authoredArchitecture.flows[%d].steps[%d].next", i, j)
			diags = append(diags, stepConditionDiagnostics(at, strings.TrimSpace(f.ID), s)...)
		}
	}
	return diags
}

// stepConditionDiagnostics reports the conditions of the ways out of one
// step, at the path of its next list.
// TRLC-LINKS: REQ-EMG-363
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func stepConditionDiagnostics(at, flowID string, s model.FlowStep) []Diagnostic {
	name := fmt.Sprintf("flow %q step %q", flowID, strings.TrimSpace(s.ID))
	if len(s.Next) == 1 {
		if s.Next[0].Conditional() {
			return []Diagnostic{flowConditionDiagnostic(codeFlowConditionSingleWay, at+"[0]",
				fmt.Sprintf("%s has one way out, to %q, and states a condition for it", name, strings.TrimSpace(s.Next[0].To)))}
		}
		return nil
	}
	diags := duplicateConditionDiagnostics(at, name, s.Next)
	return append(diags, partialConditionDiagnostics(at, name, s.Next)...)
}

// duplicateConditionDiagnostics reports each way whose condition an earlier
// way of the step states, and each otherwise way after the first.
// TRLC-LINKS: REQ-EMG-363
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func duplicateConditionDiagnostics(at, name string, ways model.FlowNext) []Diagnostic {
	var diags []Diagnostic
	seen := map[string]bool{}
	for k, w := range ways {
		key := conditionKey(w)
		if key == "" {
			continue
		}
		if seen[key] {
			diags = append(diags, flowConditionDiagnostic(codeFlowConditionDuplicate, fmt.Sprintf("%s[%d]", at, k),
				fmt.Sprintf("%s has two ways out with the condition %s; the way to %q repeats it", name, conditionText(w), strings.TrimSpace(w.To))))
		}
		seen[key] = true
	}
	return diags
}

// conditionKey is the condition of a way as it is compared: the when
// lowercased with runs of spaces as one, a key of its own for the otherwise
// way, or "" for a way without either.
// TRLC-LINKS: REQ-EMG-363
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func conditionKey(w model.FlowWay) string {
	if c := w.Condition(); c != "" {
		return "when:" + strings.ToLower(strings.Join(strings.Fields(c), " "))
	}
	if w.Otherwise {
		return "otherwise"
	}
	return ""
}

// conditionText names the condition of a way in a message.
// TRLC-LINKS: REQ-EMG-363
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func conditionText(w model.FlowWay) string {
	if c := w.Condition(); c != "" {
		return fmt.Sprintf("when %q", c)
	}
	return "otherwise: true"
}

// partialConditionDiagnostics reports each way without a condition at a
// step where another way has one.
// TRLC-LINKS: REQ-EMG-363
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func partialConditionDiagnostics(at, name string, ways model.FlowNext) []Diagnostic {
	conditioned := conditionedWays(ways)
	if conditioned == 0 || conditioned == len(ways) {
		return nil
	}
	var diags []Diagnostic
	for k, w := range ways {
		if !w.Conditional() {
			diags = append(diags, flowConditionDiagnostic(codeFlowConditionPartial, fmt.Sprintf("%s[%d]", at, k),
				fmt.Sprintf("%s has %d ways out, %d with a condition; the way to %q has none", name, len(ways), conditioned, strings.TrimSpace(w.To))))
		}
	}
	return diags
}

// conditionedWays is the number of ways with a when or otherwise: true.
// TRLC-LINKS: REQ-EMG-363
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func conditionedWays(ways model.FlowNext) int {
	n := 0
	for _, w := range ways {
		if w.Conditional() {
			n++
		}
	}
	return n
}

// flowConditionDiagnostic is a finding of a flow condition rule with the
// severity and remedy of its code.
// TRLC-LINKS: REQ-EMG-363
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func flowConditionDiagnostic(code, path, message string) Diagnostic {
	severity := SeverityWarning
	if code == codeFlowConditionDuplicate {
		severity = SeverityError
	}
	return Diagnostic{Code: code, Severity: severity, Path: path, Message: message, Remedy: flowConditionRemedies[code]}
}
