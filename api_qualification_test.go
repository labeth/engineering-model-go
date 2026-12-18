// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package engmodel_test

import (
	"path/filepath"
	"strings"
	"testing"

	engmodel "github.com/labeth/engineering-model-go"
)

// The facade gives the qualification matrix and the qualification findings
// of the example unit.
// TRLC-LINKS: REQ-EMG-390, REQ-EMG-400
func TestQualificationMatrixOfTheFacade(t *testing.T) {
	b, err := engmodel.LoadBundle(filepath.Join("examples", "qualification", "repos", "unit", "engmod.yml"))
	if err != nil {
		t.Fatal(err)
	}
	m := engmodel.BuildQualificationMatrix(b)
	if len(m.Rows) != 7 || m.Rows[0].Item != "QI-TEMP-OP-HIGH" || m.Rows[0].State != engmodel.QualSuspect || m.Rows[2].State != engmodel.QualPassed {
		t.Fatalf("rows %+v", m.Rows)
	}
	if len(m.Envelopes) != 1 || *m.Envelopes[0].MinC != 0 || *m.Envelopes[0].MaxC != 85 {
		t.Fatalf("envelopes %+v", m.Envelopes)
	}
	var codes []string
	for _, d := range engmodel.QualificationDiagnostics(b) {
		codes = append(codes, d.Code)
	}
	if got := strings.Join(codes, ","); !strings.Contains(got, "qualification.item_suspect") || len(codes) != 11 {
		t.Fatalf("diagnostics %s", got)
	}
}
