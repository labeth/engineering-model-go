// reqlinks.cue validates the optional requirement links document, documents.reqLinks
// in engmod.yml (#ReqLinksDocument), and holds the types only that document uses.
package model

#ReqLinkPin: {
	// The dependency version the link was reviewed at; equal to the
	// dependency pin in engmod.yml once reviewed (decision D23).
	version: #ExactVersion
}

// #ReqLink is a requirement link from a local requirement to a contract item
// a dependency publishes: a capability (alias::CAP-*) or an assumption of use
// (alias::AOU-*). The direction is child to parent (ADR-EMG-022), and the link
// records the published version it was reviewed at (ADR-EMG-030).
#ReqLink: {
	id: #StableID
	// The local requirement the child capability realizes upward, which meets
	// requirement.no_parent; a link to a capability needs it
	// (link.parent_missing), and it must be a local requirement
	// (link.parent_unknown).
	parent?: #StableID
	// The published contract item, alias::ID; an item the dependency does not
	// publish is link.child_unpublished, one that does not exist at the pin is
	// link.broken.
	child: #NonEmpty & =~"^[a-z][a-z0-9-]*::[A-Z][A-Z0-9-]*$"
	// Local requirement, test or control IDs that show an assumption of use
	// holds; a published assumption without such a link is link.aou_unverified.
	evidence?: [...#NonEmpty]
	// The version reviewed; link.version_mismatch while it differs from the
	// dependency pin (engws review-links lists it, engws bump moves it when the
	// meaning is unchanged).
	pinned: #ReqLinkPin
	// claimed, as engws link add writes it (link.claimed_only), or accepted
	// after a review by a person (engws review-links --accept).
	status: "claimed" | "accepted"
	rationale?: string
	// The architecture.actors entry who reviewed an accepted link
	// (link.review_unrecorded when missing or unknown).
	reviewedBy?: string
	// The calendar date of that review.
	reviewedOn?: string & =~"^[0-9]{4}-[0-9]{2}-[0-9]{2}$"
}

#ReqLinksDocument: {
	schemaVersion: #SchemaVersion
	reqLinks: [...#ReqLink]
}
