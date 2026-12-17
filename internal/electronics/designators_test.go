// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package electronics

import (
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/validate"
)

// codeDesignatorBlockMismatch is the code the test expects.
const codeDesignatorBlockMismatch = "electronics.designator_block_mismatch"

// A designator a block states must be a symbol of that block in the
// schematic: U2 stated by the power block is in the sensor block, U9 is no
// symbol of the board, and a symbol of no block is in none. A block of
// another board is checked on its own board only. Without designators the
// check asks nothing.
// Mutation: comparing only that the symbol exists lets the moved U2 pass;
// dropping the board filter reports J1 of the other board's block on
// BRD-NODE, whose J1 is in BLK-CONN.
// TRLC-LINKS: REQ-EMG-361
func TestADesignatorIsASymbolOfItsBlock(t *testing.T) {
	moved := copyFixture(t,
		edit(electronicsFile, "    designators: [U1, C1, C3]\n", "    designators: [U1, C1, C3, U2]\n"),
		edit(electronicsFile, "    designators: [U2, U3, R1, R2, C2]\n", "    designators: [U3, R1, R2, C2]\n"))
	expectOnly(t, findings(t, moved), want(codeDesignatorBlockMismatch, `block "BLK-POWER" states designator U2`, `puts U2 in block "BLK-SENSOR"`, "electronics.blocks[1].designators[3]"))

	missing := copyFixture(t, edit(electronicsFile, "    designators: [U1, C1, C3]\n", "    designators: [U1, C1, C3, U9]\n"))
	missingFindings := findings(t, missing)
	expectOnly(t, missingFindings, want(codeDesignatorBlockMismatch, "U9", `the schematic of board "BRD-NODE" does not have`))
	for _, d := range withCode(missingFindings, codeDesignatorBlockMismatch) {
		if d.Severity != validate.SeverityError {
			t.Errorf("designator_block_mismatch is no error: %s", d.Line())
		}
	}

	orphan := copyFixture(t,
		edit(rootSheetFile, `(property "EM_BLOCK" "BLK-SENSOR" (at 127 92 0) (effects (font (size 1.27 1.27)) (hide yes)))`, ``),
		edit(electronicsFile, "    sheet: /sensor/\n", "    sheet: /elsewhere/\n"))
	if got := lines(withCode(findings(t, orphan), codeDesignatorBlockMismatch)); !strings.Contains(got, "puts U2 in no block") {
		t.Errorf("U2 of a sheet in no block is not reported in no block:\n%s", got)
	}

	other := copyFixture(t,
		edit(electronicsFile, "  blocks:\n", "  - {id: BRD-OTHER, name: Other board, schematic: hardware/node.kicad_sch}\n  blocks:\n"),
		edit(electronicsFile, "  ports:\n", "  - {id: BLK-OTHER, name: Other connector, board: BRD-OTHER, sheet: /, designators: [J1]}\n  ports:\n"))
	if got := withCode(findings(t, other), codeDesignatorBlockMismatch); len(got) != 0 {
		t.Errorf("a block of another board is checked on BRD-NODE:\n%s", lines(got))
	}

	none := copyFixture(t,
		edit(electronicsFile, "    designators: [J1, D1]\n", ""),
		edit(electronicsFile, "    designators: [U1, C1, C3]\n", ""),
		edit(electronicsFile, "    designators: [U2, U3, R1, R2, C2]\n", ""))
	if diags := findings(t, none); len(diags) != 0 {
		t.Errorf("the fixture without designators has findings:\n%s", lines(diags))
	}
}
