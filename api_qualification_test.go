// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package engmodel_test

import (
	"fmt"
	"path/filepath"
	"testing"

	engmodel "github.com/labeth/engineering-model-go"
)

// matrixSummary is the rows, the states of the first and third row, the
// envelope and the number of qualification findings of a bundle.
func matrixSummary(b engmodel.Bundle) string {
	m := engmodel.BuildQualificationMatrix(b)
	env := m.Envelopes[0]
	return fmt.Sprintf("%d %s=%s %s %g..%g %d", len(m.Rows), m.Rows[0].Item, m.Rows[0].State, m.Rows[2].State, *env.MinC, *env.MaxC, len(engmodel.QualificationDiagnostics(b)))
}

// The facade gives the qualification matrix and the qualification findings
// of the example unit.
// TRLC-LINKS: REQ-EMG-390, REQ-EMG-400
func TestQualificationMatrixOfTheFacade(t *testing.T) {
	b, err := engmodel.LoadBundle(filepath.Join("examples", "qualification", "repos", "unit", "engmod.yml"))
	if err != nil {
		t.Fatal(err)
	}
	want := fmt.Sprintf("7 QI-TEMP-OP-HIGH=%s %s 0..85 11", engmodel.QualSuspect, engmodel.QualPassed)
	if got := matrixSummary(b); got != want {
		t.Fatalf("got %s, want %s", got, want)
	}
}
