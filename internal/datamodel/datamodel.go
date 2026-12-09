// ENGMODEL-OWNER-UNIT: FU-ASCIIDOC-GENERATOR

// Package datamodel builds the data model of the engine from the canonical
// CUE schema: every record kind with its YAML list and ID prefix, and every
// reference field between kinds, grouped in families. It renders the
// Mermaid diagrams of README.md and the tables of docs/data-model.md, so the
// pictures change when the schema does and a test fails when they are stale.
package datamodel

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// EdgeStyle is how an edge is drawn.
type EdgeStyle int

// The edge styles: a reference the validator checks, a reference by
// convention only, a reference resolved by composition, a containment, a
// derived link (a trace marker, a tool input or output) and a same-ID
// identity.
const (
	StyleChecked EdgeStyle = iota
	StyleConvention
	StyleComposed
	StyleContains
	StyleDerived
	StyleSameID
)

// Node is one record kind of the data model.
type Node struct {
	Key, Family, Picture, Label string
	// Where is the document and YAML path, or for a derived kind its source.
	Where    string
	Prefix   string
	Enforced bool
	Derived  bool
	Fields   []string
	Note     string
	// EnumField and Enum are a field whose values the schema limits and
	// those values, when the kind table asks the node to list them.
	EnumField string
	Enum      []string
	// Doc and FieldDocs are the schema comments of the kind and of its
	// fields, which the data model reference prints.
	Doc       string
	FieldDocs map[string]string
}

// Edge is one link between kinds: a reference field, a containment or a
// derived link. Field is the reference field path for a reference.
type Edge struct {
	From, To, Label string
	Style           EdgeStyle
	Field           string
}

// Model is the data model: families, nodes in drawing order and edges.
type Model struct {
	Families []Family
	Nodes    []*Node
	Edges    []Edge
	byKey    map[string]*Node
}

// Node returns the node with the key.
// TRLC-LINKS: REQ-EMG-292
func (m Model) Node(key string) (*Node, bool) {
	n, ok := m.byKey[key]
	return n, ok
}

// Build reads the canonical schema and returns the data model. It fails,
// naming each problem, when a schema shape has no classification, a table
// entry names no schema shape or field, or a reference names no kind.
// TRLC-LINKS: REQ-EMG-292
func Build() (Model, error) {
	shapes, err := SchemaShapes(descendInto)
	if err != nil {
		return Model{}, err
	}
	b := newBuilder(shapes)
	b.addSchemaNodes()
	b.addDocumentNodes()
	b.addDerivedNodes()
	b.addContainment()
	b.addReferences()
	b.addDerivedEdges()
	b.checkTables()
	if len(b.problems) > 0 {
		sort.Strings(b.problems)
		return Model{}, fmt.Errorf("data model tables do not match the schema:\n  %s", strings.Join(b.problems, "\n  "))
	}
	return b.m, nil
}

// descendInto walks into every shape but a detail, whose parts are drawn as
// the fields of its kind.
// TRLC-LINKS: REQ-EMG-292
func descendInto(path string) bool {
	spec, ok := classify(path)
	return !ok || spec.Role != RoleDetail
}

// classify returns the classification of a shape: its kindTable entry, or
// the node of the family that lists its document.
// TRLC-LINKS: REQ-EMG-292
func classify(path string) (kindSpec, bool) {
	if spec, ok := kindTable[path]; ok {
		return spec, true
	}
	doc, yamlPath, _ := strings.Cut(path, ":")
	i := slices.IndexFunc(families, func(f Family) bool { return contains(f.Documents, doc) })
	if i < 0 {
		return kindSpec{}, false
	}
	return documentFamilySpec(families[i], yamlPath), true
}

// documentFamilySpec classifies a shape of a document that a family lists:
// the document key is a container, every other shape a node named after
// its YAML list.
// TRLC-LINKS: REQ-EMG-292
func documentFamilySpec(f Family, yamlPath string) kindSpec {
	if !strings.Contains(yamlPath, ".") && !strings.HasSuffix(yamlPath, "[]") {
		return container
	}
	name := yamlPath[strings.LastIndex(yamlPath, ".")+1:]
	return node(at{f.ID, f.Pictures[0].ID}, humanize(strings.TrimSuffix(name, "[]")), "")
}

// humanize turns a YAML list name into a label: objectiveKeyResults becomes
// Objective key results.
// TRLC-LINKS: REQ-EMG-292
func humanize(name string) string {
	var out strings.Builder
	for i, r := range name {
		switch {
		case i == 0:
			out.WriteString(strings.ToUpper(string(r)))
		case r >= 'A' && r <= 'Z':
			out.WriteString(" " + strings.ToLower(string(r)))
		default:
			out.WriteRune(r)
		}
	}
	return out.String()
}

// builder assembles a Model and collects the problems it finds.
type builder struct {
	shapes   []Shape
	byPath   map[string]Shape
	m        Model
	problems []string
}

// newBuilder indexes the shapes.
// TRLC-LINKS: REQ-EMG-292
func newBuilder(shapes []Shape) *builder {
	b := &builder{shapes: shapes, byPath: map[string]Shape{}, m: Model{Families: families, byKey: map[string]*Node{}}}
	for _, s := range shapes {
		b.byPath[s.Path] = s
	}
	return b
}

// problem records one mismatch between the tables and the schema.
// TRLC-LINKS: REQ-EMG-292
func (b *builder) problem(format string, args ...any) {
	b.problems = append(b.problems, fmt.Sprintf(format, args...))
}

// addSchemaNodes adds a node for each shape classified as a node.
// TRLC-LINKS: REQ-EMG-292
func (b *builder) addSchemaNodes() {
	for _, s := range b.shapes {
		spec, ok := classify(s.Path)
		if !ok {
			b.problem("schema shape %s has no entry in kindTable (internal/datamodel/families.go): classify it as a node of a family, a detail or a container", s.Path)
			continue
		}
		if spec.Role == RoleNode && spec.Same == "" {
			b.addSchemaNode(s, spec)
		}
	}
}

// addSchemaNode adds the node of one shape, reporting an enum field the
// schema does not limit and a table prefix the schema contradicts.
// TRLC-LINKS: REQ-EMG-292
func (b *builder) addSchemaNode(s Shape, spec kindSpec) {
	b.addNode(&Node{Key: s.Path, Family: spec.Family, Picture: spec.Picture, Label: spec.Label,
		Where: shapeWhere(s), Prefix: nodePrefix(s, spec), Enforced: s.EnforcedPrefix() != "",
		Fields: s.Fields, EnumField: spec.Enum, Enum: s.Enums[spec.Enum], Doc: s.Doc, FieldDocs: s.FieldDocs})
	if spec.Enum != "" && len(s.Enums[spec.Enum]) == 0 {
		b.problem("%s: the schema limits field %q to no set of strings", s.Path, spec.Enum)
	}
	if p := s.EnforcedPrefix(); p != "" && spec.Prefix != "" && spec.Prefix+"-" != p {
		b.problem("%s: kindTable prefix %s- differs from the schema's enforced prefix %s", s.Path, spec.Prefix, p)
	}
}

// shapeWhere is the document and YAML path of a shape for a reader.
// TRLC-LINKS: REQ-EMG-292
func shapeWhere(s Shape) string {
	_, yamlPath, _ := strings.Cut(s.Path, ":")
	return s.Document + ": " + yamlPath
}

// nodePrefix is the ID prefix a node shows: the schema's enforced prefix,
// else the conventional one of the table.
// TRLC-LINKS: REQ-EMG-292
func nodePrefix(s Shape, spec kindSpec) string {
	if p := s.EnforcedPrefix(); p != "" {
		return strings.TrimSuffix(p, "-")
	}
	return spec.Prefix
}

// addNode adds a node, reporting a family or picture the tables do not
// declare; a node without a picture is drawn in the overview only.
// TRLC-LINKS: REQ-EMG-292
func (b *builder) addNode(n *Node) {
	if n.Picture != "" && !hasPicture(n.Family, n.Picture) || familyTitle(n.Family) == n.Family {
		b.problem("%s: family %q has no picture %q", n.Key, n.Family, n.Picture)
	}
	b.m.Nodes = append(b.m.Nodes, n)
	b.m.byKey[n.Key] = n
}

// hasPicture reports whether a family declares the picture.
// TRLC-LINKS: REQ-EMG-292
func hasPicture(family, picture string) bool {
	return slices.ContainsFunc(families, func(f Family) bool {
		return f.ID == family && slices.ContainsFunc(f.Pictures, func(p Picture) bool { return p.ID == picture })
	})
}

// addDocumentNodes adds one node per model document the manifest lists
// (documents.catalog, documents.requirements, ...), contained in the
// manifest, and the edge from each document to the kinds at its top.
// TRLC-LINKS: REQ-EMG-292
func (b *builder) addDocumentNodes() {
	docs := b.byPath["engmod.yml:documents"]
	b.addNode(&Node{Key: manifestKey, Family: "composition", Picture: "composition", Label: "Manifest", Where: "engmod.yml"})
	b.addNode(&Node{Key: workspaceKey, Family: "composition", Picture: "composition", Label: "Workspace file", Where: "engmod.work.yml"})
	for _, name := range docs.Fields {
		key := docKey(name)
		b.addNode(&Node{Key: key, Family: "documents", Label: humanize(name) + " document", Where: "engmod.yml: documents." + name})
		b.m.Edges = append(b.m.Edges, Edge{From: manifestKey, To: key, Label: "documents." + name, Style: StyleContains})
	}
	for _, s := range b.shapes {
		if e, ok := b.documentContainment(s); ok {
			b.m.Edges = append(b.m.Edges, e)
		}
	}
}

// documentContainment is the edge from a model document to a kind at its
// top (no enclosing node); ok is false for any other shape.
// TRLC-LINKS: REQ-EMG-292
func (b *builder) documentContainment(s Shape) (Edge, bool) {
	from := documentKey(s.Document)
	if !b.atDocumentTop(s) || !b.knownEnd(from) {
		return Edge{}, false
	}
	_, yamlPath, _ := strings.Cut(s.Path, ":")
	return Edge{From: from, To: s.Path, Label: yamlPath, Style: StyleContains}, true
}

// atDocumentTop reports whether a shape is a kind with no node enclosing
// it.
// TRLC-LINKS: REQ-EMG-292
func (b *builder) atDocumentTop(s Shape) bool {
	spec, _ := classify(s.Path)
	if spec.Role != RoleNode || spec.Same != "" {
		return false
	}
	parent, ok := b.nodeOf(s.Parent)
	return !ok || s.Parent == "" || parent == s.Path
}

// fileKeys are the node keys of the files that are no model document.
var fileKeys = map[string]string{"engmod.yml": manifestKey, "engmod.work.yml": workspaceKey}

// documentKey is the node key of a model document or file.
// TRLC-LINKS: REQ-EMG-292
func documentKey(document string) string {
	if key, ok := fileKeys[document]; ok {
		return key
	}
	return docKey(document)
}

// addDerivedNodes adds the derived kinds and one node per requirement kind.
// TRLC-LINKS: REQ-EMG-292
func (b *builder) addDerivedNodes() {
	for _, d := range derivedKinds {
		b.addNode(&Node{Key: d.Key, Family: d.Family, Picture: d.Picture, Label: d.Label, Where: d.Where, Derived: true})
	}
	for _, kind := range model.RequirementKinds {
		spec := requirementKinds[kind]
		b.addNode(&Node{Key: requirementKindKey(kind), Family: "behavior", Picture: "formal", Label: "kind: " + kind,
			Where: "requirements: requirements[].kind", Derived: true, Note: spec.Note})
		b.m.Edges = append(b.m.Edges, Edge{From: kREQ, To: requirementKindKey(kind), Label: "kind", Style: StyleDerived})
	}
}

// nodeOf returns the node a shape path belongs to: the shape itself, the
// node it is the same kind as, or the nearest node that encloses a detail.
// TRLC-LINKS: REQ-EMG-292
func (b *builder) nodeOf(path string) (string, bool) {
	for path != "" {
		spec, _ := classify(path)
		switch {
		case spec.Role == RoleNode && spec.Same != "":
			return spec.Same, true
		case spec.Role == RoleNode:
			return path, true
		case spec.Role == RoleContainer:
			return "", false
		}
		path = b.byPath[path].Parent
	}
	return "", false
}

// addContainment adds an edge from each node to the nodes nested in it.
// TRLC-LINKS: REQ-EMG-292
func (b *builder) addContainment() {
	for _, s := range b.shapes {
		if e, ok := b.containment(s); ok {
			b.m.Edges = append(b.m.Edges, e)
		}
	}
}

// containment is the edge from the node that encloses a node shape to it;
// ok is false for a shape that is no node, or that no other node encloses.
// TRLC-LINKS: REQ-EMG-292
func (b *builder) containment(s Shape) (Edge, bool) {
	spec, _ := classify(s.Path)
	if spec.Role != RoleNode || s.Parent == "" {
		return Edge{}, false
	}
	child, _ := b.nodeOf(s.Path)
	parent, ok := b.nodeOf(s.Parent)
	if !ok || parent == child {
		return Edge{}, false
	}
	label := s.Field
	if s.List {
		label += "[]"
	}
	return Edge{From: parent, To: child, Label: label, Style: StyleContains}, true
}

// addReferences adds an edge per target of each reference field.
// TRLC-LINKS: REQ-EMG-292
func (b *builder) addReferences() {
	for _, r := range refTable {
		b.addReference(r)
	}
}

// addReference adds the edges of one reference field, reporting a field the
// schema lacks and a target that is no kind.
// TRLC-LINKS: REQ-EMG-292
func (b *builder) addReference(r refSpec) {
	owner, field, ok := b.fieldOwner(r.Field)
	if !ok {
		b.problem("reference %s names no field of a schema shape", r.Field)
		return
	}
	for _, to := range r.To {
		if !b.knownEnd(to) {
			b.problem("reference %s names unknown kind %s", r.Field, to)
		}
		b.m.Edges = append(b.m.Edges, Edge{From: owner, To: to, Label: field, Style: refStyle(r.Check), Field: r.Field})
	}
}

// knownEnd reports whether an edge end is a node or a pseudo target.
// TRLC-LINKS: REQ-EMG-292
func (b *builder) knownEnd(key string) bool {
	_, ok := b.m.byKey[key]
	return ok || key == AnyElement || key == AnyTerm
}

// fieldOwner splits a reference field path into the node that holds it and
// the field path within that node (deadline.clock, branches.next).
// TRLC-LINKS: REQ-EMG-292
func (b *builder) fieldOwner(field string) (string, string, bool) {
	cut := strings.LastIndex(field, ".")
	if cut < 0 {
		return "", "", false
	}
	shapePath, name := field[:cut], field[cut+1:]
	s, ok := b.byPath[shapePath]
	if !ok || !contains(s.Fields, name) {
		return "", "", false
	}
	owner, ok := b.nodeOf(shapePath)
	if !ok {
		return "", "", false
	}
	inner := strings.TrimPrefix(strings.TrimPrefix(field, owner), ".")
	return owner, strings.ReplaceAll(inner, "[]", ""), true
}

// refStyle maps a check to its edge style.
// TRLC-LINKS: REQ-EMG-292
func refStyle(c Check) EdgeStyle {
	switch c {
	case Convention:
		return StyleConvention
	case Composed:
		return StyleComposed
	}
	return StyleChecked
}

// addDerivedEdges adds the derived links, the requirement kind links and the
// same-ID links.
// TRLC-LINKS: REQ-EMG-292
func (b *builder) addDerivedEdges() {
	edges := append([]derivedEdge{{kREQ, AnyTerm, "text names terms (EARS lint)"}}, derivedEdges...)
	for _, kind := range model.RequirementKinds {
		edges = append(edges, requirementKinds[kind].Edges...)
	}
	for _, e := range edges {
		b.addDerivedEdge(e, StyleDerived)
	}
	for _, e := range sameIDLinks {
		b.addDerivedEdge(e, StyleSameID)
	}
}

// addDerivedEdge adds one derived edge, reporting an end that is no node.
// TRLC-LINKS: REQ-EMG-292
func (b *builder) addDerivedEdge(e derivedEdge, style EdgeStyle) {
	for _, end := range []string{e.From, e.To} {
		if !b.knownEnd(end) {
			b.problem("derived edge %s -> %s names unknown kind %s", e.From, e.To, end)
		}
	}
	b.m.Edges = append(b.m.Edges, Edge{From: e.From, To: e.To, Label: e.Label, Style: style})
}

// checkTables reports table entries that name no schema shape, aliases of
// different shapes and requirement kinds the tables do not describe.
// TRLC-LINKS: REQ-EMG-292
func (b *builder) checkTables() {
	for path, spec := range kindTable {
		b.checkKindEntry(path, spec)
	}
	for _, kind := range model.RequirementKinds {
		if _, ok := requirementKinds[kind]; !ok {
			b.problem("requirement kind %s has no entry in requirementKinds (internal/datamodel/derived.go)", kind)
		}
	}
}

// checkKindEntry reports a kindTable entry that names no schema shape, or
// that is the same kind as a shape with other fields.
// TRLC-LINKS: REQ-EMG-292
func (b *builder) checkKindEntry(path string, spec kindSpec) {
	s, ok := b.byPath[path]
	switch {
	case !ok:
		b.problem("kindTable entry %s names no shape of the schema; remove it", path)
	case spec.Same != "" && !sameFields(s, b.byPath[spec.Same]):
		b.problem("kindTable entry %s is the same kind as %s, but their fields differ", path, spec.Same)
	}
}

// sameFields reports whether two shapes declare the same fields.
// TRLC-LINKS: REQ-EMG-292
func sameFields(a, b Shape) bool {
	return strings.Join(a.Fields, ",") == strings.Join(b.Fields, ",")
}

// contains reports whether list holds value.
// TRLC-LINKS: REQ-EMG-292
func contains(list []string, value string) bool {
	return slices.Contains(list, value)
}
