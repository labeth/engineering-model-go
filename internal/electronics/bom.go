// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package electronics

// The BOM and variant checks (ADR-EMG-323): each variant's kicad-cli BOM
// export against the schematic and the model. A fitted reference has an
// MPN and a manufacturer, one MPN has one value and footprint, the DNP
// references are the variant's and a substituted reference carries its
// part.

import (
	"fmt"
	"sort"
	"strings"

	"github.com/labeth/engineering-model-go/internal/kicad"
	"github.com/labeth/engineering-model-go/internal/model"
)

// checkBOMs reads and checks the BOM export of each variant of a board
// that names its BOM.
// TRLC-LINKS: REQ-EMG-327, REQ-EMG-328
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func (c *checker) checkBOMs() {
	if strings.TrimSpace(c.scan.Board.BOM) == "" {
		return
	}
	c.scan.BOMs = map[string][]kicad.BOMRow{}
	for _, v := range c.scan.Board.AllVariants() {
		file := c.scan.Board.BOMFile(v.Name)
		rows, err := kicad.ReadBOM(c.x.root, c.abs(file))
		if err != nil {
			c.report(CodeBOMIncomplete, file, fmt.Sprintf("board %q has no readable BOM export of variant %q: %v", c.scan.Board.ID, v.Name, err))
			continue
		}
		c.scan.BOMs[v.Name] = rows
		c.checkBOM(file, rows)
		c.checkVariant(file, v, rows)
	}
}

// checkBOM reports the fitted references without an MPN or a
// manufacturer and the MPNs with several values or footprints.
// TRLC-LINKS: REQ-EMG-327
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkBOM(file string, rows []kicad.BOMRow) {
	if incomplete := incompleteRefs(rows); len(incomplete) > 0 {
		c.report(CodeBOMIncomplete, file, fmt.Sprintf("fitted references without an MPN or a Manufacturer: %s", bounded(incomplete)))
	}
	byMPN := formsByMPN(rows)
	for _, mpn := range sortedKeys(byMPN) {
		if forms := byMPN[mpn]; len(forms) > 1 {
			c.report(CodeBOMInconsistent, file, fmt.Sprintf("MPN %s has several values or footprints: %s", mpn, strings.Join(sortedSet(forms), "; ")))
		}
	}
}

// incompleteRefs are the fitted references without an MPN or a
// manufacturer.
// TRLC-LINKS: REQ-EMG-327
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func incompleteRefs(rows []kicad.BOMRow) []string {
	var out []string
	for _, r := range rows {
		if !r.DNP && (r.MPN == "" || r.Manufacturer == "") {
			out = append(out, r.Reference)
		}
	}
	return out
}

// formsByMPN is the value and footprint pairs of the fitted references of
// each MPN.
// TRLC-LINKS: REQ-EMG-327
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func formsByMPN(rows []kicad.BOMRow) map[string]map[string]bool {
	out := map[string]map[string]bool{}
	for _, r := range rows {
		if r.DNP || r.MPN == "" {
			continue
		}
		key := strings.ToUpper(r.MPN)
		if out[key] == nil {
			out[key] = map[string]bool{}
		}
		out[key][r.Value+" / "+r.Footprint] = true
	}
	return out
}

// sortedKeys are the sorted keys of a map.
// TRLC-LINKS: REQ-EMG-327
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// sortedSet is the sorted members of a set.
// TRLC-LINKS: REQ-EMG-327
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func sortedSet(m map[string]bool) []string {
	return sortedKeys(m)
}

// checkVariant reports a BOM export that is not its variant: a reference
// the variant does not fit that the export fits or does not list, a DNP
// reference the variant fits, a reference the schematic lacks, and a
// substituted reference without its part's MPN and footprint.
// TRLC-LINKS: REQ-EMG-328
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkVariant(file string, v model.BoardVariant, rows []kicad.BOMRow) {
	listed := map[string]kicad.BOMRow{}
	for _, r := range rows {
		listed[r.Reference] = r
	}
	dnp := c.variantDNP(v)
	problems := dnpProblems(dnp, listed)
	problems = append(problems, fittedProblems(dnp, rows)...)
	problems = append(problems, c.substitutionProblems(v, listed)...)
	if len(problems) > 0 {
		c.report(CodeVariantMismatch, file, fmt.Sprintf("the BOM export of variant %q of board %q is not the variant: %s", v.Name, c.scan.Board.ID, bounded(problems)))
	}
}

// dnpProblems are the references the variant does not fit that the
// export fits or does not list.
// TRLC-LINKS: REQ-EMG-328
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func dnpProblems(dnp map[string]bool, listed map[string]kicad.BOMRow) []string {
	var out []string
	for _, ref := range sortedKeys(dnp) {
		if r, ok := listed[ref]; !ok || !r.DNP {
			out = append(out, fmt.Sprintf("%s is DNP in the model but %s", ref, fittedText(ok)))
		}
	}
	return out
}

// fittedProblems are the references DNP in the export that the variant
// fits.
// TRLC-LINKS: REQ-EMG-328
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func fittedProblems(dnp map[string]bool, rows []kicad.BOMRow) []string {
	var out []string
	for _, r := range rows {
		if r.DNP && !dnp[r.Reference] {
			out = append(out, fmt.Sprintf("%s is DNP in the export but fitted in the model", r.Reference))
		}
	}
	return out
}

// fittedText says whether a DNP reference of the model is fitted in the
// export or missing from it.
// TRLC-LINKS: REQ-EMG-328
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func fittedText(listed bool) string {
	if listed {
		return "fitted in the export"
	}
	return "not listed in the export"
}

// variantDNP are the references a variant does not fit: its DNP list,
// with the schematic's DNP symbols for the default variant.
// TRLC-LINKS: REQ-EMG-328
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) variantDNP(v model.BoardVariant) map[string]bool {
	out := map[string]bool{}
	for _, ref := range v.DNP {
		out[strings.TrimSpace(ref)] = true
	}
	if !v.Default && len(c.scan.Board.Variants) > 0 {
		return out
	}
	for _, s := range c.scan.Schematic.Symbols {
		if s.DNP && s.OnBoard {
			out[s.Reference] = true
		}
	}
	return out
}

// substitutionProblems are the substituted references of a variant whose
// export row is not their part.
// TRLC-LINKS: REQ-EMG-328
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) substitutionProblems(v model.BoardVariant, listed map[string]kicad.BOMRow) []string {
	var out []string
	for _, s := range v.Substitutions {
		ref, p := strings.TrimSpace(s.Reference), c.x.parts[strings.TrimSpace(s.Part)]
		r, ok := listed[ref]
		switch {
		case !ok:
			out = append(out, fmt.Sprintf("substituted %s is not listed", ref))
		case !strings.EqualFold(r.MPN, strings.TrimSpace(p.MPN)):
			out = append(out, fmt.Sprintf("substituted %s has MPN %q, its part %s %q", ref, r.MPN, p.ID, p.MPN))
		case strings.TrimSpace(p.Footprint) != "" && r.Footprint != strings.TrimSpace(p.Footprint):
			out = append(out, fmt.Sprintf("substituted %s has footprint %s, its part %s %s", ref, r.Footprint, p.ID, p.Footprint))
		}
	}
	return out
}

// checkVariantReferences reports the DNP and substituted references of
// the variants that the schematic lacks.
// TRLC-LINKS: REQ-EMG-328
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) checkVariantReferences() {
	for _, v := range c.scan.Board.Variants {
		if missing := c.unknownReferences(v); len(missing) > 0 {
			c.report(CodeVariantMismatch, c.path+".variants", fmt.Sprintf("variant %q of board %q names references the schematic lacks: %s", v.Name, c.scan.Board.ID, strings.Join(missing, ", ")))
		}
	}
}

// unknownReferences are the DNP and substituted references of a variant
// that the schematic lacks.
// TRLC-LINKS: REQ-EMG-328
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func (c *checker) unknownReferences(v model.BoardVariant) []string {
	refs := append([]string(nil), v.DNP...)
	for _, s := range v.Substitutions {
		refs = append(refs, s.Reference)
	}
	var missing []string
	for _, ref := range refs {
		if _, ok := c.symbolIndex()[strings.TrimSpace(ref)]; !ok {
			missing = append(missing, ref)
		}
	}
	return missing
}
