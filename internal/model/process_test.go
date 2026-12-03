// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

const processManifest = `schemaVersion: 3
module:
  path: example.com/process@v0
  version: v0.1.0
  modelId: PROCESS-TEST
  title: Process test
  introduction: A process module.
  kind: KIND
documents:
  catalog: [model/catalog.yml]
  decisions: [model/decisions.yml]
DOCUMENTS`

const processDocument = `schemaVersion: 3
process:
  roles:
  - {id: ROLE-DEV, title: Developer, kind: person}
  flows:
  - id: PROC-A
    title: A flow
    version: 1.0.0
    owner: ROLE-DEV
    steps:
    - id: S1
      title: Act
      kind: KIND
      performer: {role: ROLE-DEV, kind: person, level: LEVEL}
      events: {start: flow.step.started/s1}
`

// processFixture is a module of a kind with the documents lines of its
// manifest and the step kind and automation level of its process document.
type processFixture struct {
	kind, documents, stepKind, level string
}

// write writes the module and returns its manifest.
func (f processFixture) write(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	manifest := strings.NewReplacer("KIND", f.kind, "DOCUMENTS", f.documents).Replace(processManifest)
	writeTestFile(t, filepath.Join(dir, "engmod.yml"), manifest)
	writeTestFile(t, filepath.Join(dir, "model/catalog.yml"), "schemaVersion: 3\ncatalog: {}\n")
	writeTestFile(t, filepath.Join(dir, "model/decisions.yml"), "schemaVersion: 3\ndecisions: []\n")
	writeTestFile(t, filepath.Join(dir, "model/process.yml"), strings.NewReplacer("KIND", f.stepKind, "LEVEL", f.level).Replace(processDocument))
	writeTestFile(t, filepath.Join(dir, "model/method.yml"), "schemaVersion: 3\nmethod:\n  bindings:\n  - {id: MB-A, step: PROC-A/S1, coverage: handled}\n")
	return filepath.Join(dir, "engmod.yml")
}

// A module of kind process loads with the catalog, decisions, process and
// method documents only; the process and method documents are in the
// bundle, and its system documents are empty.
// TRLC-LINKS: REQ-EMG-263, REQ-EMG-264
func TestLoadProcessModule(t *testing.T) {
	b, err := LoadBundle(processFixture{"process", "  process: [model/process.yml]\n  method: [model/method.yml]\n", "action", "A0"}.write(t))
	if err != nil {
		t.Fatal(err)
	}
	got := fmt.Sprintln(b.Sources.Has("process"), b.Sources.Has("method"), b.Sources.Has("requirements"),
		b.Process.Process.Flows[0].Steps[0].Events.Start, b.Method.Method.Bindings[0].Step)
	if want := "true true false flow.step.started/s1 PROC-A/S1\n"; got != want {
		t.Fatalf("loaded %s, want %s", got, want)
	}
}

// The documents a module needs depend on its kind: a process module needs
// the process document, any other module the six system documents; the
// schema refuses a step kind or an automation level it does not know.
// Mutation: requiring the system documents of every kind in #ManifestDocument fails the first case.
// TRLC-LINKS: REQ-EMG-263, REQ-EMG-264
func TestProcessModuleDocumentsAndSchema(t *testing.T) {
	cases := []struct {
		name, kind, documents, stepKind, level, want string
	}{
		{"process kind without system documents", "process", "  process: [model/process.yml]\n", "decision", "A4", ""},
		{"process kind needs the process document", "process", "", "action", "A0", "process"},
		{"system kind needs the system documents", "system", "  process: [model/process.yml]\n", "action", "A0", "requirements"},
		{"unknown step kind", "process", "  process: [model/process.yml]\n", "task", "A0", "kind"},
		{"unknown automation level", "process", "  process: [model/process.yml]\n", "action", "A5", "level"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := LoadBundle(processFixture{tc.kind, tc.documents, tc.stepKind, tc.level}.write(t))
			if (tc.want == "") != (err == nil) || (err != nil && !strings.Contains(err.Error(), tc.want)) {
				t.Fatalf("error %v, want one naming %q", err, tc.want)
			}
		})
	}
}

// DocumentRequired is the document set of a module kind.
// TRLC-LINKS: REQ-EMG-263
func TestDocumentRequiredByModuleKind(t *testing.T) {
	want := map[string][2]bool{"catalog": {true, true}, "decisions": {true, true}, "process": {true, false},
		"requirements": {false, true}, "views": {false, true}, "method": {false, false}, "aviation": {false, false}}
	for kind, w := range want {
		if DocumentRequired("process", kind) != w[0] || DocumentRequired("system", kind) != w[1] {
			t.Errorf("%s: required (process, system) = (%v, %v), want %v", kind, DocumentRequired("process", kind), DocumentRequired("system", kind), w)
		}
	}
}

// A step reference names a step of the same flow, of another flow or of a
// dependency's flow, which must name its flow.
// TRLC-LINKS: REQ-EMG-265, REQ-EMG-268
func TestParseStepAddress(t *testing.T) {
	cases := map[string]string{"S1": "PROC-CTX/S1", "PROC-B/S2": "PROC-B/S2", "dep::PROC-C/S3": "dep::PROC-C/S3", "dep::S4": "error"}
	for ref, want := range cases {
		addr, err := ParseStepAddress(ref, "PROC-CTX")
		got := addr.String()
		if err != nil {
			got = "error"
		}
		if got != want {
			t.Errorf("%s: %s, want %s", ref, got, want)
		}
	}
}

// A clause resolves in the standard that defines it, needs STD-ID/ when two
// standards define it, and names an unknown standard or clause by its code.
// TRLC-LINKS: REQ-EMG-266
func TestResolveClause(t *testing.T) {
	var b Bundle
	b.Process.Process.Standards = []Standard{
		{ID: "STD-A", Clauses: []StandardClause{{ID: "8.3.3"}, {ID: "4.4"}}},
		{ID: "STD-B", Clauses: []StandardClause{{ID: "4.4"}}},
	}
	x := NewProcessIndex(b)
	cases := map[string]string{"8.3.3": "STD-A", "STD-B/4.4": "STD-B", "4.4": "process.clause_ambiguous",
		"9.9": "process.clause_unknown", "STD-C/4.4": "process.standard_unknown", "STD-B/8.3.3": "process.clause_unknown"}
	for ref, want := range cases {
		got, err := x.ResolveClause(ref)
		if err != nil {
			got = err.(*ClauseError).Code
		}
		if got != want {
			t.Errorf("%s: %s, want %s", ref, got, want)
		}
	}
}

// The reference sites of the documents carry the kind of what they name and
// the dependency aliases are the qualified ones, sorted.
// TRLC-LINKS: REQ-EMG-268
func TestProcessReferenceSites(t *testing.T) {
	var b Bundle
	b.Process.Process.Flows = []ProcessFlow{{ID: "PROC-A", Owner: "roles::ROLE-A", Steps: []ProcessStep{{ID: "S1", Next: []string{"S2"},
		Standards: []StandardMapping{{Clause: "std::4.4", Evidence: []string{"ATY-X"}}}}}}}
	var kinds []string
	for _, s := range ProcessReferenceSites(b) {
		kinds = append(kinds, s.Kind+"="+s.Ref+"@"+s.Path)
	}
	want := "role=roles::ROLE-A@process.flows[0].owner step=S2@process.flows[0].steps[0].next[0] clause=std::4.4@process.flows[0].steps[0].standards[0].clause artifactType=ATY-X@process.flows[0].steps[0].standards[0].evidence[0]"
	if got := strings.Join(kinds, " "); got != want {
		t.Fatalf("sites\n%s\nwant\n%s", got, want)
	}
	if got := strings.Join(ProcessDependencyAliases(b), ","); got != "roles,std" {
		t.Fatalf("aliases %s", got)
	}
}
