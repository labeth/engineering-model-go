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

// The facade gives the path of the ways chosen at the forks and replays the
// machines along it: the LED machine moves at the led step, with its guard
// unevaluated, and the console line moves no machine.
// TRLC-LINKS: REQ-EMG-372, REQ-EMG-373
func TestReplayFlowAndFlowPathOfTheFacade(t *testing.T) {
	b := replayBundle()
	path, err := engmodel.FlowPath(b, "FLOW-CONSOLE", "", map[string]string{"line": "led on or led off"})
	if err != nil || !reflect.DeepEqual(path, []string{"line", "led", "reply"}) {
		t.Fatalf("FlowPath = %v, %v", path, err)
	}
	if other, err := engmodel.FlowPath(b, "FLOW-CONSOLE", "", map[string]string{"line": engmodel.FlowChoiceOtherwise}); err != nil || !reflect.DeepEqual(other, []string{"line", "reply"}) {
		t.Errorf("FlowPath otherwise = %v, %v", other, err)
	}
	got, err := engmodel.ReplayFlow(b, "FLOW-CONSOLE", path)
	if err != nil {
		t.Fatal(err)
	}
	led := got.Steps[1]
	want := []engmodel.MachineMove{{Event: "EVT-LED-SWITCHED", Machine: "SM-LED", Transition: "TR-LED-ON", From: "STATE-OFF", To: "STATE-ON", UnevaluatedGuard: "command == on"}}
	if !reflect.DeepEqual(led.Moves, want) || !reflect.DeepEqual(led.After, []engmodel.MachineAt{{Machine: "SM-LED", State: "STATE-ON"}}) {
		t.Errorf("led step = %+v", led)
	}
	if f := got.Steps[0].Findings; len(f) != 1 || f[0].Kind != engmodel.ReplayEventUnhandled || f[0].Event != "EVT-CONSOLE-LINE" {
		t.Errorf("line step findings = %+v", f)
	}
	if _, err := engmodel.FlowPath(b, "FLOW-GONE", "", nil); err == nil || !strings.Contains(err.Error(), `flow "FLOW-GONE" is not in the model`) {
		t.Errorf("FlowPath of an unknown flow: %v", err)
	}
}
