// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

import (
	"fmt"
	"strings"
)

// FlowChoiceOtherwise chooses the otherwise way of a fork in Flow.PathOf.
const FlowChoiceOtherwise = "otherwise"

// PathOf is the path through the flow that the ways chosen at its forks
// give, the step IDs in order, for ReplayFlow (ADR-EMG-336). It starts at
// start, or at the one entry of the flow when start is "", and follows each
// step by its one way out; at a step with several ways out, and at any step
// whose way the caller chooses, by the way choices names for the step ID:
// the step a way leads to, the when of a way (compared trimmed and without
// case), FlowChoiceOtherwise for the otherwise way, or an onError step. The
// path ends at a step without a way out. A start that is no entry, a flow
// with several entries and no start, an unknown step, a fork without a
// choice, a choice that names no way of its step, a choice for a step the
// flow does not have and a path that comes back to a step (give a loop as
// step IDs to ReplayFlow) are errors.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
// TRLC-LINKS: REQ-EMG-373
func (f Flow) PathOf(start string, choices map[string]string) ([]string, error) {
	byID := stepsByID(f)
	chosen, err := trimmedChoices(f, byID, choices)
	if err != nil {
		return nil, err
	}
	id, err := pathStart(f, start)
	if err != nil {
		return nil, err
	}
	var path []string
	seen := map[string]bool{}
	for id != "" {
		s, ok := byID[id]
		if !ok {
			return nil, fmt.Errorf("step %q is not a step of flow %q", id, f.ID)
		}
		if seen[id] {
			return nil, fmt.Errorf("the path through flow %q comes back to step %q; give a path with a loop as step IDs", f.ID, id)
		}
		seen[id] = true
		path = append(path, id)
		if id, err = nextOnPath(f, s, chosen); err != nil {
			return nil, err
		}
	}
	return path, nil
}

// trimmedChoices is the choices with trimmed step IDs and ways, the first
// in sorted order of two keys that trim to one ID; a choice for a step the
// flow does not have is an error.
// TRLC-LINKS: REQ-EMG-373
func trimmedChoices(f Flow, byID map[string]FlowStep, choices map[string]string) (map[string]string, error) {
	out := make(map[string]string, len(choices))
	for _, k := range sortedKeys(choices) {
		id := strings.TrimSpace(k)
		if _, ok := byID[id]; !ok {
			return nil, fmt.Errorf("a way is chosen for step %q, which is not a step of flow %q", id, f.ID)
		}
		if _, dup := out[id]; !dup {
			out[id] = strings.TrimSpace(choices[k])
		}
	}
	return out, nil
}

// pathStart is the first step of the path: start, which has to be an entry
// of a flow with entries, or the one entry of the flow.
// TRLC-LINKS: REQ-EMG-373
func pathStart(f Flow, start string) (string, error) {
	start = strings.TrimSpace(start)
	switch {
	case start != "" && len(f.Entry) > 0 && !containsTrimmed(f.Entry, start):
		return "", fmt.Errorf("step %q is not an entry of flow %q", start, f.ID)
	case start != "":
		return start, nil
	case len(f.Entry) == 1:
		return strings.TrimSpace(f.Entry[0]), nil
	}
	return "", fmt.Errorf("flow %q has %d entries; name the step the path starts at", f.ID, len(f.Entry))
}

// nextOnPath is the step after s on the path, or "" at a step without a way
// out: the chosen way, else the one way out.
// TRLC-LINKS: REQ-EMG-373
func nextOnPath(f Flow, s FlowStep, choices map[string]string) (string, error) {
	id := strings.TrimSpace(s.ID)
	if choice, ok := choices[id]; ok {
		if to := wayOf(s, choice); to != "" {
			return to, nil
		}
		return "", fmt.Errorf("the way %q chosen at step %q of flow %q is no way out and no onError step of it", choice, id, f.ID)
	}
	switch len(s.Next) {
	case 0:
		return "", nil
	case 1:
		return strings.TrimSpace(s.Next[0].To), nil
	}
	return "", fmt.Errorf("step %q of flow %q has %d ways out; choose one of %s", id, f.ID, len(s.Next), strings.Join(trimmedAll(s.Next.Steps()), ", "))
}

// wayOf is the step the choice leads to from s: a way out to it, the way
// out whose when it is, the otherwise way for FlowChoiceOtherwise, or an
// onError step; "" when it names none.
// TRLC-LINKS: REQ-EMG-373
func wayOf(s FlowStep, choice string) string {
	for _, w := range s.Next {
		if strings.TrimSpace(w.To) == choice {
			return choice
		}
	}
	for _, w := range s.Next {
		if c := w.Condition(); (c != "" && strings.EqualFold(c, choice)) || (w.Otherwise && choice == FlowChoiceOtherwise) {
			return strings.TrimSpace(w.To)
		}
	}
	if containsTrimmed(s.OnError, choice) {
		return choice
	}
	return ""
}

// FlowPath is Flow.PathOf of the flow with the trimmed ID flowID; an
// unknown flow is an error.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
// TRLC-LINKS: REQ-EMG-373
func (a AuthoredArchitecture) FlowPath(flowID, start string, choices map[string]string) ([]string, error) {
	f, ok := a.flowByID(flowID)
	if !ok {
		return nil, fmt.Errorf("flow %q is not in the model", strings.TrimSpace(flowID))
	}
	return f.PathOf(start, choices)
}
