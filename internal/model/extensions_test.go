// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// odditiesExtension is an extension whose values are of every YAML shape:
// nested maps and lists, numbers, booleans, null, a key that is a number and
// an id inside the values.
const odditiesExtension = `- namespace: tool.layout
  module: {}
  records:
    BCAP-ACME-PRODUCT-DEVELOPMENT:
      rows: [1, 2.5, "three", true, null]
      grid: {1: first, 2: second}
      nested: [{id: BCAP-NOT-A-RECORD, deep: {deeper: [x]}}]
`

// The extension document of the library loads: its namespace, module data
// and records keyed by record and stage IDs, and Sources has it.
// Mutation: dropping the extensions slot of optionalSlots fails this test.
// TRLC-LINKS: REQ-EMG-315
func TestLoadExtensionDocument(t *testing.T) {
	b := loadEnterpriseLibrary(t)
	if !b.Sources.Has(ExtensionDocumentKind) || len(b.Extensions.Extensions) != 1 {
		t.Fatalf("extension document: held %v, %d extensions", b.Sources.Has(ExtensionDocumentKind), len(b.Extensions.Extensions))
	}
	e := b.Extensions.Extensions[0]
	assertFields(t, []any{e.Namespace, e.Module["title"], len(e.Module["legend"].([]any)), e.Records["VS-ACME-DELIVER-CHANGE/RELEASE"], len(e.Records)},
		[]any{"acme.display", "Acme enterprise architecture", 2, map[string]any{"icon": "release", "highlighted": true}, 5})
}

// The values are passed through unchanged: every mapping is a
// map[string]any, a list keeps its order, numbers, booleans and null stay,
// and the document encodes to YAML and JSON with sorted keys, the same on
// every run. An id inside the values is no ID of the model (no source
// position, no prefix finding).
// Mutation: dropping the map[any]any case of normalizeValue fails this test.
// TRLC-LINKS: REQ-EMG-315
func TestExtensionValuesPassThrough(t *testing.T) {
	b := loadEnterpriseLibrary(t, [3]string{"model/extensions.yml", "extensions:\n", "extensions:\n" + odditiesExtension})
	e := b.Extensions.Extensions[0]
	record := e.Records["BCAP-ACME-PRODUCT-DEVELOPMENT"].(map[string]any)
	want := map[string]any{
		"rows":   []any{1, 2.5, "three", true, nil},
		"grid":   map[string]any{"1": "first", "2": "second"},
		"nested": []any{map[string]any{"id": "BCAP-NOT-A-RECORD", "deep": map[string]any{"deeper": []any{"x"}}}},
	}
	if !reflect.DeepEqual(record, want) {
		t.Errorf("record = %#v, want %#v", record, want)
	}
	first, err := json.Marshal(b.Extensions)
	if err != nil {
		t.Fatal(err)
	}
	again, _ := json.Marshal(loadEnterpriseLibrary(t, [3]string{"model/extensions.yml", "extensions:\n", "extensions:\n" + odditiesExtension}).Extensions)
	if string(first) != string(again) || !strings.Contains(string(first), `"grid":{"1":"first","2":"second"}`) {
		t.Errorf("JSON is not stable or not sorted: %s", first)
	}
	if _, ok := b.Sources[ExtensionDocumentKind].IDs["BCAP-NOT-A-RECORD"]; ok {
		t.Error("an id inside the extension values is collected as an ID of the model")
	}
}

// yaml.Marshal of the extension document writes the field names of the
// schema (schemaVersion, extensions, namespace, description, module,
// records), so the document a tool writes from Bundle.Extensions loads again
// as the same document.
// Mutation: tagging Extension.Records with another YAML name fails this test.
// TRLC-LINKS: REQ-EMG-315
func TestExtensionDocumentRoundTrip(t *testing.T) {
	b := loadEnterpriseLibrary(t)
	out, err := yaml.Marshal(b.Extensions)
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"schemaVersion: 3", "extensions:", "namespace: acme.display", "description:", "module:", "records:"} {
		if !strings.Contains(string(out), key) {
			t.Errorf("encoded extension document has no %q:\n%s", key, out)
		}
	}
	manifest := copyEnterpriseExample(t)
	writeTestFile(t, filepath.Join(filepath.Dir(manifest), "model", "extensions.yml"), string(out))
	again, err := LoadBundle(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(again.Extensions, b.Extensions) {
		t.Errorf("round trip changed the extension document:\n%s", out)
	}
}

// The schema checks the frame only: a namespace that is not lower-case
// words joined by dots, an extension without namespace, an unknown key of an
// extension and module data that is no mapping do not load; the values of
// records may be anything.
// TRLC-LINKS: REQ-EMG-315
func TestExtensionSchemaRejects(t *testing.T) {
	cases := []struct {
		name, old, new, want string
	}{
		{"a namespace is lower-case words", "namespace: acme.display", "namespace: Acme.Display", "namespace"},
		{"an extension has a namespace", "- namespace: acme.display\n", "- description: x\n", "namespace"},
		{"an extension has no other key", "  description:", "  colour: red\n  description:", "colour"},
		{"module data is a mapping", "  module:\n    title: Acme enterprise architecture\n", "  module: [title]\n", "module"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := LoadBundle(copyEnterpriseExample(t, [3]string{"model/extensions.yml", tc.old, tc.new}))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("err = %v, want a schema error naming %s", err, tc.want)
			}
		})
	}
}

// A module of any kind may name the extension document, and one document
// may be split over files whose extensions are concatenated.
// TRLC-LINKS: REQ-EMG-315
func TestExtensionDocumentOfAnyKindAndSplit(t *testing.T) {
	if DocumentRequired(ModuleKindProcess, ExtensionDocumentKind) || DocumentRequired("", ExtensionDocumentKind) || DocumentRequired(ModuleKindLibrary, ExtensionDocumentKind) {
		t.Fatal("the extension document is required of some module kind")
	}
	manifest := copyEnterpriseExample(t, [3]string{"engmod.yml", "extensions: [model/extensions.yml]", "extensions: [model/extensions.yml, model/more-extensions.yml]"})
	writeTestFile(t, filepath.Join(filepath.Dir(manifest), "model", "more-extensions.yml"), "schemaVersion: 3\nextensions:\n"+odditiesExtension)
	b, err := LoadBundle(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Extensions.Extensions) != 2 || b.Extensions.Extensions[1].Namespace != "tool.layout" {
		t.Fatalf("extensions = %+v", b.Extensions.Extensions)
	}
}
