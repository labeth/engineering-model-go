// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package electronics

// The model records of a design package (ADR-EMG-324, R5). The packaged BOM
// takes the life cycle, export class and alternates of a part from the
// model, and the variants decide which references are fitted, so a
// manifest of format engkicad-release/2 holds the sha256 of each variant of
// the board and of each part its BOM lines name. A part or variant edited
// after the release is release_stale, as a changed source is. A manifest
// of format engkicad-release/1 has no model records and is read as
// before: a new field is a new format version, and readers keep the old
// one. The hashed form is part of the format: a change of the JSON form of a
// part or variant (a field or json tag of model.Part or model.BoardVariant)
// changes every hash, so it needs a new format version, and
// TestRecordHashesArePinned fails on it. A part a BOM line names that the
// model lacks is recorded with an empty hash, so adding it later is a change.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/labeth/engineering-model-go/internal/model"
)

// ManifestFormatV1 is the first manifest format, without model records,
// which the checks and a rerun still read.
const ManifestFormatV1 = "engkicad-release/1"

// The kinds of a model record of a manifest.
const (
	RecordPart    = "part"
	RecordVariant = "variant"
)

// ManifestRecord is the hash of one model record a package was made from:
// its kind (part or variant), its ID (the part ID or the variant name) and
// the sha256 of its JSON form.
type ManifestRecord struct {
	Kind   string `json:"kind"`
	ID     string `json:"id"`
	SHA256 string `json:"sha256"`
}

// KnownManifestFormat reports whether this engine reads a manifest of the
// format: engkicad-release/1 or engkicad-release/2.
// TRLC-LINKS: REQ-EMG-329, REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func KnownManifestFormat(format string) bool {
	return format == ManifestFormat || format == ManifestFormatV1
}

// recordHash is the hex sha256 of the JSON form of a model record. A record
// without a JSON form (a NaN or infinite number) is an error, never the hash
// of nothing.
// TRLC-LINKS: REQ-EMG-329, REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func recordHash(v any) (string, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// hasModelRecords reports whether a manifest format carries model records:
// every format after engkicad-release/1.
// TRLC-LINKS: REQ-EMG-329
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func hasModelRecords(format string) bool {
	return format != ManifestFormatV1
}

// modelRecords are the records of a package: each variant of the board, in
// its order, then each named part, sorted by ID, with an empty hash for a
// part the model lacks. A record that cannot be hashed stops the release.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func modelRecords(e model.ElectronicsModel, board model.Board, parts map[string]bool) ([]ManifestRecord, error) {
	out, err := variantRecords(board)
	if err != nil {
		return nil, err
	}
	named, err := partRecords(e, parts)
	return append(out, named...), err
}

// variantRecords are the records of the variants of the board, in order.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func variantRecords(board model.Board) ([]ManifestRecord, error) {
	var out []ManifestRecord
	for _, v := range board.AllVariants() {
		sum, err := recordHash(v)
		if err != nil {
			return nil, fmt.Errorf("variant %s of board %s: %w", v.Name, board.ID, err)
		}
		out = append(out, ManifestRecord{Kind: RecordVariant, ID: v.Name, SHA256: sum})
	}
	return out, nil
}

// partRecords are the records of the named parts, sorted by ID.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func partRecords(e model.ElectronicsModel, parts map[string]bool) ([]ManifestRecord, error) {
	var ids []string
	for id := range parts {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	byID := partsByID(e)
	var out []ManifestRecord
	for _, id := range ids {
		sum, err := partHash(byID, id)
		if err != nil {
			return nil, fmt.Errorf("part %s: %w", id, err)
		}
		out = append(out, ManifestRecord{Kind: RecordPart, ID: id, SHA256: sum})
	}
	return out, nil
}

// partHash is the record hash of a named part, or "" when the model lacks
// it.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func partHash(byID map[string]model.Part, id string) (string, error) {
	p, ok := byID[id]
	if !ok {
		return "", nil
	}
	return recordHash(p)
}

// partsByID indexes the parts of the electronics document.
// TRLC-LINKS: REQ-EMG-329, REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func partsByID(e model.ElectronicsModel) map[string]model.Part {
	out := map[string]model.Part{}
	for _, p := range e.Parts {
		out[p.ID] = p
	}
	return out
}

// currentRecords are the hashes of the board's variants and of the parts of
// the model as they are now, by kind and ID. A record that cannot be hashed
// gets a value no recorded hash equals, so it is reported as changed.
// TRLC-LINKS: REQ-EMG-329
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func currentRecords(e model.ElectronicsModel, board model.Board) map[string]string {
	out := map[string]string{}
	for _, v := range board.AllVariants() {
		out[RecordVariant+"|"+v.Name] = hashOrUnhashable(v)
	}
	for id, p := range partsByID(e) {
		out[RecordPart+"|"+id] = hashOrUnhashable(p)
	}
	return out
}

// hashOrUnhashable is the record hash, or a marker that is no hex hash when
// the record has no JSON form.
// TRLC-LINKS: REQ-EMG-329
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func hashOrUnhashable(v any) string {
	sum, err := recordHash(v)
	if err != nil {
		return "unhashable"
	}
	return sum
}

// checkModelRecords reports the model records of a format 2 manifest that
// changed since the release: a part or variant whose hash differs or that
// the model no longer has, and a variant of the board the manifest lacks.
// A format 1 manifest has no records to check; one that carries records
// anyway (a format 2 manifest relabelled) is release_incomplete.
// TRLC-LINKS: REQ-EMG-329
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkModelRecords(at string, m *Manifest) {
	if !hasModelRecords(m.Format) {
		if len(m.Model) > 0 {
			c.report(CodeReleaseIncomplete, at, fmt.Sprintf("the manifest of board %q has format %q but carries model records, which only a later format has", c.scan.Board.ID, m.Format))
		}
		return
	}
	if changed := changedRecords(c.x.b.Electronics.Electronics, c.scan.Board, m.Model); len(changed) > 0 {
		c.report(CodeReleaseStale, at, fmt.Sprintf("the model records of board %q changed since its package was made: %s", c.scan.Board.ID, bounded(changed)))
	}
}

// changedRecords are the records whose hash differs from the model now, the
// records the model lacks and the variants of the board not recorded.
// TRLC-LINKS: REQ-EMG-329
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func changedRecords(e model.ElectronicsModel, board model.Board, records []ManifestRecord) []string {
	now := currentRecords(e, board)
	recorded := map[string]bool{}
	var changed []string
	for _, r := range records {
		recorded[r.Kind+"|"+r.ID] = true
		if why := recordChange(now, r); why != "" {
			changed = append(changed, why)
		}
	}
	return append(changed, unrecordedVariants(board, recorded)...)
}

// recordChange says how a record differs from the model now, or "". A part
// recorded with an empty hash was not in the model at the release: it is a
// change once the model has it.
// TRLC-LINKS: REQ-EMG-329
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func recordChange(now map[string]string, r ManifestRecord) string {
	sum, ok := now[r.Kind+"|"+r.ID]
	if r.SHA256 == "" && r.Kind == RecordPart {
		return absentPartChange(ok, r.ID)
	}
	switch {
	case !ok:
		return fmt.Sprintf("%s %s (not in the model)", r.Kind, r.ID)
	case sum != r.SHA256:
		return r.Kind + " " + r.ID
	}
	return ""
}

// absentPartChange is the change of a part the release did not find in the
// model: none while the model still lacks it.
// TRLC-LINKS: REQ-EMG-329
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func absentPartChange(inModel bool, id string) string {
	if !inModel {
		return ""
	}
	return fmt.Sprintf("%s %s (added to the model)", RecordPart, id)
}

// unrecordedVariants are the variants of the board the manifest lacks.
// TRLC-LINKS: REQ-EMG-329
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func unrecordedVariants(board model.Board, recorded map[string]bool) []string {
	var out []string
	for _, v := range board.AllVariants() {
		if !recorded[RecordVariant+"|"+v.Name] {
			out = append(out, fmt.Sprintf("variant %s (not in the manifest)", v.Name))
		}
	}
	return out
}
