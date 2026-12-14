// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package electronics

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/testutil"
)

// fakeKicad stands for kicad-cli: it writes a file per -o argument (the
// committed BOM export of the variant for a BOM run) and records the runs.
type fakeKicad struct {
	t    *testing.T
	root string
	runs [][]string
}

// Run writes the output of one run.
func (f *fakeKicad) Run(args []string) error {
	f.runs = append(f.runs, args)
	out := argAfter(args, "-o", "")
	if strings.HasSuffix(out, "/") {
		out += "board.gbr"
	}
	testutil.WriteFile(f.t, filepath.Join(f.root, filepath.FromSlash(out)), f.contentOf(args))
	return nil
}

// contentOf is what a run writes: the committed BOM export, an empty
// report or the arguments.
func (f *fakeKicad) contentOf(args []string) string {
	switch args[1] {
	case "erc", "drc":
		return `{"violations": [], "unconnected_items": [], "schematic_parity": []}`
	}
	if args[2] != "bom" {
		return strings.Join(args, " ") + "\n"
	}
	data, err := os.ReadFile(filepath.Join(f.root, "hardware", "bom", argAfter(args, "--variant", "full")+".csv"))
	if err != nil {
		f.t.Fatal(err)
	}
	return string(data)
}

// argAfter is the argument after flag, else def.
func argAfter(args []string, flag, def string) string {
	for i := 0; i+1 < len(args); i++ {
		if args[i] == flag {
			return args[i+1]
		}
	}
	return def
}

// Version is the KiCad version.
func (f *fakeKicad) Version() (string, error) { return "10.0.8", nil }

// released is the fixture with a released package made by the fake runner.
func released(t *testing.T) (string, *fakeKicad) {
	t.Helper()
	manifest := copyFixture(t, edit(electronicsFile, "    revision: A\n", "    revision: A\n    release: {status: released, dir: release/A}\n"),
		edit(electronicsFile, "  - id: VER-NODE-BRINGUP\n", "  - id: VER-NODE-RELEASE\n    kind: release\n    requirements: [REQ-NODE-003]\n  - id: VER-NODE-BRINGUP\n"))
	run := &fakeKicad{t: t, root: filepath.Dir(manifest)}
	if _, err := Release(ReleaseRequest{Bundle: load(t, manifest), Board: "BRD-NODE", Commit: "abc123"}, run); err != nil {
		t.Fatal(err)
	}
	return manifest, run
}

// engkicad release runs one kicad-cli export per output and variant, the
// default variant without --variant, and writes a manifest that the
// release checks accept; a changed output or source after the release is
// release_stale and a missing output kind release_incomplete.
// Mutation: hashing only the outputs lets a changed schematic pass.
// TRLC-LINKS: REQ-EMG-329, REQ-EMG-330
func TestReleasePackageAndItsChecks(t *testing.T) {
	manifest, run := released(t)
	checkRuns(t, run.runs)
	if diags := findings(t, manifest); len(diags) != 0 {
		t.Fatalf("the released fixture has findings:\n%s", lines(diags))
	}
	checkReleased(t, manifest)
	root := filepath.Dir(manifest)
	testutil.ApplyEdit(t, root, edit("release/A/step/BRD-NODE.step", "step", "STEP"))
	testutil.ApplyEdit(t, root, edit(sensorSheetFile, `"100n"`, `"220n"`))
	stale := lines(withCode(findings(t, manifest), CodeReleaseStale))
	if !strings.Contains(stale, "BRD-NODE.step") || !strings.Contains(stale, "sensor.kicad_sch") {
		t.Errorf("a changed output and source are not stale:\n%s", stale)
	}
}

// checkReleased holds the release verification and the normalized BOM.
func checkReleased(t *testing.T, manifest string) {
	t.Helper()
	b := load(t, manifest)
	for _, v := range Verifications(b, Scan(b)) {
		if v.ID == "VER-NODE-RELEASE" && v.Status != "pass" {
			t.Errorf("the release verification is %q", v.Status)
		}
	}
	data, err := os.ReadFile(filepath.Join(filepath.Dir(manifest), "release", "A", "bom", "lite", "bom.json"))
	if err != nil || !strings.Contains(string(data), `"format": "engkicad-bom/1"`) {
		t.Errorf("no normalized lite BOM: %v", err)
	}
}

// checkRuns holds the kicad-cli runs of a release to the plan.
func checkRuns(t *testing.T, runs [][]string) {
	t.Helper()
	var cmds []string
	for _, r := range runs {
		cmds = append(cmds, strings.Join(r, " "))
	}
	all := strings.Join(cmds, "\n")
	for _, want := range []string{"sch export pdf", "pcb export gerbers -l F.Cu,B.Cu,F.Paste", "pcb export drill", "pcb export step",
		"--variant lite hardware/node.kicad_pcb", "--exclude-dnp", "pcb drc --format json --schematic-parity"} {
		if !strings.Contains(all, want) {
			t.Errorf("no run with %q in:\n%s", want, all)
		}
	}
	if len(runs) != 12 {
		t.Errorf("%d runs, want 12:\n%s", len(runs), all)
	}
}

// A released board without a package, of another revision, with a lite
// position file that places a DNP part or cannot be read, or with a DRC
// that did not pass is reported.
// Mutation: ignoring an unreadable position file leaves its DNP unchecked.
// TRLC-LINKS: REQ-EMG-328, REQ-EMG-329
func TestReleaseCheckFindings(t *testing.T) {
	runRed(t, []redCase{
		{"no manifest", []mutation{edit(electronicsFile, "    revision: A\n", "    revision: A\n    release: {status: released, dir: release/none}\n")},
			want(CodeReleaseIncomplete, "no readable manifest", "file does not exist")},
	})
	manifest, _ := released(t)
	root := filepath.Dir(manifest)
	testutil.ApplyEdit(t, root, edit("release/A/manifest.json", `"revision": "A"`, `"revision": "0"`))
	if got := lines(withCode(findings(t, manifest), CodeRevisionMismatch)); !strings.Contains(got, `revision "0"`) {
		t.Errorf("a manifest of another revision is not reported:\n%s", got)
	}
	testutil.WriteFile(t, filepath.Join(root, "release", "A", "positions", "lite", "positions.csv"), "Ref,Val,Package,PosX,PosY,Rot,Side\n\"U3\",\"24LC02\",\"SOIC-8\",1,2,0,top\n")
	if got := lines(withCode(findings(t, manifest), CodeVariantMismatch)); !strings.Contains(got, "places U3") {
		t.Errorf("a lite position file that places the DNP U3 is not reported:\n%s", got)
	}
	testutil.WriteFile(t, filepath.Join(root, "release", "A", "positions", "lite", "positions.csv"), "Ref,Val\n\"U3,24LC02\n")
	if got := lines(withCode(findings(t, manifest), CodeReleaseIncomplete)); !strings.Contains(got, "positions.csv of variant \"lite\" is unreadable") {
		t.Errorf("an unreadable lite position file is not reported:\n%s", got)
	}
	testutil.ApplyEdit(t, root, edit(drcFile, `"violations": []`, `"violations": [{"type": "clearance", "severity": "error", "description": "x"}]`))
	if got := lines(withCode(findings(t, manifest), CodeReleaseUnclean)); !strings.Contains(got, "DRC is fail") {
		t.Errorf("a release with a failing DRC is not unclean:\n%s", got)
	}
}

// A release into a folder that holds other files is refused.
// TRLC-LINKS: REQ-EMG-330
func TestReleaseRefusesAForeignFolder(t *testing.T) {
	manifest := copyFixture(t)
	root := filepath.Dir(manifest)
	testutil.WriteFile(t, filepath.Join(root, "out", "keep.txt"), "mine")
	_, err := Release(ReleaseRequest{Bundle: load(t, manifest), Board: "BRD-NODE", Out: "out"}, &fakeKicad{t: t, root: root})
	if err == nil || !strings.Contains(err.Error(), "no manifest.json") {
		t.Fatalf("release into a foreign folder: %v", err)
	}
	if _, err := Release(ReleaseRequest{Bundle: load(t, manifest), Board: "BRD-NODE", Out: "../x"}, &fakeKicad{t: t, root: root}); err == nil {
		t.Fatal("release outside the model folder succeeds")
	}
}

// A release never removes what it did not write: the model folder and a
// folder that holds a source of the board are refused, even with a
// manifest.json in them, and so is a folder whose manifest is of another
// board or that holds a file its manifest does not list. A rerun over the
// board's own package replaces it.
// Mutation: os.RemoveAll of a folder with any manifest.json deletes the model.
// TRLC-LINKS: REQ-EMG-330
func TestReleaseRemovesOnlyItsOwnPackage(t *testing.T) {
	manifest, run := released(t)
	root := filepath.Dir(manifest)
	b := load(t, manifest)
	for _, out := range []string{".", "./", "hardware"} {
		testutil.WriteFile(t, filepath.Join(root, filepath.FromSlash(out), "manifest.json"), `{"format": "engkicad-release/1", "board": "BRD-NODE"}`)
		refuseRelease(t, releaseErr(run, ReleaseRequest{Bundle: b, Board: "BRD-NODE", Out: out}))
		mustExist(t, manifest, filepath.Join(root, "hardware", "node.kicad_pcb"))
	}
	testutil.WriteFile(t, filepath.Join(root, "other", "manifest.json"), `{"format": "engkicad-release/1", "board": "BRD-OTHER"}`)
	testutil.WriteFile(t, filepath.Join(root, "other", "keep.txt"), "mine")
	refuseRelease(t, releaseErr(run, ReleaseRequest{Bundle: b, Board: "BRD-NODE", Out: "other"}), `"BRD-OTHER"`)
	mustExist(t, filepath.Join(root, "other", "keep.txt"))
	pkg := filepath.Join(root, "release", "A")
	testutil.WriteFile(t, filepath.Join(pkg, "notes.txt"), "mine")
	refuseRelease(t, releaseErr(run, ReleaseRequest{Bundle: b, Board: "BRD-NODE"}), "notes.txt")
	mustExist(t, filepath.Join(pkg, "notes.txt"), filepath.Join(pkg, "manifest.json"), filepath.Join(pkg, "step", "BRD-NODE.step"))
	if err := os.Remove(filepath.Join(pkg, "notes.txt")); err != nil {
		t.Fatal(err)
	}
	if _, err := Release(ReleaseRequest{Bundle: b, Board: "BRD-NODE"}, run); err != nil {
		t.Fatalf("a rerun over the board's own package: %v", err)
	}
	mustExist(t, filepath.Join(pkg, "manifest.json"))
}

// A planted manifest that lists a path outside the release folder, an
// absolute path or one with .., is refused before anything is removed, so
// the file outside and the package stay. The files a rerun removes come
// from the folder itself, so the refusal is a second safeguard.
// Mutation: dropping the filepath.IsLocal check of listedFiles lets the
// rerun replace the package.
// TRLC-LINKS: REQ-EMG-330
func TestAPlantedManifestWithAPathOutsideIsRefused(t *testing.T) {
	manifest, run := released(t)
	root := filepath.Dir(manifest)
	pkg := filepath.Join(root, "release", "A")
	outside := filepath.Join(root, "keep.txt")
	testutil.WriteFile(t, outside, "mine")
	for _, listed := range []string{outside, "../../keep.txt"} {
		m := releasedManifest(t, manifest)
		m.Files = append(m.Files, ManifestFile{Path: listed, SHA256: strings.Repeat("0", 64)})
		testutil.WriteFile(t, filepath.Join(pkg, ManifestName), string(manifestJSON(&m)))
		refuseRelease(t, releaseErr(run, ReleaseRequest{Bundle: load(t, manifest), Board: "BRD-NODE"}), "outside the folder")
		mustExist(t, outside, filepath.Join(pkg, ManifestName), filepath.Join(pkg, "step", "BRD-NODE.step"))
	}
}

// The removal of a previous package stays inside the release folder, also
// when a folder of the package was swapped for a symlink to another folder
// after its files were listed (a race the release itself cannot stage, so
// the test calls the removal directly; it needs a host with symlinks). The
// removal stops with the escape and leaves the manifest, which goes last.
// Mutation: removing by os.Remove(filepath.Join(pkg.Name(), rel)) deletes the file
// the symlink leads to; removing the files in their listed order removes
// the manifest first.
// TRLC-LINKS: REQ-EMG-330
func TestTheRemovalStaysInsideTheReleaseFolder(t *testing.T) {
	dir := t.TempDir()
	pkg := filepath.Join(dir, "release", "A")
	outside := filepath.Join(dir, "elsewhere", "BRD-NODE.step")
	testutil.WriteFile(t, outside, "mine")
	testutil.WriteFile(t, filepath.Join(pkg, ManifestName), "{}")
	if err := os.Symlink(filepath.Dir(outside), filepath.Join(pkg, "step")); err != nil {
		t.Skip("no symlinks here:", err)
	}
	root, err := os.OpenRoot(pkg)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	err = removeInside(root, []string{ManifestName, filepath.Join("step", "BRD-NODE.step")})
	if err == nil || !strings.Contains(err.Error(), "escapes") {
		t.Errorf("a removal through a symlink out of the release folder: %v, want an escape error", err)
	}
	mustExist(t, outside, filepath.Join(pkg, ManifestName))
}

// The release folder is opened through the model folder, so a folder above
// it swapped for a symlink out of the model folder after the check leads
// nowhere: the swap's view of the folder is refused and the package the
// symlink points at stays.
// Mutation: opening the release folder by its path (os.OpenRoot of
// root/out) empties the folder outside the model.
// TRLC-LINKS: REQ-EMG-330
func TestTheSwapOpensTheReleaseFolderThroughTheModelFolder(t *testing.T) {
	dir := t.TempDir()
	model := filepath.Join(dir, "model")
	elsewhere := filepath.Join(dir, "elsewhere")
	testutil.WriteFile(t, filepath.Join(elsewhere, "A", ManifestName), `{"format": "engkicad-release/2", "board": "BRD-NODE", "files": [{"path": "keep.txt"}]}`)
	testutil.WriteFile(t, filepath.Join(elsewhere, "A", "keep.txt"), "mine")
	if err := os.MkdirAll(model, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(elsewhere, filepath.Join(model, "release")); err != nil {
		t.Skip("no symlinks here:", err)
	}
	err := inPackage(model, "release/A", func(_, pkg *os.Root) error { return clearPackage(pkg, "release/A", "BRD-NODE") })
	if err == nil || !strings.Contains(err.Error(), "escapes") {
		t.Errorf("a release folder below a symlink out of the model folder: %v, want an escape error", err)
	}
	mustExist(t, filepath.Join(elsewhere, "A", "keep.txt"), filepath.Join(elsewhere, "A", ManifestName))
}

// manyFiles is a runner that also writes n extra files into the folder of
// its first run with a folder output.
type manyFiles struct {
	*fakeKicad
	n    int
	done *bool
}

// Run writes the output of one run and, on the first folder output, n more
// files.
func (m manyFiles) Run(args []string) error {
	if out := argAfter(args, "-o", ""); strings.HasSuffix(out, "/") && !*m.done {
		*m.done = true
		for i := range m.n {
			testutil.WriteFile(m.t, filepath.Join(m.root, filepath.FromSlash(out), fmt.Sprintf("extra-%d.gbr", i)), "x\n")
		}
	}
	return m.fakeKicad.Run(args)
}

// The release writes no manifest that its own checks would refuse to read:
// a package of more files than MaxManifestFiles is refused instead of
// listed in part, and the previous package stays; the size rule counts
// files, sources and records together.
// Mutation: stopping the walk at MaxManifestFiles (listing the package in
// part), or not checking the size of the manifest the release writes,
// fails this test.
// TRLC-LINKS: REQ-EMG-330
func TestTheReleaseRefusesAManifestTooLargeToRead(t *testing.T) {
	manifest, run := released(t)
	pkg := filepath.Join(filepath.Dir(manifest), "release", "A")
	before, err := os.ReadFile(filepath.Join(pkg, ManifestName))
	if err != nil {
		t.Fatal(err)
	}
	prev := releasedManifest(t, manifest)
	// The package files alone are one more than a manifest may list, and then
	// exactly as many, with the sources and records on top.
	for _, c := range []struct {
		files int
		want  string
	}{
		{4097, "the package has more than 4096 files"},
		{4096, "lists more than 4096 files and records"},
	} {
		extra := c.files - len(prev.Files)
		refuseRelease(t, releaseErr(manyFiles{run, extra, new(bool)}, ReleaseRequest{Bundle: load(t, manifest), Board: "BRD-NODE"}), c.want)
		if after, _ := os.ReadFile(filepath.Join(pkg, ManifestName)); string(after) != string(before) {
			t.Fatalf("a package of %d files: a refused release replaced the previous manifest", c.files)
		}
		onlyEntry(t, filepath.Join(filepath.Dir(manifest), "release"), "A") // no staging folder is left
	}
	m := Manifest{Files: make([]ManifestFile, 4094), Sources: make([]ManifestFile, 1), Model: make([]ManifestRecord, 1)}
	if err := checkManifestSize(&m); err != nil {
		t.Errorf("a manifest of exactly 4096 entries: %v", err)
	}
	m.Model = append(m.Model, ManifestRecord{})
	if err := checkManifestSize(&m); err == nil {
		t.Error("a manifest of 4097 entries is accepted")
	}
}

// releaseErr is the error of a release.
func releaseErr(run Runner, req ReleaseRequest) error {
	_, err := Release(req, run)
	return err
}

// refuseRelease fails the test unless a release was refused with an error
// that holds each of want.
func refuseRelease(t *testing.T, err error, want ...string) {
	t.Helper()
	if err == nil {
		t.Error("the release succeeds, want a refusal")
		return
	}
	for _, w := range want {
		if !strings.Contains(err.Error(), w) {
			t.Errorf("release: %v, want a refusal with %q", err, w)
		}
	}
}

// mustExist fails the test for each path that is not there.
func mustExist(t *testing.T, paths ...string) {
	t.Helper()
	for _, p := range paths {
		if _, err := os.Lstat(p); err != nil {
			t.Errorf("%s was removed: %v", filepath.Base(p), err)
		}
	}
}

// failingKicad is a kicad-cli whose STEP export fails, after the runs
// before it wrote their files.
type failingKicad struct{ fakeKicad }

// Run fails the STEP export and runs the others.
func (f *failingKicad) Run(args []string) error {
	if args[2] == "step" {
		return os.ErrPermission
	}
	return f.fakeKicad.Run(args)
}

// A failed release leaves the previous package as it was and no staging
// folder, so the checks still accept it and a rerun replaces it; a failed
// first release leaves no release folder.
// Mutation: making the package in the release folder itself leaves a
// folder with files but no manifest, which the rerun refuses.
// TRLC-LINKS: REQ-EMG-330
func TestAFailedReleaseCanBeRerun(t *testing.T) {
	manifest, run := released(t)
	root := filepath.Dir(manifest)
	b := load(t, manifest)
	failing := &failingKicad{fakeKicad{t: t, root: root}}
	refuseRelease(t, releaseErr(failing, ReleaseRequest{Bundle: b, Board: "BRD-NODE"}), "step")
	onlyEntry(t, filepath.Join(root, "release"), "A")
	if diags := findings(t, manifest); len(diags) != 0 {
		t.Errorf("the previous package has findings after a failed release:\n%s", lines(diags))
	}
	if _, err := Release(ReleaseRequest{Bundle: b, Board: "BRD-NODE"}, run); err != nil {
		t.Fatalf("a rerun after a failed release: %v", err)
	}
	onlyEntry(t, filepath.Join(root, "release"), "A")
	refuseRelease(t, releaseErr(failing, ReleaseRequest{Bundle: b, Board: "BRD-NODE", Out: "first/A"}), "step")
	onlyEntry(t, filepath.Join(root, "first"))
}

// A swap that fails, here because the release folder gained a file its
// manifest does not list while the package was made, returns no manifest
// and leaves no staging folder; the file and the previous package stay.
// Mutation: not removing the staging folder after a failed swap leaves it
// next to the release folder.
// TRLC-LINKS: REQ-EMG-330
func TestAFailedSwapLeavesNoStagingFolder(t *testing.T) {
	manifest, _ := released(t)
	root := filepath.Dir(manifest)
	stray := filepath.Join(root, "release", "A", "stray.txt")
	planting := &plantingKicad{fakeKicad: fakeKicad{t: t, root: root}, path: stray}
	m, err := Release(ReleaseRequest{Bundle: load(t, manifest), Board: "BRD-NODE"}, planting)
	refuseRelease(t, err, "release/A")
	if m != nil {
		t.Error("a failed swap returns a manifest")
	}
	onlyEntry(t, filepath.Join(root, "release"), "A")
	mustExist(t, stray, filepath.Join(root, "release", "A", ManifestName))
}

// plantingKicad is a kicad-cli that writes a file the previous manifest
// does not list into the release folder on its first run.
type plantingKicad struct {
	fakeKicad
	path    string
	planted bool
}

// Run plants the file once and runs the export.
func (f *plantingKicad) Run(args []string) error {
	if !f.planted {
		f.planted = true
		if err := os.WriteFile(f.path, []byte("stray"), 0o644); err != nil {
			return err
		}
	}
	return f.fakeKicad.Run(args)
}

// onlyEntry fails the test unless the folder holds exactly the names.
func onlyEntry(t *testing.T, dir string, names ...string) {
	t.Helper()
	entries, _ := os.ReadDir(dir)
	var got []string
	for _, e := range entries {
		got = append(got, e.Name())
	}
	if strings.Join(got, ",") != strings.Join(names, ",") {
		t.Errorf("%s holds %v, want %v", filepath.Base(dir), got, names)
	}
}

// A board whose board file cannot be read gets no package: the Gerbers
// would fall back to F.Cu and B.Cu and miss the inner copper.
// Mutation: releasing with an unread board file runs kicad-cli.
// TRLC-LINKS: REQ-EMG-330
func TestReleaseNeedsAReadableBoardFile(t *testing.T) {
	manifest := copyFixture(t, edit("hardware/node.kicad_pcb", "(kicad_pcb", "(kicad_pcb ("))
	run := &fakeKicad{t: t, root: filepath.Dir(manifest)}
	refuseRelease(t, releaseErr(run, ReleaseRequest{Bundle: load(t, manifest), Board: "BRD-NODE", Out: "out"}), "node.kicad_pcb", "could not be read")
	if len(run.runs) != 0 {
		t.Errorf("kicad-cli ran %d times for an unreadable board file", len(run.runs))
	}
}
