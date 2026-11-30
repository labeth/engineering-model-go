// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The second requirement and functional unit that the split fixture adds in
// a file of their own.
const (
	splitRequirementB = "  - id: REQ-B\n    text: The system shall log the outcome.\n    appliesTo: [FU-B]\n"
	splitUnitB        = "    - id: FU-B\n      name: B\n"
	splitUnitA        = "  functionalUnits:\n    - id: FU-A\n      name: A\n"
)

// splitManifest names the requirements by a glob and the architecture by two
// paths.
var splitManifest = strings.NewReplacer(
	"requirements: [model/requirements.yml]", "requirements: [model/requirements/*.yml]",
	"architecture: [model/architecture.yml]", "architecture: [model/architecture.yml, model/architecture-b.yml]",
).Replace(validManifest)

// writeSplitFixture writes the loader fixture with the requirements split
// over model/requirements/a.yml and b.yml and the architecture over two
// files; REQ-B and FU-B are in the second file of each.
func writeSplitFixture(t *testing.T) string {
	t.Helper()
	dir := writeV2Fixture(t, splitManifest)
	requirements := readTestFile(t, filepath.Join(dir, "model", "requirements.yml"))
	writeTestFile(t, filepath.Join(dir, "model", "requirements", "a.yml"), requirements)
	writeTestFile(t, filepath.Join(dir, "model", "requirements", "b.yml"), SchemaVersionLine+"\nrequirements:\n"+splitRequirementB)
	if err := os.Remove(filepath.Join(dir, "model", "requirements.yml")); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(dir, "model", "architecture-b.yml"), SchemaVersionLine+"\narchitecture:\n  functionalUnits:\n"+splitUnitB)
	return dir
}

// writeMergedFixture writes the same model as writeSplitFixture by hand, one
// file per document.
func writeMergedFixture(t *testing.T) string {
	t.Helper()
	dir := writeV2Fixture(t, validManifest)
	requirements := filepath.Join(dir, "model", "requirements.yml")
	writeTestFile(t, requirements, readTestFile(t, requirements)+splitRequirementB)
	architecture := filepath.Join(dir, "model", "architecture.yml")
	writeTestFile(t, architecture, strings.Replace(readTestFile(t, architecture), splitUnitA, splitUnitA+splitUnitB, 1))
	return dir
}

// loadFixture loads the model in dir or fails.
func loadFixture(t *testing.T, dir string) Bundle {
	t.Helper()
	bundle, err := LoadBundle(filepath.Join(dir, "engmod.yml"))
	if err != nil {
		t.Fatal(err)
	}
	return bundle
}

// A document split over files (a glob and a list of paths) loads as the
// document of one file with the same content: the same requirements and the
// same assembled architecture (but for the documents entry it repeats).
// Mutation: not appending the items of a later file to a shared list loses
// REQ-B and FU-B.
// TRLC-LINKS: REQ-EMG-212
// ENGMODEL-LINKS: FU-MODEL-LOADER
func TestSplitDocumentsLoadAsOneDocument(t *testing.T) {
	split, merged := loadFixture(t, writeSplitFixture(t)), loadFixture(t, writeMergedFixture(t))
	if !reflect.DeepEqual(split.Requirements, merged.Requirements) || len(split.Requirements.Requirements) != 2 {
		t.Fatalf("requirements differ:\nsplit  %+v\nmerged %+v", split.Requirements, merged.Requirements)
	}
	split.Architecture.Model.Documents, merged.Architecture.Model.Documents = DocumentReferences{}, DocumentReferences{}
	if !reflect.DeepEqual(split.Architecture, merged.Architecture) {
		t.Fatalf("architecture differs:\nsplit  %+v\nmerged %+v", split.Architecture.AuthoredArchitecture.FunctionalUnits, merged.Architecture.AuthoredArchitecture.FunctionalUnits)
	}
	if files := split.Sources.Files("requirements"); len(files) != 2 || filepath.Base(files[1]) != "b.yml" {
		t.Fatalf("requirements files = %v", files)
	}
}

// loadError is one model edit and the texts its load error must contain.
type loadError struct {
	name  string
	edit  func(t *testing.T, dir string)
	wants []string
}

// requireLoadErrors applies each edit to a fresh split fixture and requires
// the load to fail with every text of the case.
func requireLoadErrors(t *testing.T, cases []loadError) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := writeSplitFixture(t)
			c.edit(t, dir)
			_, err := LoadBundle(filepath.Join(dir, "engmod.yml"))
			requireErrorHas(t, err, c.wants)
		})
	}
}

// requireErrorHas fails unless err contains every text of wants.
func requireErrorHas(t *testing.T, err error, wants []string) {
	t.Helper()
	for _, want := range wants {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("want a load error containing %q, got %v", want, err)
		}
	}
}

// writeIn returns an edit that writes content to the file rel of the model.
func writeIn(rel, content string) func(t *testing.T, dir string) {
	return func(t *testing.T, dir string) { writeTestFile(t, filepath.Join(dir, filepath.FromSlash(rel)), content) }
}

// replaceIn returns an edit that replaces old by repl in the file rel.
func replaceIn(rel, old, repl string) func(t *testing.T, dir string) {
	return func(t *testing.T, dir string) {
		path := filepath.Join(dir, filepath.FromSlash(rel))
		writeTestFile(t, path, strings.Replace(readTestFile(t, path), old, repl, 1))
	}
}

// An id defined in two files of a document, and a key whose value is not a
// mapping or a list set in two files, fail the load with the file, line and
// column of both places.
// Mutation: dropping the id check of recordItem loads the duplicate.
// TRLC-LINKS: REQ-EMG-213
// ENGMODEL-LINKS: FU-MODEL-LOADER
func TestSplitDocumentsRefuseDuplicatesAcrossFiles(t *testing.T) {
	requireLoadErrors(t, []loadError{
		{"duplicate id", writeIn("model/requirements/b.yml", SchemaVersionLine+"\nrequirements:\n  - id: REQ-A\n    text: The system shall log.\n"),
			[]string{"b.yml:3:5: requirements document: requirements REQ-A is already defined at", "a.yml:4:5"}},
		{"duplicate nested id", writeIn("model/architecture-b.yml", SchemaVersionLine+"\narchitecture:\n  functionalUnits:\n    - id: FU-A\n      name: A again\n"),
			[]string{"architecture-b.yml:4:7: architecture document: architecture.functionalUnits FU-A is already defined at", "architecture.yml:4:7"}},
		{"scalar set twice", func(t *testing.T, dir string) {
			replaceIn("model/requirements/a.yml", "lintRun: {}", "lintRun: {mode: strict}")(t, dir)
			writeIn("model/requirements/b.yml", SchemaVersionLine+"\nlintRun: {mode: strict}\nrequirements: []\n")(t, dir)
		},
			[]string{"b.yml:2:11: requirements document: lintRun.mode is already set at", "a.yml:2:11"}},
		{"mapping and list", writeIn("model/architecture-b.yml", SchemaVersionLine+"\narchitecture:\n  functionalUnits: {}\n"),
			[]string{"architecture-b.yml:3:3: architecture document: architecture.functionalUnits is already set at", "architecture.yml:3:3"}},
	})
}

// A documents entry that is one path, matches no file, leaves the model
// directory or uses **, a file listed by two kinds and a file without
// schemaVersion are load errors that say what is wrong.
// Mutation: accepting a one-path entry loads the first case.
// TRLC-LINKS: REQ-EMG-212
// ENGMODEL-LINKS: FU-MODEL-LOADER
func TestDocumentsEntriesAreListsOfLocalPatterns(t *testing.T) {
	requireLoadErrors(t, []loadError{
		{"one path", replaceIn("engmod.yml", "catalog: [model/catalog.yml]", "catalog: model/catalog.yml"),
			[]string{"engmod.yml:10:12: documents.catalog must be a list of paths or globs; fix: write catalog: [model/catalog.yml]"}},
		{"no match", replaceIn("engmod.yml", "requirements/*.yml", "reqs/*.yml"), []string{`documents.requirements entry "model/reqs/*.yml" matches no file`}},
		{"outside", replaceIn("engmod.yml", "model/catalog.yml", "../catalog.yml"), []string{`documents.catalog entry "../catalog.yml" must be a path or glob inside the model directory`}},
		{"double star", replaceIn("engmod.yml", "requirements/*.yml", "**/*.yml"), []string{"no **"}},
		{"two kinds", replaceIn("engmod.yml", "views: [model/views.yml]", "views: [model/views.yml, model/catalog.yml]"),
			[]string{"documents.views: model/catalog.yml is already listed by documents.catalog"}},
		{"no schemaVersion", writeIn("model/requirements/b.yml", "requirements:\n"+splitRequirementB), []string{"b.yml", "schemaVersion"}},
	})
}

// The sources of a split document name the file that defines each stable ID,
// nested ones included, and the file, line and local YAML path of each item
// of a merged list.
// Mutation: recording the merged index as the local path names
// requirements[1] instead of requirements[0] in b.yml.
// TRLC-LINKS: REQ-EMG-213, REQ-EMG-214
// ENGMODEL-LINKS: FU-MODEL-LOADER
func TestSplitDocumentSourcesNameTheFile(t *testing.T) {
	sources := loadFixture(t, writeSplitFixture(t)).Sources
	file, _ := sources.EntityFile("requirements", "REQ-B")
	kind, state, _ := sources.Entity("STATE-B")
	item, rest, _ := sources["requirements"].Locate("requirements[1].text")
	got := []any{filepath.Base(file), kind, state.Line, filepath.Base(item.File), item.Path, item.Line, rest}
	if want := []any{"b.yml", "behavior", 9, "b.yml", "requirements[0]", 3, ".text"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("sources: got %v, want %v", got, want)
	}
}

// A schema error in a later file of a split document names that file and
// the line in it.
// Mutation: validating only the first file of a document loads the model.
// TRLC-LINKS: REQ-EMG-214
// ENGMODEL-LINKS: FU-MODEL-LOADER, FU-VALIDATION-ENGINE
func TestSplitDocumentSchemaErrorNamesTheFile(t *testing.T) {
	requireLoadErrors(t, []loadError{
		{"unknown field", replaceIn("model/requirements/b.yml", "    appliesTo: [FU-B]\n", "    appliesTo: [FU-B]\n    owner: FU-B\n"),
			[]string{"requirements.1.owner: field not allowed", "b.yml:6:5"}},
	})
}

// A field the schema of its document does not define fails the load with
// the schema error, at its file and line, whatever the field once meant:
// the removed pinned.fingerprint, contract.provides ref and
// composition.allocations have no diagnostic of their own.
// Mutation: putting fingerprint back into #ReqLinkPin loads the first case.
// TRLC-LINKS: REQ-EMG-218
// ENGMODEL-LINKS: FU-MODEL-LOADER, FU-VALIDATION-ENGINE
func TestRemovedFieldsAreNotAllowed(t *testing.T) {
	requireLoadErrors(t, []loadError{
		{"pinned.fingerprint", writeReqLinks("    pinned: {version: v1.0.0, fingerprint: sha256:aa}\n"), []string{"fingerprint: field not allowed", "req-links.yml:6:"}},
		{"provides ref", writeIn("model/architecture-b.yml", SchemaVersionLine+"\narchitecture:\n  contract:\n    provides:\n      - {id: CAP-A, kind: capability, ref: REQ-A}\n"),
			[]string{"ref: field not allowed", "architecture-b.yml:5:"}},
		{"allocations", writeIn("model/architecture-b.yml", SchemaVersionLine+"\narchitecture:\n  composition:\n    allocations: []\n"),
			[]string{"allocations: field not allowed", "architecture-b.yml:4:"}},
	})
}

// writeReqLinks returns an edit that adds a requirement link document whose
// one link has the given pinned line.
func writeReqLinks(pinned string) func(t *testing.T, dir string) {
	return func(t *testing.T, dir string) {
		replaceIn("engmod.yml", "  decisions: [model/decisions.yml]\n", "  decisions: [model/decisions.yml]\n  reqLinks: [model/req-links.yml]\n")(t, dir)
		writeIn("model/req-links.yml", SchemaVersionLine+"\nreqLinks:\n  - id: LNK-A\n    parent: REQ-A\n    child: dep::CAP-X\n"+pinned+"    status: claimed\n")(t, dir)
	}
}

// A new entity goes into the file of the first entity of its owning unit; a
// document of one file takes it in that file; a split document with no
// entity of the unit, or a new entity without a unit, asks for the file.
// Mutation: returning the first file for any unit puts FU-B's requirement
// into a.yml.
// TRLC-LINKS: REQ-EMG-215
// ENGMODEL-LINKS: FU-MODEL-LOADER
func TestNewEntityFileIsTheFileOfTheOwningUnit(t *testing.T) {
	bundle := loadFixture(t, writeSplitFixture(t))
	for _, c := range []struct{ kind, unit, want string }{
		{"requirements", "FU-B", "b.yml"}, {"requirements", "FU-A", "a.yml"}, {"catalog", "", "catalog.yml"},
		{"requirements", "FU-C", "none defines an entity of FU-C: name the file"},
		{"requirements", "", "has no owning unit: name the file"},
	} {
		file, err := bundle.NewEntityFile(c.kind, c.unit)
		if got := filepath.Base(file) + errorText(err); !strings.Contains(got, c.want) {
			t.Errorf("new %s entity of %q: %q, want %q", c.kind, c.unit, got, c.want)
		}
	}
}

// errorText is the text of err, or "".
func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// The canonical form of a split model equals the one of the same model in
// one file per document, and so does the canonical form of the merged copy
// WriteMergedModel writes; a changed value changes it. WriteMergedModel
// refuses the model's own directory.
// Mutation: not sorting the shared lists by id makes the forms differ when
// a file order changes the list order.
// TRLC-LINKS: REQ-EMG-217
// ENGMODEL-LINKS: FU-MODEL-LOADER
func TestCanonicalModelOfSplitEqualsMerged(t *testing.T) {
	splitDir, mergedDir := writeSplitFixture(t), writeMergedFixture(t)
	replaceIn("engmod.yml", "requirements/*.yml", "requirements/b.yml, model/requirements/a.yml")(t, splitDir)
	split, merged := canonicalOf(t, splitDir), canonicalOf(t, mergedDir)
	if !bytes.Equal(split, merged) || !bytes.Contains(split, []byte("REQ-B")) {
		t.Fatalf("canonical forms differ:\n%s\n---\n%s", split, merged)
	}
	out := filepath.Join(t.TempDir(), "merged")
	if err := WriteMergedModel(filepath.Join(splitDir, "engmod.yml"), out); err != nil {
		t.Fatal(err)
	}
	if copied := canonicalOf(t, out); !bytes.Equal(copied, split) {
		t.Fatalf("the merged copy differs:\n%s", copied)
	}
	replaceIn("model/requirements/b.yml", "log the outcome", "log the result")(t, splitDir)
	if bytes.Equal(canonicalOf(t, splitDir), merged) {
		t.Fatal("a changed requirement text left the canonical form unchanged")
	}
	if err := WriteMergedModel(filepath.Join(splitDir, "engmod.yml"), splitDir); err == nil {
		t.Fatal("WriteMergedModel wrote into the model's own directory")
	}
}

// canonicalOf is the canonical form of the model in dir.
func canonicalOf(t *testing.T, dir string) []byte {
	t.Helper()
	data, err := CanonicalModel(filepath.Join(dir, "engmod.yml"))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// DocumentListManifest reads a manifest of a revision committed before the
// documents entries were lists as lists of one path, and leaves a manifest
// of lists unchanged.
// Mutation: returning the manifest unchanged leaves documents.catalog a
// string.
// TRLC-LINKS: REQ-EMG-216
// ENGMODEL-LINKS: FU-MODEL-LOADER
func TestDocumentListManifestReadsOnePathAsAList(t *testing.T) {
	old := strings.ReplaceAll(strings.ReplaceAll(validManifest, ": [model/", ": model/"), ".yml]", ".yml")
	data, err := DocumentListManifest([]byte(old))
	if err != nil || !bytes.Contains(data, []byte("catalog: [model/catalog.yml]")) {
		t.Fatalf("converted manifest (%v):\n%s", err, data)
	}
	if same, err := DocumentListManifest([]byte(validManifest)); err != nil || string(same) != validManifest {
		t.Fatalf("a manifest of lists changed (%v):\n%s", err, same)
	}
}

// A model reads only its own files: a document file that is a symlink to a
// file outside the model directory fails the load naming the file, also
// through a glob, while a symlink to a file inside the model directory
// loads.
// Mutation: dropping the confinedRel check in DirMatcher loads the outside
// file.
// TRLC-LINKS: REQ-EMG-245
// ENGMODEL-LINKS: FU-MODEL-LOADER, CTRL-MCP-PATH-BOUNDARY
func TestDocumentFilesAreReadOnlyInsideTheModel(t *testing.T) {
	dir := writeSplitFixture(t)
	inside := filepath.Join(dir, "model", "requirements", "b.yml")
	kept := filepath.Join(dir, "model", "b-kept.yml")
	if err := os.Rename(inside, kept); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(kept, inside); err != nil {
		t.Fatal(err)
	}
	loadFixture(t, dir)
	outside := filepath.Join(t.TempDir(), "b.yml")
	writeTestFile(t, outside, readTestFile(t, kept))
	if err := os.Remove(inside); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, inside); err != nil {
		t.Fatal(err)
	}
	_, err := LoadBundle(filepath.Join(dir, "engmod.yml"))
	requireErrorHas(t, err, []string{"model/requirements/b.yml", "resolves outside the model root through a symlink"})
}

// A documents match that cannot be read is an error, never a file silently
// left out of the document: a file in a directory that may be listed but not
// searched (Stat fails with permission denied) fails the match naming it,
// while a dangling symlink, which does not exist, is skipped.
// Mutation: skipping every Stat error in dirMatch drops the unreadable file
// and fails this test.
// TRLC-LINKS: REQ-EMG-245
// ENGMODEL-LINKS: FU-MODEL-LOADER
func TestDirMatcherReportsUnreadableMatches(t *testing.T) {
	dir := t.TempDir()
	writeTestFile(t, filepath.Join(dir, "model", "a.yml"), "schemaVersion: 3\n")
	if err := os.Symlink(filepath.Join(dir, "gone.yml"), filepath.Join(dir, "model", "dangling.yml")); err != nil {
		t.Fatal(err)
	}
	if got, err := DirMatcher(dir)("model/*.yml"); err != nil || strings.Join(got, ",") != "model/a.yml" {
		t.Fatalf("matches = %v, %v; want model/a.yml and the dangling symlink skipped", got, err)
	}
	locked := filepath.Join(dir, "locked")
	writeTestFile(t, filepath.Join(locked, "b.yml"), "schemaVersion: 3\n")
	if err := os.Chmod(locked, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o700) })
	if _, err := os.Stat(filepath.Join(locked, "b.yml")); err == nil {
		t.Fatal("fixture: the file of a directory without search permission can be read (running as root?)")
	}
	_, err := DirMatcher(dir)("locked/*.yml")
	requireErrorHas(t, err, []string{"locked/b.yml", "permission denied"})
}
