// ENGMODEL-OWNER-UNIT: FU-SYSTEM-COMPOSITION
package composition

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// copyProcessFamily copies the process family example into a temporary
// workspace and returns the manifest of the company module.
func copyProcessFamily(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("examples/process-family")); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(dir, "repos", "company", "engmod.yml")
}

// A module of kind process resolves every dependency it declares as a
// process import, without a subsystem: each import is published through the
// union of its selected publications, resolves its own imports and is
// locked; the example composes without a diagnostic.
// Mutation: not calling resolveImport in resolveSystem fails this test.
// TRLC-LINKS: REQ-EMG-268
func TestProcessImportsResolveWithoutSubsystems(t *testing.T) {
	res, err := GenerateCompositionFromFile(copyProcessFamily(t))
	if err != nil || len(res.Diagnostics) != 0 {
		t.Fatalf("err %v, diagnostics %+v", err, res.Diagnostics)
	}
	delivery := res.Root.Imports[0]
	got := []string{importsOf(res.Root), importsOf(delivery), lockedAliases(res), publishes(delivery, "PROC-CHANGE", "MB-CHANGE-REQS", "ROLE-DEVELOPER")}
	want := []string{"delivery=process,links,method roles=roles std=catalog", "roles=roles std=catalog", "delivery,roles,std", "PROC-CHANGE MB-CHANGE-REQS"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}

// importsOf lists the imports of a system with their publications.
func importsOf(sys *ComposedSystem) string {
	var out []string
	for _, imp := range sys.Imports {
		out = append(out, imp.Dependency+"="+imp.Publication)
	}
	return strings.Join(out, " ")
}

// lockedAliases lists the locked aliases, sorted.
func lockedAliases(res CompositionResult) string {
	var out []string
	for _, l := range res.Lock.Dependencies {
		out = append(out, l.Alias)
	}
	sort.Strings(out)
	return strings.Join(out, ",")
}

// publishes lists the IDs of ids the system publishes.
func publishes(sys *ComposedSystem, ids ...string) string {
	var out []string
	for _, id := range ids {
		if sys.PublishedIDs[id] {
			out = append(out, id)
		}
	}
	return strings.Join(out, " ")
}

// The composition reports the process references to dependencies that do
// not hold: an unknown imported role, an entity of a publication the
// dependency does not select, an unknown imported flow and a mapping
// confirmed by an imported agent role.
// TRLC-LINKS: REQ-EMG-268
func TestProcessImportReferenceDiagnostics(t *testing.T) {
	manifest := copyProcessFamily(t)
	edit(t, manifest, textChange{"publications: [process, links, method]", "publications: [process, method]"})
	processFile := filepath.Join(filepath.Dir(manifest), "model", "process.yml")
	edit(t, processFile, textChange{"owner: roles::ROLE-QUALITY-MANAGER\n    group", "owner: roles::ROLE-NONE\n    group"})
	edit(t, processFile, textChange{"flow: PROC-EXT-AUDIT", "flow: delivery::PROC-SECRET"})
	edit(t, processFile, textChange{"      performer: {role: roles::ROLE-QUALITY-MANAGER, kind: person, level: A0}",
		"      performer: {role: roles::ROLE-QUALITY-MANAGER, kind: person, level: A0}\n      outputs: [delivery::ATY-PR-REVIEW]\n      standards:\n      - {clause: std::7.2, relation: contributes, status: confirmed, confirmed: {by: roles::ROLE-MODELER-AGENT, on: \"2026-12-01\", flowVersion: 1.0.0, edition: \"2024\"}}"})
	res, err := GenerateCompositionFromFile(manifest)
	if err != nil {
		t.Fatal(err)
	}
	var codes []string
	for _, d := range res.Diagnostics {
		codes = append(codes, d.Code)
	}
	sort.Strings(codes)
	want := "process.flow_unknown process.mapping_confirmed_by_agent process.reference_unpublished process.role_unknown"
	if got := strings.Join(codes, " "); got != want {
		t.Fatalf("codes %s\nwant  %s\n%+v", got, want, res.Diagnostics)
	}
}

// textChange replaces old by new.
type textChange struct{ old, new string }

// edit applies the change to the file once.
func edit(t *testing.T, path string, ch textChange) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(data), ch.old) {
		t.Fatalf("%s: %v, or no %q", path, err, ch.old)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(data), ch.old, ch.new, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}
