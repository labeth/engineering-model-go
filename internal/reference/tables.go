// ENGMODEL-OWNER-UNIT: FU-ASCIIDOC-GENERATOR
package reference

import (
	"fmt"
	"strings"

	"github.com/labeth/engineering-model-go/internal/composition"
	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// tierLetters are the letters of the tier table: D deferred, W warning, E
// error.
var tierLetters = map[string]string{"deferred": "D", "warning": "W", "error": "E"}

// tierRows returns the severity letters of each tier-keyed code, by code.
// TRLC-LINKS: REQ-EMG-292
func tierRows() map[string]string {
	rows := map[string]string{}
	for _, r := range validate.TierPolicy() {
		rows[r.Code] = letters(r.Severities)
	}
	return rows
}

// letters writes the severities of the five tiers as letters.
// TRLC-LINKS: REQ-EMG-292
func letters(severities [5]string) string {
	out := make([]string, 0, len(severities))
	for _, s := range severities {
		out = append(out, tierLetters[s])
	}
	return strings.Join(out, " ")
}

// severityOf returns the severity column of a rule: its tier row, core for a
// rank-0 code (an error at every tier), or the severity the rule states.
// TRLC-LINKS: REQ-EMG-292
func severityOf(d validate.RuleDoc, rows map[string]string) string {
	if row, ok := rows[d.Code]; ok {
		return row
	}
	if validate.IsCoreCode(d.Code) {
		return "core error"
	}
	if d.Severity != "" {
		return d.Severity
	}
	return "warning"
}

// remedyFuncs are the remedies of the rule families, asked in order; the
// consistency remedy answers last.
var remedyFuncs = []func(string) string{
	validate.RequiredRemedy, validate.StrategyRemedy, validate.SupersedeRemedy, validate.EnterpriseRemedy,
	validate.AccountabilityRemedy, validate.ExtensionRemedy, validate.ElectronicsRemedy, validate.FlowConditionRemedy,
	validate.DeploymentRemedy, validate.RaisesRemedy,
}

// remedyOf returns the remedy the engine attaches to a code, if any.
// TRLC-LINKS: REQ-EMG-292
func remedyOf(code string) string {
	for _, remedy := range remedyFuncs {
		if r := remedy(code); r != "" {
			return r
		}
	}
	return validate.ConsistencyRemedy(code)
}

// writeDiagnostics writes the table of described rules.
// TRLC-LINKS: REQ-EMG-292
func writeDiagnostics(b *strings.Builder) {
	b.WriteString("## Diagnostics\n\n")
	b.WriteString("The model link, acceptance, code coverage, requirement kind, strategy, enterprise and electronics rules (`validate.RuleDocs`). Severity is\n")
	b.WriteString("the tier row (poc, prototype, mvp, product, operational; D deferred, W warning, E error), `core error`\n")
	b.WriteString("for a rank-0 code that is an error at every tier and that no POA&M item defers, or the severity the\n")
	b.WriteString("rule has at every tier. Warnings do not fail `engdoc`; errors do.\n\n")
	b.WriteString("| Code | Reported at | Severity | Rule | Remedy |\n|---|---|---|---|---|\n")
	rows := tierRows()
	for _, d := range validate.RuleDocs() {
		code := "`" + d.Code + "`"
		if d.Variant != "" {
			code += " (" + d.Variant + ")"
		}
		fmt.Fprintf(b, "| %s | %s | %s | %s | %s |\n", code, cell(d.At), severityOf(d, rows), cell(d.Rule), cell(remedyOf(d.Code)))
	}
	b.WriteString("\nCore codes (rank 0; a trailing `*` matches a code prefix): ")
	b.WriteString(codeList(validate.CoreCodes()) + ".\n\n")
	b.WriteString("Codes the tier policy keys but no POA&M item can defer: ")
	b.WriteString(codeList(sortedCopy(validate.NonDeferrableCodes())) + ".\n\n")
}

// codeList writes codes as a comma-separated list of code spans.
// TRLC-LINKS: REQ-EMG-292
func codeList(codes []string) string {
	out := make([]string, 0, len(codes))
	for _, c := range codes {
		out = append(out, "`"+c+"`")
	}
	return strings.Join(out, ", ")
}

// writeRequiredSwitches writes the required model switches.
// TRLC-LINKS: REQ-EMG-292
func writeRequiredSwitches(b *strings.Builder) {
	b.WriteString("## Required model switches\n\n")
	b.WriteString("An absent or invalid switch is an error that names its remedy (`validate.RequiredSwitches`, ADR-EMG-061).\n\n")
	b.WriteString(validate.RequiredSwitchesMarkdown())
	b.WriteString("\n")
}

// writeTierPolicy writes the severity of every tier-keyed code per tier.
// TRLC-LINKS: REQ-EMG-292
func writeTierPolicy(b *strings.Builder) {
	b.WriteString("## Severity by life-cycle tier\n\n")
	b.WriteString("`validate.TierPolicy` (ADR-EMG-031): D deferred, W warning, E error; a row with safety applies with the\n")
	b.WriteString("safety bundle. The rules of the tier, the bundles and the POA&M deferred set are `go doc ./internal/validate`.\n\n")
	b.WriteString(validate.TierPolicyMarkdown())
	b.WriteString("\nNotes:\n\n")
	for _, r := range validate.TierPolicy() {
		if r.Note != "" {
			fmt.Fprintf(b, "- `%s`: %s\n", r.Code, r.Note)
		}
	}
	b.WriteString("\n")
}

// writeRollouts writes the engine rules that are still in rollout.
// TRLC-LINKS: REQ-EMG-292
func writeRollouts(b *strings.Builder) {
	b.WriteString("## Rule rollout\n\n")
	b.WriteString("The engine rules not yet enforced (`validate.RuleRollouts`, ADR-EMG-095); a rule not listed is enforced.\n")
	b.WriteString("The release convention is the doc comment of `engineRollouts` in `internal/validate/rollout.go`.\n\n")
	rollouts := validate.RuleRollouts()
	if len(rollouts) == 0 {
		b.WriteString("Every engine rule is enforced.\n\n")
		return
	}
	b.WriteString("| Code | Maturity | Since | Note |\n|---|---|---|---|\n")
	for _, r := range rollouts {
		fmt.Fprintf(b, "| `%s` | %s | %s | %s |\n", r.Code, r.Maturity, r.Since, cell(r.Note))
	}
	b.WriteString("\n")
}

// schemaVersions are the versions and format names of the documents the
// engine reads and writes.
// TRLC-LINKS: REQ-EMG-292
func schemaVersions() [][2]string {
	return [][2]string{
		{"Model documents (`schemaVersion` of `engmod.yml` and every domain document)", fmt.Sprint(model.CurrentSchemaVersion)},
		{"Composition lock `engmod.lock.yml`", fmt.Sprint(composition.CompositionLockSchemaVersion)},
		{"Health baseline", "`" + model.HealthBaselineSchema + "`"},
	}
}

// writeSchemaVersions writes the schema versions table, with the report
// formats the caller adds.
// TRLC-LINKS: REQ-EMG-292
func writeSchemaVersions(b *strings.Builder) {
	b.WriteString("## Schema versions\n\n")
	b.WriteString("A model document with another `schemaVersion` is `model.unsupported_schema_version`: ")
	b.WriteString(validate.RequiredRemedy("model.unsupported_schema_version") + ". A release that breaks the model\n")
	b.WriteString("format must raise the version, or `engws release-check` reports `release.schema_version_not_bumped`: ")
	b.WriteString(validate.ConsistencyRemedy("release.schema_version_not_bumped") + ".\n\n")
	b.WriteString("| Document | Version |\n|---|---|\n")
	for _, row := range append(schemaVersions(), formatVersions...) {
		fmt.Fprintf(b, "| %s | %s |\n", row[0], row[1])
	}
	b.WriteString("\n")
}
