// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

import (
	"regexp"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/labeth/engineering-model-go/internal/model"
)

// lineSuffix is the ":line", ":line:column" or ":line,line,..." (one finding
// for several lines of a file) end of a source path.
var lineSuffix = regexp.MustCompile(`:\d+(?:,\d+)*(?::\d+)?$`)

// pathStep is one step of a diagnostic path: a field name, or a list key in
// brackets (a position or an ID).
type pathStep struct {
	name  string
	key   string
	isKey bool
}

// locator turns a diagnostic path into the stable location of a finding
// (ADR-EMG-095): the path with every list position replaced by the ID of the
// item at that position and a trailing line number removed, so the location
// does not move when an item is inserted above it or a line above it changes.
// A step the documents do not resolve, and every step after it, is kept as
// written.
type locator struct {
	root map[string]any
}

// newLocator reads the documents of a bundle into one generic tree, the root
// the paths of the validators start from (requirements, authoredArchitecture,
// catalog, decisions, module and the other top-level keys); for a key that
// several documents have, the first in that order wins.
// TRLC-LINKS: REQ-EMG-221
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func newLocator(b model.Bundle) *locator {
	root := map[string]any{}
	for _, doc := range locatorDocuments(b) {
		mergeTopLevel(root, doc)
	}
	return &locator{root: root}
}

// locatorDocuments are the documents in the order their top-level keys win.
// TRLC-LINKS: REQ-EMG-221
func locatorDocuments(b model.Bundle) []any {
	docs := []any{b.Requirements, b.Architecture, b.Manifest, b.Catalog, b.Decisions, b.Behavior, b.Assurance, b.Compliance, b.Views, b.ReqLinks, b.Process, b.Method, strategyLocatorRoot(b)}
	if b.Aviation != nil {
		docs = append(docs, *b.Aviation)
	}
	if b.Sources.Has("electronics") {
		docs = append(docs, b.Electronics)
	}
	return docs
}

// strategyLocatorRoot holds the strategy documents under their kind, the
// first segment of a strategy diagnostic path ("strategy.goals[0]"), since
// their own top-level keys are plain lists.
// TRLC-LINKS: REQ-EMG-221, REQ-EMG-294
func strategyLocatorRoot(b model.Bundle) map[string]any {
	return map[string]any{
		"needs": b.Needs, "intelligence": b.Intelligence, "strategy": b.Strategy, "measures": b.Measures,
		"roadmap": b.Roadmap, "capacity": b.Capacity, "traceLinks": b.TraceLinks,
	}
}

// mergeTopLevel adds the top-level keys of a document that root lacks.
// TRLC-LINKS: REQ-EMG-221
func mergeTopLevel(root map[string]any, doc any) {
	raw, err := yaml.Marshal(doc)
	if err != nil {
		return
	}
	var generic map[string]any
	if yaml.Unmarshal(raw, &generic) != nil {
		return
	}
	for k, v := range generic {
		if _, ok := root[k]; !ok {
			root[k] = v
		}
	}
}

// stable returns the stable location of a diagnostic path.
// TRLC-LINKS: REQ-EMG-221
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (l *locator) stable(path string) string {
	path = lineSuffix.ReplaceAllString(strings.TrimSpace(path), "")
	steps, ok := parsePath(path)
	if !ok {
		return path
	}
	w := stepWriter{cur: l.root}
	for i, s := range steps {
		w.write(s, i > 0)
	}
	return w.b.String()
}

// stepWriter writes the steps of a path and follows them through the
// documents; cur is nil once a step does not resolve.
type stepWriter struct {
	b   strings.Builder
	cur any
}

// write writes one step, with the ID of the item for a resolved list
// position, after a dot when the step is a field that follows another step.
// TRLC-LINKS: REQ-EMG-221
func (w *stepWriter) write(s pathStep, dotted bool) {
	if !s.isKey {
		if dotted {
			w.b.WriteByte('.')
		}
		w.b.WriteString(s.name)
		w.cur = field(w.cur, s.name)
		return
	}
	item, id := listItem(w.cur, s.key)
	if id == "" {
		id = s.key
	}
	w.b.WriteString("[" + id + "]")
	w.cur = item
}

// field is the value of a key of a mapping, or nil.
// TRLC-LINKS: REQ-EMG-221
func field(cur any, name string) any {
	if m, ok := cur.(map[string]any); ok {
		return m[name]
	}
	return nil
}

// listItem resolves a list key (a position or an ID) to the item and its ID;
// the ID is "" when the key resolves to no item with an id.
// TRLC-LINKS: REQ-EMG-221
func listItem(cur any, key string) (any, string) {
	list, ok := cur.([]any)
	if !ok {
		return nil, ""
	}
	if n, err := strconv.Atoi(key); err == nil {
		return itemAt(list, n)
	}
	return itemWithID(list, key)
}

// itemAt is the item at a position and its ID, or nil outside the list.
// TRLC-LINKS: REQ-EMG-221
func itemAt(list []any, n int) (any, string) {
	if n < 0 || n >= len(list) {
		return nil, ""
	}
	return list[n], itemID(list[n])
}

// itemWithID is the item with the ID, or nil.
// TRLC-LINKS: REQ-EMG-221
func itemWithID(list []any, id string) (any, string) {
	for _, item := range list {
		if itemID(item) == id {
			return item, id
		}
	}
	return nil, ""
}

// itemID is the trimmed string id of a mapping, or "".
// TRLC-LINKS: REQ-EMG-221
func itemID(item any) string {
	m, ok := item.(map[string]any)
	if !ok {
		return ""
	}
	id, _ := m["id"].(string)
	return strings.TrimSpace(id)
}

// parsePath splits a path into names and bracketed keys; ok is false for a
// path that is not of that form (an unbalanced bracket), which is then kept
// as written.
// TRLC-LINKS: REQ-EMG-221
func parsePath(path string) ([]pathStep, bool) {
	var steps []pathStep
	for _, part := range strings.Split(path, ".") {
		name, rest, _ := strings.Cut(part, "[")
		steps = append(steps, pathStep{name: name})
		if rest == "" {
			continue
		}
		keys, ok := bracketKeys("[" + rest)
		if !ok {
			return nil, false
		}
		steps = append(steps, keys...)
	}
	return steps, true
}

// bracketKeys reads "[a][b]..." into key steps.
// TRLC-LINKS: REQ-EMG-221
func bracketKeys(s string) ([]pathStep, bool) {
	var keys []pathStep
	for s != "" {
		key, rest, ok := strings.Cut(strings.TrimPrefix(s, "["), "]")
		if !ok || !strings.HasPrefix(s, "[") {
			return nil, false
		}
		keys = append(keys, pathStep{key: key, isKey: true})
		s = rest
	}
	return keys, true
}
