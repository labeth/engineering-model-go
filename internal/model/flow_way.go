// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// FlowWay is one way out of a flow step (ADR-EMG-334): the step it leads to
// and, optionally, the condition under which it is taken. When is a short
// label of the condition ("led on or led off"); Otherwise marks the way taken
// when no other condition of the step holds. A next entry written as a step
// ID is a way with neither. In YAML and JSON a way without a condition is
// the step ID, a way with one the object {to, when} or {to, otherwise: true}.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
// TRLC-LINKS: REQ-EMG-362
type FlowWay struct {
	To        string `yaml:"to" json:"to"`
	When      string `yaml:"when,omitempty" json:"when,omitempty"`
	Otherwise bool   `yaml:"otherwise,omitempty" json:"otherwise,omitempty"`
}

// FlowNext is the ways out of a flow step, in the order the model gives them.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
// TRLC-LINKS: REQ-EMG-362
type FlowNext []FlowWay

// flowWayFields is FlowWay without its methods, for decoding the object form.
type flowWayFields FlowWay

// NextSteps is the ways out to the steps, none with a condition.
// TRLC-LINKS: REQ-EMG-362
func NextSteps(ids ...string) FlowNext {
	out := make(FlowNext, 0, len(ids))
	for _, id := range ids {
		out = append(out, FlowWay{To: id})
	}
	return out
}

// Steps is the step each way leads to, in order.
// TRLC-LINKS: REQ-EMG-362
func (n FlowNext) Steps() []string {
	out := make([]string, 0, len(n))
	for _, w := range n {
		out = append(out, w.To)
	}
	return out
}

// Condition is the trimmed condition label of the way, or "".
// TRLC-LINKS: REQ-EMG-362
func (w FlowWay) Condition() string {
	return strings.TrimSpace(w.When)
}

// Conditional reports whether the way states a condition or is the
// otherwise way.
// TRLC-LINKS: REQ-EMG-362
func (w FlowWay) Conditional() bool {
	return w.Condition() != "" || w.Otherwise
}

// UnmarshalYAML decodes a step ID or the object {to, when, otherwise}; an
// object field other than these is an error.
// TRLC-LINKS: REQ-EMG-362
func (w *FlowWay) UnmarshalYAML(node *yaml.Node) error {
	if node.Kind == yaml.ScalarNode {
		*w = FlowWay{To: node.Value}
		return nil
	}
	if node.Kind != yaml.MappingNode {
		return fmt.Errorf("line %d: a way out of a flow step is a step ID or {to, when} or {to, otherwise: true}", node.Line)
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if key := node.Content[i].Value; key != "to" && key != "when" && key != "otherwise" {
			return fmt.Errorf("line %d: field %s not found in a way out of a flow step (to, when, otherwise)", node.Content[i].Line, key)
		}
	}
	return node.Decode((*flowWayFields)(w))
}

// MarshalYAML encodes a way without a condition as its step ID.
// TRLC-LINKS: REQ-EMG-362
func (w FlowWay) MarshalYAML() (any, error) {
	if !w.Conditional() {
		return w.To, nil
	}
	return flowWayFields(w), nil
}

// MarshalJSON encodes a way without a condition as its step ID, so the JSON
// of a flow without conditions is the same as before ADR-EMG-334.
// TRLC-LINKS: REQ-EMG-362
func (w FlowWay) MarshalJSON() ([]byte, error) {
	if !w.Conditional() {
		return json.Marshal(w.To)
	}
	return json.Marshal(flowWayFields(w))
}

// UnmarshalJSON decodes a step ID or the object {to, when, otherwise}.
// TRLC-LINKS: REQ-EMG-362
func (w *FlowWay) UnmarshalJSON(data []byte) error {
	if trimmed := bytes.TrimSpace(data); len(trimmed) > 0 && trimmed[0] == '"' {
		*w = FlowWay{}
		return json.Unmarshal(trimmed, &w.To)
	}
	*w = FlowWay{}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	return dec.Decode((*flowWayFields)(w))
}
