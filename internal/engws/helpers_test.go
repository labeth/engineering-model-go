// ENGMODEL-OWNER-UNIT: FU-CLI-ORCHESTRATION
package engws

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/testutil"
	"golang.org/x/mod/module"
	modzip "golang.org/x/mod/zip"
)

const testFamily = "example.com/fam"

// fakeRegistry publishes the module@version pairs in published.
type fakeRegistry struct {
	published map[string]bool
	unknown   bool
}

func (f fakeRegistry) Published(_ context.Context, modulePath, version string) (Publication, string) {
	if f.unknown {
		return PublicationUnknown, "registry offline"
	}
	if f.published[modulePath+" "+tagFor(version)] {
		return PublicationPublished, ""
	}
	return PublicationMissing, ""
}

// allPublished is a registry that has every module at v0.1.0.
func allPublished(names ...string) fakeRegistry {
	r := fakeRegistry{published: map[string]bool{}}
	for _, name := range names {
		r.published[modulePathOf(name)+" v0.1.0"] = true
	}
	return r
}

func modulePathOf(name string) string { return testFamily + "/" + name + "@v0" }

// dep is a test dependency: alias, checkout name, pinned version.
type dep struct{ alias, name, version string }

// modelSpec names a test model: where it is written, its model id and version.
type modelSpec struct{ Dir, Name, Version string }

// repoSpec names a test checkout: the root it lives under and its name.
type repoSpec struct{ Root, Name string }

// modelDepsYAML renders the dependencies section of a test manifest.
func modelDepsYAML(deps []dep) string {
	if len(deps) == 0 {
		return "dependencies: []\n"
	}
	var d strings.Builder
	d.WriteString("dependencies:\n")
	for _, x := range deps {
		d.WriteString("  - alias: " + x.alias + "\n    path: " + modulePathOf(x.name) + "\n    version: " + x.version + "\n    publications: [public]\n")
	}
	return d.String()
}

// modelManifestYAML renders the engmod.yml of a test model.
func modelManifestYAML(m modelSpec, tag string, deps []dep) string {
	return `schemaVersion: 3
module:
  path: ` + modulePathOf(m.Name) + `
  version: ` + m.Version + `
  modelId: ` + m.Name + `
  title: '` + m.Name + `'
  introduction: ''
  kind: system
documents:
  catalog: [model/catalog.yml]
  requirements: [model/requirements.yml]
  architecture: [model/architecture.yml]
  behavior: [model/behavior.yml]
  assurance: [model/assurance.yml]
  compliance: [model/compliance.yml]
  views: [model/views.yml]
  decisions: [model/decisions.yml]
` + modelDepsYAML(deps) + testutil.CompleteSwitches + `publications:
  - id: public
    architecture: [CAP-` + tag + `]
    requirements: [REQ-` + tag + `-001]
`
}

// modelArchitectureYAML renders the architecture document of a test model.
func modelArchitectureYAML(tag string, deps []dep) string {
	var composition strings.Builder
	if len(deps) > 0 {
		composition.WriteString("  composition:\n    subsystems:\n")
		for _, x := range deps {
			composition.WriteString("      - id: SUB-" + strings.ToUpper(x.alias) + "\n        dependency: " + x.alias + "\n        publication: public\n")
		}
	}
	return "schemaVersion: 3\narchitecture:\n  contract:\n    provides:\n      - id: CAP-" + tag + "\n        kind: capability\n" + composition.String()
}

// writeModel writes a minimal valid schema-v2 model into m.Dir.
func writeModel(t *testing.T, m modelSpec, deps ...dep) {
	t.Helper()
	tag := strings.ToUpper(strings.ReplaceAll(m.Name, "-", ""))
	write(t, filepath.Join(m.Dir, "engmod.yml"), modelManifestYAML(m, tag, deps))
	write(t, filepath.Join(m.Dir, "cue.mod", "module.cue"), "module: \""+modulePathOf(m.Name)+"\"\nlanguage: version: \"v0.17.0\"\nsource: kind: \"self\"\n")
	system := strings.ToLower(tag) + " system"
	write(t, filepath.Join(m.Dir, "model", "catalog.yml"), "schemaVersion: 3\ncatalog:\n  systems:\n    - id: SYS-"+tag+"\n      name: "+system+"\n      definition: Test system.\n")
	write(t, filepath.Join(m.Dir, "model", "requirements.yml"), "schemaVersion: 3\nlintRun:\n  id: lint\n  mode: strict\n  catalogRef: ./catalog.yml\nrequirements:\n  - id: REQ-"+tag+"-001\n    text: 'The "+system+" shall publish one message.'\n    realizes: [CAP-"+tag+"]\n    status: verified\n")
	write(t, filepath.Join(m.Dir, "model", "architecture.yml"), modelArchitectureYAML(tag, deps))
	write(t, filepath.Join(m.Dir, "model", "behavior.yml"), "schemaVersion: 3\nbehavior: {}\n")
	write(t, filepath.Join(m.Dir, "model", "assurance.yml"), "schemaVersion: 3\nassurance: {}\n")
	write(t, filepath.Join(m.Dir, "model", "compliance.yml"), "schemaVersion: 3\ncompliance: {}\n")
	write(t, filepath.Join(m.Dir, "model", "views.yml"), "schemaVersion: 3\nviews: []\n")
	write(t, filepath.Join(m.Dir, "model", "decisions.yml"), testutil.TierDecisionPoC)
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// runGit runs git in dir with a fixed identity and fails the test on error.
func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false"}, args...)...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// checkout writes a model as its own git repository, committed and tagged v0.1.0.
func checkout(t *testing.T, repo repoSpec, deps ...dep) string {
	t.Helper()
	dir := filepath.Join(repo.Root, repo.Name)
	writeModel(t, modelSpec{Dir: dir, Name: repo.Name, Version: "v0.1.0"}, deps...)
	write(t, filepath.Join(dir, ".gitignore"), ".engmod/\nengmod.lock.local.yml\n")
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "add", ".")
	runGit(t, dir, "commit", "-q", "-m", "init")
	runGit(t, dir, "tag", "v0.1.0")
	return dir
}

// entry returns the plan entry for name.
func entry(t *testing.T, plan Plan, name string) Entry {
	t.Helper()
	for _, e := range plan.Entries {
		if e.Name == name {
			return e
		}
	}
	t.Fatalf("no entry %s in %+v", name, plan.Entries)
	return Entry{}
}

// runMain runs the CLI and returns exit code, stdout and stderr.
func runMain(t *testing.T, registry Registry, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := Main(context.Background(), args, CLI{Stdout: &out, Stderr: &errOut, Registry: registry})
	return code, out.String(), errOut.String()
}

// assertClean fails when git status shows anything in dir.
func assertClean(t *testing.T, dir string) {
	t.Helper()
	if out := runGit(t, dir, "status", "--porcelain", "--ignored"); out != "" {
		t.Fatalf("checkout %s was modified:\n%s", dir, out)
	}
}

// goProxy serves each "path@version" as an empty Go module from a file://
// GOPROXY and points the go command at it, with a private module cache and no
// checksum database, so go get works offline.
func goProxy(t *testing.T, mods ...string) {
	t.Helper()
	dir := t.TempDir()
	lists := map[string][]string{}
	for _, mv := range mods {
		path, version, _ := strings.Cut(mv, "@")
		at := filepath.Join(dir, filepath.FromSlash(path), "@v")
		gomod := "module " + path + "\n\ngo 1.21\n"
		write(t, filepath.Join(at, version+".mod"), gomod)
		write(t, filepath.Join(at, version+".info"), `{"Version":"`+version+`"}`)
		src := filepath.Join(t.TempDir(), "src")
		write(t, filepath.Join(src, "go.mod"), gomod)
		write(t, filepath.Join(src, "doc.go"), "package x\n")
		zf, err := os.Create(filepath.Join(at, version+".zip"))
		if err != nil {
			t.Fatal(err)
		}
		if err := modzip.CreateFromDir(zf, module.Version{Path: path, Version: version}, src); err != nil {
			t.Fatal(err)
		}
		zf.Close()
		lists[at] = append(lists[at], version)
	}
	for at, versions := range lists {
		write(t, filepath.Join(at, "list"), strings.Join(versions, "\n")+"\n")
	}
	t.Setenv("GOPROXY", "file://"+filepath.ToSlash(dir))
	t.Setenv("GOSUMDB", "off")
	t.Setenv("GONOSUMDB", "")
	t.Setenv("GOPRIVATE", "")
	t.Setenv("GOFLAGS", "-modcacherw")
	t.Setenv("GOMODCACHE", filepath.Join(t.TempDir(), "modcache"))
}

// regexpLine reports whether a line of text matches the pattern.
func regexpLine(text, pattern string) bool {
	return regexp.MustCompile(`(?m)` + pattern).MatchString(text)
}
