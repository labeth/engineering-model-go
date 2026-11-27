// ENGMODEL-OWNER-UNIT: FU-CLI-ORCHESTRATION
package engws

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The requirements of child-a that the split moves to a second file.
const splitAt = "- id: REQ-A-003\n"

// oneFileManifest is child-a's manifest as a revision committed before the
// documents entries were lists wrote it: one path per document.
func oneFileManifest(t *testing.T, dir string) {
	t.Helper()
	path := filepath.Join(dir, "engmod.yml")
	manifest := strings.ReplaceAll(strings.ReplaceAll(read(t, path), ": [model/", ": model/"), ".yml]\n", ".yml\n")
	write(t, path, manifest)
}

// splitRequirements moves the requirements from REQ-A-003 on into
// model/requirements/b.yml and names the requirements by a glob.
func splitRequirements(t *testing.T, dir string) {
	t.Helper()
	whole := read(t, filepath.Join(dir, "model", "requirements.yml"))
	cut := strings.Index(whole, splitAt)
	write(t, filepath.Join(dir, "model", "requirements", "a.yml"), whole[:cut])
	write(t, filepath.Join(dir, "model", "requirements", "b.yml"), "schemaVersion: 3\nrequirements:\n"+whole[cut:])
	if err := os.Remove(filepath.Join(dir, "model", "requirements.yml")); err != nil {
		t.Fatal(err)
	}
	replaceIn(t, filepath.Join(dir, "engmod.yml"), textEdit{Old: "requirements: [model/requirements.yml]", New: "requirements: [model/requirements/*.yml]"})
}

// splitHistory is child-a with three commits: v0.0.9 names one path per
// document, v1.0.0 one file per document as lists, v1.1.0 the requirements
// split over two files by a glob (the working tree).
func splitHistory(t *testing.T) string {
	t.Helper()
	dir := gitModel(t, "child-a", "v1.0.0")
	oneFileManifest(t, dir)
	runGit(t, dir, "commit", "-q", "-am", "one path per document")
	runGit(t, dir, "tag", "v0.0.9")
	runGit(t, dir, "checkout", "-q", "v1.0.0", "--", "engmod.yml")
	splitRequirements(t, dir)
	runGit(t, dir, "add", "-A")
	runGit(t, dir, "commit", "-q", "-m", "split the requirements")
	runGit(t, dir, "tag", "v1.1.0")
	return dir
}

// LoadBundleAtRef reads a model whose documents are split over files, the
// glob matched against the tree at the ref, and a revision whose manifest
// names one path per document; both hold the four requirements of child-a.
// Mutation: matching the documents glob against the working tree instead of
// the tree at the ref fails the v0.0.9 row (model/requirements/*.yml).
// TRLC-LINKS: REQ-EMG-216
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION, FU-MODEL-LOADER
func TestLoadBundleAtRefReadsSplitDocuments(t *testing.T) {
	dir := splitHistory(t)
	for ref, files := range map[string]int{"v0.0.9": 1, "v1.0.0": 1, "v1.1.0": 2} {
		b, err := LoadBundleAtRef(dir, ref)
		if err != nil {
			t.Fatalf("%s: %v", ref, err)
		}
		if got := len(b.Requirements.Requirements); got != 4 || len(b.Sources.Files("requirements")) != files {
			t.Errorf("%s: %d requirements from %v, want 4 from %d files", ref, got, b.Sources.Files("requirements"), files)
		}
	}
}

// engws normalize --ref proves the split commit lost nothing: the working
// tree (split) equals every earlier revision, and a changed requirement
// text differs with exit 1 and the changed line in the diff; without --ref
// it prints the canonical form, and --merged-out writes a merged copy that
// --against finds equal.
// Mutation: comparing the working tree with itself reports equal after the
// edit.
// TRLC-LINKS: REQ-EMG-217
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION
func TestNormalizeProvesTheSplitLosesNothing(t *testing.T) {
	dir := splitHistory(t)
	merged := filepath.Join(t.TempDir(), "merged")
	requireNormalize(t, normalizeCase{[]string{"--ref", "v0.0.9"}, 0, []string{"normalized model equals v0.0.9"}}, dir)
	requireNormalize(t, normalizeCase{[]string{"--ref", "v1.0.0"}, 0, []string{"normalized model equals v1.0.0"}}, dir)
	requireNormalize(t, normalizeCase{[]string{"--merged-out", merged, "--against", filepath.Join(merged, "engmod.yml")}, 0, []string{"equals " + merged}}, dir)
	requireNormalize(t, normalizeCase{nil, 0, []string{"REQ-A-003", "manifest:"}}, dir)
	replaceIn(t, filepath.Join(dir, "model", "requirements", "b.yml"), textEdit{Old: "append a checksum", New: "append a CRC"})
	requireNormalize(t, normalizeCase{[]string{"--ref", "v1.0.0"}, 1, []string{"differs from v1.0.0", "\n+ ", "shall append a CRC to each"}}, dir)
}

// normalizeCase is an engws normalize run: its flags, the exit code and the
// texts its output contains.
type normalizeCase struct {
	args  []string
	code  int
	wants []string
}

// requireNormalize runs engws normalize on the model in dir and checks the
// exit code and the output.
func requireNormalize(t *testing.T, c normalizeCase, dir string) {
	t.Helper()
	code, out, errOut := runMain(t, fakeRegistry{}, append([]string{"normalize", "--repo", dir}, c.args...)...)
	if code != c.code || !outputHasAll(out, c.wants...) {
		t.Fatalf("normalize %v: exit %d, want %d with %q\n%s\n%s", c.args, code, c.code, c.wants, out, errOut)
	}
}

// engws normalize refuses --ref with --against, an argument, an unknown ref
// and a model that does not load, with exit 2.
// Mutation: dropping the --ref/--against check compares with the ref only.
// TRLC-LINKS: REQ-EMG-217
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION
func TestNormalizeRefusesUnusableArguments(t *testing.T) {
	dir := splitHistory(t)
	for name, args := range map[string][]string{
		"both":        {"--ref", "v1.0.0", "--against", "x/engmod.yml"},
		"positional":  {"extra"},
		"unknown ref": {"--ref", "v9.9.9"},
		"no model":    {"--against", filepath.Join(t.TempDir(), "engmod.yml")},
	} {
		if code, _, errOut := runMain(t, fakeRegistry{}, append([]string{"normalize", "--repo", dir}, args...)...); code != 2 || !strings.Contains(errOut, "engws normalize:") {
			t.Errorf("%s: exit %d\n%s", name, code, errOut)
		}
	}
}
