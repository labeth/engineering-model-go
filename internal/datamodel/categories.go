// ENGMODEL-OWNER-UNIT: FU-ASCIIDOC-GENERATOR
package datamodel

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// mainLinkCount is how many link names an edge of the category diagram
// names before it counts the rest.
const mainLinkCount = 3

// categoryKey is the node key of a family in the category diagram.
// TRLC-LINKS: REQ-EMG-292
func categoryKey(family string) string { return "family:" + family }

// categoryPair is the ordered pair of families an edge joins; ok is false
// for an edge inside one family or to a pseudo target.
// TRLC-LINKS: REQ-EMG-292
func (m Model) categoryPair(e Edge) ([2]string, bool) {
	if !m.betweenKinds(e) {
		return [2]string{}, false
	}
	from, to := m.familyOf(e.From), m.familyOf(e.To)
	return [2]string{from, to}, from != to
}

// categoryLinkName is the name a link carries in the category diagram; a
// containment is named "contains" rather than by its YAML path.
// TRLC-LINKS: REQ-EMG-292
func categoryLinkName(e Edge) string {
	if e.Style == StyleContains {
		return "contains"
	}
	return e.Label
}

// categoryLinks returns the family pairs the model links, in edge order,
// with the number of links of each name between them.
// TRLC-LINKS: REQ-EMG-292
func (m Model) categoryLinks() ([][2]string, map[[2]string]map[string]int) {
	var order [][2]string
	names := map[[2]string]map[string]int{}
	for _, e := range m.Edges {
		pair, ok := m.categoryPair(e)
		if !ok {
			continue
		}
		if names[pair] == nil {
			names[pair] = map[string]int{}
			order = append(order, pair)
		}
		names[pair][categoryLinkName(e)]++
	}
	return order, names
}

// categories is the data model drawn as one node per family that has
// kinds: an edge joins two families when a kind of one links to a kind of
// the other, labelled with its most common link names.
// TRLC-LINKS: REQ-EMG-292
func (m Model) categories() Model {
	c := Model{Families: m.Families, byKey: map[string]*Node{}}
	for _, f := range m.Families {
		if m.hasKinds(f.ID) {
			n := &Node{Key: categoryKey(f.ID), Family: f.ID, Label: f.Title}
			c.Nodes = append(c.Nodes, n)
			c.byKey[n.Key] = n
		}
	}
	order, names := m.categoryLinks()
	for _, pair := range order {
		c.Edges = append(c.Edges, Edge{From: categoryKey(pair[0]), To: categoryKey(pair[1]), Label: mainLinks(names[pair]), Style: StyleChecked})
	}
	return c
}

// hasKinds reports whether a family has at least one kind.
// TRLC-LINKS: REQ-EMG-292
func (m Model) hasKinds(family string) bool {
	return slices.ContainsFunc(m.Nodes, func(n *Node) bool { return n.Family == family })
}

// mainLinks names the most common links, most frequent first, and counts
// the others.
// TRLC-LINKS: REQ-EMG-292
func mainLinks(counts map[string]int) string {
	names := slices.Sorted(maps.Keys(counts))
	slices.SortStableFunc(names, func(a, b string) int { return counts[b] - counts[a] })
	if len(names) <= mainLinkCount {
		return strings.Join(names, ", ")
	}
	return strings.Join(names[:mainLinkCount], ", ") + fmt.Sprintf(" +%d more", len(names)-mainLinkCount)
}

// categoryDiagram draws the category model: one box per family.
// TRLC-LINKS: REQ-EMG-292
func (m Model) categoryDiagram() *diagram {
	c := m.categories()
	d := newDiagram(c, "", c.keysWhere(func(*Node) bool { return true }))
	d.compact = true
	d.nodeClass = "family"
	d.addEdgesWhere(func(Edge) bool { return true })
	return d
}
