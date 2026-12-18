// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
)

// The qualification example reports each qualification check once, at warn
// in v0.22, and the two opt-in rules as errors.
// TRLC-LINKS: REQ-EMG-392, REQ-EMG-393, REQ-EMG-394, REQ-EMG-395, REQ-EMG-396, REQ-EMG-397, REQ-EMG-398, REQ-EMG-399
func TestTheQualificationExampleReportsEachCheck(t *testing.T) {
	diags := qualFindings(qualBundle(t))
	want := []string{
		"acceptance.actor_not_person@qualification.items[4].runs[0].acceptedBy.actor",
		"qualification.condition_uncovered@qualification.profiles[0].conditions[4]",
		"qualification.evidence_class_exceeds_model@qualification.items[4].runs[0].evidence[0]",
		"qualification.export_class_exceeds_product@electronics.parts[3]",
		"qualification.item_suspect@qualification.items[0]",
		"qualification.part_not_approved@electronics.parts[0].qualification.approval",
		"qualification.part_source_unauthorised@electronics.parts[2].qualification.channel",
		"qualification.part_temperature_outside_environment@electronics.parts[0].tempRangeC",
		"qualification.requirement_unqualified@requirements[5]",
		"qualification.requirement_unqualified@requirements[6]",
		"qualification.result_unaccepted@qualification.items[3].runs[0].acceptedBy",
	}
	if got := strings.Join(findingKeys(diags), "\n"); got != strings.Join(want, "\n") {
		t.Fatalf("findings:\n%s\nwant:\n%s", got, strings.Join(want, "\n"))
	}
	for _, d := range diags {
		optIn := d.Code == "qualification.result_unaccepted" || d.Code == "acceptance.actor_not_person"
		if optIn && (d.Severity != SeverityError || d.Maturity != "") {
			t.Errorf("%s at %s is %s with maturity %q, want an error not in rollout", d.Code, d.Path, d.Severity, d.Maturity)
		}
		if !optIn && (d.Severity != SeverityWarning || d.Maturity != string(MaturityWarn)) {
			t.Errorf("%s at %s is %s with maturity %q, want a warning at warn", d.Code, d.Path, d.Severity, d.Maturity)
		}
		if d.Remedy == "" && strings.HasPrefix(d.Code, "qualification.") {
			t.Errorf("%s at %s has no remedy", d.Code, d.Path)
		}
	}
}

// The qualification document and the qualification fields of a part, a
// board and a hardware interface read back as written.
// TRLC-LINKS: REQ-EMG-390, REQ-EMG-391
func TestTheQualificationDocumentReadsBack(t *testing.T) {
	b := qualBundle(t)
	q := b.Qualification.Qualification
	if len(q.Bases) != 1 || len(q.Profiles) != 3 || len(q.Items) != 7 || len(q.Sensitivity) != 1 {
		t.Fatalf("bases %d, profiles %d, items %d, sensitivity %d", len(q.Bases), len(q.Profiles), len(q.Items), len(q.Sensitivity))
	}
	cb := q.Bases[0]
	if cb.Product != "HW-LOGGER-UNIT" || cb.Domain != "ground_vehicle" || cb.Export.Class != "uncontrolled" || cb.Export.Basis != "trade_compliance" ||
		cb.Baseline.Revision != "B" || cb.Baseline.Firmware[0].Version != "v0.5.0" || cb.Baseline.Enclosure.Version != "B" || cb.Standards[0].Standard != "quals::STD-MIL-STD-810H" {
		t.Fatalf("basis %+v", cb)
	}
	salt := q.Profiles[0].Conditions[5]
	if salt.ID != "SALT-FOG" || salt.Applicable() || salt.Decision != "DEC-TAILOR-LGU" || !q.Profiles[0].Conditions[0].Applicable() {
		t.Fatalf("salt fog %+v", salt)
	}
	if store := q.Profiles[0].Conditions[2]; len(store.Clauses) != 2 || *store.Quantity.Min != -51 || *store.Quantity.Max != 71 {
		t.Fatalf("storage %+v", store)
	}
	rs := q.Items[5].Runs[0]
	if rs.Status != "passed_with_deviation" || rs.Deviation.Ref.Ref != "RFD-LGU-004" || rs.Evidence[0].XRef.ID != "EMITR-LGU-RS103" || rs.By.Kind != "person" {
		t.Fatalf("RS103 run %+v", rs)
	}
	if q.Items[3].Board != "BRD-SENSOR" || q.Items[4].Port != "HWIF-VEHICLE-28V" || q.Items[0].Runs[0].Envelope[0].Kind != "temperature" {
		t.Fatalf("items %+v", q.Items)
	}
	mcu := b.Electronics.Electronics.Parts[1]
	if mcu.TempRangeC.Param != "tamb" || mcu.TempRangeC.BoundSource(false) != "MCU-EX-32 datasheet rev F, page 1" || mcu.TempRangeC.BoundSource(true) != "MCU-EX-32-EP addendum rev A, page 3" ||
		mcu.Qualification.Grade != "military" || mcu.Qualification.Channel != "franchised" || mcu.Export.Jurisdiction != "eu-dual-use" {
		t.Fatalf("MCU %+v", mcu)
	}
	if ldo := b.Electronics.Electronics.Parts[0].TempRangeC; ldo.BoundSource(true) != ldo.Source || ldo.Param != "tj" {
		t.Fatalf("LDO range %+v", ldo)
	}
	main := b.Electronics.Electronics.Boards[0]
	if *main.AmbientMinC != -46 || *main.InternalRiseC != 15 {
		t.Fatalf("board %+v", main)
	}
	ifs := b.Architecture.AuthoredArchitecture.HardwareInterfaces
	if !ifs[0].External || ifs[2].External {
		t.Fatalf("interfaces %+v", ifs)
	}
}

// The schema refuses a run status the engine derives, an incomplete run or
// condition and values outside the vocabularies.
// TRLC-LINKS: REQ-EMG-390, REQ-EMG-391
func TestTheQualificationSchemaRefusesBadRecords(t *testing.T) {
	q, e := "model/qualification.yml", "model/electronics.yml"
	cases := []struct {
		name string
		edit qualEdit
		want string
	}{
		{"suspect is derived", qualEdit{q, "status: claimed", "status: suspect"}, "status"},
		{"a deviation needs its text", qualEdit{q, "      deviation: {text: One frequency band was run at a lower field strength, ", "      deviationX: {text: x, "}, "deviation"},
		{"a person's run has no tool result", qualEdit{q, "      status: claimed\n", "      status: claimed\n      toolResult: pass\n"}, "toolResult"},
		{"a temperature is in degrees Celsius", qualEdit{q, "{kind: temperature, max: 49, unit: degC}", "{kind: temperature, max: 49, unit: K}"}, "unit"},
		{"a manifest is a sha256", qualEdit{q, `manifest: "sha256:1111111111111111111111111111111111111111111111111111111111111111"`, `manifest: "md5:1111"`}, "manifest"},
		{"an item ID starts with QI-", qualEdit{q, "id: QI-TEMP-OP-LOW", "id: QX-TEMP-OP-LOW"}, "id"},
		{"a run says who ran it", qualEdit{q, "      by: {kind: agent, who: example-agent, role: implementer}\n      date: \"2027-03-15\"", "      date: \"2027-03-15\""}, "by"},
		{"a runner is a person, agent or tool", qualEdit{q, "by: {kind: agent, who: example-agent, role: implementer}\n      date: \"2027-03-15\"", "by: {kind: robot, who: x}\n      date: \"2027-03-15\""}, "kind"},
		{"an approval status is known", qualEdit{e, "approval: {status: nonstandard,", "approval: {status: maybe,"}, "status"},
		{"a source channel is known", qualEdit{e, "channel: broker", "channel: market"}, "channel"},
		{"a range parameter is known", qualEdit{e, "param: tj,", "param: tx,"}, "param"},
		{"an export basis is vendor or trade compliance", qualEdit{e, "class: dual-use, basis: vendor", "class: dual-use, basis: ai"}, "basis"},
		{"an internal rise is not negative", qualEdit{e, "internalRiseC: 15", "internalRiseC: -5"}, "internalRiseC"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := qualLoadError(t, tc.edit)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("load error %v, want one naming %q", err, tc.want)
			}
		})
	}
}

// Each reference field of the document names a record of a kind it takes.
// TRLC-LINKS: REQ-EMG-390
func TestQualificationReferencesResolve(t *testing.T) {
	q := "model/qualification.yml"
	cases := []struct {
		edit qualEdit
		path string
	}{
		{qualEdit{q, "product: HW-LOGGER-UNIT", "product: HW-GONE"}, "qualification.bases[0].product"},
		{qualEdit{q, "obligation: OBL-CONTRACT-LGU", "obligation: OBL-GONE"}, "qualification.bases[0].obligation"},
		{qualEdit{q, "profile: ENV-LGU-CLIMATIC}", "profile: ENV-GONE}"}, "qualification.bases[0].standards[0].profile"},
		{qualEdit{q, "firmware: [{unit: FU-LOGGER-FW, version: v0.5.0}]\n      enclosure", "firmware: [{unit: FU-GONE, version: v0.5.0}]\n      enclosure"}, "qualification.bases[0].baseline.firmware[0].unit"},
		{qualEdit{q, "basis: CB-LGU\n    appliesTo: [HW-LOGGER-UNIT]\n    phases", "basis: CB-GONE\n    appliesTo: [HW-LOGGER-UNIT]\n    phases"}, "qualification.profiles[0].basis"},
		{qualEdit{q, "appliesTo: [HWIF-VEHICLE-28V]", "appliesTo: [REQ-LGU-001]"}, "qualification.profiles[2].appliesTo[0]"},
		{qualEdit{q, "requirements: [REQ-LGU-007]", "requirements: [REQ-GONE]"}, "qualification.profiles[0].conditions[4].requirements[0]"},
		{qualEdit{q, "decision: DEC-TAILOR-LGU", "decision: DEC-GONE"}, "qualification.profiles[0].conditions[5].decision"},
		{qualEdit{q, "condition: ENV-LGU-CLIMATIC/TEMP-OP-LOW", "condition: ENV-LGU-CLIMATIC/TEMP-GONE"}, "qualification.items[1].condition"},
		{qualEdit{q, "board: BRD-SENSOR\n", "board: BRD-GONE\n"}, "qualification.items[3].board"},
		{qualEdit{q, "    port: HWIF-VEHICLE-28V\n    family: emc-conducted", "    port: HWIF-SENSOR-LINK\n    family: emc-conducted"}, "qualification.items[4].port"},
		{qualEdit{q, "ports: [HWIF-VEHICLE-28V]\n      requirements: [REQ-LGU-004]", "ports: [HWIF-GONE]\n      requirements: [REQ-LGU-004]"}, "qualification.profiles[1].conditions[0].ports[0]"},
		{qualEdit{q, "boards: [{board: BRD-SENSOR, revision: A,", "boards: [{board: BRD-GONE, revision: A,"}, "qualification.items[3].runs[0].configuration.boards[0].board"},
		{qualEdit{q, "clauses: [quals::STD-MIL-STD-810H/507.6]", "clauses: [STD-LOCAL/507.6]"}, "qualification.profiles[0].conditions[4].clauses[0]"},
	}
	for _, tc := range cases {
		diags := qualFindings(qualBundle(t, tc.edit))
		mustFind(t, diags, codeQualReference, tc.path)
		if n := codeCount(diags, codeQualReference); n != 1 {
			t.Errorf("%s: %d reference findings, want 1: %v", tc.path, n, findingKeys(diags))
		}
	}
	port := mustFind(t, qualFindings(qualBundle(t, cases[10].edit)), codeQualReference, "qualification.items[4].port")
	if !strings.Contains(port.Message, "without external: true") {
		t.Errorf("port message %q", port.Message)
	}
	if n := codeCount(qualFindings(qualBundle(t)), codeQualReference); n != 0 {
		t.Errorf("the example has %d reference findings", n)
	}
}

// A part whose range does not cover the operating temperature of the
// profiles is reported with the conditions and the derived envelope; the
// internal rise of the boards adds to the hot end; a storage condition is
// not compared.
// TRLC-LINKS: REQ-EMG-392
func TestPartTemperatureAgainstTheOperatingProfile(t *testing.T) {
	e := "model/electronics.yml"
	d := mustFind(t, qualFindings(qualBundle(t)), codeQualPartTemperature, "electronics.parts[0].tempRangeC")
	for _, want := range []string{"part PART-LDO is rated 0 to 125 °C (tj, LDO-EX-33 datasheet rev C, page 2, recommended operating conditions)",
		"the low end -46 °C (ENV-LGU-CLIMATIC/TEMP-OP-LOW) that CB-LGU asks for",
		"the derived envelope of HW-LOGGER-UNIT is 0 to 85 °C, limited by PART-LDO (low) and PART-RADIO (high)"} {
		if !strings.Contains(d.Message, want) {
			t.Errorf("message %q lacks %q", d.Message, want)
		}
	}
	if n := codeCount(qualFindings(qualBundle(t, qualEdit{e, "param: tj, min: 0,", "param: tj, min: -48,"})), codeQualPartTemperature); n != 0 {
		t.Errorf("a part rated -48 °C, below the operating -46 °C but above the storage -51 °C, gives %d findings", n)
	}
	hot := qualFindings(qualBundle(t, qualEdit{e, "{min: -55, max: 85, source:", "{min: -55, max: 60, source:"}))
	d = mustFind(t, hot, codeQualPartTemperature, "electronics.parts[3].tempRangeC")
	if !strings.Contains(d.Message, "the high end 64 °C (49 °C and the internal rise of 15 °C) (ENV-LGU-CLIMATIC/TEMP-OP-HIGH)") {
		t.Errorf("hot message %q", d.Message)
	}
	if n := codeCount(qualFindings(qualBundle(t, qualEdit{e, "{min: -55, max: 85, source:", "{min: -55, max: 64, source:"})), codeQualPartTemperature); n != 1 {
		t.Errorf("a part rated to the hot end 64 °C: %d findings, want only PART-LDO's", n)
	}
	m := BuildQualificationMatrix(qualBundle(t))
	env := m.Envelopes[0]
	if *env.RequiredMinC != -46 || *env.RequiredMaxC != 49 || *env.InternalRiseC != 15 || *env.MinC != 0 || *env.MaxC != 85 ||
		strings.Join(env.LowLimitedBy, ",") != "PART-LDO" || strings.Join(env.HighLimitedBy, ",") != "PART-RADIO" {
		t.Errorf("envelope %+v", env)
	}
}

// An item whose last result is on a configuration that changed in its
// scope is suspect, with what changed; a board item compares its board
// only; an accepted delta carries the result over.
// TRLC-LINKS: REQ-EMG-393
func TestAnItemIsSuspectWhenItsConfigurationChanged(t *testing.T) {
	d := mustFind(t, qualFindings(qualBundle(t)), codeQualItemSuspect, "qualification.items[0]")
	want := "product revision A, now B; FU-LOGGER-FW firmware v0.4.0, now v0.5.0; BRD-MAIN revision A, now B; BRD-MAIN release manifest sha256:111111111111, now sha256:a20085d7196e"
	if !strings.Contains(d.Message, want) {
		t.Errorf("message %q lacks %q", d.Message, want)
	}
	m := BuildQualificationMatrix(qualBundle(t))
	if r := rowOf(t, m, "QI-VIBRATION"); r.State != model.QualPassed || !r.CarriedOver || r.CarriedBy != "" {
		t.Errorf("the sensor board item %+v, want passed and carried over", r)
	}
	if r := rowOf(t, m, "QI-TEMP-STORE"); r.State != model.QualPassed || r.CarriedOver || !r.Runs[0].Current {
		t.Errorf("the current item %+v", r)
	}
	unit := qualUnit(t)
	manifest := filepath.Join(unit, "release", "BRD-SENSOR", "A", "manifest.json")
	if err := os.WriteFile(manifest, []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	b, err := model.LoadBundle(filepath.Join(unit, "engmod.yml"))
	if err != nil {
		t.Fatal(err)
	}
	changedDiags := qualFindings(b)
	for _, at := range []string{"qualification.items[2]", "qualification.items[3]"} {
		if d := mustFind(t, changedDiags, codeQualItemSuspect, at); !strings.Contains(d.Message, "BRD-SENSOR release manifest sha256:4f52aea09228, now sha256:") {
			t.Errorf("%s message %q", at, d.Message)
		}
	}
	fw := qualFindings(qualBundle(t, qualEdit{"model/qualification.yml", "firmware: [{unit: FU-LOGGER-FW, version: v0.5.0}]\n      enclosure", "firmware: [{unit: FU-LOGGER-FW, version: v0.6.0}]\n      enclosure"}))
	if d := mustFind(t, fw, codeQualItemSuspect, "qualification.items[2]"); !strings.Contains(d.Message, "(FU-LOGGER-FW firmware v0.5.0, now v0.6.0)") {
		t.Errorf("firmware message %q", d.Message)
	}
	if findingAt(fw, codeQualItemSuspect, "qualification.items[3]") != nil {
		t.Error("the sensor board item is suspect after a firmware change")
	}
	norelease := qualFindings(qualBundle(t, qualEdit{"model/electronics.yml", "    release: {status: draft, dir: release/BRD-SENSOR/A}\n", ""}))
	if d := mustFind(t, norelease, codeQualItemSuspect, "qualification.items[3]"); !strings.Contains(d.Message, "now none") {
		t.Errorf("no release message %q", d.Message)
	}
}

// A delta accepted by a person that disposes of a suspect item as
// unaffected, analysis or similarity carries its result over; retest, an
// agent's acceptance or a delta to another configuration does not.
// TRLC-LINKS: REQ-EMG-393
func TestAnAcceptedDeltaCarriesAResultOver(t *testing.T) {
	delta := func(disposition, actor, revision string) qualEdit {
		return qualEdit{"model/qualification.yml", "  sensitivity:\n", "  deltas:\n  - id: DELTA-LGU-B\n    infoClass: {level: CR}\n" +
			"    change: {system: plm, kind: ecp, ref: ECP-LGU-007, version: \"1\"}\n" +
			"    configuration: {item: HW-LOGGER-UNIT, revision: " + revision + "}\n" +
			"    dispositions:\n    - {item: QI-TEMP-OP-HIGH, disposition: " + disposition + ", rationale: The thermal analysis TA-LGU-2 shows a lower dissipation.}\n" +
			"    acceptedBy: {actor: \"" + actor + "\", date: \"2027-03-20\", statement: Accepted., role: qualification engineer, independence: other-person}\n  sensitivity:\n"}
	}
	for _, disposition := range []string{"unaffected", "analysis", "similarity"} {
		b := qualBundle(t, delta(disposition, "@qualification-engineer", "B"))
		if r := rowOf(t, BuildQualificationMatrix(b), "QI-TEMP-OP-HIGH"); r.State != model.QualPassed || !r.CarriedOver || r.CarriedBy != "DELTA-LGU-B" {
			t.Errorf("%s: row %+v", disposition, r)
		}
		if findingAt(qualFindings(b), codeQualItemSuspect, "qualification.items[0]") != nil {
			t.Errorf("%s: still suspect", disposition)
		}
	}
	for name, edit := range map[string]qualEdit{
		"retest":                delta("retest", "@qualification-engineer", "B"),
		"an agent's acceptance": delta("analysis", "claude-opus", "B"),
		"another configuration": delta("analysis", "@qualification-engineer", "C"),
	} {
		if r := rowOf(t, BuildQualificationMatrix(qualBundle(t, edit)), "QI-TEMP-OP-HIGH"); r.State != model.QualSuspect {
			t.Errorf("%s: row %+v, want suspect", name, r)
		}
	}
}

// A requirement under the document with a test or analysis method and no
// item that passes on the current configuration is reported; one whose
// item is suspect is not, so it is not reported twice.
// TRLC-LINKS: REQ-EMG-394
func TestARequirementWithNoPassingItemIsUnqualified(t *testing.T) {
	diags := qualFindings(qualBundle(t))
	if d := mustFind(t, diags, codeQualRequirementUnqualified, "requirements[5]"); !strings.Contains(d.Message, "requirement REQ-LGU-006 (analysis, test) has no qualification item that passes on the current configuration: its items are QI-SURGE claimed") {
		t.Errorf("message %q", d.Message)
	}
	if d := mustFind(t, diags, codeQualRequirementUnqualified, "requirements[6]"); !strings.Contains(d.Message, "no qualification item names it") {
		t.Errorf("message %q", d.Message)
	}
	if n := codeCount(diags, codeQualRequirementUnqualified); n != 2 {
		t.Errorf("%d findings, want REQ-LGU-006 and REQ-LGU-007 only: %v", n, findingKeys(diags))
	}
	q := "model/qualification.yml"
	passed := qualBundle(t, qualEdit{q, "      status: claimed\n      by: {kind: agent, who: example-agent, role: implementer}\n      date: \"2027-03-15\"\n",
		"      status: passed\n      by: {kind: person, who: \"@power-engineer\"}\n      date: \"2027-03-15\"\n      acceptedBy: {actor: \"@power-engineer\", date: \"2027-03-16\", statement: The analysis holds., independence: author}\n"})
	if findingAt(qualFindings(passed), codeQualRequirementUnqualified, "requirements[5]") != nil {
		t.Error("REQ-LGU-006 with a passed analysis is still unqualified")
	}
	method := qualFindings(qualBundle(t, qualEdit{"model/requirements.yml", "  verificationMethods: [test]\n  verificationCriteria: The unit meets its functional check after MIL-STD-810H method 507.6.", "  verificationMethods: [inspection]\n  verificationCriteria: The unit meets its functional check after MIL-STD-810H method 507.6."}))
	if findingAt(method, codeQualRequirementUnqualified, "requirements[6]") != nil {
		t.Error("a requirement verified by inspection is reported")
	}
}

// A requirement whose only result runs were removed reports its planned
// items.
// TRLC-LINKS: REQ-EMG-394
func TestARequirementWithPlannedItemsIsUnqualified(t *testing.T) {
	q := "model/qualification.yml"
	b := qualBundle(t, qualEdit{q, "      status: passed\n      by: {kind: person, who: \"@test-engineer\", role: test engineer}\n      date: \"2027-02-01\"", "      status: planned\n      by: {kind: person, who: \"@test-engineer\", role: test engineer}\n      date: \"2027-02-01\""})
	d := mustFind(t, qualFindings(b), codeQualRequirementUnqualified, "requirements[0]")
	if !strings.Contains(d.Message, "its items are QI-TEMP-OP-HIGH planned, QI-TEMP-OP-LOW planned") {
		t.Errorf("message %q", d.Message)
	}
}

// An applicable condition without an item, and a condition tailored out
// without a reason, are uncovered.
// TRLC-LINKS: REQ-EMG-395
func TestAConditionNeitherCoveredNorTailoredOut(t *testing.T) {
	diags := qualFindings(qualBundle(t))
	if d := mustFind(t, diags, codeQualConditionUncovered, "qualification.profiles[0].conditions[4]"); d.Message != "condition ENV-LGU-CLIMATIC/HUMIDITY is neither covered by a qualification item nor tailored out" {
		t.Errorf("message %q", d.Message)
	}
	if n := codeCount(diags, codeQualConditionUncovered); n != 1 {
		t.Errorf("%d findings, want 1", n)
	}
	unreasoned := qualFindings(qualBundle(t, qualEdit{"model/qualification.yml", "      reason: The unit is installed inside the crew compartment and not exposed to salt spray (SPEC-LGU-ENV section 3.2).\n", ""}))
	if d := mustFind(t, unreasoned, codeQualConditionUncovered, "qualification.profiles[0].conditions[5].reason"); !strings.Contains(d.Message, "ENV-LGU-CLIMATIC/SALT-FOG is tailored out (applicable: false) without a reason") {
		t.Errorf("message %q", d.Message)
	}
}

// A part that is not approved or from a broker the policy does not allow is
// reported for each basis.
// TRLC-LINKS: REQ-EMG-396
func TestAPartNotApprovedOrFromAnUnauthorisedSource(t *testing.T) {
	e, q := "model/electronics.yml", "model/qualification.yml"
	diags := qualFindings(qualBundle(t))
	if d := mustFind(t, diags, codeQualPartNotApproved, "electronics.parts[0].qualification.approval"); d.Message != "part PART-LDO is nonstandard without the decision that approves it (CB-LGU)" {
		t.Errorf("message %q", d.Message)
	}
	if d := mustFind(t, diags, codeQualPartSourceUnauthorised, "electronics.parts[2].qualification.channel"); d.Message != "part PART-SENSOR comes from a broker, which the parts policy does not allow (CB-LGU)" {
		t.Errorf("message %q", d.Message)
	}
	decided := qualEdit{e, "approval: {status: nonstandard, list:", "approval: {status: nonstandard, decision: DEC-TAILOR-LGU, list:"}
	if n := codeCount(qualFindings(qualBundle(t, decided)), codeQualPartNotApproved); n != 0 {
		t.Errorf("a nonstandard part with a decision: %d findings", n)
	}
	for status, want := range map[string]string{"prohibited": "is prohibited on the approved parts list", "pending": "is pending on the approved parts list"} {
		d := mustFind(t, qualFindings(qualBundle(t, qualEdit{e, "approval: {status: preferred,", "approval: {status: " + status + ","})), codeQualPartNotApproved, "electronics.parts[4].qualification.approval")
		if !strings.Contains(d.Message, want) {
			t.Errorf("%s message %q", status, d.Message)
		}
	}
	none := qualFindings(qualBundle(t, qualEdit{e, "      approval: {status: preferred, list: {system: plm, kind: ppsl, ref: PPSL-LGU, version: \"3\"}}\n", ""}))
	if d := mustFind(t, none, codeQualPartNotApproved, "electronics.parts[4].qualification.approval"); !strings.Contains(d.Message, "has no approval status") {
		t.Errorf("message %q", d.Message)
	}
	nopolicy := qualFindings(qualBundle(t, qualEdit{e, "      approval: {status: preferred, list: {system: plm, kind: ppsl, ref: PPSL-LGU, version: \"3\"}}\n", ""},
		qualEdit{q, "    partsPolicy:\n      list: {system: plm, kind: ppsl, ref: PPSL-LGU, version: \"3\"}\n      brokerAllowed: false\n", ""}))
	if findingAt(nopolicy, codeQualPartNotApproved, "electronics.parts[4].qualification.approval") != nil {
		t.Error("a part without approval is reported without a parts policy")
	}
	allowed := qualEdit{q, "brokerAllowed: false", "brokerAllowed: true"}
	if d := mustFind(t, qualFindings(qualBundle(t, allowed)), codeQualPartSourceUnauthorised, "electronics.parts[2].qualification.channel"); !strings.Contains(d.Message, "without the decision that approves it") {
		t.Errorf("message %q", d.Message)
	}
	broker := qualEdit{e, "      approval: {status: approved, list: {system: plm, kind: ppsl, ref: PPSL-LGU, version: \"3\"}}\n      channel: broker", "      approval: {status: approved, decision: DEC-TAILOR-LGU, list: {system: plm, kind: ppsl, ref: PPSL-LGU, version: \"3\"}}\n      channel: broker"}
	if n := codeCount(qualFindings(qualBundle(t, allowed, broker)), codeQualPartSourceUnauthorised); n != 0 {
		t.Errorf("an approved broker part under a policy that allows brokers: %d findings", n)
	}
}

// Evidence, a level reference or a record above the information class of
// the model, or with a class the ladder does not list, is reported unless
// it is an xref alone.
// TRLC-LINKS: REQ-EMG-397
func TestEvidenceAboveTheModelClass(t *testing.T) {
	q := "model/qualification.yml"
	diags := qualFindings(qualBundle(t))
	d := mustFind(t, diags, codeQualEvidenceClass, "qualification.items[4].runs[0].evidence[0]")
	if !strings.Contains(d.Message, "evidence of QI-CE102 has the information class CC, above the class CR of the model (DEC-INFO-CLASS)") {
		t.Errorf("message %q", d.Message)
	}
	if n := codeCount(diags, codeQualEvidenceClass); n != 1 {
		t.Errorf("%d findings, want 1 (the xref evidence and level reference at CC are existence only)", n)
	}
	level := qualFindings(qualBundle(t, qualEdit{q, "levelRef: {what: tailored field strengths, xref: {env: restricted-cc, id: EMC-LIMITS-LGU}, infoClass: {level: CC}}",
		"levelRef: {what: tailored field strengths, extRef: {system: plm, kind: document, ref: EMC-LIMITS-LGU, version: \"1\"}, infoClass: {level: CC}}"}))
	mustFind(t, level, codeQualEvidenceClass, "qualification.profiles[1].conditions[1].levelRef")
	record := qualFindings(qualBundle(t, qualEdit{q, "  - id: QI-TEMP-OP-LOW\n    infoClass: {level: CR}", "  - id: QI-TEMP-OP-LOW\n    infoClass: {level: XC}"}))
	mustFind(t, record, codeQualEvidenceClass, "qualification.items[1].infoClass")
	unlisted := qualFindings(qualBundle(t, qualEdit{q, "  - id: QI-TEMP-OP-LOW\n    infoClass: {level: CR}", "  - id: QI-TEMP-OP-LOW\n    infoClass: {level: SECRET}"}))
	if d := mustFind(t, unlisted, codeQualEvidenceClass, "qualification.items[1].infoClass"); !strings.Contains(d.Message, "which the ladder CU < CR < CC < XC does not list") {
		t.Errorf("message %q", d.Message)
	}
	noLadder := qualFindings(qualBundle(t, qualEdit{q, "    infoClass: [CU, CR, CC, XC]\n", ""}))
	if n := codeCount(noLadder, codeQualEvidenceClass); n != 0 {
		t.Errorf("without a ladder: %d findings", n)
	}
	noCeiling := qualFindings(qualBundle(t, qualEdit{"model/decisions.yml", "Information class: CR (the example's own ladder is CU, CR, CC, XC)", "Class: CR"}))
	if n := codeCount(noCeiling, codeQualEvidenceClass); n != 0 {
		t.Errorf("without the Information class line: %d findings", n)
	}
}

// A part's export class above the product's is reported; at tier product
// an export class still pending or not set is a warning.
// TRLC-LINKS: REQ-EMG-398
func TestAPartExportClassAgainstTheProduct(t *testing.T) {
	diags := qualFindings(qualBundle(t))
	d := mustFind(t, diags, codeQualExportExceeds, "electronics.parts[3]")
	if !strings.Contains(d.Message, "part PART-RADIO has the export class dual-use, above the class uncontrolled of product HW-LOGGER-UNIT (CB-LGU)") {
		t.Errorf("message %q", d.Message)
	}
	if codeCount(diags, codeQualExportPending) != 0 {
		t.Error("export_pending at tier prototype")
	}
	tierProduct := qualEdit{"engmod.yml", "  tier: prototype", "  tier: product"}
	tierDecision := qualEdit{"model/decisions.yml", "    Tier: prototype", "    Tier: product"}
	product := qualFindings(qualBundle(t, tierProduct, tierDecision))
	if d := mustFind(t, product, codeQualExportPending, "electronics.parts[4]"); d.Severity != SeverityWarning || !strings.Contains(d.Message, "the export class of part PART-CAP is pending at tier product (CB-LGU)") {
		t.Errorf("pending %+v", d)
	}
	notSet := qualFindings(qualBundle(t, tierProduct, tierDecision, qualEdit{"model/qualification.yml", "      class: uncontrolled\n      basis: trade_compliance", "      class: not-set\n      basis: trade_compliance"}))
	if d := mustFind(t, notSet, codeQualExportPending, "qualification.bases[0].export"); !strings.Contains(d.Message, "the export class of product HW-LOGGER-UNIT is not-set at tier product") {
		t.Errorf("basis message %q", d.Message)
	}
	if findingAt(notSet, codeQualExportExceeds, "electronics.parts[3]") != nil {
		t.Error("a part class is compared with a product class that is not set")
	}
	noLadder := qualFindings(qualBundle(t, qualEdit{"model/qualification.yml", "    exportClass: [uncontrolled, dual-use, military]\n", ""}))
	if codeCount(noLadder, codeQualExportExceeds) != 0 {
		t.Error("export classes are compared without a ladder")
	}
}

// A passed, passed_with_deviation or failed run needs the complete
// acceptance of a person; a claimed run does not.
// TRLC-LINKS: REQ-EMG-399
func TestAResultNeedsTheAcceptanceOfAPerson(t *testing.T) {
	q := "model/qualification.yml"
	diags := qualFindings(qualBundle(t))
	if d := mustFind(t, diags, codeQualResultUnaccepted, "qualification.items[3].runs[0].acceptedBy"); !strings.Contains(d.Message, "a run of qualification item QI-VIBRATION is passed without the acceptance of the person who set it") {
		t.Errorf("message %q", d.Message)
	}
	mustFind(t, diags, "acceptance.actor_not_person", "qualification.items[4].runs[0].acceptedBy.actor")
	failed := qualFindings(qualBundle(t, qualEdit{q, "      status: claimed\n", "      status: failed\n"}))
	mustFind(t, failed, codeQualResultUnaccepted, "qualification.items[6].runs[0].acceptedBy")
	noIndependence := qualFindings(qualBundle(t, qualEdit{q, "statement: The storage test passed on revision B., role: qualification engineer, independence: other-person}", "statement: The storage test passed on revision B., role: qualification engineer}"}))
	if d := mustFind(t, noIndependence, codeQualResultUnaccepted, "qualification.items[2].runs[0].acceptedBy"); !strings.Contains(d.Message, "independence") {
		t.Errorf("message %q", d.Message)
	}
	if n := codeCount(diags, codeQualResultUnaccepted); n != 1 {
		t.Errorf("%d findings, want QI-VIBRATION's only", n)
	}
}

// The matrix gives each item its state on the current configuration, the
// runs with their evidence and the proposals of the sensitivity table.
// TRLC-LINKS: REQ-EMG-400
func TestTheQualificationMatrix(t *testing.T) {
	m := BuildQualificationMatrix(qualBundle(t))
	states := []string{}
	for _, r := range m.Rows {
		states = append(states, r.Item+"="+r.State)
	}
	want := "QI-TEMP-OP-HIGH=suspect,QI-TEMP-OP-LOW=planned,QI-TEMP-STORE=passed,QI-VIBRATION=passed,QI-CE102=passed,QI-RS103=passed_with_deviation,QI-SURGE=claimed"
	if got := strings.Join(states, ","); got != want {
		t.Fatalf("states %s, want %s", got, want)
	}
	high := rowOf(t, m, "QI-TEMP-OP-HIGH")
	if high.Basis != "CB-LGU" || high.Product != "HW-LOGGER-UNIT" || high.Clause != "quals::STD-MIL-STD-810H/501.7" || high.Family != "thermal" || len(high.Changes) != 4 || high.Changes[1].Kind != "firmware" {
		t.Errorf("high %+v", high)
	}
	if len(high.Proposals) != 1 || high.Proposals[0].Sensitivity != "SENS-FIRMWARE-THERMAL" || high.Proposals[0].Disposition != "analysis" {
		t.Errorf("proposals %+v", high.Proposals)
	}
	if ev := high.Runs[0].Evidence[0]; ev.Ref != "plm:test-report:QTR-LGU-501@1" || !ev.Pinned || ev.Restricted || ev.What != "test report" || high.Runs[0].AcceptedBy != "@qualification-engineer" {
		t.Errorf("evidence %+v", high.Runs[0])
	}
	if ev := rowOf(t, m, "QI-RS103").Runs[0].Evidence[0]; ev.Ref != "xref:restricted-cc/EMITR-LGU-RS103" || !ev.Restricted || ev.Pinned {
		t.Errorf("restricted evidence %+v", ev)
	}
	if r := rowOf(t, m, "QI-CE102"); r.Port != "HWIF-VEHICLE-28V" || r.Family != "emc-conducted" || len(r.Proposals) != 0 {
		t.Errorf("CE102 %+v", r)
	}
	unproposed := BuildQualificationMatrix(qualBundle(t, qualEdit{"model/qualification.yml", "    acceptedBy: {actor: \"@example-owner\", date: \"2026-12-18\", statement: Accepted for the example., role: owner, independence: author}\n", ""}))
	if p := rowOf(t, unproposed, "QI-TEMP-OP-HIGH").Proposals; len(p) != 0 {
		t.Errorf("an unaccepted sensitivity row proposes %+v", p)
	}
	if empty := BuildQualificationMatrix(model.Bundle{}); len(empty.Rows) != 0 || len(empty.Envelopes) != 0 {
		t.Errorf("a model without the document has %+v", empty)
	}
}

// The release manifest digest is the sha256 of the manifest of a folder
// inside the model; a folder outside it, a link and a missing manifest are
// errors.
// TRLC-LINKS: REQ-EMG-393
func TestReleaseManifestDigest(t *testing.T) {
	unit := qualUnit(t)
	manifest := filepath.Join(unit, "engmod.yml")
	got, err := model.ReleaseManifestDigest(manifest, "release/BRD-SENSOR/A")
	if err != nil || got != "sha256:4f52aea09228263ff98a7dc7c4e57dc3c8d0174a1f06152e6d739cbaa0a168ab" {
		t.Fatalf("digest %q, %v", got, err)
	}
	if err := os.Symlink(filepath.Join(unit, "release", "BRD-SENSOR", "A", "manifest.json"), filepath.Join(unit, "release", "link.json")); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(unit, "release", "L"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(unit, "release", "BRD-SENSOR", "A", "manifest.json"), filepath.Join(unit, "release", "L", "manifest.json")); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"", "../outside", "/abs", `release\BRD`, "release/NONE", "release/L"} {
		if _, err := model.ReleaseManifestDigest(manifest, dir); err == nil {
			t.Errorf("%q: no error", dir)
		}
	}
}

// An item without a family takes the family of its clause in a standard
// catalog the bundle holds, local or of the dependency the alias names.
// TRLC-LINKS: REQ-EMG-391, REQ-EMG-400
func TestAnItemTakesTheFamilyOfItsClause(t *testing.T) {
	b := qualBundle(t, qualEdit{"model/qualification.yml", "    method: test\n    family: thermal\n    runs:", "    method: test\n    runs:"})
	b.Process.Process.Standards = []model.Standard{{ID: "STD-MIL-STD-810H", Clauses: []model.StandardClause{{ID: "501.7", Title: "High temperature", Family: "thermal-high"}}}}
	if r := rowOf(t, BuildQualificationMatrix(b), "QI-TEMP-OP-HIGH"); r.Family != "thermal-high" {
		t.Errorf("family %q, want the clause's thermal-high", r.Family)
	}
	if r := rowOf(t, BuildQualificationMatrix(b), "QI-TEMP-OP-LOW"); r.Family != "thermal" {
		t.Errorf("family %q, want its own thermal", r.Family)
	}
}
