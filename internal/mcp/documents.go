// ENGMODEL-OWNER-UNIT: FU-MCP-SERVER
package mcp

// The files of the manifest documents as model.diagnose and model.patch see
// them. A document may be split over several files (documents.<kind> lists
// paths and globs): a tool argument names a document by its kind, which is
// one file only when the document has one, or by the path of one of its
// files. A diagnostic of the merged document belongs to the file that writes
// the element its path names (model.DocumentSources).

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"

	goyaml "github.com/goccy/go-yaml"

	"github.com/labeth/engineering-model-go/internal/model"
)

// modelDocuments are the files of each manifest document kind, as clean slash
// paths relative to the model root, in load order.
type modelDocuments map[string][]string

// readManifestDocuments reads the manifest and resolves the files of its
// documents below the model root. An entry that is absolute or leaves the
// model root is refused.
// TRLC-LINKS: REQ-EMG-069, REQ-EMG-008, REQ-EMG-214
// ENGMODEL-LINKS: FU-MCP-SERVER, CTRL-MCP-PATH-BOUNDARY
func readManifestDocuments(manifestPath string) ([]byte, modelDocuments, error) {
	manifestBytes, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, nil, fmt.Errorf("read manifest: %w", err)
	}
	var manifest model.ManifestDocument
	if err := goyaml.Unmarshal(manifestBytes, &manifest); err != nil {
		return nil, nil, fmt.Errorf("decode manifest: %w", err)
	}
	if err := localDocumentPatterns(manifest.Documents); err != nil {
		return nil, nil, err
	}
	files, err := model.ResolveDocumentFiles(manifest.Documents, manifest.Module.Kind, model.DirMatcher(filepath.Dir(manifestPath)))
	if err != nil {
		return nil, nil, fmt.Errorf("manifest documents: %w", err)
	}
	return manifestBytes, modelDocuments(files), nil
}

// localDocumentPatterns refuses a documents entry that is not a local path.
// TRLC-LINKS: REQ-EMG-069, REQ-EMG-008
// ENGMODEL-LINKS: FU-MCP-SERVER, CTRL-MCP-PATH-BOUNDARY
func localDocumentPatterns(refs model.DocumentReferences) error {
	for _, kind := range model.DocumentKinds {
		if pattern, ok := firstNonLocal(refs.Patterns(kind)); ok {
			return fmt.Errorf("manifest document %s (%s) is outside the model root", kind, pattern)
		}
	}
	return nil
}

// firstNonLocal returns the first pattern that is not a local path.
// TRLC-LINKS: REQ-EMG-069, REQ-EMG-008
func firstNonLocal(patterns []string) (string, bool) {
	for _, pattern := range patterns {
		if !filepath.IsLocal(filepath.FromSlash(strings.TrimSpace(pattern))) {
			return pattern, true
		}
	}
	return "", false
}

// files returns every file of the documents.
// TRLC-LINKS: REQ-EMG-069, REQ-EMG-214
func (d modelDocuments) files() []string {
	var out []string
	for _, kind := range model.DocumentKinds {
		out = append(out, d[kind]...)
	}
	return out
}

// kindOf returns the kind of the document a file belongs to, or "".
// TRLC-LINKS: REQ-EMG-069, REQ-EMG-214
func (d modelDocuments) kindOf(rel string) string {
	for kind, files := range d {
		if slices.Contains(files, rel) {
			return kind
		}
	}
	return ""
}

// resolve maps a tool's document argument, a kind or the path of a file, to
// the kind and the file. A kind whose document has several files names no
// single file and is refused with the list of its files.
// TRLC-LINKS: REQ-EMG-069, REQ-EMG-214
// ENGMODEL-LINKS: FU-MCP-SERVER, CTRL-MCP-PATH-BOUNDARY, CTRL-STRICT-MCP-INPUT-SCHEMA
func (d modelDocuments) resolve(document string) (string, string, error) {
	document = strings.TrimSpace(document)
	if files, ok := d[document]; ok {
		if len(files) == 1 {
			return document, files[0], nil
		}
		return "", "", fmt.Errorf("model.diagnose document %q has %d files (%s); name the file", document, len(files), strings.Join(files, ", "))
	}
	cleaned := filepath.ToSlash(filepath.Clean(document))
	if kind := d.kindOf(cleaned); kind != "" {
		return kind, cleaned, nil
	}
	keys := make([]string, 0, len(d))
	for key := range d {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return "", "", fmt.Errorf("model.diagnose document %q is not a manifest document (use one of: %s, or its path)", document, strings.Join(keys, ", "))
}

// resolveEntity maps a model.patch document argument to the file to edit for
// the entity id: the file of a kind that defines id (sources come from the
// loaded model), else resolve.
// TRLC-LINKS: REQ-EMG-113, REQ-EMG-215
// ENGMODEL-LINKS: FU-MCP-SERVER, CTRL-MCP-PATH-BOUNDARY
func (d modelDocuments) resolveEntity(at patchDocument) (string, string, error) {
	kind := strings.TrimSpace(at.document)
	if len(d[kind]) > 1 {
		file, ok := at.sources.EntityFile(kind, at.id)
		if !ok {
			return "", "", fmt.Errorf("model.patch: no file of documents.%s defines %s", kind, at.id)
		}
		return kind, relativeToRoot(file, at.root), nil
	}
	return d.resolve(at.document)
}

// confineDocuments rejects document files that resolve, after symlinks,
// outside the model root.
// TRLC-LINKS: REQ-EMG-069, REQ-EMG-008
// ENGMODEL-LINKS: FU-MCP-SERVER, CTRL-MCP-PATH-BOUNDARY
func confineDocuments(root string, documents modelDocuments) error {
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return fmt.Errorf("resolve model root: %w", err)
	}
	for _, rel := range documents.files() {
		resolved, err := filepath.EvalSymlinks(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil {
			continue // a missing document is reported by the loader
		}
		if inside, err := filepath.Rel(realRoot, resolved); err != nil || !filepath.IsLocal(inside) {
			return fmt.Errorf("manifest document %s (%s) resolves outside the model root", documents.kindOf(rel), rel)
		}
	}
	return nil
}

// diagnosticFile returns the model-relative file a diagnostic belongs to, or
// "" when it names no document file (code, the canonical graph, the
// manifest): a file the path names, the only file of the document its path
// names, or the file that writes the element of a split document.
// TRLC-LINKS: REQ-EMG-069, REQ-EMG-214
// ENGMODEL-LINKS: FU-MCP-SERVER
func (r diagnoseRequest) diagnosticFile(path string) string {
	kind, yamlRoot, rest := splitDiagnosticPath(path)
	if kind == "" {
		return documentFileOf(path, r.root, r.documents)
	}
	if files := r.documents[kind]; len(files) == 1 {
		return files[0]
	}
	if pos, _, ok := locateSource(r.sources[kind], yamlRoot, rest); ok {
		return relativeToRoot(pos.File, r.root)
	}
	return ""
}

// documentFileOf returns the document file a file path or a "<file>#..."
// path names, or "".
// TRLC-LINKS: REQ-EMG-069, REQ-EMG-214
// ENGMODEL-LINKS: FU-MCP-SERVER
func documentFileOf(path, root string, documents modelDocuments) string {
	file := diagnosticFilePath(path)
	if file == "" {
		return ""
	}
	file = relativeToRoot(file, root)
	for _, rel := range documents.files() {
		if rel == file || strings.HasPrefix(path, rel+"#") {
			return rel
		}
	}
	return ""
}

// locateSource finds where the element of a diagnostic path (its YAML root
// and the rest, "[3].field" or "[REQ-ID].field") is written: by stable ID
// for an ID segment, else by the YAML path of the merged document. It
// returns the position and the rest of the path below it.
// TRLC-LINKS: REQ-EMG-214
// ENGMODEL-LINKS: FU-MCP-SERVER
func locateSource(source model.DocumentSource, yamlRoot, rest string) (model.Position, string, bool) {
	if id, below, ok := leadingIDSegment(rest); ok {
		pos, found := source.IDs[id]
		return pos, below, found
	}
	return source.Locate(yamlRoot + rest)
}

// leadingIDSegment splits a "[ID]rest" path whose first segment is a stable
// ID, not a list index.
// TRLC-LINKS: REQ-EMG-214
func leadingIDSegment(rest string) (string, string, bool) {
	end := strings.IndexByte(rest, ']')
	if !strings.HasPrefix(rest, "[") || end < 0 {
		return "", "", false
	}
	inner := rest[1:end]
	if _, err := strconv.Atoi(inner); err == nil {
		return "", "", false
	}
	return inner, rest[end+1:], true
}
