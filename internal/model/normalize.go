// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

// Normalization proves that splitting a document over files loses nothing.
// The canonical form of a model is one YAML mapping: the manifest without its
// documents entry, and every document merged from its files, as plain data
// (no comments, quoting or key order), without schemaVersion, and with every
// list the files of a document share whose items all carry an id sorted by
// id. Splitting a document, merging it back or moving items between its files
// leaves the canonical form unchanged; changing any authored value changes it.
// The merged form is the loadable one-file-per-document model: engmod.yml
// with documents.<kind>: [model/<kind>.yml] and each document merged in load
// order, comments kept.

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"gopkg.in/yaml.v3"
)

// MergedDocument returns the files of one document merged into one YAML
// document, in load order, as the loader reads them.
// TRLC-LINKS: REQ-EMG-217
func MergedDocument(kind string, files []string) ([]byte, error) {
	parts, err := ReadDocumentParts(files)
	if err != nil {
		return nil, err
	}
	parsed, err := parseParts(parts, nil)
	if err != nil {
		return nil, err
	}
	merged, _, err := mergeParts(kind, parsed)
	if err != nil {
		return nil, err
	}
	return yaml.Marshal(&yaml.Node{Kind: yaml.DocumentNode, Content: []*yaml.Node{merged}})
}

// CanonicalModel loads the model of the manifest and returns its canonical
// form (see the comment of the file).
// TRLC-LINKS: REQ-EMG-217
func CanonicalModel(manifestPath string) ([]byte, error) {
	bundle, err := LoadBundle(manifestPath)
	if err != nil {
		return nil, err
	}
	out := map[string]any{}
	manifest, err := canonicalManifest(bundle.ManifestPath)
	if err != nil {
		return nil, err
	}
	out["manifest"] = manifest
	for _, kind := range DocumentKinds {
		if !bundle.Sources.Has(kind) {
			continue
		}
		data, err := MergedDocument(kind, bundle.Sources.Files(kind))
		if err != nil {
			return nil, err
		}
		if out[kind], err = canonicalData(data); err != nil {
			return nil, fmt.Errorf("%s: %w", kind, err)
		}
	}
	return yaml.Marshal(out)
}

// canonicalManifest is the manifest as plain data without its documents
// entry, which names files and not model content.
// TRLC-LINKS: REQ-EMG-217
func canonicalManifest(path string) (any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var manifest map[string]any
	if err := yaml.Unmarshal(data, &manifest); err != nil {
		return nil, err
	}
	delete(manifest, "documents")
	return manifest, nil
}

// canonicalData decodes a merged document into plain data, drops
// schemaVersion and sorts the shared lists by id.
// TRLC-LINKS: REQ-EMG-217
func canonicalData(data []byte) (any, error) {
	var document map[string]any
	if err := yaml.Unmarshal(data, &document); err != nil {
		return nil, err
	}
	delete(document, "schemaVersion")
	sortSharedLists(document)
	return document, nil
}

// sortSharedLists sorts, by id, every list reached through mappings whose
// items are all mappings with an id; the content of list items is left as it
// is (the order of flow steps or machine transitions is the model's).
// TRLC-LINKS: REQ-EMG-217
func sortSharedLists(node map[string]any) {
	for key, value := range node {
		switch v := value.(type) {
		case map[string]any:
			sortSharedLists(v)
		case []any:
			node[key] = sortedByID(v)
		}
	}
}

// sortedByID returns the items sorted by id when every item is a mapping
// with a string id, else the items as they are.
// TRLC-LINKS: REQ-EMG-217
func sortedByID(items []any) []any {
	ids := make([]string, len(items))
	for i, item := range items {
		m, isMap := item.(map[string]any)
		id, isString := m["id"].(string)
		if !isMap || !isString {
			return items
		}
		ids[i] = id
	}
	order := make([]int, len(items))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool { return ids[order[a]] < ids[order[b]] })
	sorted := make([]any, len(items))
	for i, at := range order {
		sorted[i] = items[at]
	}
	return sorted
}

// WriteMergedModel writes the merged form of the model of the manifest into
// dir: engmod.yml naming one file per document, model/<kind>.yml, and each
// document merged from its files. dir must not be the model's directory.
// TRLC-LINKS: REQ-EMG-217
func WriteMergedModel(manifestPath, dir string) error {
	bundle, err := LoadBundle(manifestPath)
	if err != nil {
		return err
	}
	if same, err := sameDirectory(filepath.Dir(bundle.ManifestPath), dir); err != nil || same {
		return fmt.Errorf("the merged model must be written to another directory than the model's (%s)", dir)
	}
	refs := mergedReferences(bundle.Sources)
	if err := writeMergedDocuments(bundle.Sources, refs, dir); err != nil {
		return err
	}
	manifest, err := manifestWithDocuments(bundle.ManifestPath, refs)
	if err != nil {
		return err
	}
	return writeModelFile(filepath.Join(dir, "engmod.yml"), manifest)
}

// mergedReferences names model/<kind>.yml for every document of sources.
// TRLC-LINKS: REQ-EMG-217
func mergedReferences(sources DocumentSources) DocumentReferences {
	refs := DocumentReferences{}
	for _, kind := range DocumentKinds {
		if sources.Has(kind) {
			refs.SetPatterns(kind, []string{"model/" + kind + ".yml"})
		}
	}
	return refs
}

// writeMergedDocuments writes every document of sources, merged from its
// files, to its one path of refs below dir.
// TRLC-LINKS: REQ-EMG-217
func writeMergedDocuments(sources DocumentSources, refs DocumentReferences, dir string) error {
	for _, kind := range DocumentKinds {
		if !sources.Has(kind) {
			continue
		}
		data, err := MergedDocument(kind, sources.Files(kind))
		if err != nil {
			return err
		}
		if err := writeModelFile(filepath.Join(dir, filepath.FromSlash(refs.Patterns(kind)[0])), data); err != nil {
			return err
		}
	}
	return nil
}

// sameDirectory reports whether a and b name the same directory; a b that
// does not exist yet is another directory.
// TRLC-LINKS: REQ-EMG-217
func sameDirectory(a, b string) (bool, error) {
	ia, err := os.Stat(a)
	if err != nil {
		return false, err
	}
	ib, err := os.Stat(b)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return os.SameFile(ia, ib), nil
}

// writeModelFile writes one file of a merged model with its directories.
// TRLC-LINKS: REQ-EMG-217
func writeModelFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

// manifestWithDocuments returns the manifest at path with its documents
// entry replaced by refs, every other key, comment and order kept.
// TRLC-LINKS: REQ-EMG-217
func manifestWithDocuments(path string, refs DocumentReferences) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	var documents yaml.Node
	if err := documents.Encode(refs); err != nil {
		return nil, err
	}
	for i := 1; i < len(documents.Content); i += 2 {
		documents.Content[i].Style = yaml.FlowStyle
	}
	root := doc.Content[0]
	if at := mappingIndex(root, "documents"); at >= 0 {
		root.Content[at+1] = &documents
	}
	return yaml.Marshal(&doc)
}
