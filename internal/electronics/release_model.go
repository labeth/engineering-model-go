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
// one.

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

// recordHash is the hex sha256 of the JSON form of a model record.
// TRLC-LINKS: REQ-EMG-329, REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func recordHash(v any) string {
	data, _ := json.Marshal(v)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// modelRecords are the records of a package: each variant of the board, in
// its order, then each named part of the model, sorted by ID.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func modelRecords(e model.ElectronicsModel, board model.Board, parts map[string]bool) []ManifestRecord {
	var out []ManifestRecord
	for _, v := range board.AllVariants() {
		out = append(out, ManifestRecord{Kind: RecordVariant, ID: v.Name, SHA256: recordHash(v)})
	}
	var ids []string
	for id := range parts {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	byID := partsByID(e)
	for _, id := range ids {
		if p, ok := byID[id]; ok {
			out = append(out, ManifestRecord{Kind: RecordPart, ID: id, SHA256: recordHash(p)})
		}
	}
	return out
}

// partsByID indexes the parts of the electronics document.
// TRLC-LINKS: REQ-EMG-330
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func partsByID(e model.ElectronicsModel) map[string]model.Part {
	out := map[string]model.Part{}
	for _, p := range e.Parts {
		out[p.ID] = p
	}
	return out
}

// currentRecords are the hashes of the board's variants and of the parts of
// the model as they are now, by kind and ID.
// TRLC-LINKS: REQ-EMG-329
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func currentRecords(e model.ElectronicsModel, board model.Board) map[string]string {
	out := map[string]string{}
	for _, v := range board.AllVariants() {
		out[RecordVariant+"|"+v.Name] = recordHash(v)
	}
	for id, p := range partsByID(e) {
		out[RecordPart+"|"+id] = recordHash(p)
	}
	return out
}

// checkModelRecords reports the model records of a format 2 manifest that
// changed since the release: a part or variant whose hash differs or that
// the model no longer has, and a variant of the board the manifest lacks.
// A format 1 manifest has no records to check.
// TRLC-LINKS: REQ-EMG-329
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkModelRecords(at string, m *Manifest) {
	if m.Format != ManifestFormat {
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

// recordChange says how a record differs from the model now, or "".
// TRLC-LINKS: REQ-EMG-329
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func recordChange(now map[string]string, r ManifestRecord) string {
	sum, ok := now[r.Kind+"|"+r.ID]
	switch {
	case !ok:
		return fmt.Sprintf("%s %s (not in the model)", r.Kind, r.ID)
	case sum != r.SHA256:
		return r.Kind + " " + r.ID
	}
	return ""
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
