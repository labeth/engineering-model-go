// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"cuelang.org/go/cue"
)

// TRLC-LINKS: REQ-EMG-041, REQ-EMG-043
func TestCanonicalCUESchemaRejectsUnsupportedNAFVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "views.yml")
	source := `schemaVersion: 3
views: []
naf:
  framework: NAF
  version: "4.2"
  architectureDescription: Test
  stakeholders: []
  concerns: []
  products: []
`
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	var document ViewsDocument
	err := decodeYAMLFile(path, &document)
	if err == nil {
		t.Fatal("expected CUE validation to reject unsupported NAF version")
	}
	if !strings.Contains(err.Error(), "naf.version") {
		t.Fatalf("expected NAF version path, got: %v", err)
	}
}

// TRLC-LINKS: REQ-EMG-044, REQ-EMG-046
func TestCanonicalCUESchemaRejectsUnsupportedDocumentSchemaVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "architecture.yml")
	source := `schemaVersion: 1
architecture: {}
`
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	var document ArchitectureInputDocument
	err := decodeYAMLFile(path, &document)
	if err == nil {
		t.Fatal("expected CUE validation to reject unsupported schema version")
	}
	if !strings.Contains(err.Error(), "schemaVersion") {
		t.Fatalf("expected schemaVersion path, got: %v", err)
	}
}

// TRLC-LINKS: REQ-EMG-035
// ENGMODEL-LINKS: FU-MODEL-LOADER, FU-VALIDATION-ENGINE, DO-CANONICAL-SEMANTIC-MODEL
func TestCanonicalCUESchemaLoadsRootAndExamples(t *testing.T) {
	architectures := []string{
		filepath.Join("..", "..", "engmod.yml"),
		filepath.Join("..", "..", "examples", "bedrock-pr-review-github-app-sample", "engmod.yml"),
		filepath.Join("..", "..", "examples", "coffee-fleet-ota-cloud-sample", "engmod.yml"),
		filepath.Join("..", "..", "examples", "payments-engineering-sample", "engmod.yml"),
	}
	for _, architecture := range architectures {
		t.Run(architecture, func(t *testing.T) {
			if _, err := LoadBundle(architecture); err != nil {
				t.Fatalf("load CUE-validated bundle: %v", err)
			}
		})
	}
}

// TRLC-LINKS: REQ-EMG-035
// ENGMODEL-LINKS: FU-MODEL-LOADER, FU-VALIDATION-ENGINE, DO-CANONICAL-SEMANTIC-MODEL
func TestCanonicalCUESchemaRejectsUnknownFieldWithPath(t *testing.T) {
	var document ArchitectureInputDocument
	err := decodeYAMLFile("testdata/invalid-unknown-architecture.yml", &document)
	if err == nil {
		t.Fatal("expected CUE validation to reject an unknown field")
	}
	if !strings.Contains(err.Error(), "field not allowed") {
		t.Fatalf("expected path-aware error, got: %v", err)
	}
}

// TRLC-LINKS: REQ-EMG-035
// ENGMODEL-LINKS: FU-MODEL-LOADER, FU-VALIDATION-ENGINE, DO-CANONICAL-SEMANTIC-MODEL
func TestCanonicalCUESchemaRejectsInvalidMultiplicityBounds(t *testing.T) {
	var document ArchitectureInputDocument
	err := decodeYAMLFile("testdata/invalid-semantic-multiplicity.yml", &document)
	if err == nil {
		t.Fatal("expected CUE validation to reject upper multiplicity below lower")
	}

	if !strings.Contains(err.Error(), "semantics") {
		t.Fatalf("expected schema-v2 architecture ownership error, got: %v", err)
	}
}

// TRLC-LINKS: REQ-EMG-046, REQ-EMG-052
func TestCanonicalCUESchemaRejectsUnknownSemanticField(t *testing.T) {
	path := filepath.Join(t.TempDir(), "architecture.yml")
	source := `schemaVersion: 3
architecture:
  semantics:
    elements:
    - id: PART-A
      kind: part_definition
      inventedField: rejected
`
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	var document ArchitectureInputDocument
	err := decodeYAMLFile(path, &document)
	if err == nil {
		t.Fatal("expected strict CUE validation to reject unknown semantic field")
	}
	if !strings.Contains(err.Error(), "inventedField") {
		t.Fatalf("expected semantic field path, got: %v", err)
	}
}

// TRLC-LINKS: REQ-EMG-035
// ENGMODEL-LINKS: FU-MODEL-LOADER, FU-VALIDATION-ENGINE, DO-CANONICAL-SEMANTIC-MODEL
func TestCanonicalCUESchemaMatchesGoRuntimeRepresentations(t *testing.T) {
	documents := []any{
		(*ManifestDocument)(nil),
		(*ArchitectureInputDocument)(nil),
		(*BehaviorDocument)(nil),
		(*AssuranceDocument)(nil),
		(*ComplianceDocument)(nil),
		(*ViewsDocument)(nil),
		(*CatalogDocument)(nil),
		(*DecisionsDocument)(nil),
		(*RequirementsDocument)(nil),
		(*DesignDocument)(nil),
		(*WorkspaceDocument)(nil),
		(*ReqLinksDocument)(nil),
	}
	for _, document := range documents {
		schema, err := cueSchemaForDocument(document)
		if err != nil {
			t.Fatalf("load schema for %T: %v", document, err)
		}
		cueSchemaMatcher{t: t, visiting: map[reflect.Type]bool{}}.match(reflect.TypeOf(document), schema, cueSchemaNameForTest(document))
	}
}

// TRLC-LINKS: REQ-EMG-035
func cueSchemaNameForTest(document any) string {
	name, err := cueSchemaName(document)
	if err != nil {
		panic(err)
	}
	return "#" + name
}

// cueSchemaMatcher walks a Go type against its CUE schema, reporting every
// field present on one side only.
type cueSchemaMatcher struct {
	t        *testing.T
	visiting map[reflect.Type]bool
}

// TRLC-LINKS: REQ-EMG-035
func (m cueSchemaMatcher) match(goType reflect.Type, schema cue.Value, path string) {
	m.t.Helper()
	goType, schema = unwrapCUEType(goType, schema)
	if goType.Kind() != reflect.Struct || m.visiting[goType] {
		return
	}
	m.visiting[goType] = true
	defer delete(m.visiting, goType)

	cueFields := m.cueFields(schema, path)
	goFields := m.matchStructFields(goType, cueFields, path)
	for name := range cueFields {
		if !goFields[name] {
			m.t.Errorf("%s.%s exists in CUE but not Go", path, name)
		}
	}
}

// matchStructFields matches every YAML-visible field of goType against the
// CUE fields and returns the names of the Go fields.
func (m cueSchemaMatcher) matchStructFields(goType reflect.Type, cueFields map[string]cue.Value, path string) map[string]bool {
	m.t.Helper()
	goFields := make(map[string]bool)
	for i := 0; i < goType.NumField(); i++ {
		field := goType.Field(i)
		name := yamlFieldName(field)
		if name != "-" {
			goFields[name] = true
			m.matchField(field, cueFields, path)
		}
	}
	return goFields
}

// unwrapCUEType strips pointers and slices from the Go type, following slices
// into the schema element, and takes the struct of a disjunction such as a
// flow step's next entry (a step ID or a way, ADR-EMG-334).
func unwrapCUEType(goType reflect.Type, schema cue.Value) (reflect.Type, cue.Value) {
	for goType.Kind() == reflect.Pointer || goType.Kind() == reflect.Slice {
		if goType.Kind() == reflect.Slice {
			schema = schema.LookupPath(cue.MakePath(cue.AnyIndex))
		}
		goType = goType.Elem()
	}
	return goType, structDisjunct(schema)
}

// structDisjunct is the struct of a disjunction of a scalar and a struct, or
// the schema itself.
func structDisjunct(schema cue.Value) cue.Value {
	op, args := schema.Expr()
	if op != cue.OrOp {
		return schema
	}
	for _, arg := range args {
		if arg.IncompleteKind() == cue.StructKind {
			return arg
		}
	}
	return schema
}

// yamlFieldName is the YAML key of a struct field, or "-" when it has none.
func yamlFieldName(field reflect.StructField) string {
	name := strings.Split(field.Tag.Get("yaml"), ",")[0]
	if name == "" {
		return field.Name
	}
	return name
}

func (m cueSchemaMatcher) cueFields(schema cue.Value, path string) map[string]cue.Value {
	m.t.Helper()
	cueFields := make(map[string]cue.Value)
	fields, err := schema.Fields(cue.Optional(true))
	if err != nil {
		m.t.Fatalf("inspect CUE schema %s: %v", path, err)
	}
	for fields.Next() {
		cueFields[fields.Selector().Unquoted()] = fields.Value()
	}
	return cueFields
}

func (m cueSchemaMatcher) matchField(field reflect.StructField, cueFields map[string]cue.Value, path string) {
	m.t.Helper()
	name := yamlFieldName(field)
	cueField, ok := cueFields[name]
	if !ok {
		m.t.Errorf("%s.%s exists in Go but not CUE", path, name)
		return
	}
	m.match(field.Type, cueField, path+"."+name)
}
