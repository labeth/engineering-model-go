// ENGMODEL-OWNER-UNIT: FU-ELECTRONICS-CHECKS
package electronics

// The layout constraints in the trace (ADR-EMG-323): each constraint is a
// rule of the generated .kicad_dru, so the rule is a hardware trace item of
// kind kicad_rule at its line, implementing the requirements among the
// constraint's reasons and linking the constraint, its net class and its
// decisions. A constraint without a reason is electronics.constraint_unreasoned.

import (
	"bufio"
	"bytes"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/labeth/engineering-model-go/internal/kicad"
	"github.com/labeth/engineering-model-go/internal/model"
)

// ruleItems are the trace items of the constraints: one per constraint
// at its rule in each generated rules file that has it.
// TRLC-LINKS: REQ-EMG-335
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func ruleItems(b model.Bundle, known map[string]string) []TraceItem {
	root := filepath.Dir(b.ManifestPath)
	e := b.Electronics.Electronics
	var out []TraceItem
	for _, file := range rulesFiles(b) {
		out = append(out, fileRuleItems(ruleFile{path: file, lines: ruleLines(root, file)}, e.Constraints, known)...)
	}
	return out
}

// ruleFile is a rules file and the line of each of its rules.
type ruleFile struct {
	path  string
	lines map[string]int
}

// fileRuleItems are the items of the constraints with a rule in one file.
// TRLC-LINKS: REQ-EMG-335
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func fileRuleItems(f ruleFile, constraints []model.LayoutConstraint, known map[string]string) []TraceItem {
	var out []TraceItem
	for _, c := range constraints {
		if line, ok := f.lines[c.ID]; ok {
			out = append(out, ruleItem(c, fmt.Sprintf("%s:%d", f.path, line), known))
		}
	}
	return out
}

// ruleItem is the trace item of one constraint at a rule.
// TRLC-LINKS: REQ-EMG-335
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func ruleItem(c model.LayoutConstraint, source string, known map[string]string) TraceItem {
	links := append([]string{c.ID, strings.TrimSpace(c.NetClass)}, only(c.Reasons, known, "decision")...)
	return TraceItem{Element: c.ID, Kind: KindRule, Source: source,
		Implements: uniqueSorted(only(c.Reasons, known, "requirement")), ModelLinks: uniqueSorted(only(links, known, ""))}
}

// rulesFiles are the distinct generated rules files of the model.
// TRLC-LINKS: REQ-EMG-335
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS
func rulesFiles(b model.Bundle) []string {
	files := []string{b.Electronics.Electronics.Generate.KicadRules}
	for _, board := range b.Electronics.Electronics.Boards {
		files = append(files, board.Rules)
	}
	return uniqueSorted(files)
}

// ruleLines maps each rule name of a rules file to its line; an unreadable
// file has none.
// TRLC-LINKS: REQ-EMG-335
// ENGMODEL-LINKS: FU-ELECTRONICS-CHECKS, TB-REPO-WORKSPACE
func ruleLines(root, file string) map[string]int {
	out := map[string]int{}
	data, err := kicad.ReadBounded(root, filepath.Join(root, filepath.FromSlash(file)))
	if err != nil {
		return out
	}
	sc := bufio.NewScanner(bytes.NewReader(data))
	for n := 1; sc.Scan(); n++ {
		if name, ok := strings.CutPrefix(strings.TrimSpace(sc.Text()), "(rule \""); ok {
			out[strings.TrimSuffix(name, "\"")] = n
		}
	}
	return out
}
