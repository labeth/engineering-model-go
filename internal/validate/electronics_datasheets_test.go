// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate_test

import (
	"sort"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/testutil"
	. "github.com/labeth/engineering-model-go/internal/validate"
)

// The codes of the datasheet rules (ADR-EMG-337).
const (
	codeDatasheetMissing       = "electronics.datasheet_missing"
	codeValueUnsourced         = "electronics.value_unsourced"
	codeDatasheetMismatch      = "electronics.datasheet_mismatch"
	codeSourceQuoteMissing     = "electronics.source_quote_missing"
	codeSourceVerifiedNoPerson = "electronics.source_verified_not_person"
)

// Fixture lines of the datasheet fields, as electronics.yml writes them.
const (
	regDatasheet  = "    datasheet: DS-LDO-3V3-EX\n"
	tempDatasheet = "    datasheet: DS-TEMP-I2C-01\n"
	regRegulator  = ", source: {page: 5, ref: Table 6.5 Electrical characteristics, row: Dropout voltage at 1 A, by: human}}"
	regThermal    = ", source: {doc: DS-SOT223-THERMAL, page: 4, ref: Figure 3 Junction-to-ambient resistance on a 2-layer board, fromGraph: true, by: ai, agent: example-model 1.0}}"
	tempI2C       = ", source: {page: 9, ref: Table 7.1 Address pin connections, row: ADD0 to GND, quote: \"GND 1001000 (48h)\", by: ai, agent: example-model 1.0}}"
	tempPinQuote  = `quote: "VDD Supply voltage 1.4 3.6 V", `
	regVerifiedBy = `verified: {by: "@hw-reviewer"`
)

// withCodeAt are the paths of the diagnostics of the code, sorted.
func withCodeAt(diags []Diagnostic, code string) []string {
	var out []string
	for _, d := range diags {
		if d.Code == code {
			out = append(out, d.Path)
		}
	}
	sort.Strings(out)
	return out
}

// ofCode are the diagnostics of the code.
func ofCode(diags []Diagnostic, code string) []Diagnostic {
	var out []Diagnostic
	for _, d := range diags {
		if d.Code == code {
			out = append(out, d)
		}
	}
	return out
}

// rule is a code and the severity its findings have, for one case.
type rule struct {
	what, code string
	severity   Severity
}

// expectAt fails the test unless the code is reported at exactly the paths,
// each of the rule's severity with a remedy.
func (r rule) expectAt(t *testing.T, diags []Diagnostic, paths ...string) {
	t.Helper()
	if got := strings.Join(withCodeAt(diags, r.code), ", "); got != strings.Join(paths, ", ") {
		t.Errorf("%s: %s at [%s], want [%s]:\n%s", r.what, r.code, got, strings.Join(paths, ", "), diagLines(diags))
	}
	for _, d := range ofCode(diags, r.code) {
		if d.Severity != r.severity || d.Remedy == "" {
			t.Errorf("%s: want %s with a remedy: %s", r.what, r.severity, d.Line())
		}
	}
}

// The datasheet, the docs and the doc of a source name datasheet records:
// one that names nothing, or a record of another kind, is
// electronics.reference_unknown; the datasheet IDs join the model's IDs.
// TRLC-LINKS: REQ-EMG-374
func TestAValueSourceNamesADatasheetRecord(t *testing.T) {
	diags := electronicsFindings(t,
		electronicsEdit(regDatasheet, "    datasheet: DS-GONE\n"),
		electronicsEdit("    docs: [DS-SOT223-THERMAL]\n", "    docs: [PART-TEMP]\n"),
		electronicsEdit("source: {doc: DS-SOT223-THERMAL,", "source: {doc: DS-GONE,"),
		electronicsEdit("source: {doc: DS-EEPROM-FAMILY,", "source: {doc: VER-NODE-BRINGUP,"))
	rule{"unknown datasheet records", codeElectronicsReference, SeverityError}.expectAt(t, diags, "electronics.parts[0].datasheet", "electronics.parts[0].docs[0]", "electronics.parts[0].thermal.source.doc", "electronics.parts[2].supplyPins[0].source.doc")
	duplicate := electronicsFindings(t, electronicsEdit("  - id: DS-EEPROM-FAMILY\n", "  - id: DS-TEMP-I2C-01\n"))
	if !hasFinding(duplicate, finding{"model.duplicate_id", "", "DS-TEMP-I2C-01"}) {
		t.Errorf("a datasheet ID given twice is no duplicate:\n%s", diagLines(duplicate))
	}
}

// A part without a datasheet whose supply pin, thermal or regulator values
// name no doc in their source is electronics.datasheet_missing, once per
// part, naming those groups; values cited from a doc, a part with only an
// I2C address and the committed fixture are no finding.
// TRLC-LINKS: REQ-EMG-375
func TestAPartWithLimitsButNoDatasheetIsAWarning(t *testing.T) {
	if diags := electronicsFindings(t); len(diags) != 0 {
		t.Fatalf("the fixture has findings:\n%s", diagLines(diags))
	}
	reg := electronicsFindings(t, electronicsEdit(regDatasheet, ""))
	rule{"PART-REG without datasheet", codeDatasheetMissing, SeverityWarning}.expectAt(t, reg, "electronics.parts[0]")
	if !hasFinding(reg, finding{codeDatasheetMissing, "electronics.parts[0]", "supplyPins[0], regulator"}) || hasFinding(reg, finding{codeDatasheetMissing, "", "thermal"}) {
		t.Errorf("the finding does not name supplyPins[0] and regulator only:\n%s", diagLines(reg))
	}
	temp := electronicsFindings(t, electronicsEdit(tempDatasheet, ""))
	rule{"PART-TEMP without datasheet", codeDatasheetMissing, SeverityWarning}.expectAt(t, temp, "electronics.parts[1]")
	if !hasFinding(temp, finding{codeDatasheetMissing, "electronics.parts[1]", "supplyPins[0] values"}) || hasFinding(temp, finding{codeDatasheetMissing, "", "i2c"}) {
		t.Errorf("the finding does not name supplyPins[0] only:\n%s", diagLines(temp))
	}
	onlyI2C := electronicsFindings(t, electronicsEdit("  datasheets:\n",
		"  - {id: PART-IO, mpn: IO-1, manufacturer: X, lifecycle: active, exportClass: EAR99, footprint: F, value: V, i2c: {interface: HWIF-HOST-I2C, address: 0x20}}\n  datasheets:\n"))
	if got := ofCode(onlyI2C, codeDatasheetMissing); len(got) != 0 {
		t.Errorf("a part with only an I2C address asks for a datasheet:\n%s", diagLines(got))
	}
}

// Each value group of a part with a datasheet that has no source is
// electronics.value_unsourced at the group; a part without a datasheet is
// not asked.
// TRLC-LINKS: REQ-EMG-376
func TestAValueOfAPartWithADatasheetNeedsASource(t *testing.T) {
	diags := electronicsFindings(t,
		electronicsEdit("    regulator: {dropoutV: 1.1", "    - {pin: VCTRL, maxV: 6.0}\n    regulator: {dropoutV: 1.1"),
		electronicsEdit(regRegulator, "}"),
		electronicsEdit(regThermal, "}"),
		electronicsEdit(tempI2C, "}"))
	rule{"unsourced values", codeValueUnsourced, SeverityWarning}.expectAt(t, diags, "electronics.parts[0].regulator", "electronics.parts[0].supplyPins[1]", "electronics.parts[0].thermal", "electronics.parts[1].i2c")
	noSheet := electronicsFindings(t, electronicsEdit(regDatasheet, ""), electronicsEdit(regRegulator, "}"), electronicsEdit(regThermal, "}"))
	if got := ofCode(noSheet, codeValueUnsourced); len(got) != 0 {
		t.Errorf("a part without a datasheet is asked for sources:\n%s", diagLines(got))
	}
}

// A part whose datasheet record covers MPNs or patterns that its mpn
// matches none of (compared without case, * and ? as wildcards that also
// match a slash) is electronics.datasheet_mismatch; a record without covers
// is not asked.
// TRLC-LINKS: REQ-EMG-377
func TestAPartOutsideItsDatasheetCoversIsAWarning(t *testing.T) {
	other := electronicsFindings(t, electronicsEdit("    covers: [TEMP-I2C-01]\n", "    covers: [TEMP-I2C-02]\n"))
	rule{"a datasheet of another MPN", codeDatasheetMismatch, SeverityWarning}.expectAt(t, other, "electronics.parts[1].datasheet")
	if !hasFinding(other, finding{codeDatasheetMismatch, "", `"TEMP-I2C-01"`}) {
		t.Errorf("the finding does not name the MPN:\n%s", diagLines(other))
	}
	for name, edits := range map[string][]testutil.Edit{
		"lower case":        {electronicsEdit("    covers: [TEMP-I2C-01]\n", "    covers: [temp-i2c-01]\n")},
		"a ? wildcard":      {electronicsEdit("    covers: [LDO-3V3-EX*]\n", "    covers: [\"LDO-3V3-E?\"]\n")},
		"a slash in an MPN": {electronicsEdit("    mpn: LDO-3V3-EX\n", "    mpn: LDO-3V3-EX/NOPB\n")},
		"no covers":         {electronicsEdit("    covers: [TEMP-I2C-01]\n", "")},
	} {
		if got := ofCode(electronicsFindings(t, edits...), codeDatasheetMismatch); len(got) != 0 {
			t.Errorf("%s: %s", name, diagLines(got))
		}
	}
}

// A source an AI agent extracted from the text of a page, not off a graph,
// without a quote is electronics.source_quote_missing; a person's or a
// tool's source and a value read off a graph need none.
// TRLC-LINKS: REQ-EMG-379
func TestAnAIExtractedValueNeedsItsQuote(t *testing.T) {
	diags := electronicsFindings(t, electronicsEdit(tempPinQuote, ""), electronicsEdit(`quote: "GND 1001000 (48h)"`, `quote: "  "`))
	rule{"AI values without quote", codeSourceQuoteMissing, SeverityWarning}.expectAt(t, diags, "electronics.parts[1].i2c.source.quote", "electronics.parts[1].supplyPins[0].source.quote")
	tool := electronicsFindings(t, electronicsEdit(tempPinQuote+"by: ai", "by: tool"))
	if got := ofCode(tool, codeSourceQuoteMissing); len(got) != 0 {
		t.Errorf("a tool's source asks for a quote:\n%s", diagLines(got))
	}
}

// Only a person verifies a value: a verified.by that is an AI model, a bot
// account, an agent login or an agent actor is
// electronics.source_verified_not_person, an error; a person's login or
// name is no finding.
// TRLC-LINKS: REQ-EMG-380
func TestOnlyAPersonVerifiesAValue(t *testing.T) {
	for _, actor := range []string{"claude-opus-4", "renovate[bot]", "@ef-implementer", "openai/gpt-5"} {
		diags := electronicsFindings(t, electronicsEdit(regVerifiedBy, `verified: {by: "`+actor+`"`))
		rule{actor, codeSourceVerifiedNoPerson, SeverityError}.expectAt(t, diags, "electronics.parts[0].supplyPins[0].source.verified.by")
	}
	if got := ofCode(electronicsFindings(t, electronicsEdit(regVerifiedBy, `verified: {by: "Jane Doe"`)), codeSourceVerifiedNoPerson); len(got) != 0 {
		t.Errorf("a person's name is not a person:\n%s", diagLines(got))
	}
}

// Through Bundle the datasheet rules in rollout are warnings with maturity
// warn (ADR-EMG-095), so a model of v0.21 is not failed by them.
// TRLC-LINKS: REQ-EMG-375, REQ-EMG-376, REQ-EMG-377, REQ-EMG-379
func TestDatasheetRulesAreAtWarnThroughBundle(t *testing.T) {
	b, err := model.LoadBundle(testutil.ElectronicsFixture(t, electronicsEdit(regDatasheet, ""), electronicsEdit(tempI2C, "}"),
		electronicsEdit("    covers: [TEMP-I2C-01]\n", "    covers: [TEMP-I2C-02]\n"), electronicsEdit(tempPinQuote, "")))
	if err != nil {
		t.Fatal(err)
	}
	diags := Bundle(b)
	for _, code := range []string{codeDatasheetMissing, codeValueUnsourced, codeDatasheetMismatch, codeSourceQuoteMissing} {
		found := ofCode(diags, code)
		if len(found) != 1 || found[0].Severity != SeverityWarning || found[0].Maturity != string(MaturityWarn) {
			t.Errorf("%s through Bundle = %s", code, diagLines(found))
		}
	}
}
