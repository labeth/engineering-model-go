// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// behaviorWithRaises is a behavior document of one flow whose sample step
// has the raises field given as YAML.
func behaviorWithRaises(raises string) string {
	return `schemaVersion: 3
behavior:
  flows:
  - id: FLOW-SAMPLE
    entry: [sample]
    steps:
    - id: sample
      ref: FU-SENSOR
` + raises + `
      next: [log]
    - id: log
      ref: FU-LOG
`
}

// A flow step reads the events it raises in the order written; a step
// without raises has none.
// TRLC-LINKS: REQ-EMG-368
func TestFlowStepReadsTheEventsItRaises(t *testing.T) {
	doc, err := decodeBehavior(t, behaviorWithRaises(`      raises: [EVT-SAMPLE-TAKEN, EVT-TEMP-HIGH]`))
	if err != nil {
		t.Fatal(err)
	}
	steps := doc.Behavior.Flows[0].Steps
	if !reflect.DeepEqual(steps[0].Raises, []string{"EVT-SAMPLE-TAKEN", "EVT-TEMP-HIGH"}) {
		t.Errorf("raises = %v", steps[0].Raises)
	}
	if steps[1].Raises != nil {
		t.Errorf("a step without raises raises %v", steps[1].Raises)
	}
}

// The schema takes raises as a list of strings only: a single ID, a map
// and a list entry that is no string are refused.
// TRLC-LINKS: REQ-EMG-368
func TestFlowStepRaisesSchemaTakesAListOfIDs(t *testing.T) {
	for name, raises := range map[string]string{
		"one ID":        `      raises: EVT-SAMPLE-TAKEN`,
		"a map":         `      raises: {event: EVT-SAMPLE-TAKEN}`,
		"a number item": `      raises: [7]`,
	} {
		if _, err := decodeBehavior(t, behaviorWithRaises(raises)); err == nil {
			t.Errorf("%s: the schema accepts %s", name, strings.TrimSpace(raises))
		}
	}
}

// JSON and YAML write raises only when a step has it, so a flow without
// raises encodes as before.
// TRLC-LINKS: REQ-EMG-368
func TestFlowStepRaisesEncodesOnlyWhenSet(t *testing.T) {
	data, err := json.Marshal(FlowStep{ID: "sample", Raises: []string{"EVT-SAMPLE-TAKEN"}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"Raises":["EVT-SAMPLE-TAKEN"]`) {
		t.Errorf("JSON = %s", data)
	}
	plain, err := json.Marshal(FlowStep{ID: "sample"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(plain), "Raises") {
		t.Errorf("JSON of a step without raises = %s", plain)
	}
	out, err := yaml.Marshal(FlowStep{ID: "sample"})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), "raises") {
		t.Errorf("YAML of a step without raises = %s", out)
	}
}
