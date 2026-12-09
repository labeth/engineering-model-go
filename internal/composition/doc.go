// ENGMODEL-OWNER-UNIT: FU-SYSTEM-COMPOSITION

// Package composition composes a system of systems. A model declares exact
// dependencies in engmod.yml (alias, CUE module path, version and the
// publications it uses) and composes their selected publications from the
// subsystems and satisfactions of architecture.composition; requirement links
// to a dependency's contract items live in the reqLinks document. The package
// resolves the parent-to-child DAG, enforces the workspace boundary and
// acyclicity, and validates the bindings without modifying any subsystem.
// References are downward-only: a subsystem never knows its parents.
// Composition rejects floating or invalid versions, path escapes, cycles,
// missing manifests, unpublished targets and unsatisfied requirements.
//
// # Dependencies are CUE modules
//
// A dependency is a standard CUE module fetched from the OCI registry that
// CUE_REGISTRY selects and materialized under .engmod/modules. A module holds
// cue.mod/module.cue, engmod.yml and its domain documents. Its module file
// declares a source kind:
//
//	module: "models.example.com/company/security@v0"
//	language: version: "v0.17.0"
//	source: kind: "git"
//
// cue mod publish and engws stage refuse a module file without source
// (cue mod edit --source git adds it); this repository's own
// cue.mod/module.cue declares it, so a workspace with a checkout of the engine
// stages. Publish with the standard CUE workflow:
//
//	export CUE_REGISTRY=registry.example.com/company-models
//	cue mod tidy
//	cue mod publish v0.3.1
//
// # Workspaces
//
// For multi-repository local development, engmod.work.yml above the
// repositories lists replacements: a module path and the directory of its
// checkout. Published coordinates stay unchanged while those dependencies
// resolve from the sibling paths. engws sync writes the file for the
// checkouts under the root that are local (engws -h says when a checkout is
// local).
//
// Replacement paths must stay inside the workspace (the directory of
// engmod.work.yml), checked on the path with its symlinks followed, and the
// identity in their cue.mod/module.cue must match. This is deliberate
// (REQ-EMG-049): a workspace file redirects every dependency, so it may only
// name directories below its own. A workspace file in a shared temporary
// directory that names checkouts under a home directory, or a checkout reached
// through a symlink that points out of the workspace, is refused with
// composition.workspace_path_escape; the message names the path as written,
// where it resolves and the workspace directory. Put engmod.work.yml in a
// common parent of the checkouts instead. The upward search also refuses a
// workspace file that is world-writable or owned by another user
// (REQ-EMG-108); name a file you trust with ENGMOD_WORK=<path>.
//
// # Requirement links in the documents
//
// The architecture document shows the links in both directions. A system with
// requirement links gets a Requirement Links chapter: each requirement, its
// links with their state (version-mismatched, broken and claimed links are
// marked), the linked child items and the child requirements that realize
// them with their implementation and test status. A child that publishes
// contract items gets a Contract Items chapter (each item and its realizing
// requirements) and no list of users, also when it is rendered in a
// workspace. Only with engdoc --used-by (AsciiDocOptions.UsedBy) and an active
// workspace whose other checkouts link its items does it get a Used By
// section, computed at render time; never commit a document rendered that way
// into the child. The trace matrix and the MCP links.* and
// requirements.parents tools carry the same information.
//
// Upgrade the engine of every using system to v0.8.0 or later before a child
// publishes a release that uses realizes or contract.assumptions; older
// engines reject them.
//
// examples/coffee-fleet-ota-cloud-sample shows local composition and
// examples/atlas-industries a seven-repository company portfolio with two
// products reusing shared hardware and software, security, compliance and
// cloud modules through OCI coordinates.
package composition
