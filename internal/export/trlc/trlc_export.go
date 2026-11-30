// ENGMODEL-OWNER-UNIT: FU-TRLC-EXPORTER
package trlc

import (
	"bytes"
	_ "embed"
	"fmt"
	"sort"
	"strings"
	"text/template"

	"github.com/labeth/engineering-model-go/internal/model"
)

//go:embed templates/trlc.model.rsl.tmpl
var trlcModelTemplateText string

//go:embed templates/trlc.requirements.trlc.tmpl
var trlcRequirementsTemplateText string

// ENGMODEL-LINKS: FU-TRLC-EXPORTER, CTRL-TRACEABILITY-COVERAGE
var trlcModelTemplate = template.Must(template.New("trlc-model").Parse(trlcModelTemplateText))

// ENGMODEL-LINKS: FU-TRLC-EXPORTER, CTRL-TRACEABILITY-COVERAGE
var trlcRequirementsTemplate = template.Must(template.New("trlc-requirements").Parse(trlcRequirementsTemplateText))

// ENGMODEL-LINKS: FU-TRLC-EXPORTER, CTRL-TRACEABILITY-COVERAGE
type Options struct {
	PackageName string
}

// ENGMODEL-LINKS: FU-TRLC-EXPORTER, CTRL-TRACEABILITY-COVERAGE
type Result struct {
	PackageName      string
	ModelRSL         string
	RequirementsTRLC string
}

// ENGMODEL-LINKS: FU-TRLC-EXPORTER, CTRL-TRACEABILITY-COVERAGE
type trlcTemplateData struct {
	PackageName  string
	Requirements []trlcRequirementRecord
}

// ENGMODEL-LINKS: FU-TRLC-EXPORTER, CTRL-TRACEABILITY-COVERAGE
type trlcRequirementRecord struct {
	ObjectName string
	ID         string
	Text       string
	Notes      string
	HasNotes   bool
	AppliesTo  []string
}

// defaultPackageName is the TRLC package of a model's requirements when the
// caller names none: the document kind.
const defaultPackageName = "requirements"

// GenerateRequirementsFromFile exports the requirements document of the model
// of the engmod.yml manifest.
// TRLC-LINKS: REQ-EMG-006
// ENGMODEL-LINKS: FU-TRLC-EXPORTER, CTRL-TRACEABILITY-COVERAGE, FLOW-MODEL-CHANGE-TO-VERIFIED-ARTIFACTS
func GenerateRequirementsFromFile(manifestPath string, options Options) (Result, error) {
	bundle, err := model.LoadBundle(manifestPath)
	if err != nil {
		return Result{}, err
	}
	pkg := strings.TrimSpace(options.PackageName)
	if pkg == "" {
		pkg = defaultPackageName
	}
	return GenerateRequirements(bundle.Requirements, Options{PackageName: pkg})
}

// TRLC-LINKS: REQ-EMG-006, REQ-EMG-035, REQ-EMG-036
// ENGMODEL-LINKS: FU-TRLC-EXPORTER, CTRL-TRACEABILITY-COVERAGE, FLOW-MODEL-CHANGE-TO-VERIFIED-ARTIFACTS, DO-TRLC-REQUIREMENTS
func GenerateRequirements(requirements model.RequirementsDocument, options Options) (Result, error) {
	canonical, err := model.NewCanonicalRequirements(requirements)
	if err != nil {
		return Result{}, err
	}
	requirements = canonical.Documents().Requirements
	pkg := SanitizeIdentifier(strings.TrimSpace(options.PackageName))
	if pkg == "" {
		pkg = SanitizeIdentifier(strings.TrimSpace(requirements.LintRun.ID))
	}
	if pkg == "" {
		pkg = "Requirements"
	}
	reqs := buildTRLCRequirementRecords(requirements.Requirements)

	tplData := trlcTemplateData{PackageName: pkg, Requirements: reqs}
	modelRSL, err := executeTRLCTemplate(trlcModelTemplate, tplData)
	if err != nil {
		return Result{}, err
	}
	reqTRLC, err := executeTRLCTemplate(trlcRequirementsTemplate, tplData)
	if err != nil {
		return Result{}, err
	}

	return Result{PackageName: pkg, ModelRSL: modelRSL, RequirementsTRLC: reqTRLC}, nil
}

// buildTRLCRequirementRecords maps requirements to TRLC records with unique
// object names, sorted by requirement ID.
//
// TRLC-LINKS: REQ-EMG-006, REQ-EMG-035, REQ-EMG-036
// ENGMODEL-LINKS: FU-TRLC-EXPORTER, CTRL-TRACEABILITY-COVERAGE
func buildTRLCRequirementRecords(requirements []model.Requirement) []trlcRequirementRecord {
	used := map[string]bool{}
	reqs := make([]trlcRequirementRecord, 0, len(requirements))
	for _, r := range requirements {
		obj := uniqueTRLCObjectName(SanitizeIdentifier(strings.TrimSpace(r.ID)), used)
		if obj == "" {
			obj = uniqueTRLCObjectName("requirement", used)
		}
		applies := append([]string(nil), r.AppliesTo...)
		sort.Strings(applies)
		reqs = append(reqs, trlcRequirementRecord{
			ObjectName: obj,
			ID:         strings.TrimSpace(r.ID),
			Text:       sanitizeTRLCString(strings.TrimSpace(r.Text)),
			Notes:      sanitizeTRLCString(strings.TrimSpace(r.Notes)),
			HasNotes:   strings.TrimSpace(r.Notes) != "",
			AppliesTo:  applies,
		})
	}
	sort.SliceStable(reqs, func(i, j int) bool { return reqs[i].ID < reqs[j].ID })
	return reqs
}

// TRLC-LINKS: REQ-EMG-006
// ENGMODEL-LINKS: FU-TRLC-EXPORTER, CTRL-TRACEABILITY-COVERAGE
func executeTRLCTemplate(t *template.Template, data any) (string, error) {
	var b bytes.Buffer
	if err := t.Execute(&b, data); err != nil {
		return "", fmt.Errorf("execute TRLC template: %w", err)
	}
	return b.String(), nil
}

// TRLC-LINKS: REQ-EMG-006
// ENGMODEL-LINKS: FU-TRLC-EXPORTER, CTRL-TRACEABILITY-COVERAGE
func SanitizeIdentifier(in string) string {
	in = strings.TrimSpace(in)
	if in == "" {
		return ""
	}
	b := strings.Builder{}
	for i, r := range in {
		appendIdentifierRune(&b, i, r)
	}
	out := b.String()
	for strings.Contains(out, "__") {
		out = strings.ReplaceAll(out, "__", "_")
	}
	return strings.Trim(out, "_")
}

// isASCIILetter reports whether r is an ASCII letter (the 0x20 bit folds case).
//
// ENGMODEL-LINKS: FU-TRLC-EXPORTER, CTRL-TRACEABILITY-COVERAGE
//
// TRLC-LINKS: REQ-EMG-006
func isASCIILetter(r rune) bool {
	return r|0x20 >= 'a' && r|0x20 <= 'z'
}

// isASCIIDigit reports whether r is an ASCII digit.
//
// ENGMODEL-LINKS: FU-TRLC-EXPORTER, CTRL-TRACEABILITY-COVERAGE
//
// TRLC-LINKS: REQ-EMG-006
func isASCIIDigit(r rune) bool {
	return r >= '0' && r <= '9'
}

// appendIdentifierRune writes the identifier form of r: letters, digits and
// underscores stay (a leading digit gets an "R_" prefix), separators become
// an underscore and every other rune is dropped.
//
// TRLC-LINKS: REQ-EMG-006
// ENGMODEL-LINKS: FU-TRLC-EXPORTER, CTRL-TRACEABILITY-COVERAGE
func appendIdentifierRune(b *strings.Builder, index int, r rune) {
	switch {
	case isASCIILetter(r) || isASCIIDigit(r) || r == '_':
		if index == 0 && isASCIIDigit(r) {
			b.WriteString("R_")
		}
		b.WriteRune(r)
	case strings.ContainsRune("- ./", r):
		b.WriteByte('_')
	}
}

// TRLC-LINKS: REQ-EMG-006
// ENGMODEL-LINKS: FU-TRLC-EXPORTER, CTRL-TRACEABILITY-COVERAGE
func sanitizeTRLCString(in string) string {
	in = strings.ReplaceAll(in, "\\", "\\\\")
	in = strings.ReplaceAll(in, "\"", "\\\"")
	in = strings.ReplaceAll(in, "\r", " ")
	in = strings.ReplaceAll(in, "\n", " ")
	in = strings.Join(strings.Fields(in), " ")
	return strings.TrimSpace(in)
}

// TRLC-LINKS: REQ-EMG-006
// ENGMODEL-LINKS: FU-TRLC-EXPORTER, CTRL-TRACEABILITY-COVERAGE
func uniqueTRLCObjectName(base string, used map[string]bool) string {
	base = strings.TrimSpace(base)
	if base == "" {
		base = "requirement"
	}
	if !used[base] {
		used[base] = true
		return base
	}
	for i := 2; ; i++ {
		cand := fmt.Sprintf("%s_%d", base, i)
		if !used[cand] {
			used[cand] = true
			return cand
		}
	}
}
