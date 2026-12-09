// workspace.cue validates the local workspace file engmod.work.yml
// (#WorkspaceDocument) and holds the types only that document uses.
package model

// #WorkspaceReplacement resolves one dependency module from a local checkout
// during multi-repository development; the published coordinates in
// engmod.yml stay unchanged. engws sync writes the file for the local
// checkouts under the workspace root.
#WorkspaceReplacement: {
	// module is the module path of the dependency, as engmod.yml names it.
	module: string & !=""
	// path is the checkout directory, relative to engmod.work.yml. It must stay
	// inside the workspace with its symlinks followed
	// (composition.workspace_path_escape, REQ-EMG-049), and its
	// cue.mod/module.cue must declare the same module.
	path: string & !=""
}

// #WorkspaceDocument is engmod.work.yml, placed in a common parent of the
// checkouts. The upward search refuses a workspace file that is
// world-writable or owned by another user (REQ-EMG-108); ENGMOD_WORK=<path>
// names one explicitly and ENGMOD_WORK=off ignores every workspace file.
#WorkspaceDocument: {
	schemaVersion: #SchemaVersion
	replacements: [...#WorkspaceReplacement]
}
