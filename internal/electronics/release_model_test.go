// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package electronics

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/testutil"
)

// releasedManifest reads the manifest of the released fixture.
func releasedManifest(t *testing.T, manifest string) Manifest {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(filepath.Dir(manifest), "release", "A", ManifestName))
	if err != nil {
		t.Fatal(err)
	}
	var m Manifest
	if err := json.Unmarshal(data, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// recordIDs are the kind and ID of each model record of a manifest.
func recordIDs(m Manifest) string {
	var out []string
	for _, r := range m.Model {
		if len(r.SHA256) != 64 {
			out = append(out, "bad hash of "+r.ID)
		}
		out = append(out, r.Kind+" "+r.ID)
	}
	return strings.Join(out, ", ")
}

// engkicad release writes a manifest of format engkicad-release/2 with the
// sha256 of each variant of the board and of each part its BOM lines name.
// A part or a variant edited after the release is release_stale.
// Mutation: a manifest without the model records lets an edited part pass.
// TRLC-LINKS: REQ-EMG-329, REQ-EMG-330
func TestReleaseManifestHashesTheModelRecords(t *testing.T) {
	manifest, _ := released(t)
	m := releasedManifest(t, manifest)
	if m.Format != "engkicad-release/2" {
		t.Errorf("the manifest has format %q, want engkicad-release/2", m.Format)
	}
	want := "variant full, variant lite, part PART-EEPROM, part PART-REG, part PART-TEMP"
	if got := recordIDs(m); got != want {
		t.Errorf("the model records are %q, want %q", got, want)
	}
	root := filepath.Dir(manifest)
	testutil.ApplyEdit(t, root, edit(electronicsFile, "    lifecycle: nrnd\n", "    lifecycle: active\n"))
	testutil.ApplyEdit(t, root, edit(electronicsFile, "description: Without the EEPROM}", "description: No EEPROM}"))
	stale := lines(withCode(findings(t, manifest), CodeReleaseStale))
	if !strings.Contains(stale, "part PART-EEPROM") || !strings.Contains(stale, "variant lite") {
		t.Errorf("an edited part and variant are not stale:\n%s", stale)
	}
	if strings.Contains(stale, "PART-TEMP") || strings.Contains(stale, "variant full") {
		t.Errorf("an unchanged record is stale:\n%s", stale)
	}
}

// A part the model no longer has, and a variant added after the release,
// are release_stale too.
// Mutation: skipping the variants the manifest lacks lets a new variant pass.
// TRLC-LINKS: REQ-EMG-329
func TestReleaseRecordsOfARemovedPartAndANewVariant(t *testing.T) {
	manifest, _ := released(t)
	root := filepath.Dir(manifest)
	testutil.ApplyEdit(t, root, edit("release/A/manifest.json", `"id": "PART-TEMP"`, `"id": "PART-GONE"`))
	testutil.ApplyEdit(t, root, edit(electronicsFile, "    - {name: lite, dnp: [U3], description: Without the EEPROM}\n",
		"    - {name: lite, dnp: [U3], description: Without the EEPROM}\n    - {name: bare, dnp: [U2, U3]}\n"))
	stale := lines(withCode(findings(t, manifest), CodeReleaseStale))
	for _, want := range []string{"part PART-GONE (not in the model)", "variant bare (not in the manifest)"} {
		if !strings.Contains(stale, want) {
			t.Errorf("no %q in:\n%s", want, stale)
		}
	}
}

// A manifest of format engkicad-release/1 stays readable: it has no model
// records, so its package passes the checks and an edited part is not
// stale, and a rerun replaces it with a format 2 package. A manifest of an
// unknown format, and a format 1 manifest that carries model records, are
// release_incomplete.
// Mutation: reading only engkicad-release/2 makes a format 1 package
// incomplete; skipping the records of a relabelled manifest lets it pass.
// TRLC-LINKS: REQ-EMG-329, REQ-EMG-330
func TestReleaseManifestFormatOneIsStillRead(t *testing.T) {
	manifest, run := released(t)
	root := filepath.Dir(manifest)
	m := releasedManifest(t, manifest)
	m.Format, m.Model = "engkicad-release/1", nil
	testutil.WriteFile(t, filepath.Join(root, "release", "A", ManifestName), string(manifestJSON(&m)))
	testutil.ApplyEdit(t, root, edit(electronicsFile, "    lifecycle: nrnd\n", "    lifecycle: active\n"))
	if diags := findings(t, manifest); len(diags) != 0 {
		t.Errorf("a format 1 package has findings:\n%s", lines(diags))
	}
	if _, err := Release(ReleaseRequest{Bundle: load(t, manifest), Board: "BRD-NODE"}, run); err != nil {
		t.Fatalf("a rerun over a format 1 package fails: %v", err)
	}
	if got := releasedManifest(t, manifest).Format; got != "engkicad-release/2" {
		t.Errorf("the rerun wrote format %q", got)
	}
	testutil.ApplyEdit(t, root, edit("release/A/manifest.json", `"engkicad-release/2"`, `"engkicad-release/1"`))
	if got := lines(withCode(findings(t, manifest), CodeReleaseIncomplete)); !strings.Contains(got, "carries model records") {
		t.Errorf("a format 2 manifest relabelled as format 1 is not incomplete:\n%s", got)
	}
	testutil.ApplyEdit(t, root, edit("release/A/manifest.json", `"engkicad-release/1"`, `"engkicad-release/2"`))
	testutil.ApplyEdit(t, root, edit("release/A/manifest.json", `"engkicad-release/2"`, `"engkicad-release/3"`))
	if got := lines(withCode(findings(t, manifest), CodeReleaseIncomplete)); !strings.Contains(got, `format "engkicad-release/3"`) {
		t.Errorf("an unknown format is not incomplete:\n%s", got)
	}
}

// The hash of a record is pinned: the JSON form of model.Part and
// model.BoardVariant is part of the manifest format, so a change of it (a
// new field without omitempty, a renamed json tag) needs a new format
// version instead of making every released package stale.
// Mutation: hashing another form of the record fails this test.
// TRLC-LINKS: REQ-EMG-329, REQ-EMG-330
func TestRecordHashesArePinned(t *testing.T) {
	part := model.Part{ID: "PART-X", MPN: "MPN-1", Manufacturer: "Example", Lifecycle: "active", ExportClass: "EAR99",
		Thermal: &model.PartThermal{ThetaJA: 60, MaxTjC: 125}}
	variant := model.BoardVariant{Name: "lite", DNP: []string{"U3"}, Description: "Without the EEPROM"}
	for _, c := range []struct {
		name string
		v    any
		want string
	}{
		{"part", part, "dc94534c3e1d8dcc394665698c313f8d31fa660e39c47212cffb3da977a4a17e"},       // sha256 of {"id":"PART-X","mpn":"MPN-1","manufacturer":"Example","lifecycle":"active","exportClass":"EAR99","thermal":{"thetaJA":60,"maxTjC":125}},
		{"variant", variant, "39d999275c912f40338526542c46f6904ebf59689c9bbb6f6aee14a5f0b7e20a"}, // sha256 of {"name":"lite","dnp":["U3"],"description":"Without the EEPROM"},
	} {
		if got, err := recordHash(c.v); err != nil || got != c.want {
			t.Errorf("the %s hash is %q (%v), want %q", c.name, got, err, c.want)
		}
	}
}

// The records name only the parts the BOM lines name, and a named part the
// model lacks gets an empty hash. A part the BOM does not name is not
// checked, and a named part added to the model later is a change.
// Mutation: recording every part of the model, or dropping the missing
// part, fails this test.
// TRLC-LINKS: REQ-EMG-329, REQ-EMG-330
func TestModelRecordsNameTheBOMParts(t *testing.T) {
	board := model.Board{ID: "BRD-X"}
	e := model.ElectronicsModel{Parts: []model.Part{{ID: "PART-A"}, {ID: "PART-SPARE"}}}
	records, err := modelRecords(e, board, map[string]bool{"PART-A": true, "PART-LATER": true})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := recordShapes(records), "variant default 64, part PART-A 64, part PART-LATER 0"; got != want {
		t.Errorf("the records are %q, want %q", got, want)
	}
	if changed := changedRecords(e, board, records); len(changed) != 0 {
		t.Errorf("an unchanged model has changed records: %v", changed)
	}
	e.Parts = append(e.Parts, model.Part{ID: "PART-LATER"}, model.Part{ID: "PART-NEW"})
	if changed := strings.Join(changedRecords(e, board, records), ", "); changed != "part PART-LATER (added to the model)" {
		t.Errorf("the changed records are %q, want only the added named part", changed)
	}
}

// A record without a JSON form (a NaN) stops the release, and a part that
// becomes one after the release is a change.
// Mutation: hashing a NaN as nothing fails this test.
// TRLC-LINKS: REQ-EMG-329, REQ-EMG-330
func TestAnUnhashableRecordStopsTheRelease(t *testing.T) {
	board := model.Board{ID: "BRD-X"}
	e := model.ElectronicsModel{Parts: []model.Part{{ID: "PART-A"}}}
	records, err := modelRecords(e, board, map[string]bool{"PART-A": true})
	if err != nil {
		t.Fatal(err)
	}
	e.Parts[0].Thermal = &model.PartThermal{ThetaJA: math.NaN()}
	if _, err := modelRecords(e, board, map[string]bool{"PART-A": true}); err == nil {
		t.Error("a part with a NaN is hashed")
	}
	if changed := strings.Join(changedRecords(e, board, records), ", "); changed != "part PART-A" {
		t.Errorf("a part that cannot be hashed is not changed: %q", changed)
	}
}

// recordShapes are the kind, ID and hash length of each record.
func recordShapes(records []ManifestRecord) string {
	var out []string
	for _, r := range records {
		out = append(out, r.Kind+" "+r.ID+" "+strconv.Itoa(len(r.SHA256)))
	}
	return strings.Join(out, ", ")
}
