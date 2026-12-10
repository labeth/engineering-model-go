// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

// The extension document, documents.extensions in engmod.yml (ADR-EMG-300):
// data that a module keeps beside its model for a tool of its own, such as
// how a page of the module draws its records (colours, layout, ordering,
// the labels of codes). Each extension has a namespace, optional data about
// the module as a whole and data per entity of the module, keyed by its ID.
// The engine passes the values through unchanged: it never interprets them
// and never reads references out of them, so they join no index. The
// validator checks only that a records key names an entity of the module
// (extension.target_unknown) and that no namespace is given twice
// (extension.namespace_duplicate).

import "fmt"

// ExtensionDocumentKind is the document kind of the extension document.
const ExtensionDocumentKind = "extensions"

// ExtensionDocument is the extension document (documents.extensions).
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type ExtensionDocument struct {
	SchemaVersion int         `yaml:"schemaVersion"`
	Extensions    []Extension `yaml:"extensions"`
}

// Extension is the data of one namespace: a description, data about the
// module (Module) and data per entity of the module (Records, keyed by its
// ID). Every value is a map, a list or a scalar as written; a mapping is a
// map[string]any at every depth.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Extension struct {
	Namespace   string         `yaml:"namespace"`
	Description string         `yaml:"description,omitempty"`
	Module      map[string]any `yaml:"module,omitempty"`
	Records     map[string]any `yaml:"records,omitempty"`
}

// normalize makes every mapping of the extension values a map[string]any,
// so the values encode as JSON as well as YAML: YAML decodes a mapping with
// a key that is not a string (1:, true:) as map[any]any.
// TRLC-LINKS: REQ-EMG-315
func (d *ExtensionDocument) normalize() {
	for i := range d.Extensions {
		e := &d.Extensions[i]
		e.Module = stringMap(e.Module)
		e.Records = stringMap(e.Records)
	}
}

// stringMap normalizes the values of a map; nil stays nil.
// TRLC-LINKS: REQ-EMG-315
func stringMap(m map[string]any) map[string]any {
	if m == nil {
		return nil
	}
	out := make(map[string]any, len(m))
	for k, v := range m {
		out[k] = normalizeValue(v)
	}
	return out
}

// normalizeValue normalizes one value: a mapping becomes a map[string]any
// with its keys written as text, a list keeps its order.
// TRLC-LINKS: REQ-EMG-315
func normalizeValue(v any) any {
	switch x := v.(type) {
	case map[string]any:
		return stringMap(x)
	case map[any]any:
		out := make(map[string]any, len(x))
		for k, item := range x {
			out[fmt.Sprint(k)] = normalizeValue(item)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, item := range x {
			out[i] = normalizeValue(item)
		}
		return out
	}
	return v
}
