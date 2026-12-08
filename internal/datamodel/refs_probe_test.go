// ENGMODEL-OWNER-UNIT: FU-ASCIIDOC-GENERATOR
package datamodel

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// probeToken is in every probe value; a diagnostic or load error that names
// it reports the probed reference.
const probeToken = "PROBE"

// defaultProbe is the value written into a reference field that has no
// probe of its own: an ID no model defines.
const defaultProbe = "PROBE-DANGLING"

// fixtureRepoRoot is the repository root, relative to this package.
const fixtureRepoRoot = "../.."

// Each checked reference field of refTable is resolved by the loader or the
// validator: writing an ID no model defines into the field of a real model
// gives a diagnostic or load error that names it. Each convention field is
// not: the same probe gives none. The fixtures are the repository's own
// model and the example models; a field none of them writes needs a
// noProbe reason. Composed references are resolved by composition against
// a dependency and are not probed.
// TRLC-LINKS: REQ-EMG-292
func TestReferenceChecksMatchTheValidator(t *testing.T) {
	if testing.Short() {
		t.Skip("loads every fixture model once per reference field")
	}
	lists := listFields(t)
	fixtures := fixtureManifests(t)
	var unprobed probeLog
	t.Run("fields", func(t *testing.T) {
		for _, r := range probedReferences(t) {
			t.Run(r.Field, func(t *testing.T) {
				t.Parallel()
				c := newProbeCase(r, lists[r.Field])
				if !c.run(t, fixtures) {
					unprobed.add(r.Field)
				}
			})
		}
	})
	for _, f := range unprobed.sorted() {
		t.Errorf("reference %s: no fixture model writes its record; extend a fixture or give it a noProbe reason in refs.go", f)
	}
}

// probedReferences lists the references the validator test probes: every
// checked and convention field without a noProbe reason.
func probedReferences(t *testing.T) []refSpec {
	var out []refSpec
	for _, r := range refTable {
		switch {
		case r.Check == Composed:
		case r.NoProbe != "":
			t.Logf("%s not probed: %s", r.Field, r.NoProbe)
		default:
			out = append(out, r)
		}
	}
	return out
}

// listFields returns the reference field paths that hold a list.
func listFields(t *testing.T) map[string]bool {
	shapes, err := SchemaShapes(descendInto)
	if err != nil {
		t.Fatal(err)
	}
	lists := map[string]bool{}
	for _, s := range shapes {
		for _, f := range s.Lists {
			lists[s.Path+"."+f] = true
		}
	}
	return lists
}

// probeLog collects field paths from parallel subtests.
type probeLog struct {
	mu     sync.Mutex
	fields []string
}

// add records one field path.
func (l *probeLog) add(field string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.fields = append(l.fields, field)
}

// sorted returns the recorded field paths in order.
func (l *probeLog) sorted() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	sort.Strings(l.fields)
	return l.fields
}

// probeCase is the probe of one reference field: the field, where it lives
// and the value written into it.
type probeCase struct {
	ref      refSpec
	doc      string
	yamlPath string
	value    string
	list     bool
}

// newProbeCase prepares the probe of a reference field.
func newProbeCase(r refSpec, list bool) probeCase {
	doc, yamlPath, _ := strings.Cut(r.Field, ":")
	value := r.Probe
	if value == "" {
		value = defaultProbe
	}
	return probeCase{ref: r, doc: doc, yamlPath: yamlPath, value: value, list: list}
}

// run writes the probe into the field in each fixture that has a record
// holding it, until one reports it, and checks the result against the
// field's check: a checked field needs a fixture that reports it, a
// convention field must be reported by none. It reports false when no
// fixture has such a record.
func (c probeCase) run(t *testing.T, fixtures []string) bool {
	var tried []string
	for _, manifest := range fixtures {
		named, note, ok := c.probe(t, manifest)
		if !ok {
			continue
		}
		if len(named) > 0 {
			c.reportNamed(t, named)
			return true
		}
		tried = append(tried, note)
	}
	if len(tried) > 0 && c.ref.Check == Checked {
		t.Errorf("checked reference %s: writing %q gives no finding that reports it in %s", c.ref.Field, c.value, strings.Join(tried, ", "))
	}
	return len(tried) > 0
}

// reportNamed fails a convention field that a finding reports.
func (c probeCase) reportNamed(t *testing.T, named []string) {
	if c.ref.Check == Convention {
		t.Errorf("convention reference %s is checked after all (%s): mark it Checked", c.ref.Field, strings.Join(named, "; "))
	}
}

// probe writes the probe into one fixture and returns the new findings that
// report it, a note naming the file and every new finding, and false when
// the fixture has no record holding the field.
func (c probeCase) probe(t *testing.T, manifest string) ([]string, string, bool) {
	dir, file, ok := c.copyFixture(t, manifest)
	if !ok {
		return nil, "", false
	}
	named, added := namingProbe(fixtureFindings(manifest), findingsAt(filepath.Join(dir, manifest)), lastField(c.yamlPath))
	return named, fmt.Sprintf("%s (new findings %q)", file, added), true
}

// copyFixture copies a fixture model into a new directory, with the probe
// written into the first file of the document that holds the field's
// parent. It returns the directory, the file it changed, and false when no
// file of the document has such a record.
func (c probeCase) copyFixture(t *testing.T, manifest string) (string, string, bool) {
	t.Helper()
	for _, file := range c.documentFiles(manifest) {
		out, ok := c.probedFile(t, file)
		if !ok {
			continue
		}
		dir := t.TempDir()
		for _, f := range manifestFiles(manifest) {
			copyFile(t, filepath.Join(fixtureRepoRoot, f), filepath.Join(dir, f))
		}
		writeFile(t, filepath.Join(dir, file), out)
		return dir, file, true
	}
	return "", "", false
}

// documentFiles lists the files of a fixture that hold the probed document.
func (c probeCase) documentFiles(manifest string) []string {
	if c.doc == "engmod.yml" {
		return []string{manifest}
	}
	return manifestDocuments(manifest)[c.doc]
}

// probedFile returns a file with the probe written into it, or false when
// the file has no record holding the field.
func (c probeCase) probedFile(t *testing.T, file string) ([]byte, bool) {
	raw, err := os.ReadFile(filepath.Join(fixtureRepoRoot, file))
	if err != nil {
		return nil, false
	}
	var root yaml.Node
	if yaml.Unmarshal(raw, &root) != nil || len(root.Content) == 0 || !c.write(root.Content[0]) {
		return nil, false
	}
	out, err := yaml.Marshal(&root)
	if err != nil {
		t.Fatal(err)
	}
	return out, true
}

// write writes the probe into the field below a document mapping: into every
// record that already has the field, else into the first record that holds
// the field's parent, creating the parent's missing plain mappings
// (deadline of deadline.clock). It reports false when no record holds the
// parent.
func (c probeCase) write(node *yaml.Node) bool {
	segs := strings.Split(c.yamlPath, ".")
	field, parents := segs[len(segs)-1], segs[:len(segs)-1]
	holders := recordsAt(node, parents)
	if len(holders) == 0 {
		holders = createPath(node, parents)
	}
	if len(holders) == 0 {
		return false
	}
	having := slices.DeleteFunc(slices.Clone(holders), func(h *yaml.Node) bool { return mapValue(h, field) == nil })
	if len(having) == 0 {
		having = holders[:1]
	}
	for _, h := range having {
		c.set(h, field)
	}
	return true
}

// set writes the probe into a field of a record, appended to a list.
func (c probeCase) set(holder *yaml.Node, field string) {
	scalar := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: c.value}
	existing := mapValue(holder, field)
	switch {
	case c.list && existing != nil && existing.Kind == yaml.SequenceNode:
		existing.Content = append(existing.Content, scalar)
	case c.list:
		setMapValue(holder, field, &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq", Content: []*yaml.Node{scalar}})
	default:
		setMapValue(holder, field, scalar)
	}
}

// fixtureManifests lists the fixture models: the repository's own and the
// examples, as repository-relative manifest paths, smallest first.
func fixtureManifests(t *testing.T) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(filepath.Join(fixtureRepoRoot, "examples"), func(path string, d os.DirEntry, err error) error {
		if err == nil && d.Name() == "engmod.yml" {
			rel, _ := filepath.Rel(fixtureRepoRoot, path)
			out = append(out, rel)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Slice(out, func(i, j int) bool { return modelSize(out[i]) < modelSize(out[j]) })
	return append(out, "engmod.yml")
}

// modelSize is the byte size of a manifest and its documents.
func modelSize(manifest string) int64 {
	var n int64
	for _, f := range manifestFiles(manifest) {
		if st, err := os.Stat(filepath.Join(fixtureRepoRoot, f)); err == nil {
			n += st.Size()
		}
	}
	return n
}

// manifestFiles lists the manifest and the files its documents name, as
// repository-relative paths.
func manifestFiles(manifest string) []string {
	files := []string{manifest}
	for _, paths := range manifestDocuments(manifest) {
		files = append(files, paths...)
	}
	return files
}

// fixtureManifest is the part of a manifest the probe copies: its documents
// and the health baseline file.
type fixtureManifest struct {
	Documents map[string][]string `yaml:"documents"`
	Health    struct {
		Baseline struct {
			File string `yaml:"file"`
		} `yaml:"baseline"`
	} `yaml:"health"`
}

// manifestDocuments maps each document kind of a manifest to its files, as
// repository-relative paths; the health baseline is under #baseline.
func manifestDocuments(manifest string) map[string][]string {
	raw, err := os.ReadFile(filepath.Join(fixtureRepoRoot, manifest))
	var m fixtureManifest
	if err != nil || yaml.Unmarshal(raw, &m) != nil {
		return nil
	}
	dir := filepath.Dir(manifest)
	out := map[string][]string{}
	for kind, paths := range m.Documents {
		for _, p := range paths {
			out[kind] = append(out[kind], filepath.Join(dir, p))
		}
	}
	if m.Health.Baseline.File != "" {
		out["#baseline"] = []string{filepath.Join(dir, m.Health.Baseline.File)}
	}
	return out
}

// copyFile copies a file, creating its directory; a missing source is
// skipped (the loader reports it in both runs alike).
func copyFile(t *testing.T, from, to string) {
	t.Helper()
	if raw, err := os.ReadFile(from); err == nil {
		writeFile(t, to, raw)
	}
}

// writeFile writes a file, creating its directory.
func writeFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// createPath finds the deepest prefix of the path that has records and
// creates the rest as plain mappings in its first record; it returns the
// created mapping, or nil when the rest steps into a list or map (a new
// record would lack its required fields).
func createPath(node *yaml.Node, segs []string) []*yaml.Node {
	for cut := len(segs) - 1; cut >= 0; cut-- {
		if holders := recordsAt(node, segs[:cut]); len(holders) > 0 {
			return createMappings(holders[0], segs[cut:])
		}
	}
	return nil
}

// createMappings adds nested plain mappings for the segments below a record
// and returns the innermost one, or nil for a list or map segment.
func createMappings(h *yaml.Node, segs []string) []*yaml.Node {
	if slices.ContainsFunc(segs, isCollectionSegment) {
		return nil
	}
	for _, seg := range segs {
		child := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		setMapValue(h, seg, child)
		h = child
	}
	return []*yaml.Node{h}
}

// isCollectionSegment reports whether a path segment steps into a list or map.
func isCollectionSegment(seg string) bool {
	return strings.HasSuffix(seg, "[]") || strings.HasSuffix(seg, "{}")
}

// recordsAt returns the mappings at a path of segments below a mapping, a
// segment ending in [] stepping into every list element and one ending in
// {} into every map value.
func recordsAt(node *yaml.Node, segs []string) []*yaml.Node {
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	if len(segs) == 0 {
		return []*yaml.Node{node}
	}
	var out []*yaml.Node
	for _, item := range segmentItems(node, segs[0]) {
		out = append(out, recordsAt(item, segs[1:])...)
	}
	return out
}

// segmentItems returns the values one path segment selects below a mapping:
// the list elements of name[], the map values of name{}, the value of name.
func segmentItems(node *yaml.Node, seg string) []*yaml.Node {
	name := strings.TrimSuffix(strings.TrimSuffix(seg, "[]"), "{}")
	child := mapValue(node, name)
	switch {
	case child == nil:
		return nil
	case strings.HasSuffix(seg, "[]"):
		return sequenceItems(child)
	case strings.HasSuffix(seg, "{}"):
		return mappingValues(child)
	}
	return []*yaml.Node{child}
}

// sequenceItems returns the elements of a sequence node.
func sequenceItems(n *yaml.Node) []*yaml.Node {
	if n.Kind != yaml.SequenceNode {
		return nil
	}
	return n.Content
}

// mappingValues returns the values of a mapping node.
func mappingValues(n *yaml.Node) []*yaml.Node {
	if n.Kind != yaml.MappingNode {
		return nil
	}
	var out []*yaml.Node
	for i := 1; i < len(n.Content); i += 2 {
		out = append(out, n.Content[i])
	}
	return out
}

// mapValue returns the value of a key of a mapping, or nil.
func mapValue(node *yaml.Node, key string) *yaml.Node {
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return node.Content[i+1]
		}
	}
	return nil
}

// setMapValue sets the value of a key of a mapping, adding the key if needed.
func setMapValue(node *yaml.Node, key string, value *yaml.Node) {
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			node.Content[i+1] = value
			return
		}
	}
	node.Content = append(node.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, value)
}

// lastField is the last field name of a YAML path.
func lastField(yamlPath string) string {
	return yamlPath[strings.LastIndex(yamlPath, ".")+1:]
}

// unresolved matches a finding that says a reference names nothing (the
// aviation checks name the record, not the field).
var unresolved = regexp.MustCompile(`does not resolve|does not exist|unknown|not found|does not match|must reference|requires an approval`)

var (
	baselineMu sync.Mutex
	baselines  = map[string][]string{}
)

// fixtureFindings returns the findings of an unchanged fixture, once.
func fixtureFindings(manifest string) []string {
	baselineMu.Lock()
	defer baselineMu.Unlock()
	if f, ok := baselines[manifest]; ok {
		return f
	}
	f := findingsAt(filepath.Join(fixtureRepoRoot, manifest))
	baselines[manifest] = f
	return f
}

// findingsAt loads and validates a model and returns its load error, the
// structural aviation diagnostics the loader stops at, or its diagnostics,
// one line each.
func findingsAt(manifest string) []string {
	b, err := model.LoadBundle(manifest)
	var aviation *model.AviationValidationError
	switch {
	case errors.As(err, &aviation):
		return aviationFindings(aviation)
	case err != nil:
		return []string{"load: " + err.Error()}
	}
	var out []string
	for _, d := range validate.Bundle(b) {
		out = append(out, d.Code+" "+d.Path+": "+d.Message)
	}
	return out
}

// aviationFindings is one line per diagnostic of an aviation load error.
func aviationFindings(e *model.AviationValidationError) []string {
	out := make([]string, 0, len(e.Diagnostics))
	for _, d := range e.Diagnostics {
		out = append(out, d.Code+" "+d.Path+": "+d.Message)
	}
	return out
}

// namingProbe returns the findings of the probed model that the unchanged
// one lacks and, among them, the ones that report the probe.
func namingProbe(before, after []string, field string) (named, added []string) {
	for _, f := range after {
		if slices.Contains(before, f) {
			continue
		}
		added = append(added, f)
		if reportsProbe(f, field) {
			named = append(named, f)
		}
	}
	return named, added
}

// reportsProbe reports whether a finding reports the probe: it names it, its
// path ends at the probed field, or it says a reference does not resolve.
func reportsProbe(finding, field string) bool {
	path, _, _ := strings.Cut(finding, ": ")
	if strings.Contains(finding, probeToken) || unresolved.MatchString(finding) {
		return true
	}
	return strings.HasSuffix(path, "."+field) || strings.Contains(path, "."+field+"[")
}
