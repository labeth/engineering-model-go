// ENGMODEL-OWNER-UNIT: FU-ALLOCATION-TRACE

// Package reqlinks evaluates the requirement links of a using system
// against the dependency content it resolved, and compares the meaning of a
// contract item between two versions. A contract item is a
// contract.provides capability (CAP-*) or a contract.assumptions assumption
// of use (AOU-*), together with the requirements that realize it. A link
// records the dependency version it was reviewed at (decision D23):
// published versions are immutable, so the pinned version is the review
// record, and engws bump compares the item's meaning between the pinned and
// the new version.
//
// The model check compares no content: a pin other than the dependency pin in
// engmod.yml is link.version_mismatch, an item missing at the published
// dependency pin is link.broken, and a dependency resolved from a workspace
// replacement (a checkout, not a version) raises no link finding at all, so
// editing a child in a workspace never churns its users. Review happens when a
// dependency is bumped, with the engws commands (engws -h; the fixture is
// examples/requirement-links):
//
//	engws link add --parent REQ-SYS-002 encoder::CAP-A-1
//	  writes a claimed link pinned to the dependency version, after checking
//	  that the parent exists and the child is a published capability or
//	  assumption of use at that version (workspace off); prints
//	  "engws: added LNK-SYS-002-ENCODER-2 REQ-SYS-002 -> encoder::CAP-A-1
//	  (v0.1.0, claimed); review it with engws review-links --accept ..."
//	engws bump <repo> <alias> <version>
//	  moves the pin, then compares each link on the alias by meaning: the
//	  item's kind, text and verification criteria and each realizing
//	  requirement's text and verification criteria; status, notes,
//	  criticality, verification methods, title and tags are not compared.
//	  The same meaning moves pinned.version (moved); a changed meaning, a
//	  pinned version that cannot be resolved (review) or an item gone at the
//	  new version (broken) keeps the old pin. Lines look like
//	    review LNK-SYS-001-ENCODER (encoder::CAP-A-1: REQ-A-001 text)
//	    moved LNK-SYS-002-ENCODER v0.2.0 -> v0.3.0
//	engws review-links [--show]
//	  lists the links that need review, one line each, for example
//	    LNK-SYS-001-ENCODER encoder::CAP-A-1: version_mismatch (pinned v0.2.0,
//	    dependency v0.3.0): changed REQ-A-001 text
//	  --show adds the parent requirement and the item with its realizing
//	  requirements before and after, the changed lines marked - and +.
//	engws review-links --accept LNK-SYS-001-ENCODER --by ACT-SYSTEM-OWNER \
//	    --rationale "Two sentences per epoch still give one position per epoch."
//	  sets pinned.version to the dependency pin, reviewedBy, reviewedOn, the
//	  rationale and status accepted, changing only those lines; the actor must
//	  be in architecture.actors and a broken link cannot be accepted.
//
// An accepted link without a model actor in reviewedBy or a calendar date in
// reviewedOn is link.review_unrecorded; only accepted links at the dependency
// pin count toward the trace roll-up of the system requirement.
// pinned.fingerprint is removed: a link that carries it fails the load with
// the schema error field not allowed.
package reqlinks

import (
	"bytes"
	"encoding/json"
	"sort"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/textutil"
)

// Kind is the kind of a contract item.
type Kind string

const (
	// KindCapability is a contract.provides entry of kind capability.
	KindCapability Kind = "capability"
	// KindAssumption is a contract.assumptions assumption of use.
	KindAssumption Kind = "assumption"
)

// Realizer is a requirement that names a contract item in realizes.
// Text and VerificationCriteria are its meaning; the other fields are shown
// in reviews and the trace but never compared (D23).
// TRLC-LINKS: REQ-EMG-095
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
type Realizer struct {
	ID                   string
	Text                 string
	Notes                string
	VerificationCriteria string
	VerificationMethods  []string
	Criticality          string
	Status               string
}

// Item is a contract item with its realizing requirements.
// TRLC-LINKS: REQ-EMG-095
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
type Item struct {
	ID                   string
	Kind                 Kind
	Text                 string
	VerificationCriteria string
	Realizers            []Realizer
}

// meaningEntry and meaningRealizer fix the field order and names of the
// meaning serialization.
type meaningEntry struct {
	ID                   string `json:"id"`
	Kind                 string `json:"kind"`
	Text                 string `json:"text"`
	VerificationCriteria string `json:"verificationCriteria"`
}

type meaningRealizer struct {
	ID                   string `json:"id"`
	Text                 string `json:"text"`
	VerificationCriteria string `json:"verificationCriteria"`
}

type meaningDocument struct {
	Item      meaningEntry      `json:"item"`
	Realizers []meaningRealizer `json:"realizers"`
}

// normalize collapses every run of whitespace to one space and trims; case
// is kept.
// TRLC-LINKS: REQ-EMG-095
func normalize(s string) string { return textutil.CollapseSpace(s) }

// meaningOf returns the normalized meaning of an item, realizers sorted by ID.
// TRLC-LINKS: REQ-EMG-095
func meaningOf(item Item) meaningDocument {
	doc := meaningDocument{
		Item: meaningEntry{
			ID: normalize(item.ID), Kind: normalize(string(item.Kind)),
			Text: normalize(item.Text), VerificationCriteria: normalize(item.VerificationCriteria),
		},
		Realizers: make([]meaningRealizer, 0, len(item.Realizers)),
	}
	for _, r := range item.Realizers {
		doc.Realizers = append(doc.Realizers, meaningRealizer{ID: normalize(r.ID), Text: normalize(r.Text), VerificationCriteria: normalize(r.VerificationCriteria)})
	}
	sort.SliceStable(doc.Realizers, func(i, j int) bool { return doc.Realizers[i].ID < doc.Realizers[j].ID })
	return doc
}

// ItemMeaning returns the meaning of a contract item as compact JSON
// {"item":{id,kind,text,verificationCriteria},"realizers":[{id,text,verificationCriteria}...]}
// with realizers sorted by id, every string whitespace-collapsed and
// trimmed, no HTML escaping and no trailing newline. The text of a
// capability is its note. A realizer's status, notes, criticality,
// verification methods, title, rationale, appliesTo, priority and tags are
// not part of it: they do not change what the item obliges (D23).
// TRLC-LINKS: REQ-EMG-095
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func ItemMeaning(item Item) []byte {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(meaningOf(item)) // a struct of strings always encodes
	return bytes.TrimSuffix(buf.Bytes(), []byte("\n"))
}

// SameMeaning reports whether two versions of a contract item have the same
// meaning (ItemMeaning).
// TRLC-LINKS: REQ-EMG-095, REQ-EMG-100
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func SameMeaning(before, after Item) bool {
	return bytes.Equal(ItemMeaning(before), ItemMeaning(after))
}

// MeaningChanges names each difference in meaning between two versions of
// an item: "item kind", "item text", "item verificationCriteria", then per
// realizer by ID "<ID> added", "<ID> removed", "<ID> text" or
// "<ID> verificationCriteria"; nil when the meaning is the same.
// TRLC-LINKS: REQ-EMG-095, REQ-EMG-100
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func MeaningChanges(before, after Item) []string {
	b, a := meaningOf(before), meaningOf(after)
	return append(itemMeaningChanges(b, a), realizerMeaningChanges(b, a)...)
}

// itemMeaningChanges names the differences of the item fields of two meanings.
// TRLC-LINKS: REQ-EMG-095, REQ-EMG-100
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func itemMeaningChanges(b, a meaningDocument) []string {
	var out []string
	if b.Item.Kind != a.Item.Kind {
		out = append(out, "item kind")
	}
	if b.Item.Text != a.Item.Text {
		out = append(out, "item text")
	}
	if b.Item.VerificationCriteria != a.Item.VerificationCriteria {
		out = append(out, "item verificationCriteria")
	}
	return out
}

// realizerMeaningChanges names, by sorted realizer ID, the realizers added,
// removed or changed between two meanings.
// TRLC-LINKS: REQ-EMG-095, REQ-EMG-100
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func realizerMeaningChanges(b, a meaningDocument) []string {
	old, now := realizerIndex(b.Realizers), realizerIndex(a.Realizers)
	ids := make([]string, 0, len(old)+len(now))
	for id := range old {
		ids = append(ids, id)
	}
	for id := range now {
		if _, dup := old[id]; !dup {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	var out []string
	for _, id := range ids {
		out = append(out, realizerDiff(id, old[id], now[id])...)
	}
	return out
}

// realizerIndex maps realizer ID to the realizer; a later duplicate wins.
// TRLC-LINKS: REQ-EMG-095, REQ-EMG-100
func realizerIndex(list []meaningRealizer) map[string]*meaningRealizer {
	index := make(map[string]*meaningRealizer, len(list))
	for i := range list {
		index[list[i].ID] = &list[i]
	}
	return index
}

// realizerDiff names the change of realizer id between was and is (nil when
// absent from that version).
// TRLC-LINKS: REQ-EMG-095, REQ-EMG-100
func realizerDiff(id string, was, is *meaningRealizer) []string {
	switch {
	case was == nil:
		return []string{id + " added"}
	case is == nil:
		return []string{id + " removed"}
	}
	var out []string
	if was.Text != is.Text {
		out = append(out, id+" text")
	}
	if was.VerificationCriteria != is.VerificationCriteria {
		out = append(out, id+" verificationCriteria")
	}
	return out
}

// SortedRealizers returns a copy of realizers sorted by ID.
// TRLC-LINKS: REQ-EMG-097, REQ-EMG-105, REQ-EMG-107
func SortedRealizers(in []Realizer) []Realizer {
	out := append([]Realizer(nil), in...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// ItemsFromBundle returns every contract item of a model by local ID: each
// contract.provides capability and each assumption of use, with the
// requirements that realize it in requirement order. Interface entries are
// not contract items.
// TRLC-LINKS: REQ-EMG-091, REQ-EMG-095
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func ItemsFromBundle(bundle model.Bundle) map[string]Item {
	items := declaredItems(bundle)
	for _, r := range bundle.Requirements.Requirements {
		attachRealizer(items, r)
	}
	return items
}

// declaredItems returns the capabilities and assumptions of use of a model
// by ID, without realizers.
// TRLC-LINKS: REQ-EMG-091, REQ-EMG-095
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func declaredItems(bundle model.Bundle) map[string]Item {
	items := map[string]Item{}
	declaredCapabilities(bundle, items)
	for _, a := range bundle.Architecture.Contract.Assumptions {
		if id := strings.TrimSpace(a.ID); id != "" {
			items[id] = Item{ID: id, Kind: KindAssumption, Text: a.Text, VerificationCriteria: a.VerificationCriteria}
		}
	}
	return items
}

// declaredCapabilities adds the capabilities the bundle provides to items.
// TRLC-LINKS: REQ-EMG-091, REQ-EMG-095
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func declaredCapabilities(bundle model.Bundle, items map[string]Item) {
	for _, entry := range bundle.Architecture.Contract.Provides {
		id := strings.TrimSpace(entry.ID)
		if id == "" || !strings.EqualFold(strings.TrimSpace(entry.Kind), string(KindCapability)) {
			continue
		}
		items[id] = Item{ID: id, Kind: KindCapability, Text: entry.Note}
	}
}

// attachRealizer adds requirement r to each item it realizes.
// TRLC-LINKS: REQ-EMG-091, REQ-EMG-095
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func attachRealizer(items map[string]Item, r model.Requirement) {
	realizer := Realizer{
		ID: strings.TrimSpace(r.ID), Text: r.Text, Notes: r.Notes, VerificationCriteria: r.VerificationCriteria,
		VerificationMethods: r.VerificationMethods, Criticality: r.Criticality, Status: r.Status,
	}
	for _, target := range RealizedItems(r) {
		if item, ok := items[target]; ok {
			item.Realizers = append(item.Realizers, realizer)
			items[target] = item
		}
	}
}

// RealizedItems returns the contract item IDs a requirement realizes: its
// realizes entries, without duplicates.
// TRLC-LINKS: REQ-EMG-090, REQ-EMG-091
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func RealizedItems(r model.Requirement) []string {
	var out []string
	seen := map[string]bool{}
	add := func(id string) {
		if id = strings.TrimSpace(id); id != "" && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	for _, target := range r.Realizes {
		add(target)
	}
	return out
}

// PublishedItems is ItemsFromBundle limited to what the publications expose:
// items selected in a publication's architecture list, each with only the
// realizing requirements selected in a publication's requirements list. A
// using system fingerprints this view, so it sees what it resolved and
// nothing the child keeps private.
// TRLC-LINKS: REQ-EMG-092, REQ-EMG-095
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
func PublishedItems(bundle model.Bundle, publications ...model.ManifestPublication) map[string]Item {
	architecture, requirements := map[string]bool{}, map[string]bool{}
	for _, p := range publications {
		addTrimmed(architecture, p.Architecture)
		addTrimmed(requirements, p.Requirements)
	}
	out := map[string]Item{}
	for id, item := range ItemsFromBundle(bundle) {
		if !architecture[id] {
			continue
		}
		item.Realizers = selectRealizers(item.Realizers, requirements)
		out[id] = item
	}
	return out
}

// addTrimmed sets each trimmed id in set.
// TRLC-LINKS: REQ-EMG-092, REQ-EMG-095
func addTrimmed(set map[string]bool, ids []string) {
	for _, id := range ids {
		set[strings.TrimSpace(id)] = true
	}
}

// selectRealizers keeps the realizers whose ID is in keep.
// TRLC-LINKS: REQ-EMG-092, REQ-EMG-095
func selectRealizers(in []Realizer, keep map[string]bool) []Realizer {
	realizers := in[:0:0]
	for _, r := range in {
		if keep[r.ID] {
			realizers = append(realizers, r)
		}
	}
	return realizers
}
