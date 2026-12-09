// ENGMODEL-OWNER-UNIT: FU-ASCIIDOC-GENERATOR
package datamodel

import (
	"regexp"
	"strings"
	"testing"
)

// Every generated diagram is one connected graph (its edges taken as
// undirected), so no box stands without a line and no cluster floats apart.
// TRLC-LINKS: REQ-EMG-292
func TestEveryDiagramIsOneConnectedGraph(t *testing.T) {
	m, err := Build()
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range append(m.views(), view{name: "full", d: m.full()}) {
		if v.d == nil {
			continue
		}
		if comps := v.d.components(); len(comps) != 1 {
			t.Errorf("diagram %s has %d connected components, want 1; apart from the largest: %v", v.name, len(comps), comps[1:])
		}
	}
}

// The full diagram draws every link the schema states between two kinds:
// each reference field target, each containment and each derived or
// same-ID link is an edge of it.
// TRLC-LINKS: REQ-EMG-292
func TestFullDiagramHasEveryLink(t *testing.T) {
	m, err := Build()
	if err != nil {
		t.Fatal(err)
	}
	o := m.full()
	drawn := drawnPairs(o)
	want := m.linkPairs()
	for _, pair := range missingPairs(want, drawn) {
		t.Errorf("full diagram lacks the link %s -> %s", pair[0], pair[1])
	}
	if len(drawn) != len(want) {
		t.Errorf("full diagram draws %d node pairs, the schema links %d", len(drawn), len(want))
	}
	for _, key := range missingKinds(m, o) {
		t.Errorf("full diagram lacks the kind %s", key)
	}
}

// The category overview of the README has one box per family with kinds
// and exactly the family pairs the schema links: a link from a kind of one
// family to a kind of another is an edge between the two families.
// TRLC-LINKS: REQ-EMG-292
func TestCategoryDiagramHasEveryFamilyLink(t *testing.T) {
	m, err := Build()
	if err != nil {
		t.Fatal(err)
	}
	want := familyPairs(m)
	drawn := drawnPairs(m.categoryDiagram())
	for _, pair := range missingPairs(want, drawn) {
		t.Errorf("category diagram lacks the link %s -> %s", pair[0], pair[1])
	}
	if len(drawn) != len(want) {
		t.Errorf("category diagram draws %d family pairs, the schema links %d", len(drawn), len(want))
	}
}

// familyPairs maps every kind pair the schema links to the pair of its
// families, a link inside one family left out.
func familyPairs(m Model) map[[2]string]bool {
	want := map[[2]string]bool{}
	for pair := range m.linkPairs() {
		if from, to := m.familyOf(pair[0]), m.familyOf(pair[1]); from != to {
			want[[2]string{categoryKey(from), categoryKey(to)}] = true
		}
	}
	return want
}

// missingPairs lists the wanted pairs a diagram does not draw.
func missingPairs(want, drawn map[[2]string]bool) [][2]string {
	var out [][2]string
	for pair := range want {
		if !drawn[pair] {
			out = append(out, pair)
		}
	}
	return out
}

// Every box of the category overview carries the family style, and no other
// diagram uses it, so a family never looks like a record kind.
// TRLC-LINKS: REQ-EMG-292
func TestOnlyTheOverviewDrawsFamilyBoxes(t *testing.T) {
	m, err := Build()
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range nodesWithout(m.categoryDiagram(), "family") {
		t.Errorf("overview node %s does not have the family class", key)
	}
	for _, b := range append(m.Blocks(), Block{Name: FullFile, Content: m.Full()}) {
		if uses := strings.Contains(b.Content, "classDef family "); uses != (b.Name == "overview") {
			t.Errorf("diagram %s: uses the family class = %v, want %v", b.Name, uses, b.Name == "overview")
		}
	}
}

// nodesWithout lists the nodes of a diagram whose style class is not the
// given one.
func nodesWithout(d *diagram, class string) []string {
	var out []string
	for _, key := range d.nodes {
		if d.class(key) != class {
			out = append(out, key)
		}
	}
	return out
}

// drawnPairs is every ordered node pair a diagram links, a self-link
// included.
func drawnPairs(d *diagram) map[[2]string]bool {
	drawn := map[[2]string]bool{}
	for _, k := range d.order {
		drawn[[2]string{k.from, k.to}] = true
	}
	for key := range d.selfLinks {
		drawn[[2]string{key, key}] = true
	}
	return drawn
}

// missingKinds lists the kinds of the model a diagram does not draw.
func missingKinds(m Model, d *diagram) []string {
	var out []string
	for _, n := range m.Nodes {
		if !d.seen[n.Key] {
			out = append(out, n.Key)
		}
	}
	return out
}

// labelLine matches the text of one line of a node or edge label.
var labelLine = regexp.MustCompile(`(?:\["|\(\["|\{\{"|\[\["|\|")([^"]*)"`)

// No line of a generated label is longer than WrapWidth characters, so
// GitHub's Mermaid never clips one.
// TRLC-LINKS: REQ-EMG-292
func TestNoLabelLineIsLongerThanTheWrapWidth(t *testing.T) {
	m, err := Build()
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range append(m.Blocks(), Block{Name: FullFile, Content: m.Full()}) {
		for _, line := range longLabelLines(b.Content) {
			t.Errorf("diagram %s: label line %q is %d characters, more than %d", b.Name, line, runeLen(line), WrapWidth)
		}
	}
}

// labelTags matches the bold and italic tags of a label.
var labelTags = regexp.MustCompile(`</?[bi]>`)

// longLabelLines lists the label lines of a diagram longer than WrapWidth.
func longLabelLines(content string) []string {
	var out []string
	for _, match := range labelLine.FindAllStringSubmatch(content, -1) {
		out = append(out, longLines(labelTags.ReplaceAllString(match[1], ""))...)
	}
	return out
}

// longLines lists the lines of a label longer than WrapWidth.
func longLines(label string) []string {
	var out []string
	for _, line := range strings.Split(label, "<br/>") {
		if runeLen(line) > WrapWidth {
			out = append(out, line)
		}
	}
	return out
}

// wrap keeps every line within the width and loses no character.
// TRLC-LINKS: REQ-EMG-292
func TestWrapKeepsLinesWithinTheWidth(t *testing.T) {
	text := "contains, calls, publishes, subscribes, reads, writes, streams, allocated_to engquint check, test-results/quint-formal.json"
	got := wrap(text)
	for _, line := range longLines(got) {
		t.Errorf("line %q is longer than %d", line, WrapWidth)
	}
	if strings.ReplaceAll(strings.ReplaceAll(got, "<br/>", ""), " ", "") != strings.ReplaceAll(text, " ", "") {
		t.Errorf("wrap lost text: %q", got)
	}
}
