// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package engmodel

// ReplayFlow replays the machines of the bundle along a path of the flow
// flowID, so a viewer can animate them while the flow plays (ADR-EMG-336):
// path is the step IDs in the order they happen (FlowPath gives the path
// of the ways chosen at the forks). Every machine starts at its initial
// state; each event a step raises (FlowStep.Raises) takes, in every
// machine, the transition from its current state whose on is the event.
// Each step of the answer gives the state of every machine before and
// after it and the transitions taken, with their guards unevaluated, and
// a finding for an event no machine handles (ReplayEventUnhandled), a
// machine that handles it in another state only (ReplayEventIgnored) and
// several transitions from one state on it, of which the first is taken
// (ReplayTransitionAmbiguous). An unknown flow, an empty path, an unknown
// step and a step that does not follow the one before are errors. The
// bundle is read only and not composed: pass a bundle enriched with its
// composition to replay the flows and machines of its dependencies.
// ENGMODEL-LINKS: FU-MODEL-LOADER, IF-GO-MODEL-LOADING, DO-MODEL-BUNDLE
// TRLC-LINKS: REQ-EMG-372
func ReplayFlow(bundle Bundle, flowID string, path []string) (FlowReplay, error) {
	return bundle.Architecture.AuthoredArchitecture.ReplayFlow(flowID, path)
}

// FlowPath is the path through the flow flowID that the ways chosen at its
// forks give, for ReplayFlow (ADR-EMG-336): from start, or the one entry
// of the flow when start is "", each step is followed by its one way out,
// or by the way choices names for the step ID (the step a way leads to,
// the when of a way, FlowChoiceOtherwise or an onError step), up to a step
// without a way out. An unknown flow or step, a fork without a choice, a
// choice that names no way and a path that comes back to a step are
// errors.
// ENGMODEL-LINKS: FU-MODEL-LOADER, IF-GO-MODEL-LOADING, DO-MODEL-BUNDLE
// TRLC-LINKS: REQ-EMG-373
func FlowPath(bundle Bundle, flowID, start string, choices map[string]string) ([]string, error) {
	return bundle.Architecture.AuthoredArchitecture.FlowPath(flowID, start, choices)
}
