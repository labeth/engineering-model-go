// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

// The rules of the events a flow step raises (ADR-EMG-336). A step's raises
// names the events (EVT-*) that happen with it; a machine transition's on
// names the event that triggers it. The rules tie the two together so the
// machines can be replayed along a flow: a raises entry that names no
// behavior or catalog event (behavior.raises_unknown_event), a raised event
// that triggers no transition (behavior.raised_event_unhandled), and, in a
// model that writes raises, a transition on an event no step raises
// (behavior.transition_unreached). Each fires only on a raises entry, so a
// model without raises reports none.

import (
	"fmt"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// The codes of the raises rules.
const (
	codeRaisesUnknownEvent   = "behavior.raises_unknown_event"
	codeRaisedEventUnhandled = "behavior.raised_event_unhandled"
	codeTransitionUnreached  = "behavior.transition_unreached"
)

// raisesRemedies are the remedies of the raises codes.
var raisesRemedies = map[string]string{
	codeRaisesUnknownEvent:   "name in raises an event of behavior.events or catalog.events, or declare the event there",
	codeRaisedEventUnhandled: "add a machine transition with on: the event where the event changes a state, or remove the event from raises when no machine reacts to it",
	codeTransitionUnreached:  "add the event to the raises of the flow step that raises it, or remove the transition when nothing raises its event",
}

// RaisesRemedy returns the remedy of a raises code (ADR-EMG-336), or "" for
// any other code.
// TRLC-LINKS: REQ-EMG-369, REQ-EMG-370, REQ-EMG-371
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func RaisesRemedy(code string) string {
	return raisesRemedies[code]
}

// raisesRolloutNote is the rollout sentence of the raises rule docs.
const raisesRolloutNote = "At warn in v0.22 (rollout), enforce-new planned for v0.23"

// raisesRuleDocs describe the raises codes for the generated reference.
var raisesRuleDocs = []RuleDoc{
	{Code: codeRaisesUnknownEvent, Severity: "error, every tier", At: "`authoredArchitecture.flows[i].steps[j].raises[k]`",
		Rule: "a `raises` entry of a flow step that names no event of `behavior.events` or `catalog.events`; an `alias::` entry the bundle does not have is left to the composition (ADR-EMG-336). " + raisesRolloutNote},
	{Code: codeRaisedEventUnhandled, Severity: "warning, every tier", At: "`authoredArchitecture.flows[i].steps[j].raises[k]`",
		Rule: "a raised event that no machine transition has as `on`: raising it moves no machine (ADR-EMG-336). " + raisesRolloutNote},
	{Code: codeTransitionUnreached, Severity: "warning, every tier", At: "`authoredArchitecture.machines[i].transitions[j].on`",
		Rule: "a transition whose `on` event no flow step raises, reported only in a model one of whose flow steps has a `raises` entry; an imported `alias::` machine is checked in its own model (ADR-EMG-336). " + raisesRolloutNote},
}

// raisesDiagnostics reports the raises entries of the local flows and, when
// a local flow step raises an event, the transitions of the local machines
// that no step raises the event of. catalogEvents are the events of the
// catalog, which a step may raise as well as a behavior event.
// TRLC-LINKS: REQ-EMG-369, REQ-EMG-370, REQ-EMG-371
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func raisesDiagnostics(a model.AuthoredArchitecture, catalogEvents []model.CatalogEntry) []Diagnostic {
	c := newRaisesChecker(a, catalogEvents)
	var diags []Diagnostic
	raisesAny := false
	for i, f := range a.Flows {
		if !strings.Contains(f.ID, "::") {
			found, raises := c.flowDiagnostics(i, f)
			diags, raisesAny = append(diags, found...), raisesAny || raises
		}
	}
	if !raisesAny {
		return diags
	}
	return append(diags, unreachedTransitionDiagnostics(a, raisedEvents(a.Flows))...)
}

// raisesChecker checks raises entries against the known events (behavior
// and catalog) and the events a transition is triggered by.
type raisesChecker struct {
	known, handled refSet
}

// newRaisesChecker knows the behavior and catalog events and the events the
// transitions of every machine are triggered by.
// TRLC-LINKS: REQ-EMG-369, REQ-EMG-370
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func newRaisesChecker(a model.AuthoredArchitecture, catalogEvents []model.CatalogEntry) raisesChecker {
	c := raisesChecker{known: refSet{}, handled: refSet{}}
	for _, e := range a.Events {
		c.known.add(e.ID)
	}
	for _, e := range catalogEvents {
		c.known.add(e.ID)
	}
	for _, m := range a.Machines {
		c.handled.addTransitionEvents(m)
	}
	return c
}

// flowDiagnostics reports the raises entries of the steps of flow i, and
// whether a step of it raises anything.
// TRLC-LINKS: REQ-EMG-369, REQ-EMG-370
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c raisesChecker) flowDiagnostics(i int, f model.Flow) ([]Diagnostic, bool) {
	var diags []Diagnostic
	raisesAny := false
	for j, s := range f.Steps {
		raisesAny = raisesAny || len(s.Raises) > 0
		name := fmt.Sprintf("flow %q step %q", strings.TrimSpace(f.ID), strings.TrimSpace(s.ID))
		for k, event := range s.Raises {
			at := fmt.Sprintf("authoredArchitecture.flows[%d].steps[%d].raises[%d]", i, j, k)
			diags = append(diags, c.entryDiagnostics(at, name, strings.TrimSpace(event))...)
		}
	}
	return diags, raisesAny
}

// entryDiagnostics reports one raises entry of the step named name: an
// unknown event, unless it is an alias:: entry the composition checks, or a
// known event that no transition handles.
// TRLC-LINKS: REQ-EMG-369, REQ-EMG-370
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c raisesChecker) entryDiagnostics(at, name, event string) []Diagnostic {
	switch {
	case !c.known[event] && strings.Contains(event, "::"):
		return nil
	case !c.known[event]:
		return []Diagnostic{raisesDiagnostic(codeRaisesUnknownEvent, at,
			fmt.Sprintf("%s raises %q, which is no event of behavior.events or catalog.events", name, event))}
	case !c.handled[event]:
		return []Diagnostic{raisesDiagnostic(codeRaisedEventUnhandled, at,
			fmt.Sprintf("%s raises %q, which no machine transition has as on, so raising it moves no machine", name, event))}
	}
	return nil
}

// raisedEvents is the set of the events the steps of every flow raise,
// composed flows included.
// TRLC-LINKS: REQ-EMG-371
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func raisedEvents(flows []model.Flow) refSet {
	raised := refSet{}
	for _, f := range flows {
		for _, s := range f.Steps {
			raised.add(s.Raises...)
		}
	}
	return raised
}

// unreachedTransitionDiagnostics reports each transition of a local machine
// whose on event no flow step raises.
// TRLC-LINKS: REQ-EMG-371
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func unreachedTransitionDiagnostics(a model.AuthoredArchitecture, raised refSet) []Diagnostic {
	var diags []Diagnostic
	for i, m := range a.Machines {
		if !strings.Contains(m.ID, "::") {
			diags = append(diags, unreachedInMachine(i, m, raised)...)
		}
	}
	return diags
}

// unreachedInMachine reports each transition of machine i whose on event no
// flow step raises; a transition without on is not asked.
// TRLC-LINKS: REQ-EMG-371
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func unreachedInMachine(i int, m model.Machine, raised refSet) []Diagnostic {
	var diags []Diagnostic
	for j, t := range m.Transitions {
		if on := strings.TrimSpace(t.On); on != "" && !raised[on] {
			diags = append(diags, raisesDiagnostic(codeTransitionUnreached, fmt.Sprintf("authoredArchitecture.machines[%d].transitions[%d].on", i, j),
				fmt.Sprintf("machine %q transition %q is triggered by %q, which no flow step raises", strings.TrimSpace(m.ID), strings.TrimSpace(t.ID), on)))
		}
	}
	return diags
}

// raisesDiagnostic is a finding of a raises rule with the severity and
// remedy of its code.
// TRLC-LINKS: REQ-EMG-369, REQ-EMG-370, REQ-EMG-371
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func raisesDiagnostic(code, path, message string) Diagnostic {
	severity := SeverityWarning
	if code == codeRaisesUnknownEvent {
		severity = SeverityError
	}
	return Diagnostic{Code: code, Severity: severity, Path: path, Message: message, Remedy: raisesRemedies[code]}
}
