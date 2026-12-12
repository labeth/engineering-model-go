// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package electronics

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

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
// unknown format is release_incomplete.
// Mutation: reading only engkicad-release/2 makes a format 1 package incomplete.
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
	testutil.ApplyEdit(t, root, edit("release/A/manifest.json", `"engkicad-release/2"`, `"engkicad-release/3"`))
	if got := lines(withCode(findings(t, manifest), CodeReleaseIncomplete)); !strings.Contains(got, `format "engkicad-release/3"`) {
		t.Errorf("an unknown format is not incomplete:\n%s", got)
	}
}
