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

// Blocks renders the category overview and one block per picture of every
// family, in README order. A picture without kinds renders an empty block.
// TRLC-LINKS: REQ-EMG-292
func (m Model) Blocks() []Block {
	var blocks []Block
	for _, v := range m.views() {
		blocks = append(blocks, Block{Name: v.name, Content: fence(v.render()) + v.note})
	}
	return blocks
}

// view is one generated diagram: its block name, the diagram (nil for a
// picture without kinds), the family subgraphs it groups nodes in and a
// note written under it.
type view struct {
	name   string
	d      *diagram
	groups []Family
	note   string
}

// render writes the diagram of a view, "" when it has none.
// TRLC-LINKS: REQ-EMG-292
func (v view) render() string {
	if v.d == nil {
		return ""
	}
	return v.d.render("flowchart LR", v.groups)
}

// views builds the category overview and the picture diagrams, in README
// order.
// TRLC-LINKS: REQ-EMG-292
func (m Model) views() []view {
	note := fmt.Sprintf("\nEach box is a family of record kinds. See the full data model, all %d kinds and %d links between them: [%s](%s).\n",
		len(m.Nodes), len(m.linkPairs()), FullFile, FullFile)
	out := []view{{name: "overview", d: m.categoryDiagram(), note: note}}
	for _, f := range m.Families {
		for _, p := range f.Pictures {
			out = append(out, view{name: f.ID + "/" + p.ID, d: m.picture(f, p)})
		}
	}
	return out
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
	// nodeClass, when set, is the style class of every node (the families
	// of the category overview).
	nodeClass string
	// compact draws a node with its name and ID prefix only (the full and the category diagram).
	compact bool
	// selfLinks are the labels of the links of a kind to itself in a
	// compact diagram.
	selfLinks map[string][]string
}

// edgeKey is the ends and style of a drawn edge; parallel edges share one.
type edgeKey struct {
	from, to string
	style    EdgeStyle
}

// newDiagram starts a diagram whose local nodes are the given keys.
// TRLC-LINKS: REQ-EMG-292
func newDiagram(m Model, family string, local []string) *diagram {
	d := &diagram{m: m, family: family, local: map[string]bool{}, seen: map[string]bool{}, edges: map[edgeKey][]string{},
		present: map[string]bool{}, selfLinks: map[string][]string{}}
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

// addEdge adds an edge and its ends; a parallel edge joins its label. In a
// compact diagram (the full diagram, drawn in subgraphs) a link of a kind to
// itself is a line of the kind's label, because Mermaid cannot lay out a
// self-loop inside a subgraph.
// TRLC-LINKS: REQ-EMG-292
func (d *diagram) addEdge(e Edge) {
	d.addNode(e.From)
	d.addNode(e.To)
	if d.compact && e.From == e.To {
		d.selfLinks[e.From] = appendNew(d.selfLinks[e.From], e.Label)
		return
	}
	k := edgeKey{e.From, e.To, e.Style}
	if _, ok := d.edges[k]; !ok {
		d.order = append(d.order, k)
	}
	d.edges[k] = appendNew(d.edges[k], e.Label)
}

// picture builds the diagram of one picture of a family, or nil when the
// picture has no kinds.
// TRLC-LINKS: REQ-EMG-292
func (m Model) picture(f Family, p Picture) *diagram {
	local := m.keysWhere(func(n *Node) bool { return n.Family == f.ID && n.Picture == p.ID })
	if len(local) == 0 {
		return nil
	}
	d := newDiagram(m, f.ID, local)
	d.addEdgesWhere(func(e Edge) bool { return d.drawsInPicture(e, p) })
	return d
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
	if d.held(e, p) {
		return true
	}
	if d.hiddenEnd(e.From) || d.hiddenEnd(e.To) {
		return false
	}
	return d.drawsLocal(e, p) && !p.skips(e) || p.names(e)
}

// skips reports whether a picture leaves out a reference by its field.
// TRLC-LINKS: REQ-EMG-292
func (p Picture) skips(e Edge) bool {
	return e.Field != "" && contains(p.Skip, e.Label)
}

// hiddenEnd reports whether a picture never draws a node as an edge end:
// a requirement kind of another family or a node drawn in the full diagram only.
// TRLC-LINKS: REQ-EMG-292
func (d *diagram) hiddenEnd(key string) bool {
	return d.foreignKind(key) || d.overviewOnly(key)
}

// drawsLocal reports whether an edge leaves a kind of the picture, or
// enters one as a containment or in a picture of incoming links.
// TRLC-LINKS: REQ-EMG-292
func (d *diagram) drawsLocal(e Edge, p Picture) bool {
	if d.local[e.From] {
		return true
	}
	return d.local[e.To] && (p.Incoming || e.Style == StyleContains)
}

// held reports whether the edge is the containment of a kind of the picture
// in one of its holder documents.
// TRLC-LINKS: REQ-EMG-292
func (d *diagram) held(e Edge, p Picture) bool {
	return e.Style == StyleContains && d.local[e.To] && contains(p.Holders, e.From)
}

// names reports whether a picture's Also list names an edge, by reference
// field path or by from->to.
// TRLC-LINKS: REQ-EMG-292
func (p Picture) names(e Edge) bool {
	return contains(p.Also, e.Field) || contains(p.Also, e.From+"->"+e.To)
}

// overviewOnly reports whether a key is a node no picture holds (a model
// document): pictures leave it and its links out.
// TRLC-LINKS: REQ-EMG-292
func (d *diagram) overviewOnly(key string) bool {
	n, ok := d.m.byKey[key]
	return ok && n.Picture == ""
}

// foreignKind reports whether a key is a requirement kind of another picture.
// TRLC-LINKS: REQ-EMG-292
func (d *diagram) foreignKind(key string) bool {
	return strings.HasPrefix(key, "kind:") && !d.local[key]
}

// full builds the complete diagram of docs/data-model-full.md: every kind, in family subgraphs,
// and every link between two kinds (a reference, a containment, a derived
// or same-ID link); only the links to the any-element targets are left out.
// TRLC-LINKS: REQ-EMG-292
func (m Model) full() *diagram {
	d := newDiagram(m, "", m.keysWhere(func(*Node) bool { return true }))
	d.compact = true
	d.addEdgesWhere(m.betweenKinds)
	return d
}

// betweenKinds reports whether both ends of an edge are kinds.
// TRLC-LINKS: REQ-EMG-292
func (m Model) betweenKinds(e Edge) bool {
	return m.familyOf(e.From) != "" && m.familyOf(e.To) != ""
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
		fmt.Fprintf(b, "  subgraph %s[\"%s\"]\n", "F_"+mermaidID(f.ID), wrap(f.Title))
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

// classStyles are the node styles: kinds of another family, derived records,
// the any-element targets and the families of the category overview (amber
// with dark text, so it reads alike in light and dark mode and differs from
// every kind box).
var classStyles = map[string]string{
	"family":  "fill:#fff4d6,stroke:#9a6700,stroke-width:2px,color:#1a1a1a",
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
	case d.nodeClass != "":
		return d.nodeClass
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
	parts := []string{"<b>" + wrap(n.Label) + "</b>"}
	for _, line := range []string{d.idLine(n), d.selfLine(n), d.enumLine(n)} {
		if line != "" {
			parts = append(parts, wrap(line))
		}
	}
	if d.showsFamily(n) {
		parts = append(parts, "<i>"+wrap(familyTitle(n.Family))+"</i>")
	}
	return strings.Join(parts, "<br/>")
}

// idLine is the list name and ID prefix of a node: the prefix alone in a
// compact diagram.
// TRLC-LINKS: REQ-EMG-292
func (d *diagram) idLine(n *Node) string {
	if d.compact {
		return n.PrefixText()
	}
	return n.detailLine()
}

// selfLine names the links of a kind to itself, or is "".
// TRLC-LINKS: REQ-EMG-292
func (d *diagram) selfLine(n *Node) string {
	self := d.selfLinks[n.Key]
	if len(self) == 0 {
		return ""
	}
	return "↻ " + strings.Join(self, ", ")
}

// enumLine lists the allowed values of the enum field of a kind of the
// family picture, or is "".
// TRLC-LINKS: REQ-EMG-292
func (d *diagram) enumLine(n *Node) string {
	if len(n.Enum) == 0 || !d.local[n.Key] || d.family == "" {
		return ""
	}
	return n.EnumField + ": " + strings.Join(n.Enum, ", ")
}

// showsFamily reports whether a node of another family carries the title
// of its family; a model document does not.
// TRLC-LINKS: REQ-EMG-292
func (d *diagram) showsFamily(n *Node) bool {
	if d.family == "" || n.Family == d.family {
		return false
	}
	return !d.overviewOnly(n.Key)
}

// WrapWidth is the most characters a line of a generated label holds;
// longer text is broken at spaces (or after a comma or dot) so that GitHub's
// Mermaid never clips a label.
const WrapWidth = 28

// wrap breaks text into lines of at most WrapWidth characters joined by
// <br/>, breaking at a space, else after a comma, dot, slash or hyphen, else
// hard.
// TRLC-LINKS: REQ-EMG-292
func wrap(text string) string {
	var lines []string
	for _, word := range strings.Fields(text) {
		lines = appendWord(lines, word)
	}
	return strings.Join(lines, "<br/>")
}

// appendWord adds a word to wrapped lines: to the last line when it fits,
// else on new lines, split where it is longer than a line.
// TRLC-LINKS: REQ-EMG-292
func appendWord(lines []string, word string) []string {
	if n := len(lines); n > 0 && runeLen(lines[n-1])+1+runeLen(word) <= WrapWidth {
		lines[n-1] += " " + word
		return lines
	}
	for runeLen(word) > WrapWidth {
		cut := splitPoint(word)
		lines = append(lines, string([]rune(word)[:cut]))
		word = string([]rune(word)[cut:])
	}
	return append(lines, word)
}

// splitPoint is where a word longer than a line is cut: after the last
// comma, dot, slash, hyphen or underscore within the width, else at it.
// TRLC-LINKS: REQ-EMG-292
func splitPoint(word string) int {
	r := []rune(word)[:WrapWidth]
	if i := strings.LastIndexAny(string(r), ",./-_"); i > 0 {
		return len([]rune(string(r)[:i+1]))
	}
	return WrapWidth
}

// runeLen is the number of characters of a string.
// TRLC-LINKS: REQ-EMG-292
func runeLen(s string) int { return len([]rune(s)) }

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
	return fmt.Sprintf(`%s %s|"%s"| %s`, mermaidID(k.from), arrow, wrap(label), mermaidID(k.to))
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

// components returns the connected components of the diagram, as node keys,
// treating every edge as undirected; the largest comes first.
// TRLC-LINKS: REQ-EMG-292
func (d *diagram) components() [][]string {
	adj := map[string][]string{}
	for _, k := range d.order {
		adj[k.from] = append(adj[k.from], k.to)
		adj[k.to] = append(adj[k.to], k.from)
	}
	seen := map[string]bool{}
	var out [][]string
	for _, start := range d.nodes {
		if !seen[start] {
			out = append(out, reach(start, adj, seen))
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return len(out[i]) > len(out[j]) })
	return out
}

// reach lists the nodes reachable from start, marking them seen.
// TRLC-LINKS: REQ-EMG-292
func reach(start string, adj map[string][]string, seen map[string]bool) []string {
	seen[start] = true
	queue := []string{start}
	for i := 0; i < len(queue); i++ {
		queue = visit(queue, adj[queue[i]], seen)
	}
	return queue
}

// visit appends the nodes not seen yet to the queue, marking them seen.
// TRLC-LINKS: REQ-EMG-292
func visit(queue, next []string, seen map[string]bool) []string {
	for _, key := range next {
		if !seen[key] {
			seen[key] = true
			queue = append(queue, key)
		}
	}
	return queue
}

// appendNew appends a value that the list does not hold yet.
// TRLC-LINKS: REQ-EMG-292
func appendNew(list []string, value string) []string {
	if contains(list, value) {
		return list
	}
	return append(list, value)
}

// linkPairs is every ordered pair of kinds the model links, by any edge.
// TRLC-LINKS: REQ-EMG-292
func (m Model) linkPairs() map[[2]string]bool {
	pairs := map[[2]string]bool{}
	for _, e := range m.Edges {
		if m.betweenKinds(e) {
			pairs[[2]string{e.From, e.To}] = true
		}
	}
	return pairs
}
