// ENGMODEL-OWNER-UNIT: FU-CLI-ORCHESTRATION
package engws

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
)

// sync writes engmod.work.yml at the root with only the local checkouts and
// go.work with every checkout that has go.mod (a non-local checkout is at its
// published tag, so go test and go run work in it), and git status stays
// clean in every checkout.
// Mutation: writing the work file into a checkout, listing every checkout in
// engmod.work.yml, or listing only local checkouts in go.work fails this test.
// TRLC-LINKS: REQ-EMG-068
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION
func TestSyncWritesRootFilesOnlyForLocalCheckouts(t *testing.T) {
	root := t.TempDir()
	a := checkout(t, repoSpec{Root: root, Name: "if-a"})
	write(t, filepath.Join(a, "go.mod"), "module example.com/go/if-a\n\ngo 1.25\n")
	runGit(t, a, "add", "go.mod")
	runGit(t, a, "commit", "-q", "-m", "go")
	runGit(t, a, "tag", "-f", "v0.1.0") // still tagged -> not local
	b := checkout(t, repoSpec{Root: root, Name: "svc-b"}, dep{"ia", "if-a", "v0.1.0"})
	write(t, filepath.Join(b, "go.mod"), "module example.com/go/svc-b\n\ngo 1.25\n")
	runGit(t, b, "add", "go.mod")
	runGit(t, b, "commit", "-q", "-m", "go") // untagged -> local
	out, _ := syncOK(t, syncTarget{Registry: allPublished("if-a", "svc-b"), Root: root})
	assertSyncedWorkFile(t, root)
	assertAllIn(t, labeledText{What: "go.work", Body: read(t, filepath.Join(root, GoWorkFileName))}, "\t./svc-b\n", "\t./if-a\n", "\ngo 1.")
	assertAllIn(t, labeledText{What: "sync output", Body: out}, "1 local of 2")
	assertClean(t, a)
	assertClean(t, b)
}

// syncTarget is the registry and workspace root a sync test runs against.
type syncTarget struct {
	Registry Registry
	Root     string
}

// labeledText is a text and what it is, for failure messages.
type labeledText struct{ What, Body string }

// exitWant is an expected exit code and a part of the output.
type exitWant struct {
	Code int
	Out  string
}

// syncOK runs engws sync with extra arguments and fails the test unless it exits 0.
func syncOK(t *testing.T, target syncTarget, extra ...string) (out, errOut string) {
	t.Helper()
	code, out, errOut := runMain(t, target.Registry, append([]string{"--root", target.Root, "sync"}, extra...)...)
	if code != 0 {
		t.Fatalf("sync: %d\n%s\n%s", code, out, errOut)
	}
	return out, errOut
}

// assertAllIn fails unless text contains every part.
func assertAllIn(t *testing.T, text labeledText, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(text.Body, part) {
			t.Fatalf("%s lacks %q:\n%s", text.What, part, text.Body)
		}
	}
}

// assertNoneIn fails when text contains any part.
func assertNoneIn(t *testing.T, text labeledText, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if strings.Contains(text.Body, part) {
			t.Fatalf("%s has %q:\n%s", text.What, part, text.Body)
		}
	}
}

// assertSyncedWorkFile checks the work file of the local-only sync test: the
// generated header, the local checkout and not the published one.
func assertSyncedWorkFile(t *testing.T, root string) {
	t.Helper()
	path := filepath.Join(root, model.WorkspaceFileName)
	work := read(t, path)
	if !strings.HasPrefix(work, "# "+generatedHeader+"\nschemaVersion: 3\n") {
		t.Fatalf("work file header:\n%s", work)
	}
	assertAllIn(t, labeledText{What: "work file", Body: work}, "module: "+modulePathOf("svc-b")+"\n    path: ./svc-b")
	assertNoneIn(t, labeledText{What: "work file", Body: work}, "if-a")
	if _, err := model.LoadWorkspace(path); err != nil {
		t.Fatalf("library rejects work file: %v", err)
	}
}

// go.work is removed when no checkout has go.mod, and the work file then
// lists no replacements.
// Mutation: leaving a stale go.work fails this test.
// TRLC-LINKS: REQ-EMG-068
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION
func TestSyncRemovesGoWorkWithoutLocalGoModules(t *testing.T) {
	root := t.TempDir()
	checkout(t, repoSpec{Root: root, Name: "if-a"})
	write(t, filepath.Join(root, GoWorkFileName), "// "+generatedHeader+"\n\ngo 1.25\n\nuse ./old\n")
	if code, _, errOut := runMain(t, allPublished("if-a"), "--root", root, "sync"); code != 0 {
		t.Fatal(errOut)
	}
	if _, err := os.Stat(filepath.Join(root, GoWorkFileName)); !os.IsNotExist(err) {
		t.Fatalf("go.work still present: %v", err)
	}
	work, _ := os.ReadFile(filepath.Join(root, model.WorkspaceFileName))
	if !strings.Contains(string(work), "replacements: []") {
		t.Fatalf("work file:\n%s", work)
	}
}

// --all lists every checkout.
// Mutation: ignoring --all fails this test.
// TRLC-LINKS: REQ-EMG-068
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION
func TestSyncAllListsEveryCheckout(t *testing.T) {
	root := t.TempDir()
	checkout(t, repoSpec{Root: root, Name: "if-a"})
	checkout(t, repoSpec{Root: root, Name: "if-b"})
	if code, _, errOut := runMain(t, allPublished("if-a", "if-b"), "--root", root, "sync", "--all"); code != 0 {
		t.Fatal(errOut)
	}
	work, _ := os.ReadFile(filepath.Join(root, model.WorkspaceFileName))
	if !strings.Contains(string(work), "./if-a") || !strings.Contains(string(work), "./if-b") {
		t.Fatalf("work file:\n%s", work)
	}
}

// A hand-written engmod.work.yml or go.work is not overwritten without --force.
// Mutation: removing checkOwned fails this test.
// TRLC-LINKS: REQ-EMG-068
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION
func TestSyncRefusesHandWrittenWorkFiles(t *testing.T) {
	for _, name := range []string{model.WorkspaceFileName, GoWorkFileName} {
		t.Run(name, func(t *testing.T) {
			root, plan := handWrittenRoot(t, name)
			if _, err := Sync(plan, "1.25.0", false); !errors.Is(err, ErrHandWritten) {
				t.Fatalf("want ErrHandWritten, got %v", err)
			}
			if got := read(t, filepath.Join(root, name)); got != handWrittenContent {
				t.Fatalf("%s overwritten", name)
			}
			if code, _, _ := runMain(t, allPublished("if-a"), "--root", root, "sync"); code != 1 {
				t.Fatalf("CLI sync over a hand-written file: exit %d", code)
			}
			if _, err := Sync(plan, "1.25.0", true); err != nil {
				t.Fatalf("--force: %v", err)
			}
		})
	}
}

const handWrittenContent = "# mine\nschemaVersion: 3\nreplacements: []\n"

// handWrittenRoot is a root with one checkout and a hand-written file name.
func handWrittenRoot(t *testing.T, name string) (string, Plan) {
	t.Helper()
	root := t.TempDir()
	checkout(t, repoSpec{Root: root, Name: "if-a"})
	write(t, filepath.Join(root, name), handWrittenContent)
	plan, err := BuildPlan(context.Background(), PlanRequest{Root: root, Registry: allPublished("if-a")})
	if err != nil {
		t.Fatal(err)
	}
	return root, plan
}

// A local checkout at another version than a consumer pins is SKEW; status
// and skew exit 1 and sync still exits 0.
// Mutation: comparing pins with the registry instead of the local version, or
// returning 0 from status on skew, fails this test.
// TRLC-LINKS: REQ-EMG-068
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION
func TestSkewReportsConsumerAliasPinnedLocal(t *testing.T) {
	root := t.TempDir()
	checkout(t, repoSpec{Root: root, Name: "if-a"})
	checkout(t, repoSpec{Root: root, Name: "svc-b"}, dep{"ia", "if-a", "v0.2.1"})
	checkout(t, repoSpec{Root: root, Name: "svc-c"}, dep{"ia", "if-a", "v0.1.0"})
	reg := allPublished("if-a", "svc-b", "svc-c")
	if code, out, _ := runMain(t, reg, "--root", root, "skew"); code != 0 || out != "" {
		t.Fatalf("no local if-a: want no skew, got %d %q", code, out)
	}
	if code, _, errOut := runMain(t, reg, "--root", root, "pin", "if-a"); code != 0 {
		t.Fatal(errOut)
	}
	code, out, _ := runMain(t, reg, "--root", root, "skew")
	if code != 1 || !strings.HasPrefix(out, "SKEW svc-b ia v0.2.1 v0.1.0 ") {
		t.Fatalf("skew: %d\n%s", code, out)
	}
	assertNoneIn(t, labeledText{What: "skew", Body: out}, "svc-c")
	assertExitAndOutput(t, runMainResult(t, reg, "--root", root, "status"), exitWant{Code: 1, Out: "SKEW svc-b"})
	assertExitAndOutput(t, runMainResult(t, reg, "--root", root, "sync"), exitWant{Code: 0, Out: "SKEW svc-b"})
}

// mainResult is the exit code and standard output of one CLI run.
type mainResult struct {
	code int
	out  string
}

// runMainResult runs the CLI and keeps the exit code and standard output.
func runMainResult(t *testing.T, registry Registry, args ...string) mainResult {
	t.Helper()
	code, out, _ := runMain(t, registry, args...)
	return mainResult{code: code, out: out}
}

// assertExitAndOutput fails unless the run exited with code and printed want.
func assertExitAndOutput(t *testing.T, got mainResult, want exitWant) {
	t.Helper()
	if got.code != want.Code || !strings.Contains(got.out, want.Out) {
		t.Fatalf("want exit %d with %q, got %d\n%s", want.Code, want.Out, got.code, got.out)
	}
}

// The go directive comes from GOVERSION without the go prefix or suffix.
// Mutation: writing GOVERSION verbatim fails this test.
// TRLC-LINKS: REQ-EMG-068
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION
func TestParseGoVersion(t *testing.T) {
	for in, want := range map[string]string{"go1.27.3": "1.27.3", "go1.26": "1.26", "go1.27rc1": "1.27", "go1.27.3 X:boringcrypto": "1.27.3"} {
		if got, err := parseGoVersion(in); err != nil || got != want {
			t.Fatalf("parseGoVersion(%q) = %q, %v", in, got, err)
		}
	}
	if _, err := parseGoVersion("devel"); err == nil {
		t.Fatal("devel accepted")
	}
}

// Usage errors exit 2 and unknown commands are rejected.
// Mutation: returning 0 or 1 for usage errors fails this test.
// TRLC-LINKS: REQ-EMG-068
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION
func TestMainUsageErrors(t *testing.T) {
	for _, args := range [][]string{{}, {"frob"}, {"pin"}, {"bump", "a"}, {"sync", "--nope"}} {
		if code, _, errOut := runMain(t, fakeRegistry{}, args...); code != 2 || !strings.Contains(errOut, "usage: engws") {
			t.Fatalf("%v: exit %d\n%s", args, code, errOut)
		}
	}
	if code, out, _ := runMain(t, fakeRegistry{}, "--help"); code != 0 || !strings.Contains(out, "bump <repo> <alias> <version>") {
		t.Fatalf("--help: %d %s", code, out)
	}
}

// A consumer's go.mod require of a workspace checkout's Go module at another
// version than the checkout's version tag is SKEW, because go.work makes the
// checkout replace that require; an equal version is not.
// Mutation: comparing only engmod.yml pins (no Go requires), or reporting a
// require that equals the checkout's tag, fails this test.
// TRLC-LINKS: REQ-EMG-068
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION
func TestSkewReportsGoRequireAgainstCheckoutVersion(t *testing.T) {
	root := t.TempDir()
	ifA := checkout(t, repoSpec{Root: root, Name: "if-a"})
	write(t, filepath.Join(ifA, "go.mod"), "module example.com/go/if-a\n\ngo 1.25\n")
	svcB := checkout(t, repoSpec{Root: root, Name: "svc-b"}, dep{"ia", "if-a", "v0.1.0"})
	write(t, filepath.Join(svcB, "go.mod"), "module example.com/go/svc-b\n\ngo 1.25\n\nrequire example.com/go/if-a v0.0.9\n")
	svcC := checkout(t, repoSpec{Root: root, Name: "svc-c"}, dep{"ia", "if-a", "v0.1.0"})
	write(t, filepath.Join(svcC, "go.mod"), "module example.com/go/svc-c\n\ngo 1.25\n\nrequire example.com/go/if-a v0.1.0\n")
	for _, dir := range []string{ifA, svcB, svcC} {
		runGit(t, dir, "add", "go.mod")
		runGit(t, dir, "commit", "-q", "-m", "go")
		runGit(t, dir, "tag", "-f", "v0.1.0")
	}
	code, out, _ := runMain(t, allPublished("if-a", "svc-b", "svc-c"), "--root", root, "skew")
	if code != 1 || !strings.Contains(out, "SKEW svc-b go:example.com/go/if-a v0.0.9 v0.1.0 ") || strings.Contains(out, "svc-c") {
		t.Fatalf("skew: %d\n%s", code, out)
	}
}

// sync skips, with a warning, a checkout whose module.path is not a valid
// CUE module path (here one carrying a YAML line break) or whose directory
// name is unsafe, so neither reaches engmod.work.yml or go.work.
// Mutation: dropping the module path or directory name check in Scan fails
// this test.
// TRLC-LINKS: REQ-EMG-068
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION
func TestSyncSkipsUnsafeModulePathsAndDirectoryNames(t *testing.T) {
	root := t.TempDir()
	good := filepath.Join(root, "if-a")
	writeModel(t, modelSpec{Dir: good, Name: "if-a", Version: "v0.1.0"})
	write(t, filepath.Join(good, "go.mod"), "module example.com/go/if-a\n\ngo 1.25\n")
	badPath := filepath.Join(root, "if-b")
	writeModel(t, modelSpec{Dir: badPath, Name: "if-b", Version: "v0.1.0"})
	manifest := read(t, filepath.Join(badPath, "engmod.yml"))
	write(t, filepath.Join(badPath, "engmod.yml"), strings.Replace(manifest, "  path: "+modulePathOf("if-b")+"\n", "  path: \"x@v0\\n    path: /etc\"\n", 1))
	badDir := filepath.Join(root, "if c")
	writeModel(t, modelSpec{Dir: badDir, Name: "if-c", Version: "v0.1.0"})
	write(t, filepath.Join(badDir, "go.mod"), "module example.com/go/if-c\n\ngo 1.25\n")
	out, errOut := syncOK(t, syncTarget{Registry: allPublished(), Root: root}, "--all")
	work := read(t, filepath.Join(root, model.WorkspaceFileName))
	goWork := read(t, filepath.Join(root, GoWorkFileName))
	assertNoneIn(t, labeledText{What: "work file", Body: work}, "/etc", "if c")
	assertNoneIn(t, labeledText{What: "go.work", Body: goWork}, "if c")
	assertAllIn(t, labeledText{What: "work file", Body: work}, "./if-a")
	if _, err := model.LoadWorkspace(filepath.Join(root, model.WorkspaceFileName)); err != nil {
		t.Fatalf("work file invalid: %v", err)
	}
	assertAllIn(t, labeledText{What: "warnings", Body: out + errOut}, "warning: if-b: module.path", `warning: skipping "if c"`)
}

// go.work replaces every workspace Go module at each version a checkout
// requires, so a consumer builds against an unpublished family module whose
// own third-party requirement comes from the proxy: GOPROXY serves only the
// third-party module, never the family one.
// Mutation: writing no replace directives makes go build fail resolving
// example.com/go/if-a@v0.1.0.
// TRLC-LINKS: REQ-EMG-086
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION
func TestSyncReplacesRequiredVersionsOfWorkspaceModules(t *testing.T) {
	goProxy(t, "example.com/third@v1.0.0")
	root := t.TempDir()
	svcB := writeReplaceFamily(t, root)
	syncOK(t, syncTarget{Registry: allPublished("if-a", "svc-b", "svc-c"), Root: root})
	text := read(t, filepath.Join(root, GoWorkFileName))
	if !strings.HasPrefix(text, "// "+generatedHeader+"\n") || strings.Count(text, "=>") != 1 {
		t.Fatalf("go.work:\n%s", text)
	}
	assertAllIn(t, labeledText{What: "go.work", Body: text}, "replace example.com/go/if-a v0.1.0 => ./if-a\n")
	t.Setenv("GOWORK", filepath.Join(root, GoWorkFileName))
	build := exec.Command("go", "build", "-o", os.DevNull, ".")
	build.Dir = svcB
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build under the generated go.work: %v\n%s\ngo.work:\n%s", err, out, text)
	}
}

// writeReplaceFamily writes if-a (requires a third-party module), svc-b (uses
// if-a) and svc-c (requires if-a at the same version), commits them and returns
// the directory of svc-b.
func writeReplaceFamily(t *testing.T, root string) string {
	t.Helper()
	ifA := checkout(t, repoSpec{Root: root, Name: "if-a"})
	write(t, filepath.Join(ifA, "go.mod"), "module example.com/go/if-a\n\ngo 1.25\n\nrequire example.com/third v1.0.0\n")
	write(t, filepath.Join(ifA, "a.go"), "package a\n\nimport _ \"example.com/third\"\n\nfunc A() string { return \"a\" }\n")
	svcB := checkout(t, repoSpec{Root: root, Name: "svc-b"}, dep{"ia", "if-a", "v0.1.0"})
	write(t, filepath.Join(svcB, "go.mod"), "module example.com/go/svc-b\n\ngo 1.25\n\nrequire example.com/go/if-a v0.1.0\n")
	write(t, filepath.Join(svcB, "main.go"), "package main\n\nimport a \"example.com/go/if-a\"\n\nfunc main() { println(a.A()) }\n")
	// A second consumer at the same version adds no second replace; a
	// module nobody requires (svc-b) gets none.
	svcC := checkout(t, repoSpec{Root: root, Name: "svc-c"}, dep{"ia", "if-a", "v0.1.0"})
	write(t, filepath.Join(svcC, "go.mod"), "module example.com/go/svc-c\n\ngo 1.25\n\nrequire example.com/go/if-a v0.1.0\n")
	for _, dir := range []string{ifA, svcB, svcC} {
		runGit(t, dir, "add", ".")
		runGit(t, dir, "commit", "-q", "-m", "go")
	}
	return svcB
}

// go.work gets one replace per distinct required version: two consumers
// requiring a workspace module at v0.1.0 and v0.2.0 give two replace lines to
// the same checkout, sorted by version.
// Mutation: keying the seen set by module only writes one replace.
// TRLC-LINKS: REQ-EMG-086
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION
func TestSyncReplacesEachRequiredVersionOnce(t *testing.T) {
	root := t.TempDir()
	ifA := checkout(t, repoSpec{Root: root, Name: "if-a"})
	write(t, filepath.Join(ifA, "go.mod"), "module example.com/go/if-a\n\ngo 1.25\n")
	svcB := checkout(t, repoSpec{Root: root, Name: "svc-b"}, dep{"ia", "if-a", "v0.1.0"})
	write(t, filepath.Join(svcB, "go.mod"), "module example.com/go/svc-b\n\ngo 1.25\n\nrequire example.com/go/if-a v0.2.0\n")
	svcC := checkout(t, repoSpec{Root: root, Name: "svc-c"}, dep{"ia", "if-a", "v0.1.0"})
	write(t, filepath.Join(svcC, "go.mod"), "module example.com/go/svc-c\n\ngo 1.25\n\nrequire example.com/go/if-a v0.1.0\n")
	if code, out, errOut := runMain(t, allPublished("if-a", "svc-b", "svc-c"), "--root", root, "sync"); code != 0 {
		t.Fatalf("sync: %d\n%s\n%s", code, out, errOut)
	}
	goWork, err := os.ReadFile(filepath.Join(root, GoWorkFileName))
	if err != nil {
		t.Fatal(err)
	}
	want := "replace example.com/go/if-a v0.1.0 => ./if-a\nreplace example.com/go/if-a v0.2.0 => ./if-a\n"
	if !strings.HasSuffix(string(goWork), "\n\n"+want) || strings.Count(string(goWork), "=>") != 2 {
		t.Fatalf("go.work:\n%s\nwant replaces:\n%s", goWork, want)
	}
}

// A go.mod whose quoted module path or require path carries a line break
// cannot add a line to go.work: sync skips that checkout (module path) or
// that require with a warning, and go.work keeps only the safe entries.
// Mutation: dropping the module.CheckPath check in goWorkModules writes the
// injected "use /etc" line into go.work.
// TRLC-LINKS: REQ-EMG-068, REQ-EMG-086
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION
func TestSyncRejectsGoModPathsWithLineBreaks(t *testing.T) {
	root := t.TempDir()
	ifA := checkout(t, repoSpec{Root: root, Name: "if-a"})
	write(t, filepath.Join(ifA, "go.mod"), "module \"example.com/go/if-a\\nuse /etc\"\n\ngo 1.25\n")
	svcB := checkout(t, repoSpec{Root: root, Name: "svc-b"}, dep{"ia", "if-a", "v0.1.0"})
	write(t, filepath.Join(svcB, "go.mod"), "module example.com/go/svc-b\n\ngo 1.25\n\nrequire \"example.com/go/svc-b\\nuse /etc\" v0.1.0\n")
	out, errOut := syncOK(t, syncTarget{Registry: allPublished("if-a", "svc-b"), Root: root}, "--all")
	goWork := read(t, filepath.Join(root, GoWorkFileName))
	assertNoneIn(t, labeledText{What: "go.work", Body: goWork}, "/etc", "./if-a")
	assertAllIn(t, labeledText{What: "go.work", Body: goWork}, "\t./svc-b\n")
	assertAllIn(t, labeledText{What: "warnings", Body: out + errOut}, "warning: if-a: go.mod module path", "warning: svc-b: go.mod require")
}

// When the registry cannot be asked, sync keeps the clean checkouts at their
// tag out of engmod.work.yml as published and says so in one line: the
// checkouts it assumed published and the fix. An untagged checkout is local
// and not named; with --all, or when the registry answers, there is no line.
// Mutation: dropping the line, naming a local checkout in it, or printing it
// with --all fails this test.
// TRLC-LINKS: REQ-EMG-251
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION
func TestSyncNamesCheckoutsAssumedPublished(t *testing.T) {
	root := t.TempDir()
	checkout(t, repoSpec{Root: root, Name: "if-a"})
	checkout(t, repoSpec{Root: root, Name: "if-b"})
	c := checkout(t, repoSpec{Root: root, Name: "svc-c"})
	runGit(t, c, "tag", "-d", "v0.1.0")
	offline := syncTarget{Registry: fakeRegistry{unknown: true}, Root: root}
	out, _ := syncOK(t, offline)
	want := "note: publication not checked, assumed published and not local: if-a (" + modulePathOf("if-a") + " v0.1.0), if-b (" +
		modulePathOf("if-b") + " v0.1.0); run engws sync --all to use the local checkouts (engws pin <repo> for one), or set CUE_REGISTRY to a registry engws can reach\n"
	assertAllIn(t, labeledText{What: "sync output", Body: out}, want, "1 local of 3")
	if strings.Count(out, "publication not checked, assumed published") != 1 {
		t.Fatalf("want one line:\n%s", out)
	}
	_, status, _ := runMain(t, offline.Registry, "--root", root, "status")
	assertAllIn(t, labeledText{What: "status output", Body: status}, want)
	all, _ := syncOK(t, offline, "--all")
	assertAllIn(t, labeledText{What: "sync --all output", Body: all}, "3 local of 3")
	assertNoneIn(t, labeledText{What: "sync --all output", Body: all}, "assumed published")
	published, _ := syncOK(t, syncTarget{Registry: allPublished("if-a", "if-b", "svc-c"), Root: root})
	assertNoneIn(t, labeledText{What: "sync output with a registry", Body: published}, "assumed published")
}
