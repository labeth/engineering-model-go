// ENGMODEL-OWNER-UNIT: FU-ALLOCATION-TRACE
package trace

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
)

// A trace row carries the kind fields its requirement authors, and the JSON
// of a row without them has no kind field.
// Mutation: dropping the call of addKindFields, or the deadline copy, loses
// the fields of the row.
// TRLC-LINKS: REQ-EMG-278
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func TestTraceRowsCarryTheKindFields(t *testing.T) {
	reqs := model.RequirementsDocument{Requirements: []model.Requirement{
		{ID: "REQ-K", Text: "x", Kind: "bounded-response", Deadline: &model.RequirementDeadline{Bound: 1, Unit: "TERM-PERIOD", Clock: "SM-AUDIO.cycles"},
			ForEach: "TERM-BLOCK", Until: "EVT-DONE", After: "EVT-START", Evidence: []string{"test"}},
		{ID: "REQ-PLAIN", Text: "y"},
	}}
	m := buildTraceMatrix(model.Bundle{}, Evidence{reqs, nil, nil})
	assertJSONHas(t, mustJSON(t, m.Requirements[0]), `"kind":"bounded-response"`, `"deadline":{"bound":1,"unit":"TERM-PERIOD","clock":"SM-AUDIO.cycles"}`, `"forEach":"TERM-BLOCK"`, `"until":"EVT-DONE"`, `"after":"EVT-START"`, `"evidence":["test"]`)
	assertJSONLacks(t, mustJSON(t, m.Requirements[1]), `"kind"`, `"deadline"`, `"forEach"`, `"until"`, `"after"`, `"evidence"`)
}

// assertJSONHas checks that the JSON of a row holds each fragment.
func assertJSONHas(t *testing.T, data string, fragments ...string) {
	t.Helper()
	for _, f := range fragments {
		if !strings.Contains(data, f) {
			t.Errorf("row %s lacks %s", data, f)
		}
	}
}

// assertJSONLacks checks that the JSON of a row holds none of the fragments.
func assertJSONLacks(t *testing.T, data string, fragments ...string) {
	t.Helper()
	for _, f := range fragments {
		if strings.Contains(data, f) {
			t.Errorf("row %s has %s", data, f)
		}
	}
}

// mustJSON is the JSON of a value.
func mustJSON(t *testing.T, v any) string {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
