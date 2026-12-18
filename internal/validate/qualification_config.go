// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

// The configuration comparison of the qualification matrix (ADR-EMG-338):
// how the configuration of a run differs from the current one, the deltas
// that carry a result over and the dispositions the sensitivity table
// proposes for a suspect item. The current configuration is the baseline of
// the basis (product revision, firmware versions, enclosure) and each
// board's revision and release manifest in the electronics document.

import (
	"fmt"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// The change kinds the engine derives from two configurations.
const (
	changeProductRevision = "product_revision"
	changeBoardRevision   = "board_revision"
	changeFirmware        = "firmware"
	changeEnclosure       = "enclosure"
)

// scopedChanges lists how a configuration differs from the current one in
// the scope of an item: the one board, or with no board the product
// revision, firmware and enclosure against the basis baseline and every
// board of the configuration.
// TRLC-LINKS: REQ-EMG-393
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (m *matrixBuilder) scopedChanges(cfg *model.QualifiedConfiguration, basis *model.CertificationBasis, board string) []QualificationChange {
	var out []QualificationChange
	if board == "" && basis != nil && basis.Baseline != nil {
		out = append(out, valueChange{changeProductRevision, "product revision", cfg.Revision, basis.Baseline.Revision}.list()...)
		out = append(out, firmwareChanges(cfg.Firmware, basis.Baseline.Firmware)...)
		out = append(out, enclosureChange(cfg.Enclosure, basis.Baseline.Enclosure)...)
	}
	for _, bd := range cfg.Boards {
		if board == "" || strings.TrimSpace(bd.Board) == board {
			out = append(out, m.boardChanges(bd)...)
		}
	}
	return out
}

// valueChange is one value of a configuration, as tested and as it is
// now, with the kind of change and what the value is.
type valueChange struct{ kind, what, was, now string }

// list is the change of the value, none when either side is not known or
// both are the same.
// TRLC-LINKS: REQ-EMG-393
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (v valueChange) list() []QualificationChange {
	was, now := strings.TrimSpace(v.was), strings.TrimSpace(v.now)
	if was == "" || now == "" || was == now {
		return nil
	}
	return []QualificationChange{{Kind: v.kind, Text: fmt.Sprintf("%s %s, now %s", v.what, was, now)}}
}

// firmwareChanges are the firmware versions of a configuration that differ
// from the baseline's version of the same unit.
// TRLC-LINKS: REQ-EMG-393
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func firmwareChanges(tested, baseline []model.FirmwareVersion) []QualificationChange {
	now := map[string]string{}
	for _, f := range baseline {
		now[strings.TrimSpace(f.Unit)] = f.Version
	}
	var out []QualificationChange
	for _, f := range tested {
		unit := strings.TrimSpace(f.Unit)
		out = append(out, valueChange{changeFirmware, unit + " firmware", f.Version, now[unit]}.list()...)
	}
	return out
}

// enclosureChange is the change of the enclosure: another drawing or
// another revision of it.
// TRLC-LINKS: REQ-EMG-393
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func enclosureChange(tested, now *model.ExtRef) []QualificationChange {
	if tested == nil || now == nil {
		return nil
	}
	return valueChange{changeEnclosure, "enclosure", enclosureText(tested), enclosureText(now)}.list()
}

// enclosureText is an enclosure drawing and its revision.
// TRLC-LINKS: REQ-EMG-393
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func enclosureText(e *model.ExtRef) string {
	return strings.TrimSpace(e.Ref) + "@" + strings.TrimSpace(e.Version)
}

// boardChanges are the changes of one board of a configuration: its
// revision, and the release manifest it pins against the board's release
// folder now (none when the board has no release or its manifest cannot be
// read).
// TRLC-LINKS: REQ-EMG-393
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (m *matrixBuilder) boardChanges(bd model.QualifiedBoard) []QualificationChange {
	id := strings.TrimSpace(bd.Board)
	board := boardOf(m.b, id)
	if board == nil {
		return nil
	}
	out := valueChange{changeBoardRevision, id + " revision", bd.Revision, board.Revision}.list()
	pinned := strings.TrimSpace(bd.Manifest)
	if now := m.digest(*board); pinned != "" && now != pinned {
		out = append(out, QualificationChange{Kind: changeBoardRevision, Text: fmt.Sprintf("%s release manifest %s, now %s", id, shortDigest(pinned), shortDigest(now))})
	}
	return out
}

// digest is the sha256 of the board's release manifest now, or "none".
// TRLC-LINKS: REQ-EMG-393
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (m *matrixBuilder) digest(board model.Board) string {
	id := strings.TrimSpace(board.ID)
	if d, ok := m.digests[id]; ok {
		return d
	}
	d := "none"
	if board.Release != nil && m.b.ManifestPath != "" {
		if got, err := model.ReleaseManifestDigest(m.b.ManifestPath, board.Release.Dir); err == nil {
			d = got
		}
	}
	m.digests[id] = d
	return d
}

// shortDigest is a digest cut to sha256 and 12 hexadecimal digits.
// TRLC-LINKS: REQ-EMG-393
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func shortDigest(d string) string {
	if len(d) > len("sha256:")+12 {
		return d[:len("sha256:")+12]
	}
	return d
}

// carryingDelta is the first delta that a person accepted, that disposes of
// the item as unaffected, analysis or similarity and whose configuration
// (when it names one) is current in the item's scope, or "".
// TRLC-LINKS: REQ-EMG-393
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (m *matrixBuilder) carryingDelta(item, board, basis string) string {
	for _, d := range m.q.Deltas {
		if !m.acceptedByPerson(d.AcceptedBy) || !carriesItem(d, item) {
			continue
		}
		if d.Configuration == nil || len(m.scopedChanges(d.Configuration, m.basisByID(basis), board)) == 0 {
			return strings.TrimSpace(d.ID)
		}
	}
	return ""
}

// carriesItem reports whether a delta carries the item's result over.
// TRLC-LINKS: REQ-EMG-393
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func carriesItem(d model.QualificationDelta, item string) bool {
	for _, x := range d.Dispositions {
		if strings.TrimSpace(x.Item) == item && x.CarriesOver() {
			return true
		}
	}
	return false
}

// acceptedByPerson reports whether an acceptance record is complete and
// names a person.
// TRLC-LINKS: REQ-EMG-393, REQ-EMG-399
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (m *matrixBuilder) acceptedByPerson(rec *model.AcceptanceRecord) bool {
	if rec == nil || len(AcceptanceIncomplete(rec)) > 0 {
		return false
	}
	return m.refs.NotPerson(rec.Actor) == "" && len(m.refs.Problems(rec)) == 0
}

// proposals are the dispositions the accepted rows of the sensitivity
// table propose for a suspect item of the family, one per row whose change
// kind is among the item's changes.
// TRLC-LINKS: REQ-EMG-400
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (m *matrixBuilder) proposals(family string, changes []QualificationChange) []QualificationProposal {
	kinds := map[string]bool{}
	for _, c := range changes {
		kinds[c.Kind] = true
	}
	var out []QualificationProposal
	for _, s := range m.q.Sensitivity {
		if m.proposes(s, family, kinds) {
			out = append(out, QualificationProposal{Sensitivity: strings.TrimSpace(s.ID), Change: s.Change, Qualifier: strings.TrimSpace(s.Qualifier), Disposition: s.Disposition})
		}
	}
	return out
}

// proposes reports whether a sensitivity row proposes for an item of the
// family with changes of the kinds: an accepted row of the family and of
// one of the kinds.
// TRLC-LINKS: REQ-EMG-400
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (m *matrixBuilder) proposes(s model.Sensitivity, family string, kinds map[string]bool) bool {
	if family == "" || strings.TrimSpace(s.Family) != family {
		return false
	}
	return kinds[s.Change] && m.acceptedByPerson(s.AcceptedBy)
}
