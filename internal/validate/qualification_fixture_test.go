// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
)

// qualExampleDir is the qualification example: a shared standards module
// and the unit, a small qualified product whose model exercises every
// qualification check.
var qualExampleDir = filepath.Join("..", "..", "examples", "qualification")

// qualEdit replaces old by new, once, in a file of the unit module.
type qualEdit struct{ file, old, new string }

// qualUnit copies the qualification example to a temporary folder, applies
// the edits to the unit module and returns the folder of the unit.
func qualUnit(t *testing.T, edits ...qualEdit) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(qualExampleDir)); err != nil {
		t.Fatal(err)
	}
	unit := filepath.Join(dir, "repos", "unit")
	for _, e := range edits {
		path := filepath.Join(unit, filepath.FromSlash(e.file))
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), e.old) {
			t.Fatalf("%s has no %q", e.file, e.old)
		}
		if err := os.WriteFile(path, []byte(strings.Replace(string(data), e.old, e.new, 1)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return unit
}

// qualBundle loads the unit of the example with the edits.
func qualBundle(t *testing.T, edits ...qualEdit) model.Bundle {
	t.Helper()
	b, err := model.LoadBundle(filepath.Join(qualUnit(t, edits...), "engmod.yml"))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// qualLoadError is the error of loading the unit with the edits.
func qualLoadError(t *testing.T, edits ...qualEdit) error {
	t.Helper()
	_, err := model.LoadBundle(filepath.Join(qualUnit(t, edits...), "engmod.yml"))
	return err
}

// qualFindings are the findings of Bundle that the qualification rules
// report: their codes, and the acceptance codes at qualification paths.
func qualFindings(b model.Bundle) []Diagnostic {
	var out []Diagnostic
	for _, d := range Bundle(b) {
		if strings.HasPrefix(d.Code, "qualification.") || (strings.HasPrefix(d.Path, "qualification.") && strings.Contains(d.Code, "acceptance")) {
			out = append(out, d)
		}
	}
	return out
}

// findingKeys are the findings as code@path, sorted.
func findingKeys(diags []Diagnostic) []string {
	out := make([]string, 0, len(diags))
	for _, d := range diags {
		out = append(out, d.Code+"@"+d.Path)
	}
	sort.Strings(out)
	return out
}

// findingAt is the finding at key (code@path), or nil.
func findingAt(diags []Diagnostic, key string) *Diagnostic {
	for i, d := range diags {
		if d.Code+"@"+d.Path == key {
			return &diags[i]
		}
	}
	return nil
}

// mustFind is the finding at key (code@path); the test fails without it.
func mustFind(t *testing.T, diags []Diagnostic, key string) Diagnostic {
	t.Helper()
	d := findingAt(diags, key)
	if d == nil {
		t.Fatalf("no %s in %v", key, findingKeys(diags))
	}
	return *d
}

// absent fails the test when the finding at key (code@path) is there.
func absent(t *testing.T, diags []Diagnostic, key string) {
	t.Helper()
	if findingAt(diags, key) != nil {
		t.Errorf("%s is reported", key)
	}
}

// says fails the test when the message of the finding at key lacks the
// text.
func says(t *testing.T, diags []Diagnostic, keyAndText [2]string) {
	t.Helper()
	if d := mustFind(t, diags, keyAndText[0]); !strings.Contains(d.Message, keyAndText[1]) {
		t.Errorf("%s message %q lacks %q", keyAndText[0], d.Message, keyAndText[1])
	}
}

// eq fails the test when got is not want.
func eq(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

// codeCount is how many findings have the code.
func codeCount(diags []Diagnostic, code string) int {
	n := 0
	for _, d := range diags {
		if d.Code == code {
			n++
		}
	}
	return n
}

// rowOf is the matrix row of the item.
func rowOf(t *testing.T, m QualificationMatrix, item string) QualificationRow {
	t.Helper()
	for _, r := range m.Rows {
		if r.Item == item {
			return r
		}
	}
	t.Fatalf("no row %s", item)
	return QualificationRow{}
}
