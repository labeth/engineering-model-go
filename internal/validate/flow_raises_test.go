// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

import (
	"reflect"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
)

// raisesBundle is behaviorTestBundle (SM-RUN with TR-START on EVT-START and
// TR-TERM on EVT-TERM) with the behavior event EVT-LOGGED, which no
// transition has as on, the catalog event EVT-SAMPLE and one flow whose
// start step raises the events given.
func raisesBundle(raises ...string) model.Bundle {
	flow := model.Flow{ID: "FLOW-A", Title: "A", Kind: "control", Entry: []string{"start"}, Exits: []string{"end"}, Steps: []model.FlowStep{
		{ID: "start", Ref: "FU-A", Raises: raises, Next: model.NextSteps("end")},
		{ID: "end", Ref: "FU-A"},
	}}
	b := behaviorTestBundle(nil, []model.Flow{flow})
	a := &b.Architecture.AuthoredArchitecture
	a.Events = append(a.Events, model.Event{ID: "EVT-LOGGED", Name: "Logged", Requirements: []string{"REQ-A"}})
	b.Catalog.Catalog.Events = []model.CatalogEntry{{ID: "EVT-SAMPLE", Name: "a sample is taken"}}
	return b
}

// raisesFindings are the findings of the raises rules of raisesDiagnostics
// as "code severity path", in order, and whether each has a remedy.
func raisesFindings(b model.Bundle) ([]string, bool) {
	var out []string
	remedies := true
	for _, d := range raisesDiagnostics(b.Architecture.AuthoredArchitecture, b.Catalog.Catalog.Events) {
		out = append(out, d.Code+" "+string(d.Severity)+" "+d.Path)
		remedies = remedies && d.Remedy != ""
	}
	return out, remedies
}

// A raises entry that names no behavior or catalog event, a blank one
// included, is behavior.raises_unknown_event, an error; an alias::EVT the
// bundle does not have is left to the composition.
// TRLC-LINKS: REQ-EMG-369
func TestRaisesOfAnUnknownEventIsAnError(t *testing.T) {
	got, remedies := raisesFindings(raisesBundle("EVT-START", "EVT-TERM", "EVT-GONE", " ", "robot::EVT-REMOTE"))
	want := []string{
		"behavior.raises_unknown_event error authoredArchitecture.flows[0].steps[0].raises[2]",
		"behavior.raises_unknown_event error authoredArchitecture.flows[0].steps[0].raises[3]",
	}
	if !reflect.DeepEqual(got, want) || !remedies {
		t.Errorf("findings = %v (remedies %v)\nwant %v", got, remedies, want)
	}
}

// A raised behavior or catalog event that no machine transition has as on
// is behavior.raised_event_unhandled, a warning.
// TRLC-LINKS: REQ-EMG-370
func TestARaisedEventNoTransitionHandlesIsAWarning(t *testing.T) {
	got, remedies := raisesFindings(raisesBundle("EVT-START", "EVT-TERM", "EVT-LOGGED", "EVT-SAMPLE"))
	want := []string{
		"behavior.raised_event_unhandled warning authoredArchitecture.flows[0].steps[0].raises[2]",
		"behavior.raised_event_unhandled warning authoredArchitecture.flows[0].steps[0].raises[3]",
	}
	if !reflect.DeepEqual(got, want) || !remedies {
		t.Errorf("findings = %v (remedies %v)\nwant %v", got, remedies, want)
	}
}

// A behavior event that only a raises entry names is no
// behavior.event_unused; without the raises entry it is.
// TRLC-LINKS: REQ-EMG-370
func TestARaisedEventIsUsed(t *testing.T) {
	unusedLogged := func(b model.Bundle) int {
		n := 0
		for _, d := range codesOf(Bundle(b), "behavior.event_unused") {
			if strings.Contains(d.Message, `"EVT-LOGGED"`) {
				n++
			}
		}
		return n
	}
	if n := unusedLogged(raisesBundle("EVT-START", "EVT-TERM", "EVT-LOGGED")); n != 0 {
		t.Errorf("a raised event is unused %d times", n)
	}
	if n := unusedLogged(raisesBundle()); n != 1 {
		t.Errorf("without raises, EVT-LOGGED is unused %d times, want 1", n)
	}
}

// In a model with a raises entry, a transition of a local machine whose on
// event no flow step raises is behavior.transition_unreached, a warning at
// its on; a model without raises, a transition without on and an imported
// alias:: machine are not asked.
// TRLC-LINKS: REQ-EMG-371
func TestATransitionNoStepRaisesTheEventOfIsAWarning(t *testing.T) {
	b := raisesBundle("EVT-START")
	a := &b.Architecture.AuthoredArchitecture
	a.Machines[0].Transitions = append(a.Machines[0].Transitions, model.MachineTransition{ID: "TR-AUTO", From: "STATE-IDLE", To: "STATE-RUN", Guard: "flag"})
	a.Machines = append(a.Machines, model.Machine{ID: "robot::SM-REMOTE", Initial: "STATE-A",
		Transitions: []model.MachineTransition{{ID: "TR-REMOTE", From: "STATE-A", To: "STATE-B", On: "robot::EVT-REMOTE"}}})
	got, remedies := raisesFindings(b)
	want := []string{"behavior.transition_unreached warning authoredArchitecture.machines[0].transitions[1].on"}
	if !reflect.DeepEqual(got, want) || !remedies {
		t.Errorf("findings = %v (remedies %v)\nwant %v", got, remedies, want)
	}
	if got, _ := raisesFindings(raisesBundle()); len(got) != 0 {
		t.Errorf("a model without raises reports %v", got)
	}
	if got, _ := raisesFindings(raisesBundle("EVT-START", "EVT-TERM")); len(got) != 0 {
		t.Errorf("a model that raises every event reports %v", got)
	}
}

// A step of an imported alias:: flow is checked in its own model, and its
// raises reach the transitions of the local machines.
// TRLC-LINKS: REQ-EMG-369, REQ-EMG-371
func TestImportedFlowsRaiseButAreNotChecked(t *testing.T) {
	b := raisesBundle("EVT-START")
	a := &b.Architecture.AuthoredArchitecture
	a.Flows = append(a.Flows, model.Flow{ID: "robot::FLOW-R", Steps: []model.FlowStep{{ID: "r", Raises: []string{"EVT-TERM", "EVT-GONE"}}}})
	if got, _ := raisesFindings(b); len(got) != 0 {
		t.Errorf("findings = %v, want none", got)
	}
}

// Through Bundle the raises rules are at warn in v0.22: the unknown event
// is a warning with maturity warn, and an error when lifecycle.raise names
// the code.
// Mutation: dropping the behavior.raises_unknown_event row of
// engineRollouts fails this test.
// TRLC-LINKS: REQ-EMG-369
func TestRaisesRulesAreAtWarnThroughBundle(t *testing.T) {
	b := raisesBundle("EVT-START", "EVT-TERM", "EVT-GONE")
	found := codesOf(Bundle(b), "behavior.raises_unknown_event")
	if len(found) != 1 || found[0].Severity != SeverityWarning || found[0].Maturity != string(MaturityWarn) {
		t.Fatalf("findings = %+v, want one warning at warn", found)
	}
	b.Manifest.Lifecycle = &model.ManifestLifecycle{Tier: "poc", Bundles: []string{"foundation"}, Raise: []string{"behavior.raises_unknown_event"}}
	if raised := codesOf(Bundle(b), "behavior.raises_unknown_event"); len(raised) != 1 || raised[0].Severity != SeverityError {
		t.Errorf("raised findings = %+v, want one error", raised)
	}
}
