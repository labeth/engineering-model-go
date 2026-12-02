// ENGMODEL-OWNER-UNIT: FU-PROCESS-EXPORTER
package process

// The standards mappings of the projection as OpenSSF Gemara mapping
// documents, one per standard (design 7.4): satisfies is implements,
// contributes is supports and evidences is relates-to; a confirmed mapping
// has the confidence High and any other the confidence Low.

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	gemaraproj "github.com/gemaraproj/go-gemara"
	goyaml "github.com/goccy/go-yaml"

	"github.com/labeth/engineering-model-go/internal/export/gemara"
	"github.com/labeth/engineering-model-go/internal/model"
)

// GemaraOptions are the metadata of the mapping documents.
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER
type GemaraOptions struct {
	AuthorID   string `json:"authorId,omitempty"`
	AuthorName string `json:"authorName,omitempty"`
	Version    string `json:"version,omitempty"`
	Date       string `json:"date,omitempty"`
}

// GemaraDocument is the mapping document of one standard: its standard,
// a file name (without extension), the document and its YAML.
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER
type GemaraDocument struct {
	Standard string                     `json:"standard"`
	Name     string                     `json:"name"`
	Document gemaraproj.MappingDocument `json:"document"`
	YAML     string                     `json:"yaml"`
}

// gemaraRelations maps a mapping relation to its Gemara relationship.
var gemaraRelations = map[string]gemaraproj.RelationshipType{
	model.RelationSatisfies:   gemaraproj.RelImplements,
	model.RelationContributes: gemaraproj.RelSupports,
	model.RelationEvidences:   gemaraproj.RelRelatesTo,
}

// GemaraMappingDocuments renders one Gemara mapping document per standard
// that has a mapping that is not retired, in standard order. The source
// entries are the steps and method bindings (canonical references), the
// target entries the clause IDs of the standard.
// TRLC-LINKS: REQ-EMG-272
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER
func GemaraMappingDocuments(p Projection, opts GemaraOptions) ([]GemaraDocument, error) {
	r := gemaraRenderer{root: rootModule(p), opts: opts}
	var out []GemaraDocument
	for _, std := range p.Standards {
		mappings := gemaraMappings(p.Mappings, std)
		if len(mappings) == 0 {
			continue
		}
		doc := r.document(std, mappings)
		data, err := goyaml.Marshal(doc)
		if err != nil {
			return nil, fmt.Errorf("gemara mapping document of %s: %w", std.Ref, err)
		}
		out = append(out, GemaraDocument{Standard: std.Ref, Name: "process-mapping-" + slug(std.ID), Document: doc, YAML: string(data)})
	}
	return out, nil
}

// rootModule returns the root module of the projection.
// TRLC-LINKS: REQ-EMG-272
func rootModule(p Projection) Module {
	for _, m := range p.Modules {
		if m.Root {
			return m
		}
	}
	return Module{Path: p.Root}
}

// gemaraRenderer renders the documents of one projection.
type gemaraRenderer struct {
	root Module
	opts GemaraOptions
}

// document builds the mapping document of one standard.
// TRLC-LINKS: REQ-EMG-272
func (r gemaraRenderer) document(std Standard, mappings []gemaraproj.Mapping) gemaraproj.MappingDocument {
	root, opts := r.root, r.opts
	title := strings.TrimSpace(root.Title)
	if title == "" {
		title = root.Path
	}
	meta := gemaraproj.Metadata{
		Id: slug(root.ModelID + "-process-" + std.ID), Type: gemaraproj.MappingDocumentArtifact, GemaraVersion: gemara.Version,
		Version: strings.TrimSpace(opts.Version), Description: fmt.Sprintf("Which steps and method bindings of %s handle which clauses of %s", title, std.Title),
		Author: gemaraAuthor(opts),
		MappingReferences: []gemaraproj.MappingReference{
			{Id: "process", Title: title, Version: textOr(root.Version, "unversioned")},
			{Id: slug(std.ID), Title: std.Title, Version: textOr(std.Edition, "unversioned")},
		},
	}
	if d := strings.TrimSpace(opts.Date); d != "" {
		meta.Date = gemaraproj.Datetime(d)
	}
	return gemaraproj.MappingDocument{
		Title: title + " - process mapping to " + std.Title, Metadata: meta, Mappings: mappings,
		SourceReference: gemaraproj.TypedMapping{EntryType: gemaraproj.EntryTypeControl, ReferenceId: "process"},
		TargetReference: gemaraproj.TypedMapping{EntryType: gemaraproj.EntryTypeGuideline, ReferenceId: slug(std.ID)},
	}
}

// gemaraAuthor is the author of the documents.
// TRLC-LINKS: REQ-EMG-272
func gemaraAuthor(opts GemaraOptions) gemaraproj.Actor {
	return gemaraproj.Actor{Id: slug(textOr(opts.AuthorID, "engmod")), Name: textOr(opts.AuthorName, "Engineering Model"), Type: gemaraproj.Software}
}

// textOr is s trimmed, or fallback when s is blank.
// TRLC-LINKS: REQ-EMG-272
func textOr(s, fallback string) string {
	if t := strings.TrimSpace(s); t != "" {
		return t
	}
	return fallback
}

// gemaraMappings groups the mappings of one standard by source and relation,
// each group one Gemara mapping with a target per clause.
// TRLC-LINKS: REQ-EMG-272
func gemaraMappings(all []Mapping, std Standard) []gemaraproj.Mapping {
	groups := map[string][]Mapping{}
	var keys []string
	for _, m := range all {
		if m.Standard != std.Ref || m.Status == model.MappingRetired {
			continue
		}
		key := m.Source + "\x00" + m.Relation
		if _, seen := groups[key]; !seen {
			keys = append(keys, key)
		}
		groups[key] = append(groups[key], m)
	}
	sort.Strings(keys)
	out := make([]gemaraproj.Mapping, 0, len(keys))
	for i, key := range keys {
		out = append(out, gemaraMapping(fmt.Sprintf("MAP-%03d", i+1), groups[key]))
	}
	return out
}

// gemaraMapping is one source and relation with its clause targets.
// TRLC-LINKS: REQ-EMG-272
func gemaraMapping(id string, group []Mapping) gemaraproj.Mapping {
	first := group[0]
	out := gemaraproj.Mapping{Id: id, Source: first.Source, Relationship: gemaraRelations[first.Relation],
		Remarks: fmt.Sprintf("%s mapping of the %s layer", first.Relation, first.Layer)}
	for _, m := range group {
		out.Targets = append(out.Targets, gemaraproj.MappingTarget{
			EntryId: clauseID(m.Clause), ConfidenceLevel: confidence(m.Status),
			Rationale: textOr(m.Note, fmt.Sprintf("%s %s %s (%s).", m.Source, m.Relation, m.Clause, m.Status)),
		})
	}
	return out
}

// clauseID is the clause part of a canonical clause reference.
// TRLC-LINKS: REQ-EMG-272
func clauseID(ref string) string {
	if i := strings.LastIndex(ref, "/"); i >= 0 {
		return ref[i+1:]
	}
	return ref
}

// confidence is High for a confirmed mapping and Low otherwise.
// TRLC-LINKS: REQ-EMG-272
func confidence(status string) gemaraproj.ConfidenceLevel {
	if status == model.MappingConfirmed {
		return gemaraproj.High
	}
	return gemaraproj.Low
}

// nonSlug matches the runs of characters a slug replaces by a dash.
var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

// slug is a lower-case ID of letters, digits and dashes.
// TRLC-LINKS: REQ-EMG-272
func slug(s string) string {
	return strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(s), "-"), "-")
}
