// ENGMODEL-OWNER-UNIT: FU-ASCIIDOC-GENERATOR
package datamodel

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"

	"cuelang.org/go/cue"

	"github.com/labeth/engineering-model-go/internal/model"
)

// Shape is one record shape of the CUE schema: a list of structs or a
// struct-valued field of a document. Path is the document name, a colon and
// the YAML path in that document, a list written with [] and a map with {}
// (behavior:behavior.machines[].states, engmod.yml:lifecycle).
type Shape struct {
	Path     string
	Document string
	Parent   string
	Field    string
	List     bool
	// Fields are the scalar and list-of-scalar fields, in schema order.
	Fields []string
	// Lists are the fields of Fields that hold a list of scalars.
	Lists []string
	// Enums are the values of the fields of Fields that the schema limits
	// to a set of strings (the type of a typed relationship).
	Enums map[string][]string
	// IDPattern is the regular expression the schema puts on the id field,
	// empty when the schema leaves the id free.
	IDPattern string
	// Doc is the schema comment of the shape: the comment above its field,
	// else the comment of the definition it is.
	Doc string
	// FieldDocs are the schema comments of the fields of Fields.
	FieldDocs map[string]string
}

// EnforcedPrefix is the literal ID prefix the schema's id pattern requires
// (SM- for ^SM-[A-Z0-9]...), empty when the pattern requires none.
// TRLC-LINKS: REQ-EMG-292
func (s Shape) EnforcedPrefix() string {
	m := literalPrefix.FindStringSubmatch(s.IDPattern)
	if m == nil {
		return ""
	}
	return m[1]
}

var literalPrefix = regexp.MustCompile(`^\^([A-Z][A-Z0-9]*-)`)

// documentNames maps each CUE document definition to the name the README
// uses for it: the key in engmod.yml documents, or the file name. An empty
// name marks a definition that the loader assembles from other documents.
var documentNames = map[string]string{
	"#CatalogDocument":           "catalog",
	"#RequirementsDocument":      "requirements",
	"#ArchitectureInputDocument": "architecture",
	"#BehaviorDocument":          "behavior",
	"#AssuranceDocument":         "assurance",
	"#ComplianceDocument":        "compliance",
	"#ViewsDocument":             "views",
	"#DecisionsDocument":         "decisions",
	"#ProcessDocument":           "process",
	"#MethodDocument":            "method",
	"#ReqLinksDocument":          "reqLinks",
	"#AviationDocument":          "aviation",
	"#NeedsDocument":             "needs",
	"#IntelligenceDocument":      "intelligence",
	"#StrategyDocument":          "strategy",
	"#MeasuresDocument":          "measures",
	"#RoadmapDocument":           "roadmap",
	"#CapacityDocument":          "capacity",
	"#TraceLinksDocument":        "traceLinks",
	"#ElectronicsDocument":       "electronics",
	"#QualificationDocument":     "qualification",
	"#EnterpriseDocument":        "enterprise",
	"#GovernanceDocument":        "governance",
	"#ExtensionDocument":         "extensions",
	"#ManifestDocument":          "engmod.yml",
	"#WorkspaceDocument":         "engmod.work.yml",
	"#ArchitectureDocument":      "",
	"#DesignDocument":            "",
}

// SchemaShapes walks every document definition of the canonical schema and
// returns its record shapes in path order. walk decides, per shape, whether
// to descend into it. A document definition without an entry in
// documentNames is an error naming it.
// TRLC-LINKS: REQ-EMG-292
func SchemaShapes(descend func(path string) bool) ([]Shape, error) {
	root, err := model.CanonicalSchema()
	if err != nil {
		return nil, err
	}
	docs, err := documentDefinitions(root)
	if err != nil {
		return nil, err
	}
	w := shapeWalker{descend: descend}
	for _, d := range docs {
		w.walkStruct(d.value, fieldSite{doc: d.name})
	}
	sort.Slice(w.shapes, func(i, j int) bool { return w.shapes[i].Path < w.shapes[j].Path })
	return w.shapes, nil
}

// documentDefinition is one document definition and its README name.
type documentDefinition struct {
	name  string
	value cue.Value
}

// documentDefinitions lists the document definitions of the schema that a
// model author writes, in name order.
// TRLC-LINKS: REQ-EMG-292
func documentDefinitions(root cue.Value) ([]documentDefinition, error) {
	it, err := root.Fields(cue.Definitions(true))
	if err != nil {
		return nil, err
	}
	var docs []documentDefinition
	for it.Next() {
		def := it.Selector().String()
		if !strings.HasSuffix(def, "Document") {
			continue
		}
		name, known := documentNames[def]
		if !known {
			return nil, fmt.Errorf("schema definition %s has no entry in documentNames (internal/datamodel/schema.go)", def)
		}
		if name != "" {
			docs = append(docs, documentDefinition{name: name, value: it.Value()})
		}
	}
	sort.Slice(docs, func(i, j int) bool { return docs[i].name < docs[j].name })
	return docs, nil
}

// shapeWalker collects the record shapes below the document definitions.
type shapeWalker struct {
	descend func(path string) bool
	shapes  []Shape
}

// walkStruct records the record-shaped fields of a struct value at a site
// (its document, YAML path and enclosing shape) and walks into each one
// descend allows.
// TRLC-LINKS: REQ-EMG-292
func (w *shapeWalker) walkStruct(v cue.Value, at fieldSite) {
	it, err := v.Fields(cue.Optional(true))
	if err != nil {
		return
	}
	for it.Next() {
		name := strings.TrimRight(it.Selector().String(), "?!")
		if name == "schemaVersion" {
			continue
		}
		w.walkField(it.Value(), fieldSite{doc: at.doc, path: joinPath(at.path, name), parent: at.parent, name: name})
	}
}

// fieldSite is where a field sits: its document, YAML path, parent shape
// and name.
type fieldSite struct {
	doc, path, parent, name string
}

// walkField records a field that holds a struct, a list of structs or a map
// of structs, and walks into it when descend allows.
// TRLC-LINKS: REQ-EMG-292
func (w *shapeWalker) walkField(v cue.Value, site fieldSite) {
	elem, suffix, ok := recordElement(v)
	if !ok {
		return
	}
	path := site.path + suffix
	shape := Shape{Path: site.doc + ":" + path, Document: site.doc, Parent: site.parent, Field: site.name,
		List: suffix == "[]", IDPattern: idPattern(elem)}
	shape.Fields, shape.Lists = scalarFields(elem)
	shape.Enums = enumFields(elem)
	shape.Doc = joinDocs(definitionDoc(elem), docText(v))
	shape.FieldDocs = fieldDocs(elem)
	w.shapes = append(w.shapes, shape)
	if w.descend(shape.Path) {
		w.walkStruct(elem, fieldSite{doc: site.doc, path: path, parent: shape.Path})
	}
}

// recordElement returns the struct a field holds and the path suffix of its
// container: "" for a struct, [] for a list, {} for a map; ok is false for a
// scalar or a list or map of scalars.
// TRLC-LINKS: REQ-EMG-292
func recordElement(v cue.Value) (cue.Value, string, bool) {
	switch v.IncompleteKind() {
	case cue.ListKind:
		elem := v.LookupPath(cue.MakePath(cue.AnyIndex))
		return elem, "[]", isRecord(elem)
	case cue.StructKind:
		if hasFields(v) {
			return v, "", true
		}
		elem := v.LookupPath(cue.MakePath(cue.AnyString))
		return elem, "{}", isRecord(elem)
	}
	return cue.Value{}, "", false
}

// isRecord reports whether a value is a struct with at least one field. A
// struct the metamodel binding makes conditional reports no kind until it
// is concrete, so the fields decide.
// TRLC-LINKS: REQ-EMG-292
func isRecord(v cue.Value) bool {
	return v.Exists() && hasFields(v)
}

// hasFields reports whether a struct value declares a field.
// TRLC-LINKS: REQ-EMG-292
func hasFields(v cue.Value) bool {
	it, err := v.Fields(cue.Optional(true))
	return err == nil && it.Next()
}

// scalarFields lists the fields of a struct that hold a scalar or a list of
// scalars, in schema order, and the ones among them that hold a list.
// TRLC-LINKS: REQ-EMG-292
func scalarFields(v cue.Value) (fields, lists []string) {
	it, err := v.Fields(cue.Optional(true))
	if err != nil {
		return nil, nil
	}
	for it.Next() {
		if _, _, record := recordElement(it.Value()); record {
			continue
		}
		name := strings.TrimRight(it.Selector().String(), "?!")
		fields = append(fields, name)
		if it.Value().IncompleteKind() == cue.ListKind {
			lists = append(lists, name)
		}
	}
	return fields, lists
}

// enumFields returns, per field of a struct that the schema limits to a
// disjunction of string literals, those strings in schema order.
// TRLC-LINKS: REQ-EMG-292
func enumFields(v cue.Value) map[string][]string {
	it, err := v.Fields(cue.Optional(true))
	if err != nil {
		return nil
	}
	out := map[string][]string{}
	for it.Next() {
		if values := stringEnum(it.Value()); len(values) > 0 {
			out[strings.TrimRight(it.Selector().String(), "?!")] = values
		}
	}
	return out
}

// stringEnum returns the strings of a disjunction of string literals, or nil.
// TRLC-LINKS: REQ-EMG-292
func stringEnum(v cue.Value) []string {
	op, args := v.Eval().Expr()
	if op != cue.OrOp {
		return nil
	}
	values := make([]string, 0, len(args))
	for _, a := range args {
		s, err := a.String()
		if err != nil {
			return nil
		}
		values = append(values, s)
	}
	return values
}

// idPattern returns the regular expression the schema puts on the id field
// of a struct, or "".
// TRLC-LINKS: REQ-EMG-292
func idPattern(v cue.Value) string {
	it, err := v.Fields(cue.Optional(true))
	if err != nil {
		return ""
	}
	for it.Next() {
		if strings.TrimRight(it.Selector().String(), "?!") == "id" {
			return regexOf(it.Value(), 4)
		}
	}
	return ""
}

// regexOf returns the =~ pattern of a conjunction, depth levels deep, that
// names a literal ID prefix, else the last =~ pattern, else "".
// TRLC-LINKS: REQ-EMG-292
func regexOf(v cue.Value, depth int) string {
	op, args := v.Expr()
	if op == cue.RegexMatchOp && len(args) == 1 {
		s, _ := args[0].String()
		return s
	}
	if depth == 0 || op == cue.NoOp {
		return ""
	}
	found := ""
	for _, a := range args {
		found = preferPrefixed(found, regexOf(a, depth-1))
	}
	return found
}

// preferPrefixed picks between two patterns: the next one when it names a
// literal ID prefix or nothing was found yet, else the one found.
// TRLC-LINKS: REQ-EMG-292
func preferPrefixed(found, next string) string {
	if next != "" && (found == "" || literalPrefix.MatchString(next)) {
		return next
	}
	return found
}

// docText is the comment the schema attaches to a value, its lines joined
// into one paragraph, or "".
// TRLC-LINKS: REQ-EMG-292
func docText(v cue.Value) string {
	var parts []string
	for _, g := range v.Doc() {
		parts = append(parts, strings.Join(strings.Fields(g.Text()), " "))
	}
	return withoutDefinitionName(strings.Join(parts, " "))
}

// definitionLead matches the "#Name " or "#Name is " a definition comment
// starts with.
var definitionLead = regexp.MustCompile(`^#[A-Za-z0-9]+ (?:(?:is|are) )?`)

// withoutDefinitionName drops the definition name a comment starts with, so
// "#ReqLink is a requirement link" reads "A requirement link".
// TRLC-LINKS: REQ-EMG-292
func withoutDefinitionName(doc string) string {
	rest, found := strings.CutPrefix(doc, definitionLead.FindString(doc))
	if !found || rest == "" || rest == doc {
		return doc
	}
	return strings.ToUpper(rest[:1]) + rest[1:]
}

// definitionDoc is the comment of the definition a value refers to
// (#Requirement for a list of #Requirement), or "".
// TRLC-LINKS: REQ-EMG-292
func definitionDoc(v cue.Value) string {
	root, path := v.ReferencePath()
	if len(path.Selectors()) == 0 {
		return docText(v)
	}
	return docText(root.LookupPath(path))
}

// joinDocs joins the comments that are not empty and differ, in order.
// TRLC-LINKS: REQ-EMG-292
func joinDocs(docs ...string) string {
	var out []string
	for _, d := range docs {
		if d != "" && !slices.Contains(out, d) {
			out = append(out, d)
		}
	}
	return strings.Join(out, " ")
}

// fieldDocs returns the schema comment of each scalar field of a struct
// that has one.
// TRLC-LINKS: REQ-EMG-292
func fieldDocs(v cue.Value) map[string]string {
	it, err := v.Fields(cue.Optional(true))
	if err != nil {
		return nil
	}
	out := map[string]string{}
	for it.Next() {
		if doc := docText(it.Value()); doc != "" {
			out[strings.TrimRight(it.Selector().String(), "?!")] = doc
		}
	}
	return out
}

// joinPath joins a YAML path and a field name with a dot.
// TRLC-LINKS: REQ-EMG-292
func joinPath(path, name string) string {
	if path == "" {
		return name
	}
	return path + "." + name
}
