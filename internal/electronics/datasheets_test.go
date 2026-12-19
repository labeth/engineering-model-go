// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package electronics

import (
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/validate"
)

// codeDatasheetMismatch is the code the tests expect.
const codeDatasheetMismatch = "electronics.datasheet_mismatch"

// The Datasheet property of the fixture symbol U2 and the url of its part's
// datasheet record.
const (
	u2Datasheet   = `(property "Datasheet" "https://example.com/datasheets/temp-i2c-01.pdf"`
	tempRecordURL = "    url: https://example.com/datasheets/temp-i2c-01.pdf\n"
)

// u2DatasheetIs sets the Datasheet property of U2.
func u2DatasheetIs(value string) mutation {
	return edit(sensorSheetFile, u2Datasheet, `(property "Datasheet" "`+value+`"`)
}

// mismatches are the datasheet_mismatch findings of a fixture.
func mismatches(t *testing.T, mutations ...mutation) []validate.Diagnostic {
	t.Helper()
	return withCode(findings(t, copyFixture(t, mutations...)), codeDatasheetMismatch)
}

// A symbol whose MPN is its part's and whose Datasheet property names
// another document than the part's datasheet record is
// electronics.datasheet_mismatch, a warning at the symbol, and the only
// finding of the fixture.
// TRLC-LINKS: REQ-EMG-377
func TestASymbolDatasheetOtherThanItsPartsIsAWarning(t *testing.T) {
	diags := findings(t, copyFixture(t, u2DatasheetIs("https://example.com/datasheets/temp-i2c-01-rev-a.pdf")))
	expectOnly(t, diags, want(codeDatasheetMismatch, "symbol U2", "https://example.com/datasheets/temp-i2c-01-rev-a.pdf", "https://example.com/datasheets/temp-i2c-01.pdf"))
	if len(diags) != 1 || diags[0].Severity != validate.SeverityWarning || !strings.HasPrefix(diags[0].Path, sensorSheetFile+":") {
		t.Errorf("want one warning at the symbol:\n%s", lines(diags))
	}
}

// A symbol without EM_PART is matched to its part by its MPN.
// TRLC-LINKS: REQ-EMG-377
func TestASymbolWithoutEMPartIsMatchedByItsMPN(t *testing.T) {
	byMPN := mismatches(t, u2DatasheetIs("https://example.com/datasheets/temp-i2c-01-rev-a.pdf"),
		edit(sensorSheetFile, `(property "EM_PART" "PART-TEMP" (at 76.2 76.2 0) (effects (font (size 1.27 1.27)) (hide yes)))`, ``))
	if len(byMPN) != 1 || !strings.Contains(byMPN[0].Message, "symbol U2") {
		t.Errorf("a symbol without EM_PART is not matched by its MPN:\n%s", lines(byMPN))
	}
}

// The part's URL, a Datasheet of ~ or empty, and a part without datasheet
// are no finding.
// TRLC-LINKS: REQ-EMG-377
func TestASymbolDatasheetOfItsPartOrNoneIsNoFinding(t *testing.T) {
	for name, mutations := range map[string][]mutation{
		"the committed fixture": nil,
		"a Datasheet ~":         {u2DatasheetIs("~")},
		"an empty Datasheet":    {u2DatasheetIs("")},
		"no part datasheet":     {u2DatasheetIs("https://example.com/other.pdf"), edit(electronicsFile, "    datasheet: DS-TEMP-I2C-01\n", "")},
	} {
		if got := mismatches(t, mutations...); len(got) != 0 {
			t.Errorf("%s: %s", name, lines(got))
		}
	}
}

// A local Datasheet path compares as a path: the KiCad value from the
// project folder (the folder of the board's root schematic, also for
// ${KIPRJMOD}), the record's file from the model folder.
// TRLC-LINKS: REQ-EMG-377
func TestALocalDatasheetComparesAsAPath(t *testing.T) {
	local := edit(electronicsFile, tempRecordURL, "    file: datasheets/temp-i2c-01.pdf\n")
	for _, value := range []string{"${KIPRJMOD}/../datasheets/temp-i2c-01.pdf", "../datasheets/temp-i2c-01.pdf"} {
		if got := mismatches(t, local, u2DatasheetIs(value)); len(got) != 0 {
			t.Errorf("%s: %s", value, lines(got))
		}
	}
	got := mismatches(t, local, u2DatasheetIs("../datasheets/temp-i2c-02.pdf"))
	if len(got) != 1 || !strings.Contains(got[0].Message, "datasheets/temp-i2c-01.pdf") {
		t.Errorf("another local datasheet is no mismatch:\n%s", lines(got))
	}
	if got := mismatches(t, local); len(got) != 1 {
		t.Errorf("a URL against a record with only a file is no mismatch:\n%s", lines(got))
	}
}
