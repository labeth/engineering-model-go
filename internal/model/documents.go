// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

// A model document of one kind (catalog, requirements, architecture, ...) may
// be split over several files. documents.<kind> in engmod.yml is a list of
// paths or globs relative to the manifest directory; the files they match, in
// list order and sorted within one glob, are read as one document:
//
//   - every file is a document of the kind and declares schemaVersion;
//   - mappings are merged key by key, lists are concatenated in file order;
//   - any other value (a scalar, or a key that is a mapping in one file and a
//     list in another) may be set in one file only: a second one is an error
//     naming both places (file:line:column);
//   - an item with an id in a list two files share may be defined by one file
//     only: a second definition is an error naming both places.
//
// One file is a list of one file: there is no other representation. The
// merged document is validated against the CUE schema once, with the
// positions of the files, and decoded strictly. The DocumentSource of each
// kind records the file and line of every stable ID and of every key and list
// item of the merged document, so diagnostics and writers name the file.

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// DocumentKinds are the document kinds of a manifest, in manifest order.
var DocumentKinds = []string{"catalog", "requirements", "architecture", "behavior", "assurance", "compliance", "views", "decisions", "aviation", "electronics", "qualification", "reqLinks", "process", "method", "needs", "intelligence", "strategy", "measures", "roadmap", "capacity", "traceLinks", "enterprise", "governance", ExtensionDocumentKind}

// StrategyDocumentKinds are the optional strategy documents (ADR-EMG-293),
// in manifest order.
var StrategyDocumentKinds = []string{"needs", "intelligence", "strategy", "measures", "roadmap", "capacity", "traceLinks"}

// EnterpriseDocumentKinds are the optional enterprise architecture documents
// (ADR-EMG-294), in manifest order.
var EnterpriseDocumentKinds = []string{"enterprise", "governance"}

// RecordDocumentKinds are the documents whose records share #RecordCore, the
// prefix registry and one index (StrategyIndex): the strategy documents and
// the enterprise architecture documents, in manifest order.
var RecordDocumentKinds = append(append([]string(nil), StrategyDocumentKinds...), EnterpriseDocumentKinds...)

// optionalDocumentKinds are the kinds a manifest of any module kind may
// leave out.
var optionalDocumentKinds = map[string]bool{
	"aviation": true, "electronics": true, "qualification": true, "reqLinks": true, "process": true, "method": true,
	"needs": true, "intelligence": true, "strategy": true, "measures": true, "roadmap": true, "capacity": true, "traceLinks": true,
	"enterprise": true, "governance": true, ExtensionDocumentKind: true,
}

// systemDocumentKinds are the kinds every module but one of kind process,
// strategy or library requires; a process module requires the catalog,
// decisions and process documents only (ADR-EMG-264), a strategy module the
// catalog, decisions and strategy documents (ADR-EMG-293) and a library
// module the catalog and decisions (ADR-EMG-294).
var systemDocumentKinds = map[string]bool{"requirements": true, "architecture": true, "behavior": true, "assurance": true, "compliance": true, "views": true}

// DocumentRequired reports whether a module of moduleKind must name the
// document kind.
// TRLC-LINKS: REQ-EMG-263, REQ-EMG-293, REQ-EMG-346
// ENGMODEL-LINKS: FU-MODEL-LOADER
func DocumentRequired(moduleKind, kind string) bool {
	if required, ok := requiredDocumentsByKind[strings.TrimSpace(moduleKind)]; ok {
		return kind == "catalog" || kind == "decisions" || kind == required
	}
	return !optionalDocumentKinds[kind]
}

// requiredDocumentsByKind is the document, besides the catalog and the
// decisions, that a module kind without system documents requires ("" for
// a library, which requires only those two).
var requiredDocumentsByKind = map[string]string{
	ModuleKindProcess: "process", ModuleKindStrategy: "strategy", ModuleKindLibrary: "",
}

// IsSystemDocumentKind reports whether kind is one of the six documents
// that a module of kind process or strategy may leave out.
// TRLC-LINKS: REQ-EMG-263
func IsSystemDocumentKind(kind string) bool {
	return systemDocumentKinds[kind]
}

// documentField is the field of r that holds the patterns of kind, or nil.
// TRLC-LINKS: REQ-EMG-212
func documentField(r *DocumentReferences, kind string) *[]string {
	fields := map[string]*[]string{
		"catalog": &r.Catalog, "requirements": &r.Requirements, "architecture": &r.Architecture,
		"behavior": &r.Behavior, "assurance": &r.Assurance, "compliance": &r.Compliance,
		"views": &r.Views, "decisions": &r.Decisions, "aviation": &r.Aviation, "electronics": &r.Electronics, "qualification": &r.Qualification, "reqLinks": &r.ReqLinks,
		"process": &r.Process, "method": &r.Method,
		"needs": &r.Needs, "intelligence": &r.Intelligence, "strategy": &r.Strategy, "measures": &r.Measures,
		"roadmap": &r.Roadmap, "capacity": &r.Capacity, "traceLinks": &r.TraceLinks,
		"enterprise": &r.Enterprise, "governance": &r.Governance, ExtensionDocumentKind: &r.Extensions,
	}
	return fields[kind]
}

// Patterns returns the paths and globs the manifest lists for kind.
// TRLC-LINKS: REQ-EMG-212
func (r DocumentReferences) Patterns(kind string) []string {
	if field := documentField(&r, kind); field != nil {
		return *field
	}
	return nil
}

// SetPatterns replaces the paths and globs of kind.
// TRLC-LINKS: REQ-EMG-212, REQ-EMG-217
func (r *DocumentReferences) SetPatterns(kind string, patterns []string) {
	if field := documentField(r, kind); field != nil {
		*field = patterns
	}
}

// checkDocumentLists refuses a manifest whose documents entry names a kind
// with one path instead of a list, with the fix: the CUE message for it
// (mismatched types string and list) does not say what to write.
// TRLC-LINKS: REQ-EMG-212
func checkDocumentLists(path string, data []byte) error {
	var head struct {
		Documents map[string]yaml.Node `yaml:"documents"`
	}
	// A manifest that is not YAML is reported by the decoder, with its line.
	_ = yaml.Unmarshal(data, &head)
	for _, kind := range DocumentKinds {
		if node, ok := head.Documents[kind]; ok && node.Kind == yaml.ScalarNode {
			return fmt.Errorf("%s:%d:%d: documents.%s must be a list of paths or globs; fix: write %s: [%s]", path, node.Line, node.Column, kind, kind, node.Value)
		}
	}
	return nil
}

// DocumentListManifest returns a manifest whose documents entries are all
// lists: a manifest committed before documents were lists names one path per
// kind, which reads as a list of that one path. It is for the tools that read
// a model as committed at a git revision (gitmodel, the health policy of a
// base revision); the loader refuses such a manifest. A manifest without a
// one-path entry is returned unchanged.
// TRLC-LINKS: REQ-EMG-216
func DocumentListManifest(data []byte) ([]byte, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	documents := documentsNode(&doc)
	if documents == nil {
		return data, nil
	}
	changed := false
	for i := 1; i < len(documents.Content); i += 2 {
		if value := documents.Content[i]; value.Kind == yaml.ScalarNode {
			documents.Content[i] = &yaml.Node{Kind: yaml.SequenceNode, Tag: "!!seq", Style: yaml.FlowStyle, Content: []*yaml.Node{value}}
			changed = true
		}
	}
	if !changed {
		return data, nil
	}
	return yaml.Marshal(&doc)
}

// documentsNode is the documents mapping of a parsed manifest, or nil.
// TRLC-LINKS: REQ-EMG-216
func documentsNode(doc *yaml.Node) *yaml.Node {
	if len(doc.Content) == 0 || doc.Content[0].Kind != yaml.MappingNode {
		return nil
	}
	root := doc.Content[0]
	at := mappingIndex(root, "documents")
	if at < 0 || root.Content[at+1].Kind != yaml.MappingNode {
		return nil
	}
	return root.Content[at+1]
}

// DocumentFiles maps each document kind to its files: slash paths relative
// to the manifest directory, in load order.
type DocumentFiles map[string][]string

// Matcher returns the files a pattern (a clean slash path relative to the
// manifest directory, possibly with * ? [ ] wildcards) matches, sorted.
type Matcher func(pattern string) ([]string, error)

// DirMatcher matches patterns against the regular files below dir. A match
// that resolves, through a symlink, to a file outside dir is an error: a
// model reads only its own files, as model.patch writes only them
// (REQ-EMG-245). A match that does not exist (a dangling symlink) and one
// that is no regular file are skipped; a match that cannot be read (Stat
// fails otherwise, for example permission denied) is an error, never a file
// silently left out of the document (REQ-EMG-245).
// TRLC-LINKS: REQ-EMG-212, REQ-EMG-245
func DirMatcher(dir string) Matcher {
	return func(pattern string) ([]string, error) {
		matches, err := filepath.Glob(filepath.Join(dir, filepath.FromSlash(pattern)))
		if err != nil {
			return nil, err
		}
		var out []string
		for _, match := range matches {
			rel, ok, err := dirMatch(dir, match)
			if err != nil {
				return nil, err
			}
			if ok {
				out = append(out, rel)
			}
		}
		return out, nil
	}
}

// dirMatch returns the slash path of one glob match relative to dir and
// whether it is a document file: a regular file, after symlinks, inside dir.
// TRLC-LINKS: REQ-EMG-245
func dirMatch(dir, match string) (string, bool, error) {
	info, err := os.Stat(match)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return "", false, nil
	case err != nil:
		return "", false, err
	case !info.Mode().IsRegular():
		return "", false, nil
	}
	rel, err := confinedRel(dir, match)
	return rel, err == nil, err
}

// ErrDocumentOutsideModel is the error of a document file that resolves
// outside the model directory.
var ErrDocumentOutsideModel = errors.New("resolves outside the model root")

// confinedRel returns the slash path of match relative to dir, or an error
// when match resolves after symlinks to a file outside dir.
// TRLC-LINKS: REQ-EMG-245
func confinedRel(dir, match string) (string, error) {
	rel, err := filepath.Rel(dir, match)
	if err != nil {
		return "", err
	}
	realDir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", err
	}
	resolved, err := filepath.EvalSymlinks(match)
	if err != nil {
		return "", err
	}
	if inside, err := filepath.Rel(realDir, resolved); err != nil || !filepath.IsLocal(inside) {
		return "", fmt.Errorf("document file %s %w through a symlink; a model reads only files below its engmod.yml", filepath.ToSlash(rel), ErrDocumentOutsideModel)
	}
	return filepath.ToSlash(rel), nil
}

// ListMatcher matches patterns against a list of slash paths, such as the
// files of a git tree below the manifest directory.
// TRLC-LINKS: REQ-EMG-212, REQ-EMG-216
func ListMatcher(files []string) Matcher {
	return func(pattern string) ([]string, error) {
		var out []string
		for _, file := range files {
			ok, err := path.Match(pattern, file)
			if err != nil {
				return nil, err
			}
			if ok {
				out = append(out, file)
			}
		}
		sort.Strings(out)
		return out, nil
	}
}

// ResolveDocumentFiles expands the patterns of every document kind with
// match. A kind that a module of moduleKind requires without a pattern, a
// pattern that is absolute, leaves the manifest directory, uses ** or
// matches no file, and a file that two patterns match are errors.
// TRLC-LINKS: REQ-EMG-212, REQ-EMG-263
func ResolveDocumentFiles(refs DocumentReferences, moduleKind string, match Matcher) (DocumentFiles, error) {
	r := documentResolver{match: match, moduleKind: moduleKind, out: DocumentFiles{}, listedBy: map[string]string{}}
	for _, kind := range DocumentKinds {
		if err := r.resolveKind(kind, refs.Patterns(kind)); err != nil {
			return nil, err
		}
	}
	return r.out, nil
}

// documentResolver collects the files of the documents of a manifest and
// the kind that lists each file.
type documentResolver struct {
	match      Matcher
	moduleKind string
	out        DocumentFiles
	listedBy   map[string]string
}

// resolveKind adds the files of the patterns of one kind.
// TRLC-LINKS: REQ-EMG-212
func (r *documentResolver) resolveKind(kind string, patterns []string) error {
	if len(patterns) == 0 && DocumentRequired(r.moduleKind, kind) {
		return fmt.Errorf("model.documents.%s is required", kind)
	}
	for _, pattern := range patterns {
		files, err := matchDocumentPattern(kind, pattern, r.match)
		if err != nil {
			return err
		}
		if err := r.add(kind, files); err != nil {
			return err
		}
	}
	return nil
}

// add adds files to kind, refusing a file another pattern already lists.
// TRLC-LINKS: REQ-EMG-212
func (r *documentResolver) add(kind string, files []string) error {
	for _, file := range files {
		if other, listed := r.listedBy[file]; listed {
			return fmt.Errorf("documents.%s: %s is already listed by documents.%s; a file belongs to one document", kind, file, other)
		}
		r.listedBy[file] = kind
		r.out[kind] = append(r.out[kind], file)
	}
	return nil
}

// CleanDocumentPattern returns a documents entry as a clean slash path, or
// an error when it is empty, absolute, leaves the manifest directory or uses
// the unsupported ** wildcard.
// TRLC-LINKS: REQ-EMG-212
func CleanDocumentPattern(kind, pattern string) (string, error) {
	clean := path.Clean(filepath.ToSlash(strings.TrimSpace(pattern)))
	if strings.TrimSpace(pattern) == "" || !filepath.IsLocal(filepath.FromSlash(clean)) || strings.Contains(clean, "**") {
		return "", fmt.Errorf("documents.%s entry %q must be a path or glob inside the model directory (not absolute, no .., no **)", kind, pattern)
	}
	if _, err := path.Match(clean, ""); err != nil {
		return "", fmt.Errorf("documents.%s entry %q: %w", kind, pattern, err)
	}
	return clean, nil
}

// matchDocumentPattern returns the files one documents entry matches.
// TRLC-LINKS: REQ-EMG-212
func matchDocumentPattern(kind, pattern string, match Matcher) ([]string, error) {
	clean, err := CleanDocumentPattern(kind, pattern)
	if err != nil {
		return nil, err
	}
	files, err := match(clean)
	if err != nil {
		return nil, fmt.Errorf("documents.%s entry %q: %w", kind, pattern, err)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("documents.%s entry %q matches no file", kind, pattern)
	}
	return files, nil
}

// Position is where an element of a merged document is written: the file
// (absolute), the 1-based line and column, and its YAML path in that file
// ("requirements[2]"), which differs from the merged path for a list item.
type Position struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
	Path   string `json:"path,omitempty"`
}

// DocumentSource is where the parts of one document come from.
type DocumentSource struct {
	// Files are the files of the document, absolute, in load order.
	Files []string
	// IDs maps each stable ID the document defines, nested ones (flow steps,
	// machine states) included, to the list item that defines it (the first
	// one when a file defines it twice).
	IDs map[string]Position
	// Paths maps the YAML path of every key and of every item of a merged
	// list ("lintRun.mode", "requirements[5]", "architecture.functionalUnits[0]")
	// to where it is written.
	Paths map[string]Position
}

// Locate returns where the YAML path of the merged document is written: the
// position of its longest recorded prefix and the rest of the path below it,
// so the path in the file is Position.Path + rest.
// TRLC-LINKS: REQ-EMG-214
func (s DocumentSource) Locate(yamlPath string) (Position, string, bool) {
	for candidate := yamlPath; candidate != ""; candidate = parentYAMLPath(candidate) {
		if pos, ok := s.Paths[candidate]; ok {
			return pos, yamlPath[len(candidate):], true
		}
	}
	return Position{}, "", false
}

// parentYAMLPath drops the last ".key" or "[index]" segment of a YAML path.
// TRLC-LINKS: REQ-EMG-214
func parentYAMLPath(p string) string {
	if cut := strings.LastIndexAny(p, ".["); cut > 0 {
		return p[:cut]
	}
	return ""
}

// DocumentSources is the DocumentSource of every document kind of a bundle.
type DocumentSources map[string]DocumentSource

// Files returns the files of kind, absolute, in load order.
// TRLC-LINKS: REQ-EMG-213
func (s DocumentSources) Files(kind string) []string {
	return s[kind].Files
}

// Has reports whether the bundle has a document of kind.
// TRLC-LINKS: REQ-EMG-213
func (s DocumentSources) Has(kind string) bool {
	return len(s[kind].Files) > 0
}

// EntityFile returns the file of the kind document that defines id.
// TRLC-LINKS: REQ-EMG-213, REQ-EMG-215
func (s DocumentSources) EntityFile(kind, id string) (string, bool) {
	pos, ok := s[kind].IDs[strings.TrimSpace(id)]
	return pos.File, ok
}

// Entity returns the document kind and position of the item that defines id,
// in DocumentKinds order.
// TRLC-LINKS: REQ-EMG-213
func (s DocumentSources) Entity(id string) (string, Position, bool) {
	for _, kind := range DocumentKinds {
		if pos, ok := s[kind].IDs[strings.TrimSpace(id)]; ok {
			return kind, pos, true
		}
	}
	return "", Position{}, false
}

// AllFiles returns the files of every document, in DocumentKinds order.
// TRLC-LINKS: REQ-EMG-213
func (s DocumentSources) AllFiles() []string {
	var out []string
	for _, kind := range DocumentKinds {
		out = append(out, s[kind].Files...)
	}
	return out
}

// Rebase returns the sources with every file path mapped by fn.
// TRLC-LINKS: REQ-EMG-214
func (s DocumentSources) Rebase(fn func(string) string) DocumentSources {
	out := DocumentSources{}
	for kind, src := range s {
		rebased := DocumentSource{IDs: map[string]Position{}, Paths: map[string]Position{}}
		for _, file := range src.Files {
			rebased.Files = append(rebased.Files, fn(file))
		}
		for id, pos := range src.IDs {
			pos.File = fn(pos.File)
			rebased.IDs[id] = pos
		}
		for p, pos := range src.Paths {
			pos.File = fn(pos.File)
			rebased.Paths[p] = pos
		}
		out[kind] = rebased
	}
	return out
}

// DocumentPart is one file of a document: its path, as named in errors and
// positions, and its content.
type DocumentPart struct {
	Path string
	Data []byte
}

// parsedPart is a DocumentPart with its top-level mapping.
type parsedPart struct {
	DocumentPart
	root *yaml.Node
}

// ReadDocumentParts reads the files of a document.
// TRLC-LINKS: REQ-EMG-212
func ReadDocumentParts(files []string) ([]DocumentPart, error) {
	parts := make([]DocumentPart, 0, len(files))
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", file, err)
		}
		parts = append(parts, DocumentPart{Path: file, Data: data})
	}
	return parts, nil
}

// DecodeDocument merges the parts of one document of kind, validates the
// merged document against the CUE schema of out and decodes it strictly into
// out. It returns where each element of the merged document comes from.
// TRLC-LINKS: REQ-EMG-212, REQ-EMG-213
func DecodeDocument(kind string, parts []DocumentPart, out any) (DocumentSource, error) {
	parsed, err := parseParts(parts, out)
	if err != nil {
		return DocumentSource{}, err
	}
	merged, source, err := mergeParts(kind, parsed)
	if err != nil {
		return DocumentSource{}, err
	}
	if err := validateCanonicalParts(parts, out); err != nil {
		return DocumentSource{}, err
	}
	if err := decodeStrict(merged, out); err != nil {
		return DocumentSource{}, fmt.Errorf("decode %s: %w", describeParts(parts), err)
	}
	return source, nil
}

// describeParts names the files of a document in an error.
// TRLC-LINKS: REQ-EMG-212
func describeParts(parts []DocumentPart) string {
	if len(parts) == 1 {
		return parts[0].Path
	}
	names := make([]string, 0, len(parts))
	for _, p := range parts {
		names = append(names, p.Path)
	}
	return strings.Join(names, ", ")
}

// parseParts checks the schema version of every part and parses it into its
// top-level mapping.
// TRLC-LINKS: REQ-EMG-212
func parseParts(parts []DocumentPart, out any) ([]parsedPart, error) {
	parsed := make([]parsedPart, 0, len(parts))
	for _, part := range parts {
		if err := checkSchemaVersion(part.Path, part.Data, out); err != nil {
			return nil, err
		}
		root, err := parseSingleMapping(part.Data)
		if err != nil {
			return nil, fmt.Errorf("decode %s: %w", part.Path, err)
		}
		parsed = append(parsed, parsedPart{DocumentPart: part, root: root})
	}
	return parsed, nil
}

// parseSingleMapping parses data, which must be one YAML document holding a
// mapping (an empty document is an empty mapping).
// TRLC-LINKS: REQ-EMG-001, REQ-EMG-212
func parseSingleMapping(data []byte) (*yaml.Node, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	var doc yaml.Node
	if err := dec.Decode(&doc); err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	if err := ensureSingleYAMLDocument(dec); err != nil {
		return nil, err
	}
	if len(doc.Content) == 0 {
		return &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}, nil
	}
	root := doc.Content[0]
	if root.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("line %d: the document must be a mapping", root.Line)
	}
	return root, nil
}

// decodeStrict decodes a merged mapping into out, refusing unknown fields.
// TRLC-LINKS: REQ-EMG-212
func decodeStrict(root *yaml.Node, out any) error {
	data, err := yaml.Marshal(&yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{root}})
	if err != nil {
		return err
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(out); err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}

// documentMerger merges the parts of one document and records the sources;
// file is the part being merged.
type documentMerger struct {
	kind    string
	file    string
	source  DocumentSource
	listIDs map[string]map[string]Position
}

// yamlEntry is one key of a mapping with its value.
type yamlEntry struct{ key, value *yaml.Node }

// itemIndex is the index of a list item in the merged list and in its file.
type itemIndex struct{ merged, local int }

// mergeParts merges the top-level mappings of the parts, in order, into one.
// The extension document defines no ID: an id in its values is data
// (ADR-EMG-300), so its IDs are not collected.
// TRLC-LINKS: REQ-EMG-212, REQ-EMG-213, REQ-EMG-358
func mergeParts(kind string, parts []parsedPart) (*yaml.Node, DocumentSource, error) {
	m := &documentMerger{kind: kind, listIDs: map[string]map[string]Position{},
		source: DocumentSource{IDs: map[string]Position{}, Paths: map[string]Position{}}}
	merged := &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
	for _, part := range parts {
		m.file = part.Path
		m.source.Files = append(m.source.Files, part.Path)
		if kind != ExtensionDocumentKind {
			collectIDs(part.Path, part.root, m.source.IDs)
		}
		if err := m.mapping("", merged, part.root); err != nil {
			return nil, DocumentSource{}, err
		}
	}
	return merged, m.source, nil
}

// mapping merges the keys of from into into.
// TRLC-LINKS: REQ-EMG-212
func (m *documentMerger) mapping(prefix string, into, from *yaml.Node) error {
	for i := 0; i+1 < len(from.Content); i += 2 {
		if err := m.mergeKey(prefix, into, yamlEntry{from.Content[i], from.Content[i+1]}); err != nil {
			return err
		}
	}
	return nil
}

// mergeKey adds a key the merged mapping does not have yet, or merges its
// value into the one an earlier file set.
// TRLC-LINKS: REQ-EMG-212
func (m *documentMerger) mergeKey(prefix string, into *yaml.Node, e yamlEntry) error {
	keyPath := joinYAMLPath(prefix, e.key.Value)
	if at := mappingIndex(into, e.key.Value); at >= 0 {
		return m.mergeValue(keyPath, into.Content[at+1], e)
	}
	into.Content = append(into.Content, e.key, e.value)
	return m.recordNew(keyPath, e)
}

// mergeValue merges the value of a key that an earlier file set too:
// mappings key by key, lists by concatenation; schemaVersion, equal in every
// file, stays; anything else is set twice.
// TRLC-LINKS: REQ-EMG-212, REQ-EMG-213
func (m *documentMerger) mergeValue(keyPath string, into *yaml.Node, e yamlEntry) error {
	switch {
	case keyPath == "schemaVersion":
		return nil
	case into.Kind == yaml.MappingNode && e.value.Kind == yaml.MappingNode:
		return m.mapping(keyPath, into, e.value)
	case into.Kind == yaml.SequenceNode && e.value.Kind == yaml.SequenceNode:
		return m.sequence(keyPath, into, e.value)
	}
	first := m.source.Paths[keyPath]
	return fmt.Errorf("%s:%d:%d: %s document: %s is already set at %s:%d:%d; a key whose value is not a mapping or a list in both files is set in one file only",
		m.file, e.key.Line, e.key.Column, m.kind, keyPath, first.File, first.Line, first.Column)
}

// recordNew records a key a file adds to the merged document, with the keys
// of its mappings and the items of its lists.
// TRLC-LINKS: REQ-EMG-212, REQ-EMG-213
func (m *documentMerger) recordNew(keyPath string, e yamlEntry) error {
	m.source.Paths[keyPath] = Position{File: m.file, Line: e.key.Line, Column: e.key.Column, Path: keyPath}
	switch e.value.Kind {
	case yaml.MappingNode:
		return m.recordKeys(keyPath, e.value)
	case yaml.SequenceNode:
		return m.recordItems(keyPath, e.value)
	}
	return nil
}

// recordKeys records every key of a new mapping.
// TRLC-LINKS: REQ-EMG-212, REQ-EMG-213
func (m *documentMerger) recordKeys(keyPath string, mapping *yaml.Node) error {
	for i := 0; i+1 < len(mapping.Content); i += 2 {
		key := mapping.Content[i]
		if err := m.recordNew(joinYAMLPath(keyPath, key.Value), yamlEntry{key, mapping.Content[i+1]}); err != nil {
			return err
		}
	}
	return nil
}

// recordItems records every item of a new list.
// TRLC-LINKS: REQ-EMG-212, REQ-EMG-213
func (m *documentMerger) recordItems(keyPath string, list *yaml.Node) error {
	for i, item := range list.Content {
		if err := m.recordItem(keyPath, itemIndex{merged: i, local: i}, item); err != nil {
			return err
		}
	}
	return nil
}

// sequence appends the items of from to into.
// TRLC-LINKS: REQ-EMG-212
func (m *documentMerger) sequence(keyPath string, into, from *yaml.Node) error {
	for local, item := range from.Content {
		if err := m.recordItem(keyPath, itemIndex{merged: len(into.Content), local: local}, item); err != nil {
			return err
		}
		into.Content = append(into.Content, item)
	}
	return nil
}

// recordItem records one item of a merged list and refuses an id another
// file of the document already defines in the list.
// TRLC-LINKS: REQ-EMG-212, REQ-EMG-213
func (m *documentMerger) recordItem(listPath string, at itemIndex, item *yaml.Node) error {
	pos := Position{File: m.file, Line: item.Line, Column: item.Column, Path: listPath + "[" + strconv.Itoa(at.local) + "]"}
	m.source.Paths[listPath+"["+strconv.Itoa(at.merged)+"]"] = pos
	id := itemID(item)
	if id == "" {
		return nil
	}
	ids := m.idsOf(listPath)
	first, defined := ids[id]
	if !defined {
		ids[id] = pos
		return nil
	}
	if first.File == m.file {
		return nil
	}
	return fmt.Errorf("%s:%d:%d: %s document: %s %s is already defined at %s:%d:%d; an id is defined in one file only",
		m.file, item.Line, item.Column, m.kind, listPath, id, first.File, first.Line, first.Column)
}

// idsOf is the set of the ids the items of a merged list define.
// TRLC-LINKS: REQ-EMG-213
func (m *documentMerger) idsOf(listPath string) map[string]Position {
	ids := m.listIDs[listPath]
	if ids == nil {
		ids = map[string]Position{}
		m.listIDs[listPath] = ids
	}
	return ids
}

// collectIDs records the position of every mapping with an id below node,
// keeping the first one of an id.
// TRLC-LINKS: REQ-EMG-213
func collectIDs(file string, node *yaml.Node, into map[string]Position) {
	if id := itemID(node); id != "" {
		if _, seen := into[id]; !seen {
			into[id] = Position{File: file, Line: node.Line, Column: node.Column}
		}
	}
	for _, child := range childValues(node) {
		collectIDs(file, child, into)
	}
}

// childValues are the values of a mapping or the items of a list.
// TRLC-LINKS: REQ-EMG-213
func childValues(node *yaml.Node) []*yaml.Node {
	if node.Kind == yaml.SequenceNode {
		return node.Content
	}
	if node.Kind != yaml.MappingNode {
		return nil
	}
	values := make([]*yaml.Node, 0, len(node.Content)/2)
	for i := 1; i < len(node.Content); i += 2 {
		values = append(values, node.Content[i])
	}
	return values
}

// itemID is the trimmed scalar id of a mapping, or "".
// TRLC-LINKS: REQ-EMG-212
func itemID(node *yaml.Node) string {
	if node.Kind != yaml.MappingNode {
		return ""
	}
	at := mappingIndex(node, "id")
	if at < 0 || node.Content[at+1].Kind != yaml.ScalarNode {
		return ""
	}
	return strings.TrimSpace(node.Content[at+1].Value)
}

// mappingIndex is the index of key in the content of a mapping, or -1.
// TRLC-LINKS: REQ-EMG-212
func mappingIndex(node *yaml.Node, key string) int {
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return i
		}
	}
	return -1
}

// joinYAMLPath appends a key to a YAML path.
// TRLC-LINKS: REQ-EMG-212
func joinYAMLPath(prefix, key string) string {
	if prefix == "" {
		return key
	}
	return prefix + "." + key
}
