// ENGMODEL-OWNER-UNIT: FU-CLI-ORCHESTRATION
package engws

import (
	"path/filepath"
	"testing"
)

// staleDeferAssurance is an assurance document with an open POA&M item of tier
// poc that defers a trace finding at a unit the model does not have.
const staleDeferAssurance = `schemaVersion: 3
assurance:
  risks:
    - id: RISK-DEBT
      title: Existing findings
      status: accepted
      likelihood: low
      impact: low
      response: accept
  poamItems:
    - id: POAM-DEBT
      riskRef: RISK-DEBT
      milestone: tier:poc
      dueDate: '2099-01-01'
      reason: The unit was removed and its finding stays until the item is cleaned up.
      status: planned
      defers:
        - {code: code.unit_unlinked, ref: FU-GONE}
`

// The in-process check judges the POA&M defers against its merged list: a
// defers entry for a trace finding that no diagnostic of the check matches is
// lifecycle.poam_defers_unused, an error, so the check fails.
// Mutation: dropping UnusedDefers from libraryCheck fails this test.
// TRLC-LINKS: REQ-EMG-223
func TestCheckFailsOnAnUnusedDefer(t *testing.T) {
	root := t.TempDir()
	dir := checkout(t, repoSpec{Root: root, Name: "if-a"})
	write(t, filepath.Join(dir, "model", "assurance.yml"), staleDeferAssurance)
	code, out, errOut := runMain(t, allPublished("if-a"), "--root", root, "check", "--in-process")
	if code != 1 {
		t.Fatalf("check with an unused defer: %d\n%s\n%s", code, out, errOut)
	}
	assertAllIn(t, labeledText{What: "unused defer", Body: out}, "FAIL if-a (", "lifecycle.poam_defers_unused [error]", "FU-GONE")
}
