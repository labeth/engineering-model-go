// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// behaviorWithNext is a behavior document of one flow whose console-line
// step has the ways out given as YAML.
func behaviorWithNext(next string) string {
	return `schemaVersion: 3
behavior:
  flows:
  - id: FLOW-CONSOLE
    entry: [console-line]
    exits: [line-answered]
    steps:
    - id: console-line
      ref: EVT-LINE
      next:
` + next + `
    - id: led-switched
      ref: FU-GPIO
      next: [line-answered]
    - id: line-answered
      ref: FU-GPIO
`
}

// decodeBehavior decodes a behavior document through the CUE schema and
// strict decoding, as the loader does.
func decodeBehavior(t *testing.T, source string) (BehaviorDocument, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "behavior.yml")
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	var doc BehaviorDocument
	err := decodeYAMLFile(path, &doc)
	return doc, err
}

// A next entry is a step ID or a way with its condition: the loader keeps
// the order, the step of each way and its condition or otherwise mark, and a
// step ID is a way without either.
// TRLC-LINKS: REQ-EMG-362
func TestFlowStepWaysCarryTheirCondition(t *testing.T) {
	doc, err := decodeBehavior(t, behaviorWithNext(`      - {to: led-switched, when: led on or led off}
      - {to: line-answered, otherwise: true}
      - line-answered`))
	if err != nil {
		t.Fatal(err)
	}
	steps := doc.Behavior.Flows[0].Steps
	want := FlowNext{{To: "led-switched", When: "led on or led off"}, {To: "line-answered", Otherwise: true}, {To: "line-answered"}}
	if !reflect.DeepEqual(steps[0].Next, want) {
		t.Fatalf("ways = %+v, want %+v", steps[0].Next, want)
	}
	if got := steps[0].Next.Steps(); !reflect.DeepEqual(got, []string{"led-switched", "line-answered", "line-answered"}) {
		t.Errorf("Steps() = %v", got)
	}
	if !reflect.DeepEqual(steps[1].Next, NextSteps("line-answered")) {
		t.Errorf("a step ID is a way to it: %+v", steps[1].Next)
	}
}

// A way with a when has that condition; an otherwise way is conditional
// without a condition text; a plain way is neither.
// TRLC-LINKS: REQ-EMG-362
func TestFlowWayConditionAndConditional(t *testing.T) {
	type answer struct {
		condition   string
		conditional bool
	}
	for _, c := range []struct {
		way  FlowWay
		want answer
	}{
		{FlowWay{To: "a", When: " led on or led off "}, answer{"led on or led off", true}},
		{FlowWay{To: "a", Otherwise: true}, answer{"", true}},
		{FlowWay{To: "a"}, answer{"", false}},
	} {
		if got := (answer{c.way.Condition(), c.way.Conditional()}); got != c.want {
			t.Errorf("%+v: got %+v, want %+v", c.way, got, c.want)
		}
	}
}

// The schema takes a way as {to, when} or {to, otherwise: true} and refuses
// both conditions on one way, a way with neither, a way without to, a when
// that is empty or only spaces and any other field.
// TRLC-LINKS: REQ-EMG-362
func TestFlowWaySchemaRefusesAnIncompleteWay(t *testing.T) {
	for name, next := range map[string]string{
		"when and otherwise": `      - {to: led-switched, when: led on, otherwise: true}`,
		"to alone":           `      - {to: led-switched}`,
		"no to":              `      - {when: led on}`,
		"otherwise false":    `      - {to: led-switched, otherwise: false}`,
		"another field":      `      - {to: led-switched, when: led on, guard: x}`,
		"empty when":         `      - {to: led-switched, when: ""}`,
		"blank when":         `      - {to: led-switched, when: "   "}`,
	} {
		if _, err := decodeBehavior(t, behaviorWithNext(next)); err == nil {
			t.Errorf("%s: the schema accepts %s", name, strings.TrimSpace(next))
		}
	}
	if _, err := decodeBehavior(t, behaviorWithNext(`      - led-switched`)); err != nil {
		t.Errorf("a step ID is refused: %v", err)
	}
}

// YAML and JSON write a way without a condition as its step ID, so a flow
// without conditions encodes as before, and a way with one as the object;
// both read back to the same ways.
// TRLC-LINKS: REQ-EMG-362
func TestFlowWaysEncodeAsTheyAreWritten(t *testing.T) {
	ways := FlowNext{{To: "a"}, {To: "b", When: "led on"}, {To: "c", Otherwise: true}}
	data, err := json.Marshal(ways)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `["a",{"to":"b","when":"led on"},{"to":"c","otherwise":true}]` {
		t.Errorf("JSON = %s", data)
	}
	var back FlowNext
	if err := json.Unmarshal(data, &back); err != nil || !reflect.DeepEqual(back, ways) {
		t.Errorf("JSON round trip = %+v, %v", back, err)
	}
}

// YAML writes a way without a condition as its step ID and a way with one
// as the object, and reads them back to the same ways.
// TRLC-LINKS: REQ-EMG-362
func TestFlowWaysEncodeAsTheyAreWrittenInYAML(t *testing.T) {
	ways := FlowNext{{To: "a"}, {To: "b", When: "led on"}, {To: "c", Otherwise: true}}
	out, err := yaml.Marshal(ways)
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != "- a\n- to: b\n  when: led on\n- to: c\n  otherwise: true\n" {
		t.Errorf("YAML = %q", out)
	}
	var back FlowNext
	if err := yaml.Unmarshal(out, &back); err != nil || !reflect.DeepEqual(back, ways) {
		t.Errorf("YAML round trip = %+v, %v", back, err)
	}
}

// YAML and JSON refuse a way with an unknown field, and YAML a list as a
// way.
// TRLC-LINKS: REQ-EMG-362
func TestFlowWaysRefuseAnUnknownShape(t *testing.T) {
	var back FlowNext
	for name, decode := range map[string]func() error{
		"JSON unknown field": func() error { return json.Unmarshal([]byte(`[{"to":"b","guard":"x"}]`), &back) },
		"YAML unknown field": func() error { return yaml.Unmarshal([]byte("- {to: b, guard: x}\n"), &back) },
		"YAML list as a way": func() error { return yaml.Unmarshal([]byte("- [a, b]\n"), &back) },
	} {
		if decode() == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

// A way decoded from JSON into an element that held another way keeps
// nothing of it: decoding {"to":"b","when":"led on"} into the otherwise way
// to a, alone or as the element of a reused list, gives the way to b with
// the condition led on and without otherwise.
// TRLC-LINKS: REQ-EMG-362
func TestAReusedFlowWayDecodesAfresh(t *testing.T) {
	want := FlowWay{To: "b", When: "led on"}
	way := FlowWay{To: "a", Otherwise: true}
	if err := json.Unmarshal([]byte(`{"to":"b","when":"led on"}`), &way); err != nil || way != want {
		t.Errorf("way = %+v, %v; want %+v", way, err, want)
	}
	ways := FlowNext{{To: "a", Otherwise: true}}
	if err := json.Unmarshal([]byte(`[{"to":"b","when":"led on"}]`), &ways); err != nil || !reflect.DeepEqual(ways, FlowNext{want}) {
		t.Errorf("ways = %+v, %v; want %+v", ways, err, FlowNext{want})
	}
}
