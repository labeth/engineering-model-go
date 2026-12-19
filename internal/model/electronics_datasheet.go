// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

import (
	"fmt"
	"regexp"
	"strings"
)

// The datasheets of the parts and the source of their values (ADR-EMG-337).
// A part carries values read from its datasheet, grouped as the datasheet
// groups them: each supply pin rating, the thermal data, the regulator data
// and the I2C address. Each group says in its Source where its values were
// read, who read them and who checked them, so a reviewer of the design sees
// which numbers someone claims to have read, where to look them up and which
// of them nobody has checked yet.

// Datasheet is a document the values of parts come from (DS-*): a
// datasheet, an errata sheet, a reference manual, an application note, a
// standard or a tool export (Kind), with its title, maker, document number,
// revision and date as printed, where it is published (URL), the path and
// sha256 of a pinned copy in the model folder (File, SHA256) and the MPNs or
// ordering-code patterns it covers.
// TRLC-LINKS: REQ-EMG-374
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Datasheet struct {
	ID           string   `yaml:"id" json:"id"`
	Kind         string   `yaml:"kind" json:"kind"`
	Title        string   `yaml:"title" json:"title"`
	Manufacturer string   `yaml:"manufacturer,omitempty" json:"manufacturer,omitempty"`
	Number       string   `yaml:"number,omitempty" json:"number,omitempty"`
	Revision     string   `yaml:"revision" json:"revision"`
	Date         string   `yaml:"date,omitempty" json:"date,omitempty"`
	URL          string   `yaml:"url,omitempty" json:"url,omitempty"`
	File         string   `yaml:"file,omitempty" json:"file,omitempty"`
	SHA256       string   `yaml:"sha256,omitempty" json:"sha256,omitempty"`
	Covers       []string `yaml:"covers,omitempty" json:"covers,omitempty"`
	Description  string   `yaml:"description,omitempty" json:"description,omitempty"`
}

// ValueSource says where the values of a group were read: the datasheet
// record (Doc; the part's datasheet when empty), the 1-based page index of
// the PDF (Page; Label is the printed page number when it differs), the
// table or figure (Ref), the row as printed (Row), the row text verbatim
// (Quote) and whether the values were read off a graph (FromGraph); who
// extracted them (By: human, ai or tool) with the model or tool (Agent),
// and the person who checked them against the page (Verified).
// TRLC-LINKS: REQ-EMG-374
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type ValueSource struct {
	Doc       string         `yaml:"doc,omitempty" json:"doc,omitempty"`
	Page      int            `yaml:"page,omitempty" json:"page,omitempty"`
	Label     string         `yaml:"label,omitempty" json:"label,omitempty"`
	Ref       string         `yaml:"ref,omitempty" json:"ref,omitempty"`
	Row       string         `yaml:"row,omitempty" json:"row,omitempty"`
	Quote     string         `yaml:"quote,omitempty" json:"quote,omitempty"`
	FromGraph bool           `yaml:"fromGraph,omitempty" json:"fromGraph,omitempty"`
	By        string         `yaml:"by" json:"by"`
	Agent     string         `yaml:"agent,omitempty" json:"agent,omitempty"`
	Verified  *ValueVerified `yaml:"verified,omitempty" json:"verified,omitempty"`
}

// ValueVerified is the person who checked a source's values against the
// page, and the date (YYYY-MM-DD). Only a person sets it; no tool of the
// engine writes it.
// TRLC-LINKS: REQ-EMG-374, REQ-EMG-380, REQ-EMG-381
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type ValueVerified struct {
	By string `yaml:"by" json:"by"`
	On string `yaml:"on" json:"on"`
}

// The extractors of a value source (ValueSource.By).
const (
	SourceByHuman = "human"
	SourceByAI    = "ai"
	SourceByTool  = "tool"
)

// ValueEvidence is how solid the source of a value group is.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type ValueEvidence string

// The evidence of a value group: verified (extracted by a tool, or checked
// by a person), unverified (extracted by a person or an AI agent and not
// checked) and assumed (no source).
const (
	ValueEvidenceVerified   ValueEvidence = "verified"
	ValueEvidenceUnverified ValueEvidence = "unverified"
	ValueEvidenceAssumed    ValueEvidence = "assumed"
)

// The value groups of a part.
const (
	ValueGroupSupplyPin = "supplyPins"
	ValueGroupThermal   = "thermal"
	ValueGroupRegulator = "regulator"
	ValueGroupI2C       = "i2c"
)

// Evidence is the evidence of the source: assumed for a nil source,
// verified for a tool or a person's check, else unverified.
// TRLC-LINKS: REQ-EMG-378
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (s *ValueSource) Evidence() ValueEvidence {
	switch {
	case s == nil:
		return ValueEvidenceAssumed
	case s.Verified != nil || strings.TrimSpace(s.By) == SourceByTool:
		return ValueEvidenceVerified
	}
	return ValueEvidenceUnverified
}

// SourceDoc is the datasheet record a source names: its doc, else the
// part's datasheet; "" for a nil source or when neither is set.
// TRLC-LINKS: REQ-EMG-374, REQ-EMG-378
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (p Part) SourceDoc(s *ValueSource) string {
	if s == nil {
		return ""
	}
	if doc := strings.TrimSpace(s.Doc); doc != "" {
		return doc
	}
	return strings.TrimSpace(p.Datasheet)
}

// Datasheet returns the datasheet record of the ID.
// TRLC-LINKS: REQ-EMG-374, REQ-EMG-378
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (e ElectronicsModel) Datasheet(id string) (Datasheet, bool) {
	id = strings.TrimSpace(id)
	for _, d := range e.Datasheets {
		if id != "" && strings.TrimSpace(d.ID) == id {
			return d, true
		}
	}
	return Datasheet{}, false
}

// CoversMPN reports whether the record covers the MPN: true when it lists no
// covers, else when a pattern matches the whole MPN, compared without case,
// * matching any run of characters (a slash too) and ? any one character.
// TRLC-LINKS: REQ-EMG-377
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (d Datasheet) CoversMPN(mpn string) bool {
	if len(d.Covers) == 0 {
		return true
	}
	for _, pattern := range d.Covers {
		if coverPattern(pattern).MatchString(strings.TrimSpace(mpn)) {
			return true
		}
	}
	return false
}

// coverPattern is the regular expression of a covers pattern.
// TRLC-LINKS: REQ-EMG-377
// ENGMODEL-LINKS: FU-MODEL-LOADER
func coverPattern(pattern string) *regexp.Regexp {
	quoted := regexp.QuoteMeta(strings.TrimSpace(pattern))
	quoted = strings.NewReplacer(`\*`, ".*", `\?`, ".").Replace(quoted)
	return regexp.MustCompile("(?i)^" + quoted + "$")
}

// PartValueSource is one value group of a part with its source: the part,
// the path of the group (below the part from Part.ValueSources, from the
// document root from ElectronicsModel.PartValueSources), the group
// (ValueGroupSupplyPin, ValueGroupThermal, ValueGroupRegulator or
// ValueGroupI2C), the pin of a supply pin, the source, the datasheet record
// it names (Doc; Datasheet once resolved, nil when the model lacks it) and
// its evidence.
// TRLC-LINKS: REQ-EMG-378
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type PartValueSource struct {
	Part      string        `json:"part"`
	Path      string        `json:"path"`
	Group     string        `json:"group"`
	Pin       string        `json:"pin,omitempty"`
	Source    *ValueSource  `json:"source,omitempty"`
	Doc       string        `json:"doc,omitempty"`
	Datasheet *Datasheet    `json:"datasheet,omitempty"`
	Evidence  ValueEvidence `json:"evidence"`
}

// ValueSources lists the value groups of the part in model order (each
// supply pin entry, then thermal, regulator and i2c), with the path below
// the part; a part without value groups gives none. Datasheet is left nil:
// ElectronicsModel.PartValueSources resolves it.
// TRLC-LINKS: REQ-EMG-378
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (p Part) ValueSources() []PartValueSource {
	var out []PartValueSource
	for j, pin := range p.SupplyPins {
		row := p.valueSource(fmt.Sprintf("%s[%d]", ValueGroupSupplyPin, j), ValueGroupSupplyPin, pin.Source)
		row.Pin = pin.Pin
		out = append(out, row)
	}
	if p.Thermal != nil {
		out = append(out, p.valueSource(ValueGroupThermal, ValueGroupThermal, p.Thermal.Source))
	}
	if p.Regulator != nil {
		out = append(out, p.valueSource(ValueGroupRegulator, ValueGroupRegulator, p.Regulator.Source))
	}
	if p.I2C != nil {
		out = append(out, p.valueSource(ValueGroupI2C, ValueGroupI2C, p.I2C.Source))
	}
	return out
}

// valueSource is the row of one value group of the part.
// TRLC-LINKS: REQ-EMG-378
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (p Part) valueSource(path, group string, s *ValueSource) PartValueSource {
	return PartValueSource{Part: p.ID, Path: path, Group: group, Source: s, Doc: p.SourceDoc(s), Evidence: s.Evidence()}
}

// PartValueSources lists the value groups of every part in model order,
// with the path from the document root (electronics.parts[i].<group>) and
// the datasheet record each source names.
// TRLC-LINKS: REQ-EMG-378
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (e ElectronicsModel) PartValueSources() []PartValueSource {
	var out []PartValueSource
	for i, p := range e.Parts {
		for _, row := range p.ValueSources() {
			out = append(out, e.resolved(fmt.Sprintf("electronics.parts[%d].", i), row))
		}
	}
	return out
}

// resolved is a row with the path from the document root and the
// datasheet record its doc names.
// TRLC-LINKS: REQ-EMG-378
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (e ElectronicsModel) resolved(prefix string, row PartValueSource) PartValueSource {
	row.Path = prefix + row.Path
	if d, ok := e.Datasheet(row.Doc); ok {
		row.Datasheet = &d
	}
	return row
}
