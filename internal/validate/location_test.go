// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

import (
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
)

// The stable location replaces each list position the documents resolve with
// the ID of the item, drops a line number or a list of line numbers, and keeps every other path as it
// is written.
// Mutation: writing the position instead of the ID in writeStep, or keeping the line suffix, fails this test.
// TRLC-LINKS: REQ-EMG-221
func TestStableLocation(t *testing.T) {
	b := rolloutBundle(model.TierPoC, "2027-01-31")
	b.Architecture.AuthoredArchitecture.FunctionalUnits = []model.FunctionalUnit{{ID: "FU-A"}, {ID: "FU-B", Tags: []string{"t"}}}
	l := newLocator(b)
	for path, want := range map[string]string{
		"requirements[1].status":                          "requirements[REQ-B].status",
		"requirements[REQ-A]":                             "requirements[REQ-A]",
		"authoredArchitecture.functionalUnits[1]":         "authoredArchitecture.functionalUnits[FU-B]",
		"authoredArchitecture.functionalUnits[1].tags[0]": "authoredArchitecture.functionalUnits[FU-B].tags[0]",
		"requirements[9].status":                          "requirements[9].status",
		"internal/a.go:12":                                "internal/a.go",
		"internal/a.go:12:3":                              "internal/a.go",
		"internal/a.go:12,34,56":                          "internal/a.go",
		"internal/a.go:7,9:3":                             "internal/a.go",
		"requirements[0":                                  "requirements[0",
		"":                                                "",
	} {
		if got := l.stable(path); got != want {
			t.Errorf("stable(%q) = %q, want %q", path, got, want)
		}
	}
}
