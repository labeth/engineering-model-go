// ENGMODEL-OWNER-UNIT: FU-ASCIIDOC-GENERATOR
package datamodel

import (
	"fmt"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// Block is one generated README block: a name and its Markdown.
type Block struct {
	Name    string
	Content string
}

// Blocks renders the overview and one block per picture of every family, in
// README order. A picture without kinds renders an empty block.
// TRLC-LINKS: REQ-EMG-292
func (m Model) Blocks() []Block {
	blocks := []Block{{Name: "overview", Content: fence(m.overview())}}
	for _, f := range m.Families {
		for _, p := range f.Pictures {
			blocks = append(blocks, Block{Name: f.ID + "/" + p.ID, Content: fence(m.picture(f, p))})
		}
	}
	return blocks
}

// fence wraps a Mermaid diagram in a Markdown code fence; no diagram gives
// no fence.
// TRLC-LINKS: REQ-EMG-292
func fence(body string) string {
	if body == "" {
		return ""
	}
	return "```mermaid\n" + body + "```\n"
}

// diagram collects the nodes and edges of one Mermaid flowchart.
type diagram struct {
	m       Model
	local   map[string]bool
	nodes   []string
	seen    map[string]bool
	edges   map[edgeKey][]string
	order   []edgeKey
	family  string
	present map[string]bool
}

// edgeKey is the ends and style of a drawn edge; parallel edges share one.
type edgeKey struct {
	from, to string
	style    EdgeStyle
}

// newDiagram starts a diagram whose local nodes are the given keys.
// TRLC-LINKS: REQ-EMG-292
func newDiagram(m Model, family string, local []string) *diagram {
	d := &diagram{m: m, family: family, local: map[string]bool{}, seen: map[string]bool{}, edges: map[edgeKey][]string{}, present: map[string]bool{}}
	for _, k := range local {
		d.local[k] = true
		d.addNode(k)
	}
	return d
}

// addNode adds a node to the diagram once.
// TRLC-LINKS: REQ-EMG-292
func (d *diagram) addNode(key string) {
	if !d.seen[key] {
		d.seen[key] = true
		d.nodes = append(d.nodes, key)
	}
}

// addEdge adds an edge and its ends; a parallel edge joins its label.
// TRLC-LINKS: REQ-EMG-292
func (d *diagram) addEdge(e Edge) {
	d.addNode(e.From)
	d.addNode(e.To)
	k := edgeKey{e.From, e.To, e.Style}
	if _, ok := d.edges[k]; !ok {
		d.order = append(d.order, k)
	}
	if !contains(d.edges[k], e.Label) {
		d.edges[k] = append(d.edges[k], e.Label)
	}
}

// picture renders the diagram of one picture of a family, or "" when the
// picture has no kinds.
// TRLC-LINKS: REQ-EMG-292
func (m Model) picture(f Family, p Picture) string {
	local := m.keysWhere(func(n *Node) bool { return n.Family == f.ID && n.Picture == p.ID })
	if len(local) == 0 {
		return ""
	}
	d := newDiagram(m, f.ID, local)
	d.addEdgesWhere(func(e Edge) bool { return d.drawsInPicture(e, p) })
	return d.render("flowchart LR", nil)
}

// keysWhere lists the keys of the nodes a predicate selects, in node order.
// TRLC-LINKS: REQ-EMG-292
func (m Model) keysWhere(keep func(*Node) bool) []string {
	var keys []string
	for _, n := range m.Nodes {
		if keep(n) {
			keys = append(keys, n.Key)
		}
	}
	return keys
}

// addEdgesWhere adds the edges of the model a predicate selects.
// TRLC-LINKS: REQ-EMG-292
func (d *diagram) addEdgesWhere(keep func(Edge) bool) {
	for _, e := range d.m.Edges {
		if keep(e) {
			d.addEdge(e)
		}
	}
}

// drawsInPicture reports whether a picture draws an edge: an edge from one
// of its kinds, a containment into one, any edge into one with Incoming, and
// the edges Also names. The links of a requirement kind are drawn only in
// the picture that holds the kinds.
// TRLC-LINKS: REQ-EMG-292
func (d *diagram) drawsInPicture(e Edge, p Picture) bool {
	switch {
	case d.foreignKind(e.From) || d.foreignKind(e.To):
		return false
	case d.local[e.From]:
		return true
	case d.local[e.To] && (p.Incoming || e.Style == StyleContains):
		return true
	}
	return contains(p.Also, e.Field) || contains(p.Also, e.From+"->"+e.To)
}

// foreignKind reports whether a key is a requirement kind of another picture.
// TRLC-LINKS: REQ-EMG-292
func (d *diagram) foreignKind(key string) bool {
	return strings.HasPrefix(key, "kind:") && !d.local[key]
}

// overview renders the families as subgraphs with the headline kinds and the
// key edges that cross families, with their ends.
// TRLC-LINKS: REQ-EMG-292
func (m Model) overview() string {
	d := newDiagram(m, "", m.keysWhere(func(n *Node) bool { return n.Headline }))
	d.addEdgesWhere(m.crossFamilyKey)
	for _, k := range d.nodes {
		d.local[k] = true
	}
	return d.render("flowchart LR", m.Families)
}

// crossFamilyKey reports whether the overview draws an edge: a key edge
// between kinds of two families.
// TRLC-LINKS: REQ-EMG-292
func (m Model) crossFamilyKey(e Edge) bool {
	if !e.Key {
		return false
	}
	return m.familyOf(e.From) != m.familyOf(e.To) && m.familyOf(e.To) != ""
}

// familyOf is the family of a node, "" for a pseudo target.
// TRLC-LINKS: REQ-EMG-292
func (m Model) familyOf(key string) string {
	if n, ok := m.byKey[key]; ok {
		return n.Family
	}
	return ""
}

// render writes the flowchart: nodes (in family subgraphs when groups is
// set), edges, and the class definitions.
// TRLC-LINKS: REQ-EMG-292
func (d *diagram) render(header string, groups []Family) string {
	var b strings.Builder
	b.WriteString(header + "\n")
	if groups == nil {
		for _, k := range d.nodes {
			b.WriteString("  " + d.nodeDecl(k) + "\n")
		}
	} else {
		d.renderGroups(&b, groups)
	}
	for _, k := range d.order {
		b.WriteString("  " + d.edgeDecl(k) + "\n")
	}
	d.renderClasses(&b)
	return b.String()
}

// renderGroups writes one subgraph per family that has nodes in the diagram.
// TRLC-LINKS: REQ-EMG-292
func (d *diagram) renderGroups(b *strings.Builder, groups []Family) {
	for _, f := range groups {
		keys := slices.DeleteFunc(slices.Clone(d.nodes), func(k string) bool { return d.m.familyOf(k) != f.ID })
		if len(keys) == 0 {
			continue
		}
		fmt.Fprintf(b, "  subgraph %s[\"%s\"]\n", "F_"+mermaidID(f.ID), f.Title)
		for _, k := range keys {
			b.WriteString("    " + d.nodeDecl(k) + "\n")
		}
		b.WriteString("  end\n")
	}
}

// renderClasses writes the class definitions and assignments the diagram uses.
// TRLC-LINKS: REQ-EMG-292
func (d *diagram) renderClasses(b *strings.Builder) {
	classes := map[string][]string{}
	for _, k := range d.nodes {
		if c := d.class(k); c != "" {
			classes[c] = append(classes[c], mermaidID(k))
		}
	}
	names := make([]string, 0, len(classes))
	for c := range classes {
		names = append(names, c)
	}
	sort.Strings(names)
	for _, c := range names {
		fmt.Fprintf(b, "  classDef %s %s\n", c, classStyles[c])
		fmt.Fprintf(b, "  class %s %s\n", strings.Join(classes[c], ","), c)
	}
}

// classStyles are the node styles: kinds of another family, derived records
// and the any-element targets.
var classStyles = map[string]string{
	"other":   "fill:#eeeeee,stroke:#888888,color:#222222",
	"derived": "fill:#e3eefb,stroke:#3d6fb0,color:#111111",
	"any":     "fill:#ffffff,stroke:#888888,color:#444444",
}

// class is the style class of a node in this diagram.
// TRLC-LINKS: REQ-EMG-292
func (d *diagram) class(key string) string {
	n, ok := d.m.byKey[key]
	switch {
	case !ok:
		return "any"
	case !d.local[key]:
		return "other"
	case n.Derived:
		return "derived"
	}
	return ""
}

// nodeDecl declares one node with its shape and label.
// TRLC-LINKS: REQ-EMG-292
func (d *diagram) nodeDecl(key string) string {
	id := mermaidID(key)
	n, ok := d.m.byKey[key]
	if !ok {
		return id + `[["` + anyLabels[key] + `"]]`
	}
	label := d.nodeLabel(n)
	switch {
	case strings.HasPrefix(key, "kind:"):
		return id + `{{"` + label + `"}}`
	case n.Derived:
		return id + `(["` + label + `"])`
	}
	return id + `["` + label + `"]`
}

// anyLabels are the labels of the pseudo targets.
var anyLabels = map[string]string{AnyElement: "Any model element", AnyTerm: "Any catalog term"}

// nodeLabel is the label of a node: its name and, for a schema kind, its
// YAML list and ID prefix; a kind of another family names that family.
// TRLC-LINKS: REQ-EMG-292
func (d *diagram) nodeLabel(n *Node) string {
	parts := []string{"<b>" + n.Label + "</b>"}
	if line := n.detailLine(); line != "" {
		parts = append(parts, line)
	}
	if len(n.Enum) > 0 && d.local[n.Key] && d.family != "" {
		parts = append(parts, n.EnumField+": "+wrapValues(n.Enum, 4))
	}
	if d.family != "" && n.Family != d.family {
		parts = append(parts, "<i>"+familyTitle(n.Family)+"</i>")
	}
	return strings.Join(parts, "<br/>")
}

// detailLine is the second line of a node label: the YAML list and the ID
// prefix of a schema kind, the source of a derived one, the note of a
// requirement kind.
// TRLC-LINKS: REQ-EMG-292
func (n *Node) detailLine() string {
	switch {
	case strings.HasPrefix(n.Key, "kind:"):
		return n.Note
	case n.Derived:
		return n.Where
	}
	line := lastSegment(n.Key)
	if p := n.PrefixText(); p != "" {
		line += " · " + p
	}
	return line
}

// PrefixText is the ID prefix of a kind for a reader: SM-… (required) when
// the schema enforces it, REQ-… when it is a convention.
// TRLC-LINKS: REQ-EMG-292
func (n *Node) PrefixText() string {
	if n.Prefix == "" {
		return ""
	}
	var parts []string
	for _, p := range strings.Split(n.Prefix, ", ") {
		parts = append(parts, p+"-…")
	}
	text := strings.Join(parts, ", ")
	if n.Enforced {
		text += " (required)"
	}
	return text
}

// wrapValues joins values with commas, perRow values to a label line.
// TRLC-LINKS: REQ-EMG-292
func wrapValues(values []string, perRow int) string {
	var rows []string
	for i := 0; i < len(values); i += perRow {
		rows = append(rows, strings.Join(values[i:min(i+perRow, len(values))], ", "))
	}
	return strings.Join(rows, ",<br/>")
}

// lastSegment is the YAML list or field of a schema key: states[] for
// behavior:behavior.machines[].states[].
// TRLC-LINKS: REQ-EMG-292
func lastSegment(key string) string {
	_, path, _ := strings.Cut(key, ":")
	return path[strings.LastIndex(path, ".")+1:]
}

// familyTitle is the title of a family.
// TRLC-LINKS: REQ-EMG-292
func familyTitle(id string) string {
	for _, f := range families {
		if f.ID == id {
			return f.Title
		}
	}
	return id
}

// edgeDecl writes one edge with its arrow and joined labels.
// TRLC-LINKS: REQ-EMG-292
func (d *diagram) edgeDecl(k edgeKey) string {
	label := strings.Join(d.edges[k], ", ")
	arrow := "-->"
	switch k.style {
	case StyleConvention:
		arrow, label = "-.->", label+" (not checked)"
	case StyleComposed:
		label += " (alias::ID)"
	case StyleContains:
		arrow = "--o"
	case StyleSameID:
		arrow = "-.-"
	}
	return fmt.Sprintf(`%s %s|"%s"| %s`, mermaidID(k.from), arrow, label, mermaidID(k.to))
}

var nonIdent = regexp.MustCompile(`[^A-Za-z0-9]+`)

// mermaidID is a Mermaid node ID for a key.
// TRLC-LINKS: REQ-EMG-292
func mermaidID(key string) string {
	switch key {
	case AnyElement:
		return "ANY_ELEMENT"
	case AnyTerm:
		return "ANY_TERM"
	}
	return strings.Trim(nonIdent.ReplaceAllString(key, "_"), "_")
}
