// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

import (
	"reflect"
	"strings"
	"testing"
)

// replayArchitecture is a temperature logger: an alarm machine, a log
// machine with two transitions on one event from one state, and a flow
// whose steps raise the events, one of which no machine handles.
func replayArchitecture() AuthoredArchitecture {
	return AuthoredArchitecture{
		Machines: []Machine{
			{ID: "SM-ALARM", Initial: "STATE-IDLE", Transitions: []MachineTransition{
				{ID: "TR-ALARM-RAISE", From: "STATE-IDLE", To: "STATE-ALARM", On: "EVT-TEMP-HIGH", Guard: "temperature >= threshold"},
				{ID: "TR-ALARM-ACK", From: "STATE-ALARM", To: "STATE-ACKED", On: "EVT-ALARM-ACK"},
				{ID: "TR-ALARM-CLEAR", From: "STATE-ACKED", To: "STATE-IDLE", On: "EVT-TEMP-NORMAL"},
			}},
			{ID: "SM-LOG", Initial: "STATE-LOGGING", Transitions: []MachineTransition{
				{ID: "TR-LOG-HIGH-KEEP", From: "STATE-LOGGING", To: "STATE-LOGGING", On: "EVT-TEMP-HIGH"},
				{ID: "TR-LOG-HIGH-FULL", From: "STATE-LOGGING", To: "STATE-FULL", On: "EVT-TEMP-HIGH"},
			}},
		},
		Flows: []Flow{{ID: "FLOW-SAMPLE", Entry: []string{"sample"}, Exits: []string{"done"}, Steps: []FlowStep{
			{ID: "sample", Raises: []string{"EVT-SAMPLE-TAKEN"}, Next: FlowNext{{To: "alarm", When: "too hot"}, {To: "done", Otherwise: true}}},
			{ID: "alarm", Raises: []string{" EVT-TEMP-HIGH "}, Next: NextSteps("ack"), OnError: []string{"fault"}},
			{ID: "ack", Raises: []string{"EVT-ALARM-ACK", "EVT-ALARM-ACK"}, Next: NextSteps("done")},
			{ID: "fault", Raises: []string{"EVT-TEMP-NORMAL"}},
			{ID: "done"},
		}}},
	}
}

// at is the machines SM-ALARM and SM-LOG in the states given.
func at(alarm, log string) []MachineAt {
	return []MachineAt{{Machine: "SM-ALARM", State: alarm}, {Machine: "SM-LOG", State: log}}
}

// Replaying sample, alarm, ack and done starts both machines at their
// initial states; the sample event moves no machine (event_unhandled), the
// high temperature raises the alarm with its guard unevaluated and takes
// the first of the two log transitions (transition_ambiguous), the first
// acknowledgement moves the alarm, the second finds it acknowledged
// (event_ignored), and done raises nothing.
// TRLC-LINKS: REQ-EMG-372
func TestReplayFlowMovesTheMachinesStepByStep(t *testing.T) {
	got, err := replayArchitecture().ReplayFlow("FLOW-SAMPLE", []string{"sample", "alarm", "ack", "done"})
	if err != nil {
		t.Fatal(err)
	}
	want := FlowReplay{Flow: "FLOW-SAMPLE", Path: []string{"sample", "alarm", "ack", "done"}, Initial: at("STATE-IDLE", "STATE-LOGGING"), Steps: []FlowReplayStep{
		{Step: "sample", Raises: []string{"EVT-SAMPLE-TAKEN"}, Before: at("STATE-IDLE", "STATE-LOGGING"), After: at("STATE-IDLE", "STATE-LOGGING"),
			Findings: []ReplayFinding{{Kind: "event_unhandled", Step: "sample", Event: "EVT-SAMPLE-TAKEN",
				Message: `step "sample" raises "EVT-SAMPLE-TAKEN", which triggers no transition of any machine`}}},
		{Step: "alarm", Raises: []string{"EVT-TEMP-HIGH"}, Before: at("STATE-IDLE", "STATE-LOGGING"), After: at("STATE-ALARM", "STATE-LOGGING"),
			Moves: []MachineMove{
				{Event: "EVT-TEMP-HIGH", Machine: "SM-ALARM", Transition: "TR-ALARM-RAISE", From: "STATE-IDLE", To: "STATE-ALARM", UnevaluatedGuard: "temperature >= threshold"},
				{Event: "EVT-TEMP-HIGH", Machine: "SM-LOG", Transition: "TR-LOG-HIGH-KEEP", From: "STATE-LOGGING", To: "STATE-LOGGING"},
			},
			Findings: []ReplayFinding{{Kind: "transition_ambiguous", Step: "alarm", Event: "EVT-TEMP-HIGH", Machine: "SM-LOG", State: "STATE-LOGGING",
				Message: `machine "SM-LOG" has 2 transitions from state "STATE-LOGGING" on "EVT-TEMP-HIGH"; guards are not evaluated, so the first, "TR-LOG-HIGH-KEEP", is taken`}}},
		{Step: "ack", Raises: []string{"EVT-ALARM-ACK", "EVT-ALARM-ACK"}, Before: at("STATE-ALARM", "STATE-LOGGING"), After: at("STATE-ACKED", "STATE-LOGGING"),
			Moves: []MachineMove{{Event: "EVT-ALARM-ACK", Machine: "SM-ALARM", Transition: "TR-ALARM-ACK", From: "STATE-ALARM", To: "STATE-ACKED"}},
			Findings: []ReplayFinding{{Kind: "event_ignored", Step: "ack", Event: "EVT-ALARM-ACK", Machine: "SM-ALARM", State: "STATE-ACKED",
				Message: `machine "SM-ALARM" has no transition from state "STATE-ACKED" on "EVT-ALARM-ACK", so it stays in "STATE-ACKED"`}}},
		{Step: "done", Before: at("STATE-ACKED", "STATE-LOGGING"), After: at("STATE-ACKED", "STATE-LOGGING")},
	}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ReplayFlow =\n%+v\nwant\n%+v", got, want)
	}
}

// An onError step follows the step it handles; the replay leaves the
// model as it was.
// TRLC-LINKS: REQ-EMG-372
func TestReplayFlowFollowsAnErrorStepAndWritesNothing(t *testing.T) {
	a := replayArchitecture()
	got, err := a.ReplayFlow("FLOW-SAMPLE", []string{"sample", "alarm", "fault"})
	if err != nil {
		t.Fatal(err)
	}
	want := FlowReplayStep{Step: "fault", Raises: []string{"EVT-TEMP-NORMAL"}, Before: at("STATE-ALARM", "STATE-LOGGING"), After: at("STATE-ALARM", "STATE-LOGGING"),
		Findings: []ReplayFinding{{Kind: "event_ignored", Step: "fault", Event: "EVT-TEMP-NORMAL", Machine: "SM-ALARM", State: "STATE-ALARM",
			Message: `machine "SM-ALARM" has no transition from state "STATE-ALARM" on "EVT-TEMP-NORMAL", so it stays in "STATE-ALARM"`}}}
	if !reflect.DeepEqual(got.Steps[2], want) {
		t.Errorf("fault step = %+v\nwant %+v", got.Steps[2], want)
	}
	if !reflect.DeepEqual(a, replayArchitecture()) {
		t.Error("ReplayFlow changed the model")
	}
}

// An unknown flow, an empty path, an unknown step, a first step that is no
// entry and a step that does not follow the one before are errors that
// name them.
// TRLC-LINKS: REQ-EMG-372
func TestReplayFlowRefusesAPathTheFlowDoesNotHave(t *testing.T) {
	a := replayArchitecture()
	for _, c := range []struct {
		flow string
		path []string
		want string
	}{
		{"FLOW-GONE", []string{"sample"}, `flow "FLOW-GONE" is not in the model`},
		{"FLOW-SAMPLE", nil, `the path through flow "FLOW-SAMPLE" has no step`},
		{"FLOW-SAMPLE", []string{"sample", "gone"}, `step "gone" is not a step of flow "FLOW-SAMPLE"`},
		{"FLOW-SAMPLE", []string{"alarm", "ack"}, `step "alarm" is not an entry of flow "FLOW-SAMPLE"`},
		{"FLOW-SAMPLE", []string{"sample", "ack"}, `step "ack" does not follow step "sample" in flow "FLOW-SAMPLE"`},
	} {
		_, err := a.ReplayFlow(c.flow, c.path)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("ReplayFlow(%s, %v) error = %v, want %q", c.flow, c.path, err, c.want)
		}
	}
}

// The ways chosen at the forks give the path: a when, otherwise, the step a
// way leads to and an onError step; a step with one way out needs no
// choice.
// TRLC-LINKS: REQ-EMG-373
func TestFlowPathOfTheWaysChosenAtTheForks(t *testing.T) {
	f := replayArchitecture().Flows[0]
	for _, c := range []struct {
		choices FlowChoices
		want    []string
	}{
		{FlowChoices{Ways: map[string]string{"sample": "TOO HOT"}}, []string{"sample", "alarm", "ack", "done"}},
		{FlowChoices{Ways: map[string]string{"sample": "otherwise"}}, []string{"sample", "done"}},
		{FlowChoices{Ways: map[string]string{" sample ": "alarm", "alarm": "fault"}}, []string{"sample", "alarm", "fault"}},
		{FlowChoices{Start: "sample", Ways: map[string]string{"sample": "done"}}, []string{"sample", "done"}},
	} {
		got, err := f.PathOf(c.choices)
		if err != nil || !reflect.DeepEqual(got, c.want) {
			t.Errorf("PathOf(%+v) = %v, %v, want %v", c.choices, got, err, c.want)
		}
	}
}

// A fork without a choice, a choice that names no way, a choice for a step
// the flow does not have, a start that is no entry, several entries without
// a start and a path that comes back to a step are errors.
// TRLC-LINKS: REQ-EMG-373
func TestFlowPathRefusesAnOpenOrUnknownChoice(t *testing.T) {
	f := replayArchitecture().Flows[0]
	loop := Flow{ID: "FLOW-LOOP", Entry: []string{"a"}, Steps: []FlowStep{{ID: "a", Next: NextSteps("b")}, {ID: "b", Next: NextSteps("a")}}}
	twoEntries := Flow{ID: "FLOW-TWO", Entry: []string{"a", "b"}, Steps: []FlowStep{{ID: "a"}, {ID: "b"}}}
	for _, c := range []struct {
		flow    Flow
		choices FlowChoices
		want    string
	}{
		{f, FlowChoices{}, `step "sample" of flow "FLOW-SAMPLE" has 2 ways out; choose one of alarm, done`},
		{f, FlowChoices{Ways: map[string]string{"sample": "too cold"}}, `the way "too cold" chosen at step "sample" of flow "FLOW-SAMPLE" is no way out and no onError step of it`},
		{f, FlowChoices{Ways: map[string]string{"sample": "too hot", "gone": "x"}}, `a way is chosen for step "gone", which is not a step of flow "FLOW-SAMPLE"`},
		{f, FlowChoices{Start: "alarm"}, `step "alarm" is not an entry of flow "FLOW-SAMPLE"`},
		{twoEntries, FlowChoices{}, `flow "FLOW-TWO" has 2 entries; name the step the path starts at`},
		{loop, FlowChoices{}, `the path through flow "FLOW-LOOP" comes back to step "a"`},
	} {
		got, err := c.flow.PathOf(c.choices)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("PathOf(%+v) = %v, %v, want the error %q", c.choices, got, err, c.want)
		}
	}
}
