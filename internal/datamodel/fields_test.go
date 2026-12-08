// ENGMODEL-OWNER-UNIT: FU-ASCIIDOC-GENERATOR
package datamodel

import (
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// Every field of a schema shape that holds the ID of a record in some
// fixture model (the repository's own model and the examples) is a
// reference of refTable, or is listed in notReferences with the reason it
// is not one. A reference field the tables miss fails here with its path
// and an example value, so no link of the schema is left out of the
// diagrams.
// TRLC-LINKS: REQ-EMG-292
func TestEveryFieldThatHoldsAnIDIsAReference(t *testing.T) {
	shapes, err := SchemaShapes(descendInto)
	if err != nil {
		t.Fatal(err)
	}
	found := unlistedIDFields(shapes, fixtureManifests(t))
	for _, field := range sortedKeys(found) {
		t.Errorf("field %s holds a record ID (%s) but is no reference of refTable (internal/datamodel/refs.go); add it, or list it in notReferences with the reason", field, found[field])
	}
}

// stableID matches a record ID of the PREFIX-NAME form; a lower-case word
// such as an alias or a kind name is no ID.
var stableID = regexp.MustCompile(`^[A-Z][A-Z0-9]*-[A-Za-z0-9.-]+$`)

// idFieldScan collects the fields that hold a record ID in a fixture but
// are neither a reference of refTable nor listed in notReferences, with one
// example value each.
type idFieldScan struct {
	known map[string]bool
	found map[string]string
}

// unlistedIDFields scans every non-container shape in every fixture.
func unlistedIDFields(shapes []Shape, fixtures []string) map[string]string {
	ids := fixtureIDs(fixtures)
	scan := idFieldScan{known: map[string]bool{}, found: map[string]string{}}
	for _, r := range allReferences() {
		scan.known[r.Field] = true
	}
	for _, s := range shapes {
		if spec, _ := classify(s.Path); spec.Role == RoleContainer {
			continue
		}
		for _, manifest := range fixtures {
			scan.add(idValuedFields(s, manifest, ids), manifest)
		}
	}
	return scan.found
}

// add records the fields of a fixture that are not known yet.
func (scan idFieldScan) add(fields map[string]string, manifest string) {
	for field, example := range fields {
		if !scan.known[field] && notReferences[field] == "" && scan.found[field] == "" {
			scan.found[field] = example + " in " + manifest
		}
	}
}

// fixtureIDs collects every id value of every fixture model.
func fixtureIDs(fixtures []string) map[string]bool {
	ids := map[string]bool{}
	for _, manifest := range fixtures {
		for _, file := range manifestFiles(manifest) {
			collectFileIDs(file, ids)
		}
	}
	return ids
}

// collectFileIDs adds the id values of one fixture file.
func collectFileIDs(file string, ids map[string]bool) {
	var root yaml.Node
	if raw, err := os.ReadFile(filepath.Join(fixtureRepoRoot, file)); err == nil && yaml.Unmarshal(raw, &root) == nil {
		collectIDs(&root, ids)
	}
}

// collectIDs adds the value of every id key below a YAML node.
func collectIDs(n *yaml.Node, ids map[string]bool) {
	if n.Kind == yaml.MappingNode {
		if v := mapValue(n, "id"); v != nil && v.Kind == yaml.ScalarNode && stableID.MatchString(v.Value) {
			ids[v.Value] = true
		}
	}
	for _, c := range n.Content {
		collectIDs(c, ids)
	}
}

// idValuedFields returns the fields of a shape that hold a known ID in a
// fixture, other than the record's own id, with one such value each.
func idValuedFields(s Shape, manifest string, ids map[string]bool) map[string]string {
	out := map[string]string{}
	_, yamlPath, _ := strings.Cut(s.Path, ":")
	for _, record := range fixtureRecords(manifest, s.Document, yamlPath) {
		maps.Copy(out, recordIDFields(s, record, ids))
	}
	return out
}

// recordIDFields returns the fields of one record that hold a known ID.
func recordIDFields(s Shape, record *yaml.Node, ids map[string]bool) map[string]string {
	out := map[string]string{}
	for _, f := range s.Fields {
		if v := idValue(mapValue(record, f), ids); v != "" && f != "id" {
			out[s.Path+"."+f] = v
		}
	}
	return out
}

// fixtureRecords returns the records at a YAML path of a document of a
// fixture.
func fixtureRecords(manifest, doc, yamlPath string) []*yaml.Node {
	files := manifestDocuments(manifest)[doc]
	if doc == "engmod.yml" {
		files = []string{manifest}
	}
	var out []*yaml.Node
	for _, file := range files {
		var root yaml.Node
		raw, err := os.ReadFile(filepath.Join(fixtureRepoRoot, file))
		if err != nil || yaml.Unmarshal(raw, &root) != nil || len(root.Content) == 0 {
			continue
		}
		out = append(out, recordsAt(root.Content[0], strings.Split(yamlPath, "."))...)
	}
	return out
}

// idValue returns the first value of a scalar or list field that is a known
// ID, also as the ID part of alias::ID, or "".
func idValue(n *yaml.Node, ids map[string]bool) string {
	if n == nil {
		return ""
	}
	values := []*yaml.Node{n}
	if n.Kind == yaml.SequenceNode {
		values = n.Content
	}
	for _, v := range values {
		if v.Kind != yaml.ScalarNode {
			continue
		}
		if isKnownID(v.Value, ids) {
			return v.Value
		}
	}
	return ""
}

// isKnownID reports whether a value is a known ID, also as alias::ID.
func isKnownID(value string, ids map[string]bool) bool {
	_, local, qualified := strings.Cut(value, "::")
	return ids[value] || qualified && ids[local]
}

// sortedKeys returns the keys of a map in order.
func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
