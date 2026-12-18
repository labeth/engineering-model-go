// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
)

// The paths of the documents of the example unit that the tests edit.
const (
	qualDoc = "model/qualification.yml"
	elecDoc = "model/electronics.yml"
)

// exampleFindings are the qualification findings of the example unit.
var exampleFindings = []string{
	"qualification.condition_uncovered@qualification.profiles[0].conditions[4]",
	"qualification.evidence_class_exceeds_model@qualification.items[4].runs[0].evidence[0]",
	"qualification.export_class_exceeds_product@electronics.parts[3]",
	"qualification.item_suspect@qualification.items[0]",
	"qualification.part_not_approved@electronics.parts[0].qualification.approval",
	"qualification.part_source_unauthorised@electronics.parts[2].qualification.channel",
	"qualification.part_temperature_outside_environment@electronics.parts[0].tempRangeC",
	"qualification.requirement_unqualified@requirements[5]",
	"qualification.requirement_unqualified@requirements[6]",
}

// severityOfFinding is a finding's severity, maturity and whether it has a
// remedy.
func severityOfFinding(d Diagnostic) string {
	return fmt.Sprintf("%s %s %s %v", d.Code, d.Severity, d.Maturity, d.Remedy != "")
}

// The qualification example, a valid model, reports each qualification
// check in rollout once, a warning at warn in v0.22.
// TRLC-LINKS: REQ-EMG-392, REQ-EMG-393, REQ-EMG-394, REQ-EMG-395, REQ-EMG-396, REQ-EMG-397, REQ-EMG-398
func TestTheQualificationExampleReportsEachCheck(t *testing.T) {
	diags := qualFindings(qualBundle(t))
	eq(t, strings.Join(findingKeys(diags), "\n"), strings.Join(exampleFindings, "\n"))
	for _, d := range diags {
		eq(t, severityOfFinding(d), d.Code+" warning warn true")
	}
}

// basisText is the fields of a basis the tests read.
func basisText(cb model.CertificationBasis) string {
	return fmt.Sprintf("%s %s %s/%s %s %s %s %s", cb.Product, cb.Domain, cb.Export.Class, cb.Export.Basis, cb.Baseline.Revision,
		cb.Baseline.Firmware[0].Version, cb.Baseline.Enclosure.Version, cb.Standards[0].Standard)
}

// The qualification document reads back as written.
// TRLC-LINKS: REQ-EMG-390
func TestTheQualificationDocumentReadsBack(t *testing.T) {
	q := qualBundle(t).Qualification.Qualification
	eq(t, fmt.Sprintf("%d %d %d %d", len(q.Bases), len(q.Profiles), len(q.Items), len(q.Sensitivity)), "1 3 7 1")
	eq(t, basisText(q.Bases[0]), "HW-LOGGER-UNIT ground_vehicle uncontrolled/trade_compliance B v0.5.0 B quals::STD-MIL-STD-810H")
	salt, high, store := q.Profiles[0].Conditions[5], q.Profiles[0].Conditions[0], q.Profiles[0].Conditions[2]
	eq(t, fmt.Sprintf("%s %v %s %v", salt.ID, salt.Applicable(), salt.Decision, high.Applicable()), "SALT-FOG false DEC-TAILOR-LGU true")
	eq(t, fmt.Sprintf("%d %g %g", len(store.Clauses), *store.Quantity.Min, *store.Quantity.Max), "2 -51 71")
	rs := q.Items[5].Runs[0]
	eq(t, fmt.Sprintf("%s %s %s %s", rs.Status, rs.Deviation.Ref.Ref, rs.Evidence[0].XRef.ID, rs.By.Kind), "passed_with_deviation RFD-LGU-004 EMITR-LGU-RS103 person")
	eq(t, fmt.Sprintf("%s %s %s", q.Items[3].Board, q.Items[4].Port, q.Items[0].Runs[0].Envelope[0].Kind), "BRD-SENSOR HWIF-VEHICLE-28V temperature")
}

// partText is the qualification fields of a part the tests read.
func partText(p model.Part) string {
	r := p.TempRangeC
	return fmt.Sprintf("%s|%s|%s|%s|%s|%s", r.Param, r.BoundSource(false), r.BoundSource(true), p.Qualification.Grade, p.Qualification.Channel, p.Export.Jurisdiction)
}

// The qualification fields of a part, a board and a hardware interface read
// back as written.
// TRLC-LINKS: REQ-EMG-391
func TestThePartBoardAndInterfaceFieldsReadBack(t *testing.T) {
	b := qualBundle(t)
	parts := b.Electronics.Electronics.Parts
	eq(t, partText(parts[1]), "tamb|MCU-EX-32 datasheet rev F, page 1|MCU-EX-32-EP addendum rev A, page 3|military|franchised|eu-dual-use")
	eq(t, partText(parts[0]), "tj|LDO-EX-33 datasheet rev C, page 2, recommended operating conditions|LDO-EX-33 datasheet rev C, page 2, recommended operating conditions|commercial|authorised|eu-dual-use")
	main := b.Electronics.Electronics.Boards[0]
	eq(t, fmt.Sprintf("%g %g", *main.AmbientMinC, *main.InternalRiseC), "-46 15")
	ifs := b.Architecture.AuthoredArchitecture.HardwareInterfaces
	eq(t, fmt.Sprintf("%v %v", ifs[0].External, ifs[2].External), "true false")
}

// schemaCase is an edit the schema refuses and the field its error names.
type schemaCase struct {
	name string
	edit qualEdit
	want string
}

// schemaCases are the edits the schema refuses.
var schemaCases = []schemaCase{
	{"suspect is derived", qualEdit{qualDoc, "status: claimed", "status: suspect"}, "status"},
	{"a deviation needs its text", qualEdit{qualDoc, "      deviation: {text: One frequency band was run at a lower field strength, ", "      deviationX: {text: x, "}, "deviation"},
	{"a person's run has no tool result", qualEdit{qualDoc, "      status: claimed\n", "      status: claimed\n      toolResult: pass\n"}, "toolResult"},
	{"a temperature is in degrees Celsius", qualEdit{qualDoc, "{kind: temperature, max: 49, unit: degC}", "{kind: temperature, max: 49, unit: K}"}, "unit"},
	{"a manifest is a sha256", qualEdit{qualDoc, `manifest: "sha256:1111111111111111111111111111111111111111111111111111111111111111"`, `manifest: "md5:1111"`}, "manifest"},
	{"an item ID starts with QI-", qualEdit{qualDoc, "id: QI-TEMP-OP-LOW", "id: QX-TEMP-OP-LOW"}, "id"},
	{"a run says who ran it", qualEdit{qualDoc, "      by: {kind: agent, who: example-agent, role: implementer}\n      date: \"2027-03-15\"", "      date: \"2027-03-15\""}, "by"},
	{"a runner is a person, agent or tool", qualEdit{qualDoc, "by: {kind: agent, who: example-agent, role: implementer}\n      date: \"2027-03-15\"", "by: {kind: robot, who: x}\n      date: \"2027-03-15\""}, "kind"},
	{"an approval status is known", qualEdit{elecDoc, "approval: {status: nonstandard,", "approval: {status: maybe,"}, "status"},
	{"a source channel is known", qualEdit{elecDoc, "channel: broker", "channel: market"}, "channel"},
	{"a range parameter is known", qualEdit{elecDoc, "param: tj,", "param: tx,"}, "param"},
	{"an export basis is vendor or trade compliance", qualEdit{elecDoc, "class: dual-use, basis: vendor", "class: dual-use, basis: ai"}, "basis"},
	{"an internal rise is not negative", qualEdit{elecDoc, "internalRiseC: 15", "internalRiseC: -5"}, "internalRiseC"},
}

// The schema refuses a run status the engine derives, an incomplete run and
// values outside the vocabularies.
// TRLC-LINKS: REQ-EMG-390, REQ-EMG-391
func TestTheQualificationSchemaRefusesBadRecords(t *testing.T) {
	for _, tc := range schemaCases {
		t.Run(tc.name, func(t *testing.T) {
			err := fmt.Sprint(qualLoadError(t, tc.edit))
			eq(t, fmt.Sprint(strings.Contains(err, "CUE schema validation failed") && strings.Contains(err, tc.want)), "true")
		})
	}
}

// refCase is an edit that leaves a reference unresolved and its path.
type refCase struct {
	edit qualEdit
	path string
}

// refCases are the edits that leave one reference unresolved.
var refCases = []refCase{
	{qualEdit{qualDoc, "product: HW-LOGGER-UNIT", "product: HW-GONE"}, "qualification.bases[0].product"},
	{qualEdit{qualDoc, "obligation: OBL-CONTRACT-LGU", "obligation: OBL-GONE"}, "qualification.bases[0].obligation"},
	{qualEdit{qualDoc, "profile: ENV-LGU-CLIMATIC}", "profile: ENV-GONE}"}, "qualification.bases[0].standards[0].profile"},
	{qualEdit{qualDoc, "firmware: [{unit: FU-LOGGER-FW, version: v0.5.0}]\n      enclosure", "firmware: [{unit: FU-GONE, version: v0.5.0}]\n      enclosure"}, "qualification.bases[0].baseline.firmware[0].unit"},
	{qualEdit{qualDoc, "basis: CB-LGU\n    appliesTo: [HW-LOGGER-UNIT]\n    phases", "basis: CB-GONE\n    appliesTo: [HW-LOGGER-UNIT]\n    phases"}, "qualification.profiles[0].basis"},
	{qualEdit{qualDoc, "appliesTo: [HWIF-VEHICLE-28V]", "appliesTo: [REQ-LGU-001]"}, "qualification.profiles[2].appliesTo[0]"},
	{qualEdit{qualDoc, "requirements: [REQ-LGU-007]", "requirements: [REQ-GONE]"}, "qualification.profiles[0].conditions[4].requirements[0]"},
	{qualEdit{qualDoc, "decision: DEC-TAILOR-LGU", "decision: DEC-GONE"}, "qualification.profiles[0].conditions[5].decision"},
	{qualEdit{qualDoc, "condition: ENV-LGU-CLIMATIC/TEMP-OP-LOW", "condition: ENV-LGU-CLIMATIC/TEMP-GONE"}, "qualification.items[1].condition"},
	{qualEdit{qualDoc, "board: BRD-SENSOR\n", "board: BRD-GONE\n"}, "qualification.items[3].board"},
	{qualEdit{qualDoc, "    port: HWIF-VEHICLE-28V\n    family: emc-conducted", "    port: HWIF-SENSOR-LINK\n    family: emc-conducted"}, "qualification.items[4].port"},
	{qualEdit{qualDoc, "ports: [HWIF-VEHICLE-28V]\n      requirements: [REQ-LGU-004]", "ports: [HWIF-GONE]\n      requirements: [REQ-LGU-004]"}, "qualification.profiles[1].conditions[0].ports[0]"},
	{qualEdit{qualDoc, "boards: [{board: BRD-SENSOR, revision: A,", "boards: [{board: BRD-GONE, revision: A,"}, "qualification.items[3].runs[0].configuration.boards[0].board"},
	{qualEdit{qualDoc, "clauses: [quals::STD-MIL-STD-810H/507.6]", "clauses: [STD-LOCAL/507.6]"}, "qualification.profiles[0].conditions[4].clauses[0]"},
}

// Each reference field of the document names a record of a kind it takes.
// TRLC-LINKS: REQ-EMG-390
func TestQualificationReferencesResolve(t *testing.T) {
	for _, tc := range refCases {
		diags := qualFindings(qualBundle(t, tc.edit))
		mustFind(t, diags, codeQualReference+"@"+tc.path)
		eq(t, fmt.Sprintf("%s %d", tc.path, codeCount(diags, codeQualReference)), tc.path+" 1")
	}
	says(t, qualFindings(qualBundle(t, refCases[10].edit)), [2]string{codeQualReference + "@qualification.items[4].port", "without external: true"})
	eq(t, fmt.Sprint(codeCount(qualFindings(qualBundle(t)), codeQualReference)), "0")
}

// tempKey is the key of the temperature finding of a part.
func tempKey(part int) string {
	return fmt.Sprintf("%s@electronics.parts[%d].tempRangeC", codeQualPartTemperature, part)
}

// A part whose range does not cover the operating temperature of the
// profiles is reported with the conditions and the derived envelope; a
// storage condition is not compared.
// TRLC-LINKS: REQ-EMG-392
func TestPartTemperatureAgainstTheOperatingProfile(t *testing.T) {
	diags := qualFindings(qualBundle(t))
	for _, text := range []string{"part PART-LDO is rated 0 to 125 °C (tj, LDO-EX-33 datasheet rev C, page 2, recommended operating conditions)",
		"the low end -46 °C (ENV-LGU-CLIMATIC/TEMP-OP-LOW) that CB-LGU asks for",
		"the derived envelope of HW-LOGGER-UNIT is 0 to 85 °C, limited by PART-LDO (low) and PART-RADIO (high)"} {
		says(t, diags, [2]string{tempKey(0), text})
	}
	eq(t, fmt.Sprint(codeCount(diags, codeQualPartTemperature)), "1")
	cold := qualFindings(qualBundle(t, qualEdit{elecDoc, "param: tj, min: 0,", "param: tj, min: -48,"}))
	eq(t, fmt.Sprint(codeCount(cold, codeQualPartTemperature)), "0")
}

// The internal rise of the boards adds to the hot end, and the matrix
// gives the envelope.
// TRLC-LINKS: REQ-EMG-392
func TestTheHotEndIncludesTheInternalRise(t *testing.T) {
	hot := qualFindings(qualBundle(t, qualEdit{elecDoc, "{min: -55, max: 85, source:", "{min: -55, max: 60, source:"}))
	says(t, hot, [2]string{tempKey(3), "the high end 64 °C (49 °C and the internal rise of 15 °C) (ENV-LGU-CLIMATIC/TEMP-OP-HIGH)"})
	edge := qualFindings(qualBundle(t, qualEdit{elecDoc, "{min: -55, max: 85, source:", "{min: -55, max: 64, source:"}))
	absent(t, edge, tempKey(3))
	env := BuildQualificationMatrix(qualBundle(t)).Envelopes[0]
	eq(t, fmt.Sprintf("%g %g %g %g %g %v %v", *env.RequiredMinC, *env.RequiredMaxC, *env.InternalRiseC, *env.MinC, *env.MaxC, env.LowLimitedBy, env.HighLimitedBy),
		"-46 49 15 0 85 [PART-LDO] [PART-RADIO]")
}

// suspectKey is the key of the suspect finding of an item.
func suspectKey(item int) string {
	return fmt.Sprintf("%s@qualification.items[%d]", codeQualItemSuspect, item)
}

// rowState is the state of a row and why.
func rowState(r QualificationRow) string {
	current := len(r.Runs) > 0 && r.Runs[0].Current
	return fmt.Sprintf("%s carried=%v by=%s current=%v", r.State, r.CarriedOver, r.CarriedBy, current)
}

// An item whose last result is on a configuration that changed in its
// scope is suspect, with what changed; a board item compares its board
// only.
// TRLC-LINKS: REQ-EMG-393
func TestAnItemIsSuspectWhenItsConfigurationChanged(t *testing.T) {
	says(t, qualFindings(qualBundle(t)), [2]string{suspectKey(0), "product revision A, now B; FU-LOGGER-FW firmware v0.4.0, now v0.5.0; BRD-MAIN revision A, now B; BRD-MAIN release manifest sha256:111111111111, now sha256:a20085d7196e"})
	m := BuildQualificationMatrix(qualBundle(t))
	eq(t, rowState(rowOf(t, m, "QI-VIBRATION")), "passed carried=true by= current=true")
	eq(t, rowState(rowOf(t, m, "QI-CE102")), "passed carried=false by= current=true")
	eq(t, rowState(rowOf(t, m, "QI-TEMP-STORE")), "passed carried=false by= current=true")
	fw := qualFindings(qualBundle(t, qualEdit{qualDoc, "firmware: [{unit: FU-LOGGER-FW, version: v0.5.0}]\n      enclosure", "firmware: [{unit: FU-LOGGER-FW, version: v0.6.0}]\n      enclosure"}))
	says(t, fw, [2]string{suspectKey(2), "(FU-LOGGER-FW firmware v0.5.0, now v0.6.0)"})
	absent(t, fw, suspectKey(3))
	norelease := qualFindings(qualBundle(t, qualEdit{elecDoc, "    release: {status: draft, dir: release/BRD-SENSOR/A}\n", ""}))
	says(t, norelease, [2]string{suspectKey(3), "now none"})
}

// A release manifest that changed makes the items that pin it suspect.
// TRLC-LINKS: REQ-EMG-393
func TestARewrittenReleaseManifestMakesItsItemsSuspect(t *testing.T) {
	unit := qualUnit(t)
	if err := os.WriteFile(filepath.Join(unit, "release", "BRD-SENSOR", "A", "manifest.json"), []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	b, err := model.LoadBundle(filepath.Join(unit, "engmod.yml"))
	if err != nil {
		t.Fatal(err)
	}
	diags := qualFindings(b)
	says(t, diags, [2]string{suspectKey(2), "BRD-SENSOR release manifest sha256:4f52aea09228, now sha256:"})
	says(t, diags, [2]string{suspectKey(3), "BRD-SENSOR release manifest sha256:4f52aea09228, now sha256:"})
}

// deltaEdit adds a delta of QI-TEMP-OP-HIGH with the disposition, accepted
// by the actor, to the revision.
func deltaEdit(disposition, actor, revision string) qualEdit {
	return qualEdit{qualDoc, "  sensitivity:\n", "  deltas:\n  - id: DELTA-LGU-B\n    infoClass: {level: CR}\n" +
		"    change: {system: plm, kind: ecp, ref: ECP-LGU-007, version: \"1\"}\n" +
		"    configuration: {item: HW-LOGGER-UNIT, revision: " + revision + "}\n" +
		"    dispositions:\n    - {item: QI-TEMP-OP-HIGH, disposition: " + disposition + ", rationale: The thermal analysis TA-LGU-2 shows a lower dissipation.}\n" +
		"    acceptedBy: {actor: \"" + actor + "\", date: \"2027-03-20\", statement: Accepted., role: qualification engineer, independence: other-person}\n  sensitivity:\n"}
}

// highState is the state of QI-TEMP-OP-HIGH with the edits, and whether it
// is reported suspect.
func highState(t *testing.T, edits ...qualEdit) string {
	b := qualBundle(t, edits...)
	return fmt.Sprintf("%s reported=%v", rowState(rowOf(t, BuildQualificationMatrix(b), "QI-TEMP-OP-HIGH")), findingAt(qualFindings(b), suspectKey(0)) != nil)
}

// A delta accepted by a person that disposes of a suspect item as
// unaffected, analysis or similarity carries its result over; retest, an
// agent's acceptance or a delta to another configuration does not.
// TRLC-LINKS: REQ-EMG-393
func TestAnAcceptedDeltaCarriesAResultOver(t *testing.T) {
	for _, disposition := range []string{"unaffected", "analysis", "similarity"} {
		eq(t, disposition+" "+highState(t, deltaEdit(disposition, "@qualification-engineer", "B")), disposition+" passed carried=true by=DELTA-LGU-B current=false reported=false")
	}
	eq(t, highState(t, deltaEdit("retest", "@qualification-engineer", "B")), "suspect carried=false by= current=false reported=true")
	eq(t, highState(t, deltaEdit("analysis", "claude-opus", "B")), "suspect carried=false by= current=false reported=true")
	eq(t, highState(t, deltaEdit("analysis", "@qualification-engineer", "C")), "suspect carried=false by= current=false reported=true")
}

// unqualifiedKey is the key of the unqualified finding of a requirement.
func unqualifiedKey(req int) string {
	return fmt.Sprintf("%s@requirements[%d]", codeQualRequirementUnqualified, req)
}

// A requirement with a test or analysis method and no item that passes on
// the current configuration is reported; one whose item is suspect is not,
// so it is not reported twice.
// TRLC-LINKS: REQ-EMG-394
func TestARequirementWithNoPassingItemIsUnqualified(t *testing.T) {
	diags := qualFindings(qualBundle(t))
	says(t, diags, [2]string{unqualifiedKey(5), "requirement REQ-LGU-006 (analysis, test) has no qualification item that passes on the current configuration: its items are QI-SURGE claimed"})
	says(t, diags, [2]string{unqualifiedKey(6), "no qualification item names it"})
	eq(t, fmt.Sprint(codeCount(diags, codeQualRequirementUnqualified)), "2")
	passed := qualBundle(t, qualEdit{qualDoc, "      status: claimed\n      by: {kind: agent, who: example-agent, role: implementer}\n      date: \"2027-03-15\"\n",
		"      status: passed\n      by: {kind: person, who: \"@power-engineer\"}\n      date: \"2027-03-15\"\n      acceptedBy: {actor: \"@power-engineer\", date: \"2027-03-16\", statement: The analysis holds., independence: author}\n"})
	absent(t, qualFindings(passed), unqualifiedKey(5))
	inspection := qualFindings(qualBundle(t, qualEdit{"model/requirements.yml", "  verificationMethods: [test]\n  verificationCriteria: The unit meets its functional check after MIL-STD-810H method 507.6.", "  verificationMethods: [inspection]\n  verificationCriteria: The unit meets its functional check after MIL-STD-810H method 507.6."}))
	absent(t, inspection, unqualifiedKey(6))
}

// A requirement whose result runs are planned again reports its planned
// items.
// TRLC-LINKS: REQ-EMG-394
func TestARequirementWithPlannedItemsIsUnqualified(t *testing.T) {
	b := qualBundle(t, qualEdit{qualDoc, "      status: passed\n      by: {kind: person, who: \"@test-engineer\", role: test engineer}\n      date: \"2027-02-01\"", "      status: planned\n      by: {kind: person, who: \"@test-engineer\", role: test engineer}\n      date: \"2027-02-01\""})
	says(t, qualFindings(b), [2]string{unqualifiedKey(0), "its items are QI-TEMP-OP-HIGH planned, QI-TEMP-OP-LOW planned"})
}

// An applicable condition without an item, and a condition tailored out
// without a reason, are uncovered.
// TRLC-LINKS: REQ-EMG-395
func TestAConditionNeitherCoveredNorTailoredOut(t *testing.T) {
	diags := qualFindings(qualBundle(t))
	eq(t, mustFind(t, diags, codeQualConditionUncovered+"@qualification.profiles[0].conditions[4]").Message, "condition ENV-LGU-CLIMATIC/HUMIDITY is neither covered by a qualification item nor tailored out")
	eq(t, fmt.Sprint(codeCount(diags, codeQualConditionUncovered)), "1")
	unreasoned := qualFindings(qualBundle(t, qualEdit{qualDoc, "      reason: The unit is installed inside the crew compartment and not exposed to salt spray (SPEC-LGU-ENV section 3.2).\n", ""}))
	says(t, unreasoned, [2]string{codeQualConditionUncovered + "@qualification.profiles[0].conditions[5].reason", "ENV-LGU-CLIMATIC/SALT-FOG is tailored out (applicable: false) without a reason"})
}

// The keys and edits of the part approval tests.
const (
	ldoApproval     = codeQualPartNotApproved + "@electronics.parts[0].qualification.approval"
	capApproval     = codeQualPartNotApproved + "@electronics.parts[4].qualification.approval"
	sensorSource    = codeQualPartSourceUnauthorised + "@electronics.parts[2].qualification.channel"
	capApprovalLine = "      approval: {status: preferred, list: {system: plm, kind: ppsl, ref: PPSL-LGU, version: \"3\"}}\n"
)

// A part that is not approved is reported for each basis.
// TRLC-LINKS: REQ-EMG-396
func TestAPartNotApproved(t *testing.T) {
	diags := qualFindings(qualBundle(t))
	eq(t, mustFind(t, diags, ldoApproval).Message, "part PART-LDO is nonstandard without the decision that approves it (CB-LGU)")
	absent(t, qualFindings(qualBundle(t, qualEdit{elecDoc, "approval: {status: nonstandard, list:", "approval: {status: nonstandard, decision: DEC-TAILOR-LGU, list:"})), ldoApproval)
	for _, status := range []string{"prohibited", "pending"} {
		edit := qualEdit{elecDoc, "approval: {status: preferred,", "approval: {status: " + status + ","}
		says(t, qualFindings(qualBundle(t, edit)), [2]string{capApproval, "is " + status + " on the approved parts list"})
	}
	says(t, qualFindings(qualBundle(t, qualEdit{elecDoc, capApprovalLine, ""})), [2]string{capApproval, "has no approval status"})
	nopolicy := qualEdit{qualDoc, "    partsPolicy:\n      list: {system: plm, kind: ppsl, ref: PPSL-LGU, version: \"3\"}\n      brokerAllowed: false\n", ""}
	absent(t, qualFindings(qualBundle(t, qualEdit{elecDoc, capApprovalLine, ""}, nopolicy)), capApproval)
}

// A part from a broker the policy does not allow, or that no decision
// approves, is reported.
// TRLC-LINKS: REQ-EMG-396
func TestAPartFromAnUnauthorisedSource(t *testing.T) {
	eq(t, mustFind(t, qualFindings(qualBundle(t)), sensorSource).Message, "part PART-SENSOR comes from a broker, which the parts policy does not allow (CB-LGU)")
	allowed := qualEdit{qualDoc, "brokerAllowed: false", "brokerAllowed: true"}
	says(t, qualFindings(qualBundle(t, allowed)), [2]string{sensorSource, "without the decision that approves it"})
	broker := qualEdit{elecDoc, "      approval: {status: approved, list: {system: plm, kind: ppsl, ref: PPSL-LGU, version: \"3\"}}\n      channel: broker", "      approval: {status: approved, decision: DEC-TAILOR-LGU, list: {system: plm, kind: ppsl, ref: PPSL-LGU, version: \"3\"}}\n      channel: broker"}
	absent(t, qualFindings(qualBundle(t, allowed, broker)), sensorSource)
}

// The keys and edits of the evidence class tests.
const (
	ce102Evidence = codeQualEvidenceClass + "@qualification.items[4].runs[0].evidence[0]"
	lowItemClass  = codeQualEvidenceClass + "@qualification.items[1].infoClass"
	lowItemLine   = "  - id: QI-TEMP-OP-LOW\n    infoClass: {level: CR}"
)

// Evidence, a level reference or a record above the information class of
// the model is reported unless it is an xref alone.
// TRLC-LINKS: REQ-EMG-397
func TestEvidenceAboveTheModelClass(t *testing.T) {
	diags := qualFindings(qualBundle(t))
	says(t, diags, [2]string{ce102Evidence, "evidence of QI-CE102 has the information class CC, above the class CR of the model (DEC-INFO-CLASS)"})
	eq(t, fmt.Sprint(codeCount(diags, codeQualEvidenceClass)), "1")
	level := qualEdit{qualDoc, "levelRef: {what: tailored field strengths, xref: {env: restricted-cc, id: EMC-LIMITS-LGU}, infoClass: {level: CC}}",
		"levelRef: {what: tailored field strengths, extRef: {system: plm, kind: document, ref: EMC-LIMITS-LGU, version: \"1\"}, infoClass: {level: CC}}"}
	mustFind(t, qualFindings(qualBundle(t, level)), codeQualEvidenceClass+"@qualification.profiles[1].conditions[1].levelRef")
	mustFind(t, qualFindings(qualBundle(t, qualEdit{qualDoc, lowItemLine, "  - id: QI-TEMP-OP-LOW\n    infoClass: {level: XC}"})), lowItemClass)
	says(t, qualFindings(qualBundle(t, qualEdit{qualDoc, lowItemLine, "  - id: QI-TEMP-OP-LOW\n    infoClass: {level: SECRET}"})), [2]string{lowItemClass, "which the ladder CU < CR < CC < XC does not list"})
}

// Without the ladder or the class of the model nothing is compared.
// TRLC-LINKS: REQ-EMG-397
func TestEvidenceClassNeedsTheLadderAndTheModelClass(t *testing.T) {
	noLadder := qualFindings(qualBundle(t, qualEdit{qualDoc, "    infoClass: [CU, CR, CC, XC]\n", ""}))
	noCeiling := qualFindings(qualBundle(t, qualEdit{"model/decisions.yml", "Information class: CR (the example's own ladder is CU, CR, CC, XC)", "Class: CR"}))
	eq(t, fmt.Sprintf("%d %d", codeCount(noLadder, codeQualEvidenceClass), codeCount(noCeiling, codeQualEvidenceClass)), "0 0")
}

// tierProduct are the edits that raise the example to tier product.
var tierProduct = []qualEdit{{"engmod.yml", "  tier: prototype", "  tier: product"}, {"model/decisions.yml", "    Tier: prototype", "    Tier: product"}}

// A part's export class above the product's is reported; at tier product
// an export class still pending is a warning.
// TRLC-LINKS: REQ-EMG-398
func TestAPartExportClassAgainstTheProduct(t *testing.T) {
	diags := qualFindings(qualBundle(t))
	says(t, diags, [2]string{codeQualExportExceeds + "@electronics.parts[3]", "part PART-RADIO has the export class dual-use, above the class uncontrolled of product HW-LOGGER-UNIT (CB-LGU)"})
	eq(t, fmt.Sprint(codeCount(diags, codeQualExportPending)), "0")
	d := mustFind(t, qualFindings(qualBundle(t, tierProduct...)), codeQualExportPending+"@electronics.parts[4]")
	eq(t, string(d.Severity)+" "+d.Message, "warning the export class of part PART-CAP is pending at tier product (CB-LGU)")
	noLadder := qualFindings(qualBundle(t, qualEdit{qualDoc, "    exportClass: [uncontrolled, dual-use, military]\n", ""}))
	eq(t, fmt.Sprint(codeCount(noLadder, codeQualExportExceeds)), "0")
}

// A product whose export class is not set is pending at tier product, and
// no part is compared with it.
// TRLC-LINKS: REQ-EMG-398
func TestAProductExportClassNotSetAtTierProduct(t *testing.T) {
	notSet := qualFindings(qualBundle(t, append(tierProduct, qualEdit{qualDoc, "      class: uncontrolled\n      basis: trade_compliance", "      class: not-set\n      basis: trade_compliance"})...))
	says(t, notSet, [2]string{codeQualExportPending + "@qualification.bases[0].export", "the export class of product HW-LOGGER-UNIT is not-set at tier product"})
	absent(t, notSet, codeQualExportExceeds+"@electronics.parts[3]")
}

// The edits that leave the result of QI-VIBRATION unaccepted and have an
// AI model accept the result of QI-CE102.
var (
	vibrationUnaccepted = qualEdit{qualDoc, "      acceptedBy: {actor: \"@qualification-engineer\", date: \"2027-02-12\", statement: The vibration test of the sensor board passed., role: qualification engineer, independence: other-person}\n", ""}
	ce102ByAnAgent      = qualEdit{qualDoc, "acceptedBy: {actor: \"@qualification-engineer\", date: \"2027-03-11\"", "acceptedBy: {actor: claude-opus, date: \"2027-03-11\""}
)

// A passed, passed_with_deviation or failed run needs the complete
// acceptance of a person, an error outside the rollout; a claimed run does
// not.
// TRLC-LINKS: REQ-EMG-399
func TestAResultNeedsTheAcceptanceOfAPerson(t *testing.T) {
	diags := qualFindings(qualBundle(t, vibrationUnaccepted, ce102ByAnAgent))
	unaccepted := mustFind(t, diags, codeQualResultUnaccepted+"@qualification.items[3].runs[0].acceptedBy")
	eq(t, severityOfFinding(unaccepted), "qualification.result_unaccepted error  true")
	says(t, diags, [2]string{unaccepted.Code + "@" + unaccepted.Path, "a run of qualification item QI-VIBRATION is passed without the acceptance of the person who set it"})
	eq(t, string(mustFind(t, diags, "acceptance.actor_not_person@qualification.items[4].runs[0].acceptedBy.actor").Severity), "error")
	eq(t, fmt.Sprint(codeCount(diags, codeQualResultUnaccepted)), "1")
	eq(t, fmt.Sprint(codeCount(qualFindings(qualBundle(t)), codeQualResultUnaccepted)), "0")
	mustFind(t, qualFindings(qualBundle(t, qualEdit{qualDoc, "      status: claimed\n", "      status: failed\n"})), codeQualResultUnaccepted+"@qualification.items[6].runs[0].acceptedBy")
	noIndependence := qualEdit{qualDoc, "statement: The storage test passed on revision B., role: qualification engineer, independence: other-person}", "statement: The storage test passed on revision B., role: qualification engineer}"}
	says(t, qualFindings(qualBundle(t, noIndependence)), [2]string{codeQualResultUnaccepted + "@qualification.items[2].runs[0].acceptedBy", "independence"})
}

// rowText is the fields of a row the matrix test reads.
func rowText(r QualificationRow) string {
	return fmt.Sprintf("%s %s %s %s %d proposals=%v", r.Basis, r.Product, r.Clause, r.Family, len(r.Changes), r.Proposals)
}

// evidenceText is a piece of evidence of a row.
func evidenceText(e QualificationEvidence) string {
	return fmt.Sprintf("%s pinned=%v restricted=%v %s", e.Ref, e.Pinned, e.Restricted, e.What)
}

// The matrix gives each item its state on the current configuration, its
// runs with their evidence and the proposals of the sensitivity table.
// TRLC-LINKS: REQ-EMG-400
func TestTheQualificationMatrix(t *testing.T) {
	m := BuildQualificationMatrix(qualBundle(t))
	var states []string
	for _, r := range m.Rows {
		states = append(states, r.Item+"="+r.State)
	}
	eq(t, strings.Join(states, ","), "QI-TEMP-OP-HIGH=suspect,QI-TEMP-OP-LOW=planned,QI-TEMP-STORE=passed,QI-VIBRATION=passed,QI-CE102=passed,QI-RS103=passed_with_deviation,QI-SURGE=claimed")
	high := rowOf(t, m, "QI-TEMP-OP-HIGH")
	eq(t, rowText(high), "CB-LGU HW-LOGGER-UNIT quals::STD-MIL-STD-810H/501.7 thermal 4 proposals=[{SENS-FIRMWARE-THERMAL firmware  analysis}]")
	eq(t, high.Changes[1].Kind+" "+high.Runs[0].AcceptedBy, "firmware @qualification-engineer")
	eq(t, evidenceText(high.Runs[0].Evidence[0]), "plm:test-report:QTR-LGU-501@1 pinned=true restricted=false test report")
	eq(t, evidenceText(rowOf(t, m, "QI-RS103").Runs[0].Evidence[0]), "xref:restricted-cc/EMITR-LGU-RS103 pinned=false restricted=true EMI test report")
	ce := rowOf(t, m, "QI-CE102")
	eq(t, fmt.Sprintf("%s %s %d", ce.Port, ce.Family, len(ce.Proposals)), "HWIF-VEHICLE-28V emc-conducted 0")
}

// Only an accepted sensitivity row proposes, and a model without the
// document has an empty matrix.
// TRLC-LINKS: REQ-EMG-400
func TestTheMatrixProposalsAndAnEmptyMatrix(t *testing.T) {
	unaccepted := qualEdit{qualDoc, "    acceptedBy: {actor: \"@example-owner\", date: \"2026-12-18\", statement: Accepted for the example., role: owner, independence: author}\n", ""}
	high := rowOf(t, BuildQualificationMatrix(qualBundle(t, unaccepted)), "QI-TEMP-OP-HIGH")
	empty := BuildQualificationMatrix(model.Bundle{})
	eq(t, fmt.Sprintf("%d %d %d", len(high.Proposals), len(empty.Rows), len(empty.Envelopes)), "0 0 0")
}

// An item without a family takes the family of its clause in a standard
// catalog the bundle holds, local or of the dependency the alias names.
// TRLC-LINKS: REQ-EMG-391, REQ-EMG-400
func TestAnItemTakesTheFamilyOfItsClause(t *testing.T) {
	b := qualBundle(t, qualEdit{qualDoc, "    method: test\n    family: thermal\n    runs:", "    method: test\n    runs:"})
	b.Process.Process.Standards = []model.Standard{{ID: "STD-MIL-STD-810H", Clauses: []model.StandardClause{{ID: "501.7", Title: "High temperature", Family: "thermal-high"}}}}
	m := BuildQualificationMatrix(b)
	eq(t, rowOf(t, m, "QI-TEMP-OP-HIGH").Family+" "+rowOf(t, m, "QI-TEMP-OP-LOW").Family, "thermal-high thermal")
}

// The release manifest digest is the sha256 of the manifest of a folder
// inside the model.
// TRLC-LINKS: REQ-EMG-393
func TestReleaseManifestDigest(t *testing.T) {
	got, err := model.ReleaseManifestDigest(filepath.Join(qualUnit(t), "engmod.yml"), "release/BRD-SENSOR/A")
	eq(t, fmt.Sprintf("%s %v", got, err), "sha256:4f52aea09228263ff98a7dc7c4e57dc3c8d0174a1f06152e6d739cbaa0a168ab <nil>")
}

// A folder outside the model, a link and a missing manifest are errors.
// TRLC-LINKS: REQ-EMG-393
func TestReleaseManifestDigestRefusesAFolderOutsideTheModel(t *testing.T) {
	unit := qualUnit(t)
	if err := os.MkdirAll(filepath.Join(unit, "release", "L"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(unit, "release", "BRD-SENSOR", "A", "manifest.json"), filepath.Join(unit, "release", "L", "manifest.json")); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"", "../outside", "/abs", `release\BRD`, "release/NONE", "release/L"} {
		_, err := model.ReleaseManifestDigest(filepath.Join(unit, "engmod.yml"), dir)
		eq(t, fmt.Sprintf("%q %v", dir, err != nil), fmt.Sprintf("%q true", dir))
	}
}
