// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

import (
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
)

// conditionFlow is a flow whose fork step has the ways out given and whose
// other steps lead to the end.
func conditionFlow(id string, ways model.FlowNext) model.Flow {
	return model.Flow{ID: id, Title: "Console", Kind: "control", Entry: []string{"fork"}, Exits: []string{"end"}, Steps: []model.FlowStep{
		{ID: "fork", Ref: "FU-A", Next: ways},
		{ID: "led", Ref: "FU-A", Next: model.NextSteps("end")},
		{ID: "button", Ref: "FU-A", Next: model.NextSteps("end")},
		{ID: "end", Ref: "FU-A"},
	}}
}

// flowConditionFindings are the findings of the three flow condition codes
// for a bundle of one flow with the ways out of its fork step.
func flowConditionFindings(ways model.FlowNext) []Diagnostic {
	b := behaviorTestBundle(nil, []model.Flow{conditionFlow("FLOW-A", ways)})
	var out []Diagnostic
	for _, d := range Bundle(b) {
		switch d.Code {
		case codeFlowConditionSingleWay, codeFlowConditionDuplicate, codeFlowConditionPartial:
			out = append(out, d)
		}
	}
	return out
}

// A condition on the one way out of a step is a warning at the way; two ways
// of a step with the same condition (compared without case and with runs of
// spaces as one), or two otherwise ways, are an error at the second; a way
// without a condition at a fork where another way has one is a warning at
// each such way; every way with a when, or all but one otherwise way, is no
// finding.
// TRLC-LINKS: REQ-EMG-363
func TestFlowConditionsAtAFork(t *testing.T) {
	at := "authoredArchitecture.flows[0].steps[0].next"
	led, button := model.FlowWay{To: "led", When: "led on or led off"}, model.FlowWay{To: "button", When: "button"}
	otherwise := model.FlowWay{To: "end", Otherwise: true}
	cases := []struct {
		name     string
		ways     model.FlowNext
		code     string
		severity Severity
		paths    []string
	}{
		{"one way with a condition", model.FlowNext{led}, "behavior.flow_condition_single_way", SeverityWarning, []string{at + "[0]"}},
		{"one otherwise way", model.FlowNext{otherwise}, "behavior.flow_condition_single_way", SeverityWarning, []string{at + "[0]"}},
		{"the same condition twice", model.FlowNext{led, {To: "button", When: " LED  on or led OFF "}}, "behavior.flow_condition_duplicate", SeverityError, []string{at + "[1]"}},
		{"two otherwise ways", model.FlowNext{led, otherwise, {To: "button", Otherwise: true}}, "behavior.flow_condition_duplicate", SeverityError, []string{at + "[2]"}},
		{"a fork partly conditioned", model.FlowNext{{To: "led"}, button, {To: "end"}}, "behavior.flow_condition_partial", SeverityWarning, []string{at + "[0]", at + "[2]"}},
		{"an otherwise way and a way without", model.FlowNext{{To: "led"}, otherwise}, "behavior.flow_condition_partial", SeverityWarning, []string{at + "[0]"}},
	}
	for _, c := range cases {
		checkConditionFindings(t, flowConditionFindings(c.ways), conditionWant{c.name, c.code, c.severity, c.paths})
	}
}

// conditionWant is the code and severity a case wants at each path.
type conditionWant struct {
	name     string
	code     string
	severity Severity
	paths    []string
}

// checkConditionFindings reports a finding count other than the paths
// wanted, and a finding without the code, severity, path or a remedy.
func checkConditionFindings(t *testing.T, got []Diagnostic, want conditionWant) {
	t.Helper()
	name := want.name
	if len(got) != len(want.paths) {
		t.Errorf("%s: want %d of %s, got %+v", name, len(want.paths), want.code, got)
		return
	}
	for i, d := range got {
		found := Diagnostic{Code: d.Code, Severity: d.Severity, Path: d.Path}
		if found != (Diagnostic{Code: want.code, Severity: want.severity, Path: want.paths[i]}) {
			t.Errorf("%s: want %s %s at %s, got %+v", name, want.severity, want.code, want.paths[i], d)
		}
		if d.Remedy == "" {
			t.Errorf("%s: want a remedy, got %+v", name, d)
		}
	}
}

// A fork whose ways all have a when, or all but one otherwise way, a fork
// without conditions, a step with one plain way and an imported alias::
// flow report none of the flow condition codes.
// TRLC-LINKS: REQ-EMG-363
func TestFlowConditionsOfAReadableForkAreNoFinding(t *testing.T) {
	led, button := model.FlowWay{To: "led", When: "led on or led off"}, model.FlowWay{To: "button", When: "button"}
	for name, ways := range map[string]model.FlowNext{
		"every way with a when":          {led, button},
		"the others and one otherwise":   {led, button, {To: "end", Otherwise: true}},
		"no condition":                   model.NextSteps("led", "button", "end"),
		"one way without a condition":    model.NextSteps("end"),
		"different conditions of a word": {led, {To: "button", When: "led on"}},
	} {
		if got := flowConditionFindings(ways); len(got) != 0 {
			t.Errorf("%s: want no finding, got %+v", name, got)
		}
	}
	b := behaviorTestBundle(nil, []model.Flow{conditionFlow("dep::FLOW-A", model.FlowNext{led})})
	for _, d := range flowConditionDiagnostics(b.Architecture.AuthoredArchitecture) {
		t.Errorf("an imported flow is reported: %+v", d)
	}
}
