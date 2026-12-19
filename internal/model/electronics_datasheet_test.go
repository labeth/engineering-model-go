// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// datasheetRecord is the YAML of the sensor's datasheet record.
const datasheetRecord = `  - id: DS-TEMP-I2C-01
    kind: datasheet
    title: TEMP-I2C-01 digital temperature sensor
    manufacturer: Example Semiconductors
    number: EXS-2001
    revision: B
    date: "2023-11-20"
    url: https://example.com/datasheets/temp-i2c-01.pdf
    file: datasheets/temp-i2c-01.pdf
    sha256: 9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08
    covers: [TEMP-I2C-01*]
`

// sourcedPart is a part with a datasheet, an application note and a source
// of each extractor on its value groups.
const sourcedPart = `    datasheet: DS-TEMP-I2C-01
    docs: [DS-TEMP-APPNOTE]
    supplyPins:
    - pin: VDD
      minV: 1.4
      maxV: 3.6
      source: {page: 2, label: "2", ref: Table 6.3 Recommended operating conditions, row: Supply voltage, quote: "VDD Supply voltage 1.4 3.6 V", by: ai, agent: example-model 1.0, verified: {by: "@hw-reviewer", on: "2024-01-15"}}
    i2c: {interface: HWIF-HOST-I2C, address: 0x48, source: {doc: DS-TEMP-APPNOTE, page: 9, ref: Table 3 Address selection, by: human}}
    thermal: {thetaJA: 200, maxTjC: 150, source: {page: 12, ref: Figure 8, fromGraph: true, by: ai}}
    regulator: {quiescentA: 0.0001, source: {by: tool, agent: example-decoder 2.1}}
`

// electronicsWith is an electronics document of the datasheet records and
// one part with the given lines after its identity.
func electronicsWith(records, part string) string {
	return "schemaVersion: 3\nelectronics:\n  datasheets:\n" + records + "  parts:\n  - id: PART-TEMP\n    mpn: TEMP-I2C-01\n" + part
}

// decodeElectronics decodes an electronics document through the CUE schema
// and strict decoding, as the loader does.
func decodeElectronics(t *testing.T, source string) (ElectronicsDocument, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "electronics.yml")
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	var doc ElectronicsDocument
	err := decodeYAMLFile(path, &doc)
	return doc, err
}

// sourcedDocument decodes the document of the sourced part and a part
// without the fields.
func sourcedDocument(t *testing.T) ElectronicsModel {
	t.Helper()
	doc, err := decodeElectronics(t, electronicsWith(datasheetRecord, sourcedPart+"  - id: PART-BARE\n    supplyPins:\n    - {pin: VDD, maxV: 3.6}\n"))
	if err != nil {
		t.Fatal(err)
	}
	return doc.Electronics
}

// The electronics document reads its datasheet records, a part its
// datasheet and docs; a part without them has none.
// TRLC-LINKS: REQ-EMG-374
func TestPartReadsItsDatasheetDocumentsAndSources(t *testing.T) {
	e := sourcedDocument(t)
	want := Datasheet{ID: "DS-TEMP-I2C-01", Kind: "datasheet", Title: "TEMP-I2C-01 digital temperature sensor", Manufacturer: "Example Semiconductors",
		Number: "EXS-2001", Revision: "B", Date: "2023-11-20", URL: "https://example.com/datasheets/temp-i2c-01.pdf", File: "datasheets/temp-i2c-01.pdf",
		SHA256: "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08", Covers: []string{"TEMP-I2C-01*"}}
	if got, ok := e.Datasheet("DS-TEMP-I2C-01"); !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("datasheet record = %+v", got)
	}
	p := e.Parts[0]
	if got := []string{p.Datasheet, strings.Join(p.Docs, ",")}; !reflect.DeepEqual(got, []string{"DS-TEMP-I2C-01", "DS-TEMP-APPNOTE"}) {
		t.Errorf("datasheet and docs = %v", got)
	}
	bare := e.Parts[1]
	if got := []any{bare.Datasheet, bare.Docs, bare.SupplyPins[0].Source}; !reflect.DeepEqual(got, []any{"", []string(nil), (*ValueSource)(nil)}) {
		t.Errorf("a part without the fields = %+v", bare)
	}
}

// Each value group reads its source: the page, label, table, row, quote,
// graph mark, extractor, agent and verifier, and the doc it names, the
// part's datasheet when it names none.
// TRLC-LINKS: REQ-EMG-374
func TestValueGroupsReadTheirSources(t *testing.T) {
	p := sourcedDocument(t).Parts[0]
	pin := ValueSource{Page: 2, Label: "2", Ref: "Table 6.3 Recommended operating conditions", Row: "Supply voltage", Quote: "VDD Supply voltage 1.4 3.6 V",
		By: "ai", Agent: "example-model 1.0", Verified: &ValueVerified{By: "@hw-reviewer", On: "2024-01-15"}}
	sources := []*ValueSource{p.SupplyPins[0].Source, p.I2C.Source, p.Thermal.Source, p.Regulator.Source}
	want := []*ValueSource{&pin, {Doc: "DS-TEMP-APPNOTE", Page: 9, Ref: "Table 3 Address selection", By: "human"},
		{Page: 12, Ref: "Figure 8", FromGraph: true, By: "ai"}, {By: "tool", Agent: "example-decoder 2.1"}}
	if !reflect.DeepEqual(sources, want) {
		t.Errorf("sources = %+v", sources)
	}
	docs := []string{p.SourceDoc(sources[0]), p.SourceDoc(sources[1]), p.SourceDoc(nil)}
	if !reflect.DeepEqual(docs, []string{"DS-TEMP-I2C-01", "DS-TEMP-APPNOTE", ""}) {
		t.Errorf("source docs = %v", docs)
	}
}

// recordWith is a datasheet record with the given fields after its title
// and revision.
func recordWith(fields string) string {
	return "  - {id: DS-X, kind: datasheet, title: X, revision: A, " + fields + "}\n"
}

// The schema takes a datasheet record with a kind, a title, a revision and
// a url (http or https) or a file inside the model folder, a YYYY-MM-DD
// date and a 64-digit sha256.
// TRLC-LINKS: REQ-EMG-374
func TestPartDatasheetSchemaRefusesABadDocumentOrSource(t *testing.T) {
	refused := map[string]string{
		"an ftp url":            recordWith("url: ftp://example.com/x.pdf"),
		"an absolute file":      recordWith("file: /abs/x.pdf"),
		"a file out of it":      recordWith("file: ../x.pdf"),
		"a drive letter":        recordWith("file: C:/x.pdf"),
		"neither url nor file":  recordWith("number: X1"),
		"a short date":          recordWith(`url: https://example.com/x.pdf, date: "2023-11-2"`),
		"a short sha256":        recordWith("url: https://example.com/x.pdf, sha256: abc"),
		"an unknown kind":       "  - {id: DS-X, kind: brochure, title: X, revision: A, url: https://example.com/x.pdf}\n",
		"no revision":           "  - {id: DS-X, kind: datasheet, title: X, url: https://example.com/x.pdf}\n",
		"an id of another kind": "  - {id: DOC-X, kind: datasheet, title: X, revision: A, url: https://example.com/x.pdf}\n",
	}
	for name, records := range refused {
		if _, err := decodeElectronics(t, electronicsWith(records, "")); err == nil {
			t.Errorf("%s: the schema accepts %s", name, strings.TrimSpace(records))
		}
	}
	if _, err := decodeElectronics(t, electronicsWith(datasheetRecord+recordWith("file: datasheets/x y.pdf"), sourcedPart)); err != nil {
		t.Errorf("the schema refuses the sourced part: %v", err)
	}
}

// The schema takes a source with an extractor and, unless a tool extracted
// it, a page of 1 or more, and a verifier with a YYYY-MM-DD date.
// TRLC-LINKS: REQ-EMG-374
func TestValueSourceSchemaRefusesAnIncompleteSource(t *testing.T) {
	sources := map[string]string{
		"no extractor":        "{page: 2}",
		"an unknown one":      "{page: 2, by: robot}",
		"no page":             "{by: ai}",
		"page 0":              "{page: 0, by: human}",
		"a short verify date": `{page: 2, by: ai, verified: {by: "@hw-reviewer", on: "2024-1-15"}}`,
		"a verify without by": `{page: 2, by: ai, verified: {on: "2024-01-15"}}`,
	}
	for name, source := range sources {
		part := "    supplyPins: [{pin: VDD, maxV: 3.6, source: " + source + "}]\n"
		if _, err := decodeElectronics(t, electronicsWith(datasheetRecord, part)); err == nil {
			t.Errorf("source with %s: the schema accepts %s", name, source)
		}
	}
}

// JSON and YAML write the datasheet, the docs and a source only when set,
// so a part without them encodes as before.
// TRLC-LINKS: REQ-EMG-374
func TestPartDatasheetFieldsEncodeOnlyWhenSet(t *testing.T) {
	bare := Part{ID: "PART-TEMP", SupplyPins: []SupplyPin{{Pin: "VDD", MaxV: 3.6}}, Thermal: &PartThermal{ThetaJA: 200, MaxTjC: 150},
		Regulator: &PartRegulator{QuiescentA: 0.0001}, I2C: &I2CAddress{Interface: "HWIF-HOST-I2C", Address: 0x48}}
	js, err := json.Marshal(bare)
	if err != nil {
		t.Fatal(err)
	}
	ym, err := yaml.Marshal(bare)
	if err != nil {
		t.Fatal(err)
	}
	empty, err := json.Marshal(ElectronicsModel{})
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{"datasheet", "docs", "source"} {
		if strings.Contains(string(js)+string(ym)+string(empty), field) {
			t.Errorf("a part without %s writes it:\n%s\n%s\n%s", field, js, ym, empty)
		}
	}
}

// JSON writes the datasheet of a part and the source of a value group.
// TRLC-LINKS: REQ-EMG-374
func TestPartDatasheetFieldsEncodeWhenSet(t *testing.T) {
	sourced := Part{ID: "PART-TEMP", Datasheet: "DS-X", SupplyPins: []SupplyPin{{Pin: "VDD", MaxV: 3.6, Source: &ValueSource{Page: 2, By: "ai"}}}}
	js, err := json.Marshal(sourced)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(js), `"datasheet":"DS-X","supplyPins":[{"pin":"VDD","maxV":3.6,"source":{"page":2,"by":"ai"}}]`) {
		t.Errorf("JSON of a sourced part = %s", js)
	}
}

// PartValueSources lists each value group of each part in model order with
// the datasheet record its source names and its evidence: a tool or a
// person's check is verified, a person's or an AI agent's extraction
// unverified and a group without a source assumed; a doc the model lacks
// resolves to no record, and a part without value groups gives no row.
// TRLC-LINKS: REQ-EMG-378
func TestPartValueSourcesListEachGroupWithItsSource(t *testing.T) {
	e := ElectronicsModel{
		Datasheets: []Datasheet{{ID: "DS-TEMP", URL: "https://example.com/datasheets/temp-i2c-01.pdf"}, {ID: "DS-NOTE", File: "datasheets/temp-i2c-appnote.pdf"}},
		Parts: []Part{
			{ID: "PART-NONE"},
			{ID: "PART-TEMP", Datasheet: "DS-TEMP",
				SupplyPins: []SupplyPin{{Pin: "VDD", Source: &ValueSource{Page: 2, By: "ai", Verified: &ValueVerified{By: "@hw-reviewer", On: "2024-01-15"}}}, {Pin: "VIO"}},
				Thermal:    &PartThermal{Source: &ValueSource{Doc: "DS-NOTE", Page: 4, By: "ai"}},
				Regulator:  &PartRegulator{Source: &ValueSource{Doc: "DS-GONE", Page: 5, By: "human"}},
				I2C:        &I2CAddress{Source: &ValueSource{By: "tool"}}},
			{ID: "PART-BARE", Thermal: &PartThermal{Source: &ValueSource{Page: 1, By: "human"}}},
		},
	}
	want := []string{
		"PART-TEMP electronics.parts[1].supplyPins[0] supplyPins VDD DS-TEMP https://example.com/datasheets/temp-i2c-01.pdf verified",
		"PART-TEMP electronics.parts[1].supplyPins[1] supplyPins VIO   assumed",
		"PART-TEMP electronics.parts[1].thermal thermal  DS-NOTE datasheets/temp-i2c-appnote.pdf unverified",
		"PART-TEMP electronics.parts[1].regulator regulator  DS-GONE  unverified",
		"PART-TEMP electronics.parts[1].i2c i2c  DS-TEMP https://example.com/datasheets/temp-i2c-01.pdf verified",
		"PART-BARE electronics.parts[2].thermal thermal    unverified",
	}
	var got []string
	for _, row := range e.PartValueSources() {
		where := ""
		if row.Datasheet != nil {
			where = row.Datasheet.URL + row.Datasheet.File
		}
		got = append(got, strings.Join([]string{row.Part, row.Path, row.Group, row.Pin, row.Doc, where, string(row.Evidence)}, " "))
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("PartValueSources =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if rows := e.Parts[1].ValueSources(); rows[2].Path != "thermal" || rows[0].Source != e.Parts[1].SupplyPins[0].Source || rows[0].Datasheet != nil {
		t.Errorf("Part.ValueSources = %+v", rows)
	}
}
