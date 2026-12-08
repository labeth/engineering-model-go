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
	drawn := map[[2]string]bool{}
	for _, k := range o.order {
		drawn[[2]string{k.from, k.to}] = true
	}
	for key := range o.selfLinks {
		drawn[[2]string{key, key}] = true
	}
	want := m.linkPairs()
	for pair := range want {
		if !drawn[pair] {
			t.Errorf("overview lacks the link %s -> %s", pair[0], pair[1])
		}
	}
	if len(drawn) != len(want) {
		t.Errorf("overview draws %d node pairs, the schema links %d", len(drawn), len(want))
	}
	for _, n := range m.Nodes {
		if !o.seen[n.Key] {
			t.Errorf("overview lacks the kind %s", n.Key)
		}
	}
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
	tags := regexp.MustCompile(`</?[bi]>`)
	for _, b := range m.Blocks() {
		for _, match := range labelLine.FindAllStringSubmatch(b.Content, -1) {
			for _, line := range strings.Split(tags.ReplaceAllString(match[1], ""), "<br/>") {
				if runeLen(line) > WrapWidth {
					t.Errorf("diagram %s: label line %q is %d characters, more than %d", b.Name, line, runeLen(line), WrapWidth)
				}
			}
		}
	}
}

// wrap keeps every line within the width and loses no character.
// TRLC-LINKS: REQ-EMG-292
func TestWrapKeepsLinesWithinTheWidth(t *testing.T) {
	text := "contains, calls, publishes, subscribes, reads, writes, streams, allocated_to engquint check, test-results/quint-formal.json"
	got := wrap(text)
	for _, line := range strings.Split(got, "<br/>") {
		if runeLen(line) > WrapWidth {
			t.Errorf("line %q is longer than %d", line, WrapWidth)
		}
	}
	if strings.ReplaceAll(strings.ReplaceAll(got, "<br/>", ""), " ", "") != strings.ReplaceAll(text, " ", "") {
		t.Errorf("wrap lost text: %q", got)
	}
}
