// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

// The write-back rule of a document split over files. A tool that edits an
// existing entity edits the file that defines its stable ID
// (DocumentSources.EntityFile). A new entity goes into the file the change
// names (model.patch names a file path as its document, a requirements delta
// names it in file:); without one, into the file of its owning unit: the
// first file, in load order, that defines an entity of the same unit; a
// document of one file takes it in that file. A document of several files
// with no entity of the unit is an error that asks for the file: the tool
// never guesses where a new unit goes.
//
// The owning unit of a requirement is its first appliesTo entry; the owning
// unit of a requirement link is the owning unit of its parent requirement.

import (
	"fmt"
	"strings"
)

// RequirementUnit is the owning unit of a requirement: its first appliesTo
// entry, or "".
// TRLC-LINKS: REQ-EMG-215
func RequirementUnit(r Requirement) string {
	for _, id := range r.AppliesTo {
		if id = strings.TrimSpace(id); id != "" {
			return id
		}
	}
	return ""
}

// LinkUnit is the owning unit of a requirement link: the owning unit of its
// parent requirement in b, or "".
// TRLC-LINKS: REQ-EMG-215
func (b Bundle) LinkUnit(l ReqLink) string {
	parent := strings.TrimSpace(l.Parent)
	for _, r := range b.Requirements.Requirements {
		if strings.TrimSpace(r.ID) == parent {
			return RequirementUnit(r)
		}
	}
	return ""
}

// NewEntityFile returns the file of the kind document that a new entity of
// the owning unit goes into (see the comment of the file). Only the
// requirements and reqLinks documents know the unit of their entities; for
// another kind, and for an empty unit, only a document of one file has an
// answer.
// TRLC-LINKS: REQ-EMG-215
func (b Bundle) NewEntityFile(kind, unit string) (string, error) {
	for _, id := range b.entitiesOfUnit(kind, unit) {
		if file, ok := b.Sources.EntityFile(kind, id); ok {
			return file, nil
		}
	}
	files := b.Sources.Files(kind)
	if len(files) == 1 {
		return files[0], nil
	}
	if unit == "" {
		return "", fmt.Errorf("documents.%s has %d files and the new entity has no owning unit: name the file", kind, len(files))
	}
	return "", fmt.Errorf("documents.%s has %d files and none defines an entity of %s: name the file", kind, len(files), unit)
}

// entitiesOfUnit returns, in document order, the IDs of the entities of kind
// whose owning unit is unit.
// TRLC-LINKS: REQ-EMG-215
func (b Bundle) entitiesOfUnit(kind, unit string) []string {
	if unit == "" {
		return nil
	}
	switch kind {
	case "requirements":
		return requirementsOfUnit(b.Requirements.Requirements, unit)
	case "reqLinks":
		return b.linksOfUnit(unit)
	}
	return nil
}

// requirementsOfUnit returns the IDs of the requirements of unit.
// TRLC-LINKS: REQ-EMG-215
func requirementsOfUnit(requirements []Requirement, unit string) []string {
	var ids []string
	for _, r := range requirements {
		if RequirementUnit(r) == unit {
			ids = append(ids, r.ID)
		}
	}
	return ids
}

// linksOfUnit returns the IDs of the requirement links of unit.
// TRLC-LINKS: REQ-EMG-215
func (b Bundle) linksOfUnit(unit string) []string {
	var ids []string
	for _, l := range b.ReqLinks.ReqLinks {
		if b.LinkUnit(l) == unit {
			ids = append(ids, l.ID)
		}
	}
	return ids
}
