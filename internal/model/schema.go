// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

import (
	"embed"
	"fmt"
	"io/fs"
	"reflect"
	"sync"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/ast"
	"cuelang.org/go/cue/build"
	"cuelang.org/go/cue/cuecontext"
	cueyaml "cuelang.org/go/encoding/yaml"
)

//go:embed schema/*.cue
var canonicalSchemaFS embed.FS

var (
	canonicalSchemaOnce sync.Once
	canonicalSchema     cue.Value
	canonicalSchemaErr  error
)

// validateCanonicalParts validates the files of one document, merged as the
// loader merges them, against the CUE contract before strict Go decoding
// populates the runtime representation. Each file keeps its own positions,
// so an error names the file, line and column it is in.
//
// TRLC-LINKS: REQ-EMG-035, REQ-EMG-053, REQ-EMG-054, REQ-EMG-212, REQ-EMG-214
// ENGMODEL-LINKS: FU-MODEL-LOADER, FU-VALIDATION-ENGINE, DO-CANONICAL-SEMANTIC-MODEL
func validateCanonicalParts(parts []DocumentPart, out any) error {
	schema, err := cueSchemaForDocument(out)
	if err != nil {
		return err
	}
	files := make([]*ast.File, 0, len(parts))
	for _, part := range parts {
		file, err := cueyaml.Extract(part.Path, part.Data)
		if err != nil {
			return fmt.Errorf("validate %s: parse YAML for CUE validation: %w", part.Path, err)
		}
		files = append(files, file)
	}
	instance := cuecontext.New().BuildFile(mergeCUEFiles(files))
	if err := instance.Err(); err != nil {
		return fmt.Errorf("validate %s: build YAML value for CUE validation: %w", describeParts(parts), err)
	}
	validated := schema.Unify(instance)
	if err := validated.Validate(cue.Concrete(true), cue.Final()); err != nil {
		return fmt.Errorf("validate %s: CUE schema validation failed:\n%s", describeParts(parts), schemaErrorDetails(instance, err))
	}
	return nil
}

// mergeCUEFiles merges the CUE values of the files of a document as the
// loader merges their YAML: structs field by field, lists by concatenation,
// and the first value of a field set in several files (the YAML merge allows
// that for schemaVersion only).
// TRLC-LINKS: REQ-EMG-212
func mergeCUEFiles(files []*ast.File) *ast.File {
	merged := &ast.StructLit{Elts: files[0].Decls}
	for _, file := range files[1:] {
		mergeCUEStruct(merged, &ast.StructLit{Elts: file.Decls})
	}
	files[0].Decls = merged.Elts
	return files[0]
}

// mergeCUEStruct merges the fields of from into into.
// TRLC-LINKS: REQ-EMG-212
func mergeCUEStruct(into, from *ast.StructLit) {
	fields := map[string]*ast.Field{}
	for _, decl := range into.Elts {
		if field, name, ok := cueField(decl); ok {
			fields[name] = field
		}
	}
	for _, decl := range from.Elts {
		mergeCUEDecl(into, fields, decl)
	}
}

// mergeCUEDecl merges one declaration of a later file into the struct whose
// fields are fields: a field it already has merges its value, any other
// declaration is added.
// TRLC-LINKS: REQ-EMG-212
func mergeCUEDecl(into *ast.StructLit, fields map[string]*ast.Field, decl ast.Decl) {
	field, name, ok := cueField(decl)
	if existing, set := fields[name]; ok && set {
		existing.Value = mergeCUEValue(existing.Value, field.Value)
		return
	}
	into.Elts = append(into.Elts, decl)
	if ok {
		fields[name] = field
	}
}

// cueField returns a declaration as a field with its label name.
// TRLC-LINKS: REQ-EMG-212
func cueField(decl ast.Decl) (*ast.Field, string, bool) {
	field, ok := decl.(*ast.Field)
	if !ok {
		return nil, "", false
	}
	name, _, err := ast.LabelName(field.Label)
	return field, name, err == nil
}

// mergeCUEValue merges two values of one field.
// TRLC-LINKS: REQ-EMG-212
func mergeCUEValue(a, b ast.Expr) ast.Expr {
	switch x := a.(type) {
	case *ast.StructLit:
		if y, ok := b.(*ast.StructLit); ok {
			mergeCUEStruct(x, y)
		}
	case *ast.ListLit:
		if y, ok := b.(*ast.ListLit); ok {
			x.Elts = append(x.Elts, y.Elts...)
		}
	}
	return a
}

// TRLC-LINKS: REQ-EMG-035
func cueSchemaForDocument(out any) (cue.Value, error) {
	name, err := cueSchemaName(out)
	if err != nil {
		return cue.Value{}, err
	}

	root, err := loadCanonicalSchema()
	if err != nil {
		return cue.Value{}, err
	}
	schema := root.LookupPath(cue.MakePath(cue.Def(name)))
	if !schema.Exists() {
		return cue.Value{}, fmt.Errorf("load CUE schema #%s: not defined", name)
	}
	// Validate without concreteness: a field the definition decides on a
	// value of the document (#ManifestDocument requires documents by
	// module.kind) is incomplete until the document is unified with it.
	if err := schema.Validate(); err != nil {
		return cue.Value{}, fmt.Errorf("load CUE schema #%s: %w", name, err)
	}
	return schema, nil
}

// cueSchemaNames maps each document type to its canonical CUE definition.
var cueSchemaNames = map[reflect.Type]string{
	reflect.TypeOf((*ArchitectureDocument)(nil)):      "ArchitectureDocument",
	reflect.TypeOf((*ManifestDocument)(nil)):          "ManifestDocument",
	reflect.TypeOf((*ArchitectureInputDocument)(nil)): "ArchitectureInputDocument",
	reflect.TypeOf((*BehaviorDocument)(nil)):          "BehaviorDocument",
	reflect.TypeOf((*AssuranceDocument)(nil)):         "AssuranceDocument",
	reflect.TypeOf((*ComplianceDocument)(nil)):        "ComplianceDocument",
	reflect.TypeOf((*ViewsDocument)(nil)):             "ViewsDocument",
	reflect.TypeOf((*CatalogDocument)(nil)):           "CatalogDocument",
	reflect.TypeOf((*DecisionsDocument)(nil)):         "DecisionsDocument",
	reflect.TypeOf((*RequirementsDocument)(nil)):      "RequirementsDocument",
	reflect.TypeOf((*DesignDocument)(nil)):            "DesignDocument",
	reflect.TypeOf((*WorkspaceDocument)(nil)):         "WorkspaceDocument",
	reflect.TypeOf((*AviationDocument)(nil)):          "AviationDocument",
	reflect.TypeOf((*ElectronicsDocument)(nil)):       "ElectronicsDocument",
	reflect.TypeOf((*QualificationDocument)(nil)):     "QualificationDocument",
	reflect.TypeOf((*ReqLinksDocument)(nil)):          "ReqLinksDocument",
	reflect.TypeOf((*ProcessDocument)(nil)):           "ProcessDocument",
	reflect.TypeOf((*MethodDocument)(nil)):            "MethodDocument",
	reflect.TypeOf((*NeedsDocument)(nil)):             "NeedsDocument",
	reflect.TypeOf((*IntelligenceDocument)(nil)):      "IntelligenceDocument",
	reflect.TypeOf((*StrategyDocument)(nil)):          "StrategyDocument",
	reflect.TypeOf((*MeasuresDocument)(nil)):          "MeasuresDocument",
	reflect.TypeOf((*RoadmapDocument)(nil)):           "RoadmapDocument",
	reflect.TypeOf((*CapacityDocument)(nil)):          "CapacityDocument",
	reflect.TypeOf((*TraceLinksDocument)(nil)):        "TraceLinksDocument",
	reflect.TypeOf((*EnterpriseDocument)(nil)):        "EnterpriseDocument",
	reflect.TypeOf((*GovernanceDocument)(nil)):        "GovernanceDocument",
	reflect.TypeOf((*ExtensionDocument)(nil)):         "ExtensionDocument",
}

// TRLC-LINKS: REQ-EMG-035
func cueSchemaName(out any) (string, error) {
	if name, ok := cueSchemaNames[reflect.TypeOf(out)]; ok {
		return name, nil
	}
	return "", fmt.Errorf("no canonical CUE schema registered for %T", out)
}

// CanonicalSchema returns the compiled CUE schema the loader validates every
// document against, so tools can read its definitions (the data model
// diagrams of internal/datamodel).
// TRLC-LINKS: REQ-EMG-292
func CanonicalSchema() (cue.Value, error) {
	return loadCanonicalSchema()
}

// TRLC-LINKS: REQ-EMG-035
func loadCanonicalSchema() (cue.Value, error) {
	canonicalSchemaOnce.Do(func() {
		files, err := fs.Glob(canonicalSchemaFS, "schema/*.cue")
		if err != nil {
			canonicalSchemaErr = fmt.Errorf("list embedded CUE schema: %w", err)
			return
		}
		instance := build.NewContext().NewInstance("schema", nil)
		for _, name := range files {
			source, err := canonicalSchemaFS.ReadFile(name)
			if err != nil {
				canonicalSchemaErr = fmt.Errorf("read embedded CUE schema %s: %w", name, err)
				return
			}
			if err := instance.AddFile(name, source); err != nil {
				canonicalSchemaErr = fmt.Errorf("parse embedded CUE schema %s: %w", name, err)
				return
			}
		}
		canonicalSchema = cuecontext.New().BuildInstance(instance)
		if err := canonicalSchema.Err(); err != nil {
			canonicalSchemaErr = fmt.Errorf("compile embedded CUE schema: %w", err)
		}
	})
	return canonicalSchema, canonicalSchemaErr
}
