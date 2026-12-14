// extensions.cue validates the optional extension document,
// documents.extensions in engmod.yml (#ExtensionDocument, ADR-EMG-300): data
// a module keeps beside its model for a tool of its own, such as how a page
// draws its records (colours, layout, ordering, the labels of codes). A
// module of any kind may name it.
//
// Each extension has a namespace (lower-case words joined by dots, given
// once per module: extension.namespace_duplicate), data about the module as
// a whole (module) and data per entity of this module (records), keyed by
// the entity's ID without alias: a record of a record document, a part of
// one (VS-X/STAGE, POL-X/1) or any other entity with a stable ID
// (extension.target_unknown when the module has none). The values are any
// YAML (maps, lists, scalars) and are passed through unchanged: the engine
// never interprets them and never reads references out of them. No
// publication exposes them.
package model

#Extension: {
	namespace:    =~"^[a-z][a-z0-9-]*(\\.[a-z][a-z0-9-]*)*$"
	description?: string
	module?: {...}
	records?: [string]: _
}

#ExtensionDocument: {
	schemaVersion: #SchemaVersion
	extensions: [...#Extension]
}
