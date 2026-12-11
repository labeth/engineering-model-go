// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package electronics

import (
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/testutil"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// fixtureDir is the generic sensor node board: a host connector with an I2C
// port, a 3.3 V regulator sheet and a sensor sheet with a temperature sensor
// and an EEPROM on the bus (testutil.ElectronicsFixture copies it).
const fixtureDir = "testdata/node"

// mutation replaces old with new in one file of a fixture copy.
type mutation = testutil.Edit

// edit is the mutation of one file.
func edit(file, old, new string) mutation {
	return mutation{File: file, Old: old, New: new}
}

// copyFixture copies the fixture into a temporary directory, applies the
// mutations and returns the manifest path.
func copyFixture(t *testing.T, mutations ...mutation) string {
	t.Helper()
	return testutil.ElectronicsFixture(t, mutations...)
}

// load loads a fixture manifest.
func load(t *testing.T, manifest string) model.Bundle {
	t.Helper()
	b, err := model.LoadBundle(manifest)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// findings are the model and KiCad diagnostics of a manifest, as engkicad
// check reports them.
func findings(t *testing.T, manifest string) []validate.Diagnostic {
	t.Helper()
	b := load(t, manifest)
	return append(validate.ElectronicsDiagnostics(b), Scan(b).Diagnostics...)
}

// withCode are the diagnostics of a code.
func withCode(diags []validate.Diagnostic, code string) []validate.Diagnostic {
	var out []validate.Diagnostic
	for _, d := range diags {
		if d.Code == code {
			out = append(out, d)
		}
	}
	return out
}

// lines renders diagnostics for a failure message.
func lines(diags []validate.Diagnostic) string {
	var out []string
	for _, d := range diags {
		out = append(out, d.Line())
	}
	return strings.Join(out, "\n")
}

// expectation is a code and the fragments its messages hold together.
type expectation struct {
	code      string
	fragments []string
}

// want is the expectation of a code with the fragments.
func want(code string, fragments ...string) expectation {
	return expectation{code: code, fragments: fragments}
}

// expectOnly asserts that the diagnostics hold the code of the expectation
// with each of its fragments in some message, each with a remedy, and no
// error of another code.
func expectOnly(t *testing.T, diags []validate.Diagnostic, e expectation) {
	t.Helper()
	got := withCode(diags, e.code)
	if len(got) == 0 {
		t.Fatalf("no %s among:\n%s", e.code, lines(diags))
	}
	text := lines(got)
	for _, f := range e.fragments {
		if !strings.Contains(text, f) {
			t.Errorf("%s lacks %q:\n%s", e.code, f, text)
		}
	}
	for _, d := range unexpected(diags, e.code) {
		t.Errorf("unexpected error besides %s, or no remedy: %s", e.code, d.Line())
	}
}

// unexpected are the errors of another code and the diagnostics of the code
// without a remedy.
func unexpected(diags []validate.Diagnostic, code string) []validate.Diagnostic {
	var out []validate.Diagnostic
	for _, d := range diags {
		other := d.Code != code && d.Severity == validate.SeverityError
		if other || d.Code == code && d.Remedy == "" {
			out = append(out, d)
		}
	}
	return out
}
