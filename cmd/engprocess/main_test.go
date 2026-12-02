// ENGMODEL-OWNER-UNIT: FU-PROCESS-EXPORTER
package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// family copies the process family example and returns its directory.
func family(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("..", "..", "examples", "process-family"))); err != nil {
		t.Fatal(err)
	}
	return dir
}

// runCLI runs engprocess and returns the exit code, stdout and stderr.
func runCLI(args ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

// companyManifest is the company module of a copy of the example.
func companyManifest(t *testing.T) string {
	t.Helper()
	return filepath.Join(family(t), "repos", "company", "engmod.yml")
}

// expect is the exit code of a run and the texts its output holds.
type expect struct {
	code int
	want []string
}

// wantRun fails unless the command exits with the expected code and its
// output holds every wanted text.
func wantRun(t *testing.T, e expect, args ...string) string {
	t.Helper()
	got, out, errOut := runCLI(args...)
	if got != e.code {
		t.Fatalf("%v: exit %d, want %d\n%s\n%s", args, got, e.code, out, errOut)
	}
	for _, w := range e.want {
		if !strings.Contains(out+errOut, w) {
			t.Fatalf("%v: output lacks %q\n%s\n%s", args, w, out, errOut)
		}
	}
	return out
}

// export writes the projection with the top-level keys of
// engmod-process-projection/1.
// TRLC-LINKS: REQ-EMG-270
func TestEngprocessExport(t *testing.T) {
	out := wantRun(t, expect{0, []string{`"schema": "engmod-process-projection/1"`}}, "export", "--model", companyManifest(t))
	var p map[string]json.RawMessage
	if err := json.Unmarshal([]byte(out), &p); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"root", "modules", "phases", "roles", "tools", "artifactTypes", "flows", "methodBindings", "standards", "applicability", "mappings", "coverage", "unboundSteps", "diagnostics"} {
		if p[key] == nil {
			t.Errorf("the projection has no %s", key)
		}
	}
}

// coverage writes the coverage of the selected standard only; gemara writes
// one mapping document per mapped standard; a subcommand without --model is
// a usage error.
// TRLC-LINKS: REQ-EMG-269, REQ-EMG-272
func TestEngprocessCoverageAndGemara(t *testing.T) {
	manifest := companyManifest(t)
	std := "models.example.com/standards/example@v0::STD-EXSEC"
	out := wantRun(t, expect{0, []string{`"standard": "` + std + `"`}}, "coverage", "--model", manifest, "--tier", "prototype", "--standard", std)
	if strings.Contains(out, "STD-EXQ") {
		t.Fatalf("coverage reports another standard\n%s", out)
	}
	wantRun(t, expect{0, []string{"wrote 2 mapping document(s)"}}, "gemara", "--model", manifest, "--out-dir", t.TempDir())
	wantRun(t, expect{2, nil}, "export")
}

// git runs git in dir with a fixed identity.
func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=test", "-c", "user.email=test@example.com", "-c", "commit.gpgsign=false"}, args...)...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// versions compares the flows with the model at the base ref: a removed step
// without a major bump fails with process.flow_version_unbumped, a major bump
// passes.
// TRLC-LINKS: REQ-EMG-271
func TestEngprocessVersions(t *testing.T) {
	repo := filepath.Join(family(t), "repos", "delivery")
	git(t, repo, "init", "-q")
	git(t, repo, "add", ".")
	git(t, repo, "commit", "-q", "-m", "release")
	processFile := filepath.Join(repo, "model", "process.yml")
	data, _ := os.ReadFile(processFile)
	changed := strings.Replace(string(data), "      next: [COMMENT]\n", "", 1)
	changed = strings.Replace(changed, "    - id: COMMENT\n      title: The reviewer comments on the change\n      kind: action\n", "    - id: COMMENT\n      title: The reviewer comments on the change\n      kind: decision\n      rapid: {D: [roles::ROLE-REVIEWER]}\n", 1)
	if err := os.WriteFile(processFile, []byte(changed), 0o644); err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(repo, "engmod.yml")
	wantRun(t, expect{1, []string{"PROC-REVIEW 1.0.0 -> 1.0.0: requires major", "process.flow_version_unbumped"}}, "versions", "--model", manifest, "--base", "HEAD")
	bumped := strings.Replace(changed, "    version: 1.0.0\n    owner: roles::ROLE-PROCESS-OWNER\n    group: change\n    steps:\n    - id: READ", "    version: 2.0.0\n    owner: roles::ROLE-PROCESS-OWNER\n    group: change\n    steps:\n    - id: READ", 1)
	if err := os.WriteFile(processFile, []byte(bumped), 0o644); err != nil {
		t.Fatal(err)
	}
	wantRun(t, expect{0, []string{"PROC-REVIEW 1.0.0 -> 2.0.0: requires major, bumped major"}}, "versions", "--model", manifest, "--base", "HEAD")
}
