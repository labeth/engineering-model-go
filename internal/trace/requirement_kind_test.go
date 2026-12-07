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
	kind, plain := mustJSON(t, m.Requirements[0]), mustJSON(t, m.Requirements[1])
	for _, want := range []string{`"kind":"bounded-response"`, `"deadline":{"bound":1,"unit":"TERM-PERIOD","clock":"SM-AUDIO.cycles"}`, `"forEach":"TERM-BLOCK"`, `"until":"EVT-DONE"`, `"after":"EVT-START"`, `"evidence":["test"]`} {
		if !strings.Contains(kind, want) {
			t.Errorf("row %s lacks %s", kind, want)
		}
	}
	for _, field := range []string{`"kind"`, `"deadline"`, `"forEach"`, `"until"`, `"after"`, `"evidence"`} {
		if strings.Contains(plain, field) {
			t.Errorf("row without kind fields has %s: %s", field, plain)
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
