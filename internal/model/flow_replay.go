// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

// The replay of the machines along one path of a flow (ADR-EMG-336). A flow
// step raises events (FlowStep.Raises); a machine transition is triggered by
// an event (MachineTransition.On). Replaying a path starts every machine at
// its initial state and, step by step and event by event, takes the
// transition from the current state of each machine that the event
// triggers. Guards are not evaluated: the guard of a transition taken is
// given as unevaluated. The replay reads the model only and is
// deterministic: the machines in model order, the events of a step in the
// order the step raises them, the first transition in model order when
// several match.

import (
	"fmt"
	"strings"
)

// The kinds of a replay finding.
const (
	// ReplayEventUnhandled: no transition of any machine is triggered by
	// the event, so no machine moves.
	ReplayEventUnhandled = "event_unhandled"
	// ReplayEventIgnored: the machine has transitions on the event, but none
	// from its current state, so it stays in that state.
	ReplayEventIgnored = "event_ignored"
	// ReplayTransitionAmbiguous: several transitions from the current state
	// of the machine are triggered by the event; their guards are not
	// evaluated, so the first in model order is taken.
	ReplayTransitionAmbiguous = "transition_ambiguous"
)

// FlowReplay is the replay of the machines of a model along one path of a
// flow: the path, the state of each machine before the first step, and
// each step with what it raised and what moved.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
// TRLC-LINKS: REQ-EMG-372
type FlowReplay struct {
	Flow    string           `json:"flow"`
	Path    []string         `json:"path"`
	Initial []MachineAt      `json:"initial"`
	Steps   []FlowReplayStep `json:"steps"`
}

// MachineAt is a machine in one of its states.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
// TRLC-LINKS: REQ-EMG-372
type MachineAt struct {
	Machine string `json:"machine"`
	State   string `json:"state"`
}

// FlowReplayStep is one step of a replayed path: the events it raises, the
// state of every machine before and after it (model order), the
// transitions it took and the findings of its events.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
// TRLC-LINKS: REQ-EMG-372
type FlowReplayStep struct {
	Step     string          `json:"step"`
	Raises   []string        `json:"raises,omitempty"`
	Before   []MachineAt     `json:"before"`
	After    []MachineAt     `json:"after"`
	Moves    []MachineMove   `json:"moves,omitempty"`
	Findings []ReplayFinding `json:"findings,omitempty"`
}

// MachineMove is a transition a raised event took: the event, the machine,
// the transition and the states it left and entered. UnevaluatedGuard is
// the guard of the transition, which the replay does not evaluate, or "".
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
// TRLC-LINKS: REQ-EMG-372
type MachineMove struct {
	Event            string `json:"event"`
	Machine          string `json:"machine"`
	Transition       string `json:"transition"`
	From             string `json:"from"`
	To               string `json:"to"`
	UnevaluatedGuard string `json:"unevaluatedGuard,omitempty"`
}

// ReplayFinding is what a raised event did not do: its kind (ReplayEvent*,
// ReplayTransitionAmbiguous), the step and event, the machine and its state
// ("" for an event no machine handles) and a message.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
// TRLC-LINKS: REQ-EMG-372
type ReplayFinding struct {
	Kind    string `json:"kind"`
	Step    string `json:"step"`
	Event   string `json:"event"`
	Machine string `json:"machine,omitempty"`
	State   string `json:"state,omitempty"`
	Message string `json:"message"`
}

// ReplayFlow replays the machines of the model along a path of the flow
// flowID: path is the step IDs in the order they happen, the first an entry
// of the flow when it has entries and each next one a way out (next) or an
// onError step of the one before. Every machine starts at its initial
// state; each event a step raises takes, in every machine, the transition
// from its current state whose on is the event. An unknown flow, an empty
// path, an unknown step and a step that does not follow the one before are
// errors. The model is read only.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
// TRLC-LINKS: REQ-EMG-372
func (a AuthoredArchitecture) ReplayFlow(flowID string, path []string) (FlowReplay, error) {
	flow, ok := a.flowByID(flowID)
	if !ok {
		return FlowReplay{}, fmt.Errorf("flow %q is not in the model", strings.TrimSpace(flowID))
	}
	steps, err := pathSteps(flow, path)
	if err != nil {
		return FlowReplay{}, err
	}
	r := newMachineReplay(a.Machines)
	out := FlowReplay{Flow: strings.TrimSpace(flow.ID), Path: trimmedAll(path), Initial: r.snapshot()}
	for _, s := range steps {
		out.Steps = append(out.Steps, r.step(s))
	}
	return out, nil
}

// flowByID is the flow with the trimmed ID.
// TRLC-LINKS: REQ-EMG-372
func (a AuthoredArchitecture) flowByID(id string) (Flow, bool) {
	id = strings.TrimSpace(id)
	for _, f := range a.Flows {
		if strings.TrimSpace(f.ID) == id {
			return f, true
		}
	}
	return Flow{}, false
}

// pathSteps is the steps of the path, checked: not empty, every step of the
// flow, the first an entry when the flow has entries and each next one a
// way out or an onError step of the one before.
// TRLC-LINKS: REQ-EMG-372
func pathSteps(f Flow, path []string) ([]FlowStep, error) {
	if len(path) == 0 {
		return nil, fmt.Errorf("the path through flow %q has no step", f.ID)
	}
	byID := stepsByID(f)
	out := make([]FlowStep, 0, len(path))
	for i, id := range path {
		s, ok := byID[strings.TrimSpace(id)]
		if !ok {
			return nil, fmt.Errorf("step %q is not a step of flow %q", strings.TrimSpace(id), f.ID)
		}
		err := entryProblem(f, s)
		if i > 0 {
			err = followProblem(f, out[i-1], s)
		}
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}

// entryProblem is why step s cannot start a path through the flow, or nil:
// a flow with entries starts at one of them.
// TRLC-LINKS: REQ-EMG-372
func entryProblem(f Flow, s FlowStep) error {
	if id := strings.TrimSpace(s.ID); len(f.Entry) > 0 && !containsTrimmed(f.Entry, id) {
		return fmt.Errorf("step %q is not an entry of flow %q", id, f.ID)
	}
	return nil
}

// followProblem is why step s cannot follow step prev on a path, or nil: it
// follows as a way out or an onError step of prev.
// TRLC-LINKS: REQ-EMG-372
func followProblem(f Flow, prev, s FlowStep) error {
	id := strings.TrimSpace(s.ID)
	if containsTrimmed(prev.Next.Steps(), id) || containsTrimmed(prev.OnError, id) {
		return nil
	}
	return fmt.Errorf("step %q does not follow step %q in flow %q: it is no way out and no onError step of it", id, strings.TrimSpace(prev.ID), f.ID)
}

// stepsByID indexes the steps of a flow by their trimmed ID; the first of
// two steps with one ID wins.
// TRLC-LINKS: REQ-EMG-372
func stepsByID(f Flow) map[string]FlowStep {
	out := make(map[string]FlowStep, len(f.Steps))
	for _, s := range f.Steps {
		id := strings.TrimSpace(s.ID)
		if _, seen := out[id]; id != "" && !seen {
			out[id] = s
		}
	}
	return out
}

// containsTrimmed reports whether a trimmed value of list is id.
// TRLC-LINKS: REQ-EMG-372
func containsTrimmed(list []string, id string) bool {
	for _, v := range list {
		if strings.TrimSpace(v) == id {
			return true
		}
	}
	return false
}

// trimmedOrNil is the values trimmed, or nil when there are none.
// TRLC-LINKS: REQ-EMG-372
func trimmedOrNil(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	return trimmedAll(values)
}

// machineReplay is the machines of a replay with the current state of each.
type machineReplay struct {
	machines []Machine
	current  []string
	handled  map[string]bool
}

// newMachineReplay starts every machine at its initial state and records
// the events any transition is triggered by.
// TRLC-LINKS: REQ-EMG-372
func newMachineReplay(machines []Machine) *machineReplay {
	r := &machineReplay{machines: machines, current: make([]string, len(machines)), handled: map[string]bool{}}
	for i, m := range machines {
		r.current[i] = strings.TrimSpace(m.Initial)
		r.addHandled(m)
	}
	return r
}

// addHandled records the events the transitions of a machine are
// triggered by.
// TRLC-LINKS: REQ-EMG-372
func (r *machineReplay) addHandled(m Machine) {
	for _, t := range m.Transitions {
		if on := strings.TrimSpace(t.On); on != "" {
			r.handled[on] = true
		}
	}
}

// snapshot is every machine in its current state, in model order.
// TRLC-LINKS: REQ-EMG-372
func (r *machineReplay) snapshot() []MachineAt {
	out := make([]MachineAt, 0, len(r.machines))
	for i, m := range r.machines {
		out = append(out, MachineAt{Machine: strings.TrimSpace(m.ID), State: r.current[i]})
	}
	return out
}

// step replays the events one step raises, in their order.
// TRLC-LINKS: REQ-EMG-372
func (r *machineReplay) step(s FlowStep) FlowReplayStep {
	out := FlowReplayStep{Step: strings.TrimSpace(s.ID), Raises: trimmedOrNil(s.Raises), Before: r.snapshot()}
	for _, event := range out.Raises {
		r.raise(&out, event)
	}
	out.After = r.snapshot()
	return out
}

// raise moves every machine that has a transition from its current state on
// the event, and records a finding for an event no machine handles and for
// each machine that handles it in another state only.
// TRLC-LINKS: REQ-EMG-372
func (r *machineReplay) raise(out *FlowReplayStep, event string) {
	if !r.handled[event] {
		out.Findings = append(out.Findings, ReplayFinding{Kind: ReplayEventUnhandled, Step: out.Step, Event: event,
			Message: fmt.Sprintf("step %q raises %q, which triggers no transition of any machine", out.Step, event)})
		return
	}
	for i := range r.machines {
		r.raiseIn(out, i, event)
	}
}

// raiseIn takes, in machine i, the first transition from its current state
// on the event; a machine with no transition on the event does not take
// part.
// TRLC-LINKS: REQ-EMG-372
func (r *machineReplay) raiseIn(out *FlowReplayStep, i int, event string) {
	m, from := r.machines[i], r.current[i]
	id := strings.TrimSpace(m.ID)
	matches, listens := transitionsOn(m, from, event)
	if len(matches) == 0 {
		if listens {
			out.Findings = append(out.Findings, ReplayFinding{Kind: ReplayEventIgnored, Step: out.Step, Event: event, Machine: id, State: from,
				Message: fmt.Sprintf("machine %q has no transition from state %q on %q, so it stays in %q", id, from, event, from)})
		}
		return
	}
	if len(matches) > 1 {
		out.Findings = append(out.Findings, ReplayFinding{Kind: ReplayTransitionAmbiguous, Step: out.Step, Event: event, Machine: id, State: from,
			Message: fmt.Sprintf("machine %q has %d transitions from state %q on %q; guards are not evaluated, so the first, %q, is taken", id, len(matches), from, event, strings.TrimSpace(matches[0].ID))})
	}
	t := matches[0]
	r.current[i] = strings.TrimSpace(t.To)
	out.Moves = append(out.Moves, MachineMove{Event: event, Machine: id, Transition: strings.TrimSpace(t.ID), From: from,
		To: r.current[i], UnevaluatedGuard: strings.TrimSpace(t.Guard)})
}

// transitionsOn is the transitions of the machine from the state on the
// event, in model order, and whether any transition of it is on the event.
// TRLC-LINKS: REQ-EMG-372
func transitionsOn(m Machine, from, event string) ([]MachineTransition, bool) {
	var out []MachineTransition
	listens := false
	for _, t := range m.Transitions {
		if strings.TrimSpace(t.On) != event {
			continue
		}
		listens = true
		if strings.TrimSpace(t.From) == from {
			out = append(out, t)
		}
	}
	return out, listens
}
