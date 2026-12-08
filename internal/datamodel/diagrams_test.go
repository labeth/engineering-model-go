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
	for _, v := range m.views() {
		if v.d == nil {
			continue
		}
		if comps := v.d.components(); len(comps) != 1 {
			t.Errorf("diagram %s has %d connected components, want 1; apart from the largest: %v", v.name, len(comps), comps[1:])
		}
	}
}

// The overview draws every link the schema states between two kinds: each
// reference field target, each containment and each derived or same-ID
// link is an edge of the overview.
// TRLC-LINKS: REQ-EMG-292
func TestOverviewHasEveryLink(t *testing.T) {
	m, err := Build()
	if err != nil {
		t.Fatal(err)
	}
	o := m.overview()
	drawn := drawnPairs(o)
	want := m.linkPairs()
	for pair := range want {
		if !drawn[pair] {
			t.Errorf("overview lacks the link %s -> %s", pair[0], pair[1])
		}
	}
	if len(drawn) != len(want) {
		t.Errorf("overview draws %d node pairs, the schema links %d", len(drawn), len(want))
	}
	for _, key := range missingKinds(m, o) {
		t.Errorf("overview lacks the kind %s", key)
	}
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
	for _, b := range m.Blocks() {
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
