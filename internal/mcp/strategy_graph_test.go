// ENGMODEL-OWNER-UNIT: FU-MCP-SERVER
package mcp

import (
	"path/filepath"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
)

// The records of the strategy documents are graph nodes of their kind and
// model entities; a trace link is an edge of its type, also to a dependency
// capability, and a reference of a record an edge named by its field.
// Mutation: not appending strategyEdges in graphEdges fails this test.
// TRLC-LINKS: REQ-EMG-298
func TestStrategyRecordsInGraphAndEntity(t *testing.T) {
	s := strategyServer(t)
	if nodes := s.graphNodes("trusted", 10); len(nodes) != 1 || nodes[0]["id"] != "GOAL-ATLAS-TRUSTED-EDGE" || nodes[0]["kind"] != "goal" {
		t.Fatalf("graph search: %+v", nodes)
	}
	for id, want := range map[string]string{"INI-ATLAS-EDGE-TRUST": "initiative", "CH-ATLAS-SIGNED-UPDATES": "strategic_choice", "LNK-ATLAS-001": "trace_link"} {
		s.assertHardwareLookup(t, id, want)
		s.assertHardwareListed(t, id, want)
	}
	have := edgeSet(s.graphEdges("INI-ATLAS-EDGE-TRUST", 100))
	for _, want := range []string{"delivers portfolio::CAP-ATLAS-PORTFOLIO", "ref OBJ-ATLAS-FIELD-UPDATES", "actions INI-ATLAS-EDGE-TRUST"} {
		if !have[want] {
			t.Errorf("edge %q missing from %v", want, have)
		}
	}
}

// strategyServer is a server on the strategy module of the atlas example.
func strategyServer(t *testing.T) *Server {
	t.Helper()
	b, err := model.LoadBundle(filepath.Join("..", "..", "examples", "atlas-industries", "repos", "company-strategy", "engmod.yml"))
	if err != nil {
		t.Fatal(err)
	}
	s := NewServer()
	s.bundle = &b
	return s
}

// edgeSet is the set of "type to" of the edges.
func edgeSet(edges []map[string]any) map[string]bool {
	have := map[string]bool{}
	for _, e := range edges {
		have[e["type"].(string)+" "+e["to"].(string)] = true
	}
	return have
}
