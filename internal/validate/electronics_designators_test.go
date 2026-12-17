// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate_test

import (
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/testutil"
	. "github.com/labeth/engineering-model-go/internal/validate"
)

// The codes of the designator rules (ADR-EMG-333).
const (
	codeDesignatorDuplicate   = "electronics.designator_duplicate"
	codeDesignatorUnused      = "electronics.designator_unused"
	codePortDesignatorUnowned = "electronics.port_designator_unowned"
)

// The designators of the fixture blocks, as electronics.yml writes them.
const (
	connDesignators   = "    designators: [J1, D1]\n"
	powerDesignators  = "    designators: [U1, C1, C3]\n"
	sensorDesignators = "    designators: [U2, U3, R1, R2, C2]\n"
)

// withoutDesignators removes the designators of every fixture block: the
// document of a model written before the field.
var withoutDesignators = []testutil.Edit{
	electronicsEdit(connDesignators, ""), electronicsEdit(powerDesignators, ""), electronicsEdit(sensorDesignators, ""),
}

// atTier are the fixture edits that set its tier.
func atTier(tier string) []testutil.Edit {
	return []testutil.Edit{
		{File: "engmod.yml", Old: "  tier: prototype\n", New: "  tier: " + tier + "\n"},
		{File: "model/decisions.yml", Old: "Tier: prototype", New: "Tier: " + tier},
	}
}

// tieredFindings are the diagnostics of the fixture with the edits after
// the tier policy of its tier.
func tieredFindings(t *testing.T, edits ...testutil.Edit) []Diagnostic {
	t.Helper()
	b, err := model.LoadBundle(testutil.ElectronicsFixture(t, edits...))
	if err != nil {
		t.Fatal(err)
	}
	return ApplyTierPolicy(b, Bundle(b))
}

// expect checks the designator findings of one case, named what.
type expect struct {
	t    *testing.T
	what string
}

// finding fails the test when no diagnostic matches f.
func (x expect) finding(diags []Diagnostic, f finding) {
	x.t.Helper()
	if !hasFinding(diags, f) {
		x.t.Errorf("%s: no %s at %s:\n%s", x.what, f.code, f.path, diagLines(diags))
	}
}

// severity fails the test for each diagnostic not of the severity or
// without a remedy.
func (x expect) severity(diags []Diagnostic, want Severity) {
	x.t.Helper()
	for _, d := range diags {
		if d.Severity != want || d.Remedy == "" {
			x.t.Errorf("%s: want %s with a remedy: %s", x.what, want, d.Line())
		}
	}
}

// blockID is the block of the designator on the board, or "" for none.
func blockID(e model.ElectronicsModel, board, designator string) string {
	if b, ok := e.BlockOfDesignator(board, designator); ok {
		return b.ID
	}
	return ""
}

// portOwner is the block of the port's connector and what it realizes, or
// "" for none.
func portOwner(e model.ElectronicsModel, p model.Port) string {
	if b, ok := e.PortBlock(p); ok {
		return b.ID + " realizing " + strings.Join(b.Realizes, ",")
	}
	return ""
}

// designatorFindings are the diagnostics of the designator rules.
func designatorFindings(diags []Diagnostic) []Diagnostic {
	var out []Diagnostic
	for _, d := range diags {
		switch d.Code {
		case codeDesignatorDuplicate, codeDesignatorUnused, codePortDesignatorUnowned:
			out = append(out, d)
		}
	}
	return out
}

// The fixture states the designators of its three blocks: the model alone
// finds the block of each designator, and
// none of the rules fires. U2 and R1, which no port names, are no finding:
// only a connector needs a port.
// TRLC-LINKS: REQ-EMG-361
func TestBlockDesignatorsNameTheOwnerOfAPart(t *testing.T) {
	b, err := model.LoadBundle(testutil.ElectronicsFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	if diags := designatorFindings(Bundle(b)); len(diags) != 0 {
		t.Fatalf("the fixture has designator findings:\n%s", diagLines(diags))
	}
	e := b.Electronics.Electronics
	blocks := map[[2]string]string{
		{"BRD-NODE", "J1"}: "BLK-CONN", {"BRD-NODE", "U1"}: "BLK-POWER", {"BRD-NODE", "U2"}: "BLK-SENSOR",
		{"BRD-NODE", "R1"}: "BLK-SENSOR", {"BRD-NODE", "U9"}: "", {"BRD-OTHER", "U2"}: "",
	}
	for at, want := range blocks {
		if got := blockID(e, at[0], at[1]); got != want {
			t.Errorf("BlockOfDesignator(%s, %s) = %q; want %q", at[0], at[1], got, want)
		}
	}
}

// Each port of the fixture is on J1, which the connector block states:
// the port resolves to that block and what it realizes.
// TRLC-LINKS: REQ-EMG-361
func TestAPortResolvesToTheBlockOfItsConnector(t *testing.T) {
	b, err := model.LoadBundle(testutil.ElectronicsFixture(t))
	if err != nil {
		t.Fatal(err)
	}
	e := b.Electronics.Electronics
	if len(e.Ports) != 2 {
		t.Fatalf("want the two J1 ports of the fixture, got %d", len(e.Ports))
	}
	for _, p := range e.Ports {
		if got := portOwner(e, p); got != "BLK-CONN realizing FU-HOST-LINK" {
			t.Errorf("PortBlock(%s) = %q; want BLK-CONN realizing FU-HOST-LINK", p.ID, got)
		}
	}
}

// otherBoard adds a second board whose root block states J1, which the
// first board's connector block states too, and puts the fixture ports on
// the first board.
var otherBoard = []testutil.Edit{
	electronicsEdit("  blocks:\n", "  - {id: BRD-OTHER, name: Other board, schematic: hardware/node.kicad_sch}\n  blocks:\n"),
	electronicsEdit("  ports:\n", "  - {id: BLK-OTHER, name: Other connector, board: BRD-OTHER, sheet: /, designators: [J1]}\n  ports:\n"),
	electronicsEdit("    connector: J1\n    pin: \"3\"", "    board: BRD-NODE\n    connector: J1\n    pin: \"3\""),
	electronicsEdit("    connector: J1\n    pin: \"4\"", "    board: BRD-NODE\n    connector: J1\n    pin: \"4\""),
}

// A designator that two blocks of one board state, or one block twice, is
// a duplicate error at the second, naming the first; the same designator
// on two boards is none.
// Mutation: keying the owners by designator alone (without the board)
// reports J1 of the other board as a duplicate.
// TRLC-LINKS: REQ-EMG-361
func TestADesignatorHasOneBlock(t *testing.T) {
	diags := electronicsFindings(t, electronicsEdit(sensorDesignators, "    designators: [U2, U3, R1, R2, C2, U1]\n"))
	expect{t, "U1 in two blocks"}.finding(diags, finding{codeDesignatorDuplicate, "electronics.blocks[2].designators[5]", `block "BLK-POWER"`})
	expect{t, "a duplicate designator"}.severity(designatorFindings(diags), SeverityError)
	if diags := designatorFindings(electronicsFindings(t, otherBoard...)); hasFinding(diags, finding{codeDesignatorDuplicate, "", ""}) {
		t.Errorf("J1 of two boards is a duplicate:\n%s", diagLines(diags))
	}
	twice := electronicsFindings(t, electronicsEdit(powerDesignators, "    designators: [U1, C1, C3, C1]\n"))
	expect{t, "C1 twice in one block"}.finding(twice, finding{codeDesignatorDuplicate, "electronics.blocks[1].designators[3]", "the block itself"})
}

// A connector designator that no port of the board names is a warning; a
// chip or passive designator without a port is not asked, and a port of
// another board does not count.
// Mutation: dropping the connector test reports U2, U3, D1 and the
// passives of the fixture; dropping the board filter lets the ports of
// BRD-NODE count for J1 of BRD-OTHER.
// TRLC-LINKS: REQ-EMG-361
func TestAConnectorDesignatorCarriesAPort(t *testing.T) {
	got := designatorFindings(electronicsFindings(t, electronicsEdit(connDesignators, "    designators: [J1, D1, J2]\n")))
	if len(got) != 1 {
		t.Errorf("want one finding for J2:\n%s", diagLines(got))
	}
	j2 := expect{t, "J2 without a port"}
	j2.finding(got, finding{codeDesignatorUnused, "electronics.blocks[0].designators[2]", "J2"})
	j2.severity(got, SeverityWarning)
	other := designatorFindings(electronicsFindings(t, otherBoard...))
	if len(other) != 1 {
		t.Errorf("want one finding for J1 of BRD-OTHER:\n%s", diagLines(other))
	}
	expect{t, "J1 of BRD-OTHER, whose ports are on BRD-NODE"}.finding(other, finding{codeDesignatorUnused, "electronics.blocks[3].designators[0]", `board "BRD-OTHER"`})
}

// Once a block of the board states designators, a port whose connector no
// block states is port_designator_unowned at the port's connector: a
// warning at poc, prototype and mvp and an error at product and operational
// (tier row WWWEE).
// Mutation: asking every port, also on a board whose blocks state none,
// fails TestModelsWithoutDesignatorsAreUnchanged.
// TRLC-LINKS: REQ-EMG-361
func TestAPortConnectorHasAnOwnerOnceTheBoardStatesDesignators(t *testing.T) {
	unowned := electronicsEdit(connDesignators, "    designators: [D1]\n")
	for tier, want := range map[string]Severity{"poc": SeverityWarning, "prototype": SeverityWarning, "mvp": SeverityWarning, "product": SeverityError, "operational": SeverityError} {
		diags := designatorFindings(tieredFindings(t, append(atTier(tier), unowned)...))
		if len(diags) != 2 {
			t.Errorf("at %s want two findings:\n%s", tier, diagLines(diags))
		}
		at := expect{t, tier}
		at.finding(diags, finding{codePortDesignatorUnowned, "electronics.ports[0].connector", "J1"})
		at.finding(diags, finding{codePortDesignatorUnowned, "electronics.ports[1].connector", "J1"})
		at.severity(diags, want)
	}
}

// A model written before the field states no designators: none of the
// rules fires, at any tier, and a port without a board in a model of two
// boards is not asked either.
// TRLC-LINKS: REQ-EMG-361
func TestModelsWithoutDesignatorsAreUnchanged(t *testing.T) {
	if diags := electronicsFindings(t, withoutDesignators...); len(diags) != 0 {
		t.Fatalf("the fixture without designators has findings:\n%s", diagLines(diags))
	}
	product := append(atTier("product"), withoutDesignators...)
	if diags := designatorFindings(tieredFindings(t, product...)); len(diags) != 0 {
		t.Fatalf("designator findings at product without designators:\n%s", diagLines(diags))
	}
	twoBoards := electronicsEdit("  blocks:\n", "  - {id: BRD-OTHER, name: Other board, schematic: hardware/node.kicad_sch}\n  blocks:\n")
	diags := designatorFindings(electronicsFindings(t, twoBoards, electronicsEdit(connDesignators, "    designators: [D1]\n")))
	if len(diags) != 0 {
		t.Errorf("a port without a board in a model of two boards is asked:\n%s", diagLines(diags))
	}
}

// The designator rules are documented with their remedies, and the tier
// policy keys the port rule only.
// TRLC-LINKS: REQ-EMG-361
func TestDesignatorRulesAreDocumented(t *testing.T) {
	docs := map[string]RuleDoc{}
	for _, d := range RuleDocs() {
		docs[d.Code] = d
	}
	for code, keyed := range map[string]bool{codeDesignatorDuplicate: false, codeDesignatorUnused: false, codePortDesignatorUnowned: true, "electronics.designator_block_mismatch": false} {
		if _, ok := docs[code]; !ok || ElectronicsRemedy(code) == "" || TierKeyed(code) != keyed {
			t.Errorf("%s: want a rule doc, a remedy and tier keyed %v", code, keyed)
		}
	}
	if !strings.Contains(docs[codePortDesignatorUnowned].Rule, "WWWEE") {
		t.Errorf("the port rule doc does not give its tier row: %s", docs[codePortDesignatorUnowned].Rule)
	}
}
