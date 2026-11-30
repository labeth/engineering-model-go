// ENGMODEL-OWNER-UNIT: FU-MCP-SERVER
package mcp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// splitPaymentsModel copies the payments model with its requirements split
// over model/requirements/a.yml (REQ-PAY-001..003) and b.yml (REQ-PAY-004
// on), named by a glob, and starts a server on it.
func splitPaymentsModel(t *testing.T) (*Server, string) {
	t.Helper()
	dir := copyPaymentsModel(t)
	whole := readMCPFile(t, filepath.Join(dir, "model", "requirements.yml"))
	cut := strings.Index(whole, "- id: REQ-PAY-004\n")
	writeMCPFile(t, filepath.Join(dir, "model", "requirements", "a.yml"), whole[:cut])
	writeMCPFile(t, filepath.Join(dir, "model", "requirements", "b.yml"), "schemaVersion: 3\nrequirements:\n"+whole[cut:])
	if err := os.Remove(filepath.Join(dir, "model", "requirements.yml")); err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(dir, "engmod.yml")
	writeMCPFile(t, manifest, strings.Replace(readMCPFile(t, manifest), "requirements: [model/requirements.yml]", "requirements: [model/requirements/*.yml]", 1))
	return initializedServerAt(t, dir), dir
}

// readMCPFile reads a fixture file.
func readMCPFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// model.diagnose of one file of a split document reports the diagnostics of
// that file, at their line in it, and counts the other file's as other
// documents; the kind of a split document names no single file and is
// refused with its files.
// Mutation: attributing a diagnostic by document kind only counts the
// REQ-PAY-002 error of a.yml as an error of b.yml.
// TRLC-LINKS: REQ-EMG-214
// ENGMODEL-LINKS: FU-MCP-SERVER, DO-MCP-TOOL-RESULT
func TestModelDiagnoseAttributesDiagnosticsToTheFile(t *testing.T) {
	s, dir := splitPaymentsModel(t)
	b := readMCPFile(t, filepath.Join(dir, "model", "requirements", "b.yml"))
	bad := s.callToolPayload(t, "model.diagnose", map[string]any{"document": "model/requirements/b.yml", "content": brokenSourceRef(t, b, "REQ-PAY-005")})
	if bad["valid"] != false || bad["path"] != "model/requirements/b.yml" || !containsString(diagnosticCodes(bad, "diagnostics"), "model.invalid_requirement_source_ref") {
		t.Fatalf("b.yml with a broken sourceRef: %+v", bad)
	}
	requireSourceRefLine(t, bad, 1+strings.Count(b[:strings.Index(b, "- id: REQ-PAY-005")], "\n"))
	if other := s.callToolPayload(t, "model.diagnose", map[string]any{"document": "model/requirements/b.yml", "content": b}); other["errors"] != float64(0) {
		t.Fatalf("unchanged b.yml: %+v", other)
	}
	a := readMCPFile(t, filepath.Join(dir, "model", "requirements", "a.yml"))
	if inA := s.callToolPayload(t, "model.diagnose", map[string]any{"document": "model/requirements/a.yml", "content": brokenSourceRef(t, a, "REQ-PAY-002")}); inA["errors"] == float64(0) {
		t.Fatalf("a.yml with a broken sourceRef: %+v", inA)
	}
	if payload, isErr := s.callToolRaw(t, "model.diagnose", map[string]any{"document": "requirements", "content": b}); !isErr {
		t.Fatalf("the kind of a split document must be refused: %+v", payload)
	}
}

// brokenSourceRef adds an unknown sourceRef to requirement id of content.
func brokenSourceRef(t *testing.T, content, id string) string {
	t.Helper()
	broken := strings.Replace(content, "- id: "+id+"\n", "- id: "+id+"\n  sourceRefs: [REQ-DOES-NOT-EXIST]\n", 1)
	if broken == content {
		t.Fatalf("no %s in the fixture", id)
	}
	return broken
}

// requireSourceRefLine fails unless every invalid sourceRef diagnostic of
// the payload is at line want or the line after it.
func requireSourceRefLine(t *testing.T, payload map[string]any, want int) {
	t.Helper()
	for _, item := range payload["diagnostics"].([]any) {
		row := item.(map[string]any)
		if line, _ := row["line"].(float64); row["code"] == "model.invalid_requirement_source_ref" && (int(line) < want || int(line) > want+1) {
			t.Fatalf("diagnostic line %v, want about %d: %+v", row["line"], want, row)
		}
	}
}

// model.patch edits the file of a split document that defines the entity,
// the kind naming the document, and leaves the other files as they are;
// an id that no file defines is refused. requirements.suggestEditPlan names
// the file of the requirement.
// Mutation: resolving the kind to its first file edits a.yml, which has no
// REQ-PAY-005.
// TRLC-LINKS: REQ-EMG-215
// ENGMODEL-LINKS: FU-MCP-SERVER, CTRL-REPO-LOCAL-WRITES
func TestModelPatchWritesTheFileThatDefinesTheEntity(t *testing.T) {
	s, dir := splitPaymentsModel(t)
	a := readMCPFile(t, filepath.Join(dir, "model", "requirements", "a.yml"))
	wrote := s.callToolPayload(t, "model.patch", map[string]any{"document": "requirements", "id": "REQ-PAY-005", "write": true, "set": map[string]any{"notes": "Patched in b."}})
	patch, _ := wrote["patch"].(string)
	if wrote["written"] != true || !strings.HasPrefix(patch, "--- a/model/requirements/b.yml\n") {
		t.Fatalf("patch of REQ-PAY-005: %+v", wrote)
	}
	if b := readMCPFile(t, filepath.Join(dir, "model", "requirements", "b.yml")); !strings.Contains(b, "notes: Patched in b.") || readMCPFile(t, filepath.Join(dir, "model", "requirements", "a.yml")) != a {
		t.Fatalf("b.yml must take the edit and a.yml stay:\n%s", b)
	}
	if payload, isErr := s.callToolRaw(t, "model.patch", map[string]any{"document": "requirements", "id": "REQ-NONE", "set": map[string]any{"notes": "x"}}); !isErr {
		t.Fatalf("an id no file defines must be refused: %+v", payload)
	}
	s.requireEditPlanFile(t, "REQ-PAY-002", "model/requirements/a.yml")
}

// requireEditPlanFile fails unless the first step of the edit plan of the
// requirement names exactly its file.
func (s *Server) requireEditPlanFile(t *testing.T, id, want string) {
	t.Helper()
	plan := s.callToolPayload(t, "requirements.suggestEditPlan", map[string]any{"requirementId": id})
	steps, _ := plan["editPlan"].([]any)
	if len(steps) == 0 || !strings.HasSuffix(stepFiles(steps[0]), want) || strings.Contains(stepFiles(steps[0]), ",") {
		t.Fatalf("edit plan of %s must name %s only: %+v", id, want, plan["editPlan"])
	}
}

// stepFiles is the files of an edit plan step, joined.
func stepFiles(step any) string {
	row, _ := step.(map[string]any)
	files, _ := row["files"].([]any)
	var out []string
	for _, f := range files {
		s, _ := f.(string)
		out = append(out, s)
	}
	return strings.Join(out, ",")
}
