// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package engmodel_test

import (
	"reflect"
	"strings"
	"testing"

	engmodel "github.com/labeth/engineering-model-go"
)

// replayBundle is a bundle of a status LED machine and a console flow whose
// fork leads to the step that switches the LED or to the reply.
func replayBundle() engmodel.Bundle {
	var b engmodel.Bundle
	a := &b.Architecture.AuthoredArchitecture
	a.Machines = []engmodel.Machine{{ID: "SM-LED", Initial: "STATE-OFF", Transitions: []engmodel.MachineTransition{
		{ID: "TR-LED-ON", From: "STATE-OFF", To: "STATE-ON", On: "EVT-LED-SWITCHED", Guard: "command == on"},
	}}}
	a.Flows = []engmodel.Flow{{ID: "FLOW-CONSOLE", Entry: []string{"line"}, Steps: []engmodel.FlowStep{
		{ID: "line", Raises: []string{"EVT-CONSOLE-LINE"}, Next: engmodel.FlowNext{{To: "led", When: "led on or led off"}, {To: "reply", Otherwise: true}}},
		{ID: "led", Raises: []string{"EVT-LED-SWITCHED"}, Next: engmodel.NextSteps("reply")},
		{ID: "reply"},
	}}}
	return b
}

// The facade replays the machines along a path: the LED machine moves at
// the led step, with its guard unevaluated, and the console line moves no
// machine.
// TRLC-LINKS: REQ-EMG-372
func TestReplayFlowOfTheFacade(t *testing.T) {
	got, err := engmodel.ReplayFlow(replayBundle(), "FLOW-CONSOLE", []string{"line", "led", "reply"})
	if err != nil {
		t.Fatal(err)
	}
	want := []engmodel.FlowReplayStep{
		{Step: "line", Raises: []string{"EVT-CONSOLE-LINE"}, Before: []engmodel.MachineAt{{Machine: "SM-LED", State: "STATE-OFF"}}, After: []engmodel.MachineAt{{Machine: "SM-LED", State: "STATE-OFF"}},
			Findings: []engmodel.ReplayFinding{{Kind: engmodel.ReplayEventUnhandled, Step: "line", Event: "EVT-CONSOLE-LINE",
				Message: `step "line" raises "EVT-CONSOLE-LINE", which triggers no transition of any machine`}}},
		{Step: "led", Raises: []string{"EVT-LED-SWITCHED"}, Before: []engmodel.MachineAt{{Machine: "SM-LED", State: "STATE-OFF"}}, After: []engmodel.MachineAt{{Machine: "SM-LED", State: "STATE-ON"}},
			Moves: []engmodel.MachineMove{{Event: "EVT-LED-SWITCHED", Machine: "SM-LED", Transition: "TR-LED-ON", From: "STATE-OFF", To: "STATE-ON", UnevaluatedGuard: "command == on"}}},
		{Step: "reply", Before: []engmodel.MachineAt{{Machine: "SM-LED", State: "STATE-ON"}}, After: []engmodel.MachineAt{{Machine: "SM-LED", State: "STATE-ON"}}},
	}
	if !reflect.DeepEqual(got.Steps, want) {
		t.Errorf("steps = %+v\nwant %+v", got.Steps, want)
	}
}

// The facade gives the path of the ways chosen at the forks, by the when of
// a way or by otherwise, and an unknown flow is an error.
// TRLC-LINKS: REQ-EMG-373
func TestFlowPathOfTheFacade(t *testing.T) {
	b := replayBundle()
	for choice, want := range map[string][]string{"led on or led off": {"line", "led", "reply"}, engmodel.FlowChoiceOtherwise: {"line", "reply"}} {
		got, err := engmodel.FlowPath(b, "FLOW-CONSOLE", engmodel.FlowChoices{Ways: map[string]string{"line": choice}})
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("FlowPath(%q) = %v, %v, want %v", choice, got, err, want)
		}
	}
	if _, err := engmodel.FlowPath(b, "FLOW-GONE", engmodel.FlowChoices{}); err == nil || !strings.Contains(err.Error(), `flow "FLOW-GONE" is not in the model`) {
		t.Errorf("FlowPath of an unknown flow: %v", err)
	}
}
