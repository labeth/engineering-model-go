// ENGMODEL-OWNER-UNIT: FU-MCP-SERVER
package mcp

// The records of the strategy documents (ADR-EMG-293) in graph.search and
// model.entity: every record is a node of its kind, every trace link an edge
// of its link type and every other reference an edge named by its field.

import (
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// strategyNodes are the records of the record documents whose ID, title or
// source reference (extRef as system:kind:ref) matches query; a record with
// a source reference returns it as extRef.
// TRLC-LINKS: REQ-EMG-299, REQ-EMG-307
// ENGMODEL-LINKS: FU-MCP-SERVER, DO-MCP-TOOL-RESULT
func strategyNodes(index model.StrategyIndex, query string) []map[string]any {
	out := []map[string]any{}
	for _, r := range index.Records {
		if !graphNodeMatches(query, r.ID, r.Title) && !extRefMatches(query, r.ExtRef) {
			continue
		}
		node := map[string]any{"kind": r.Kind, "id": r.ID, "name": r.Title}
		if r.ExtRef != "" {
			node["extRef"] = r.ExtRef
		}
		out = append(out, node)
	}
	return out
}

// extRefMatches reports whether a source reference contains the query.
// TRLC-LINKS: REQ-EMG-307
func extRefMatches(query, extRef string) bool {
	return extRef != "" && query != "" && strings.Contains(strings.ToLower(extRef), strings.ToLower(query))
}

// strategyEdges are the trace links and the references of the strategy
// records whose ends or type match the lower-case query.
// TRLC-LINKS: REQ-EMG-299
// ENGMODEL-LINKS: FU-MCP-SERVER, DO-MCP-TOOL-RESULT
func strategyEdges(b model.Bundle, query string) []map[string]any {
	out := traceLinkEdges(b.TraceLinks.TraceLinks, query)
	for _, r := range model.NewStrategyIndex(b).Refs {
		if !strings.HasPrefix(r.From, "LNK-") && edgeMatches(query, r.From, r.Target, r.Field) {
			out = append(out, map[string]any{"type": r.Field, "from": r.From, "to": r.Target, "description": r.Path})
		}
	}
	return out
}

// traceLinkEdges are the trace links that match the lower-case query, as
// edges of their type.
// TRLC-LINKS: REQ-EMG-299
func traceLinkEdges(links []model.TraceLink, query string) []map[string]any {
	out := []map[string]any{}
	for _, l := range links {
		if edgeMatches(query, l.From, l.To, l.Type) {
			out = append(out, map[string]any{"type": l.Type, "from": l.From, "to": l.To, "description": l.ID, "status": l.Status})
		}
	}
	return out
}

// edgeMatches reports whether an empty query or one of the fields contains
// the lower-case query.
// TRLC-LINKS: REQ-EMG-299
func edgeMatches(query string, fields ...string) bool {
	if query == "" {
		return true
	}
	for _, f := range fields {
		if strings.Contains(strings.ToLower(f), query) {
			return true
		}
	}
	return false
}
