// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// releaseHeading is a released version heading of CHANGELOG.md.
var releaseHeading = regexp.MustCompile(`(?m)^## \[(\d+)\.(\d+)\.\d+\]`)

// sinceForm is the form of RuleRollout.Since.
var sinceForm = regexp.MustCompile(`^v(\d+)\.(\d+)$`)

// optInCodes are the new codes that fire only on a field a model has to opt
// into, so they cannot turn an existing model red and need no rollout: code to
// the field. TestEveryNewRuleStartsInRollout accepts them. The process and
// method rules (ADR-EMG-264) fire only on the documents a model opts into.
var optInCodes = map[string]string{
	// The electronics rules (ADR-EMG-310) fire only on a model with the
	// electronics document; the quantity of a parametric requirement only on
	// the kind value new in the release.
	"architecture.interface_one_sided":       "documents.electronics",
	"architecture.interface_data_unlinked":   "authoredArchitecture.hardwareInterfaces[].dataObjects",
	"architecture.interface_data_undeclared": "authoredArchitecture.hardwareInterfaces[].dataObjects",
	"electronics.generated_marker_foreign":   "the ENGMODEL-GENERATED marker",
	"model.invalid_hardware_data_object":     "authoredArchitecture.hardwareInterfaces[].dataObjects",
	"requirement.quantity_missing":           "requirements[].kind: parametric",
	"electronics.reference_unknown":          "documents.electronics",
	"electronics.source_verified_not_person": "the verified field of a value source (ADR-EMG-337)",
	// The reference and result rules of the qualification document
	// (ADR-EMG-338) fire only on the new document; its matrix and part
	// rules start at warn in v0.22 instead (engineRollouts).
	"qualification.reference_unknown":         "documents.qualification",
	"qualification.result_unaccepted":         "documents.qualification",
	"electronics.port_signal_mismatch":        "documents.electronics",
	"electronics.signal_without_port":         "documents.electronics",
	"electronics.rail_overloaded":             "documents.electronics",
	"electronics.rail_out_of_requirement":     "documents.electronics",
	"electronics.part_incomplete":             "documents.electronics",
	"electronics.i2c_address_duplicate":       "documents.electronics",
	"electronics.constraint_invalid":          "documents.electronics",
	"electronics.kicad_unreadable":            "documents.electronics",
	"electronics.netlist_missing":             "documents.electronics",
	"electronics.netlist_stale":               "documents.electronics",
	"electronics.sheet_orphan":                "documents.electronics",
	"electronics.block_marker_missing":        "documents.electronics",
	"electronics.symbol_orphan":               "documents.electronics",
	"electronics.link_unknown":                "documents.electronics",
	"electronics.block_sheet_mismatch":        "documents.electronics",
	"electronics.port_net_mismatch":           "documents.electronics",
	"electronics.interface_net_unconnected":   "documents.electronics",
	"electronics.power_pin_unrailed":          "documents.electronics",
	"electronics.supply_voltage_out_of_range": "documents.electronics",
	"electronics.part_mismatch":               "documents.electronics",
	"electronics.symbol_part_incomplete":      "documents.electronics",
	"electronics.generated_stale":             "documents.electronics",
	"electronics.footprint_missing":           "documents.electronics",
	"electronics.footprint_extra":             "documents.electronics",
	"electronics.footprint_mismatch":          "documents.electronics",
	"electronics.pcb_net_mismatch":            "documents.electronics",
	"electronics.pcb_stackup_mismatch":        "documents.electronics",
	"electronics.drc_report_missing":          "documents.electronics",
	"electronics.drc_violation":               "documents.electronics",
	"electronics.drc_unrouted":                "documents.electronics",
	"electronics.drc_parity":                  "documents.electronics",
	"electronics.drc_warning":                 "documents.electronics",
	"electronics.netclass_drift":              "documents.electronics",
	"electronics.bom_incomplete":              "documents.electronics",
	"electronics.bom_inconsistent":            "documents.electronics",
	"electronics.variant_mismatch":            "documents.electronics",
	"electronics.revision_mismatch":           "documents.electronics",
	"electronics.release_incomplete":          "documents.electronics",
	"electronics.release_stale":               "documents.electronics",
	"electronics.release_unclean":             "documents.electronics",
	"electronics.pullup_missing":              "documents.electronics",
	"electronics.decoupling_missing":          "documents.electronics",
	"electronics.connector_pin_unmapped":      "documents.electronics",
	"electronics.constraint_unreasoned":       "documents.electronics",
	"electronics.part_eol":                    "documents.electronics",
	"electronics.mate_pin_mismatch":           "documents.electronics",
	"electronics.power_tree_invalid":          "documents.electronics",
	"electronics.regulator_dropout":           "documents.electronics",
	"electronics.regulator_thermal":           "documents.electronics",
	// The board simulator rules (ADR-EMG-329 to ADR-EMG-331) fire only on
	// a model with the electronics document, which no release has yet.
	"electronics.simulator_missing":           "documents.electronics",
	"electronics.simulator_part_uncovered":    "documents.electronics",
	"electronics.simulator_external_unpinned": "documents.electronics",
	"electronics.simulator_config_missing":    "documents.electronics",
	"electronics.simulator_marker_unknown":    "documents.electronics",
	"electronics.simulator_unit_missing":      "documents.electronics",
	// The designator rules (ADR-EMG-333) fire only on the designators field
	// of a block, new in this release: a board none of whose blocks states
	// designators reports none of them.
	"electronics.designator_duplicate":      "electronics.blocks[].designators",
	"electronics.designator_unused":         "electronics.blocks[].designators",
	"electronics.port_designator_unowned":   "electronics.blocks[].designators",
	"electronics.designator_block_mismatch": "electronics.blocks[].designators",
	// The flow condition rules (ADR-EMG-334) fire only on a next entry with
	// when or otherwise, new in this release: a flow whose next entries are
	// step IDs reports none of them.
	"behavior.flow_condition_single_way": "behavior.flows[].steps[].next[].when, .otherwise",
	"behavior.flow_condition_duplicate":  "behavior.flows[].steps[].next[].when, .otherwise",
	"behavior.flow_condition_partial":    "behavior.flows[].steps[].next[].when, .otherwise",
	// The layer, tier and placement rules (ADR-EMG-335) fire only on the
	// stackLayer, deployableTo, defaultContinuum, continuum, carriedBy and
	// deployment fields, new in this release.
	"model.invalid_continuum":                 "continuum, deployableTo, defaultContinuum",
	"model.invalid_stack_layer":               "functionalUnits[].stackLayer, hardwareItems[].stackLayer",
	"model.invalid_interface_carrier":         "interfaces[].carriedBy",
	"architecture.layer_hardware_unit":        "functionalUnits[].stackLayer",
	"architecture.hardware_item_above_hal":    "hardwareItems[].stackLayer",
	"architecture.placement_unknown":          "architecture.deployment",
	"architecture.placement_host_unknown":     "architecture.deployment",
	"architecture.placement_not_deployable":   "functionalUnits[].deployableTo",
	"architecture.variant_duplicate":          "architecture.deployment",
	"architecture.variant_default_multiple":   "architecture.deployment",
	"method.step_unknown":                     "documents.method",
	"process.accepted_by_missing":             "documents.process",
	"process.artifact_type_unknown":           "documents.process",
	"process.artifact_type_unlinkable":        "documents.process",
	"process.artifact_type_unowned":           "documents.process",
	"process.clause_ambiguous":                "documents.process",
	"process.clause_unknown":                  "documents.process",
	"process.decider_missing":                 "documents.process",
	"process.decider_multiple":                "documents.process",
	"process.dependency_undeclared":           "documents.process",
	"process.duplicate_id":                    "documents.process",
	"process.flow_unknown":                    "documents.process",
	"process.flow_version_unbumped":           "documents.process",
	"process.mapping_confirmation_incomplete": "documents.process",
	"process.mapping_confirmation_stale":      "documents.process",
	"process.mapping_confirmed_by_agent":      "documents.process",
	"process.mapping_without_evidence":        "documents.process",
	"process.module_version_conflict":         "documents.process",
	"process.module_version_too_small":        "documents.process",
	"process.not_applicable_unreasoned":       "documents.process",
	"process.phase_unknown":                   "documents.process",
	"process.rapid_not_person":                "documents.process",
	"process.reference_unpublished":           "documents.process",
	"process.reverse_missing":                 "documents.process",
	"process.role_unknown":                    "documents.process",
	"process.standard_unknown":                "documents.process",
	"process.step_unknown":                    "documents.process",
	"process.target_missing":                  "documents.process",
	"process.tool_unknown":                    "documents.process",
	// The AI decides rules (ADR-EMG-301) fire only on an acceptance with role
	// ai-decides or a requirement note AI approved:, which no released model writes.
	"acceptance.ai_decided":           "acceptedBy.role ai-decides, requirement notes AI approved:",
	"acceptance.ai_decided_while_off": "acceptedBy.role ai-decides, requirement notes AI approved:",
	// The strategy rules (ADR-EMG-293) fire only on the strategy documents.
	"strategy.duplicate_id":           "documents.strategy",
	"strategy.reference_unknown":      "documents.strategy",
	"strategy.dependency_undeclared":  "documents.strategy",
	"strategy.reference_unpublished":  "documents.strategy",
	"strategy.link_type_mismatch":     "documents.traceLinks",
	"strategy.link_version_mismatch":  "documents.traceLinks",
	"strategy.link_claimed_only":      "documents.traceLinks",
	"strategy.link_review_unrecorded": "documents.traceLinks",
	"statement.verb_first":            "documents.strategy",
	"coherence.means_end":             "documents.strategy",
}

// enforcedFromStart are the new rank-0 codes that ship enforced, with no warn
// stage, because a warning would let what they forbid pass a gate: code to the
// reason. TestEveryNewRuleStartsInRollout accepts them.
var enforcedFromStart = map[string]string{
	"acceptance.actor_not_person": "an acceptance by an AI model, bot or agent is never a person's decision; a warning would leave it recorded in the model as one (ADR-EMG-230)",
}

// releasedMinor returns the major and minor version of the latest release in
// CHANGELOG.md.
func releasedMinor(t *testing.T) (int, int) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "CHANGELOG.md"))
	if err != nil {
		t.Fatal(err)
	}
	m := releaseHeading.FindStringSubmatch(string(data))
	if m == nil {
		t.Fatal("CHANGELOG.md has no released version heading")
	}
	major, _ := strconv.Atoi(m[1])
	minor, _ := strconv.Atoi(m[2])
	return major, minor
}

// sinceProblem returns why a rule's Since breaks the release convention at
// the released version, or "": it is vMAJOR.MINOR of the latest release or the
// next one, so a rule ships at a maturity below enforce for one minor release
// and the release after it has to promote it.
func sinceProblem(r RuleRollout, major, minor int) string {
	m := sinceForm.FindStringSubmatch(r.Since)
	if m == nil {
		return fmt.Sprintf("since %q is not vMAJOR.MINOR", r.Since)
	}
	if m[1] != strconv.Itoa(major) {
		return fmt.Sprintf("since %s is not of major version %d", r.Since, major)
	}
	switch m[2] {
	case strconv.Itoa(minor), strconv.Itoa(minor + 1):
		return ""
	}
	return fmt.Sprintf("since %s: v%d.%d is released, so the rule had its minor release at %s; promote it (warn to enforce-new or enforce, enforce-new to enforce, which removes it from the table and adds it to testdata/enforced-codes.txt)", r.Since, major, minor, r.Maturity)
}

// maturityProblem returns why the maturity of an engine rule is not allowed:
// enforce is not listed (an enforced rule leaves the table), and a core or
// non-deferrable code cannot be at enforce-new, because nothing may defer it:
// it goes from warn to enforce.
func maturityProblem(r RuleRollout) string {
	switch {
	case r.Maturity != MaturityOff && r.Maturity != MaturityWarn && r.Maturity != MaturityEnforceNew:
		return fmt.Sprintf("maturity %q: list off, warn or enforce-new; an enforced rule leaves the table", r.Maturity)
	case r.Maturity == MaturityEnforceNew && (IsCoreCode(r.Code) || IsNonDeferrable(r.Code)):
		return "a core or non-deferrable code cannot be at enforce-new: nothing may defer it, so it goes from warn to enforce"
	}
	return ""
}

// The engine rollout table follows the release convention of
// the convention of engineRollouts (rollout.go): a rule is listed at off, warn or enforce-new with the
// minor release that set it, which is the latest release in CHANGELOG.md or the
// next one, so a new rule is a warning for one minor release; a core or gate
// code is never at enforce-new.
// Mutation: a row with since v0.11, or a gate code at enforce-new, fails this test.
// TRLC-LINKS: REQ-EMG-225
func TestEngineRolloutsFollowTheReleaseConvention(t *testing.T) {
	major, minor := releasedMinor(t)
	for _, r := range RuleRollouts() {
		if problem := rolloutProblem(r, major, minor); problem != "" {
			t.Errorf("engineRollouts %s: %s", r.Code, problem)
		}
	}
	if p := sinceProblem(RuleRollout{Code: "x", Since: fmt.Sprintf("v%d.%d", major, minor-1)}, major, minor); p == "" {
		t.Error("sinceProblem accepts a rule older than the latest release")
	}
}

// rolloutProblem is the first problem of a row, or "".
func rolloutProblem(r RuleRollout, major, minor int) string {
	if p := sinceProblem(r, major, minor); p != "" {
		return p
	}
	return maturityProblem(r)
}

// enforcedCodes reads testdata/enforced-codes.txt.
func enforcedCodes(t *testing.T) map[string]bool {
	t.Helper()
	f, err := os.Open(filepath.Join("testdata", "enforced-codes.txt"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	codes := map[string]bool{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if line := strings.TrimSpace(scanner.Text()); line != "" && !strings.HasPrefix(line, "#") {
			codes[line] = true
		}
	}
	return codes
}

// A new rule starts in the rollout table: every code the engine emits is an
// enforced code of testdata/enforced-codes.txt, a rule of engineRollouts, an
// opt-in code or a rank-0 code enforced from the start, and every enforced
// code is still emitted. A rule enters the list
// of enforced codes only when a release promotes it.
// Mutation: dropping the row of a rule in rollout from engineRollouts, or renaming the code a rule emits so
// that it has no row, fails this test.
// TRLC-LINKS: REQ-EMG-225
func TestEveryNewRuleStartsInRollout(t *testing.T) {
	emitted, enforced := emittedCodes(t), enforcedCodes(t)
	for _, code := range unrolledCodes(emitted, enforced) {
		t.Errorf("new rule %s: add it to engineRollouts at warn with since the next minor release (the convention of engineRollouts in rollout.go)", code)
	}
	for _, code := range missingCodes(enforced, emitted) {
		t.Errorf("testdata/enforced-codes.txt lists %s, which the engine no longer emits", code)
	}
}

// unrolledCodes are the emitted codes that are neither enforced, in rollout nor opt-in, sorted.
func unrolledCodes(emitted, enforced map[string]bool) []string {
	inRollout := map[string]bool{}
	for _, r := range RuleRollouts() {
		inRollout[r.Code] = true
	}
	var out []string
	for code := range emitted {
		if !enforced[code] && !inRollout[code] && !exemptFromRollout(code) {
			out = append(out, code)
		}
	}
	sort.Strings(out)
	return out
}

// exemptFromRollout reports whether a new code needs no rollout row: it is an
// opt-in code or a rank-0 code enforced from the start.
func exemptFromRollout(code string) bool {
	return optInCodes[code] != "" || enforcedFromStart[code] != ""
}

// missingCodes are the codes of want that got lacks, sorted.
func missingCodes(want, got map[string]bool) []string {
	var out []string
	for code := range want {
		if !got[code] {
			out = append(out, code)
		}
	}
	sort.Strings(out)
	return out
}
