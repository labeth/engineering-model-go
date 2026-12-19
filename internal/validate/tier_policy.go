// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

import (
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/labeth/engineering-model-go/internal/model"
)

// Tier severities of the policy table: deferred is a warning with the
// Deferred flag (evidence debt, still reported), then warning, then error.
const (
	tierDeferred = "deferred"
	tierWarning  = "warning"
	tierError    = "error"
)

// TierRule is one tier-keyed code of the policy table: its severity at each
// tier poc..operational (deferred, warning or error), the row that applies
// with the safety bundle, the tier from which it is an error (empty when it
// never is) without and with safety, and the bundle that emits it (empty for
// every model with lifecycle).
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, DO-MODEL-AUTHORING-CONTRACT
type TierRule struct {
	Code               string    `json:"code"`
	Severities         [5]string `json:"severities"`
	SafetySeverities   [5]string `json:"safetySeverities"`
	RequiredFrom       string    `json:"requiredFrom,omitempty"`
	RequiredFromSafety string    `json:"requiredFromSafety,omitempty"`
	Bundle             string    `json:"bundle,omitempty"`
	Note               string    `json:"note,omitempty"`
}

// tierRow is one table entry before export.
type tierRow struct {
	base   string // D, W or E per tier, poc..operational
	safety string // the row with the safety bundle; empty: same as base
	bundle string
	note   string
}

const (
	rowDebtToProduct     = "DDWEE" // deferred to prototype, warning at mvp, error from product
	rowDebtToOperational = "DDDWE"
	rowHygiene           = "DDWWE"
	rowStrictCoverage    = "WWWEE"
	rowSafetyFromMVP     = "DDEEE"
	// rowTopTwoTiers is a warning up to mvp and an error at product and
	// operational, the two highest tiers (the owner's rules for an architectural
	// dependency that names no interface and an interface that carries no data,
	// ADR-EMG-085 and ADR-EMG-086); nothing is deferred.
	rowTopTwoTiers = "WWWEE"
	// rowHealthDebt is a warning up to mvp and an error at product and
	// operational, the two highest tiers, where the bar for code quality is the
	// same and highest (ADR-EMG-057); with the safety bundle it is an error from
	// mvp. lifecycle.raise: [health.*] remains the escape hatch that makes debt
	// blocking at a lower tier.
	rowHealthDebt       = "WWWEE"
	rowHealthDebtSafety = "WWEEE"
	rowHealthDebtNote   = "code health debt (only with a health block); a warning up to mvp, an error at product and operational (from mvp with the safety bundle), an error at any tier with lifecycle.raise: [health.*]"
	// The requirement link rules follow the effective requirementLinks mode
	// (ADR-EMG-022 amended): guided below mvp unless declared strict,
	// strict from mvp.
	rowLinksStrictFromMVP = "DDEEE"
	// rowStaleEntry is a warning up to mvp and an error at product and
	// operational: an entry of an exception list (a health baseline entry, a
	// codeCoverage.exempt entry, an ENGMODEL-NOT-A-STATE comment) that matches
	// nothing, so it can be removed and the list can only shrink. Product and
	// operational apply the same engineering rules; operational adds only
	// deployment and operation (ADR-EMG-263).
	rowStaleEntry = "WWWEE"
	// rowRequirementKind is a warning up to mvp and an error at product and
	// operational: the kind fields of a requirement (ADR-EMG-275) that do
	// not resolve or that a kind needs. The rules were in rollout at warn in
	// v0.16 and at enforce-new in v0.17, and are enforced since v0.18.
	rowRequirementKind = "WWWEE"
	// rowHint is a warning at every tier: a text heuristic that suggests a
	// field, never an error (ADR-EMG-275).
	rowHint = "WWWWW"
	// rowOwnership is a warning at poc and prototype and an error from mvp:
	// the owners and fits of the enterprise and governance records
	// (ADR-EMG-295, ADR-EMG-296), so a module of reference data converted from
	// another system starts at prototype with a backlog and has to clean it
	// before it reaches mvp. The rules were in rollout at warn in v0.20 and
	// are at enforce-new since v0.21 (engineRollouts).
	rowOwnership = "WWEEE"
	// rowDecisionChain is a warning up to mvp and an error at product and
	// operational: a superseded decision whose successor the record does not
	// name (ADR-EMG-298). At warn in v0.20 and at enforce-new since v0.21
	// (engineRollouts).
	rowDecisionChain = "WWWEE"
	// rowQualification is a warning up to mvp and an error at product and
	// operational: the qualification rules (ADR-EMG-338), in rollout at warn
	// in v0.22 (engineRollouts).
	rowQualification = "WWWEE"
)

// requirementLinkCodes are the strictness-dependent rules of ADR-EMG-022:
// with requirementLinks: strict declared they are errors at every tier (the
// effective mode is the maximum of the declared one and the tier default).
var requirementLinkCodes = map[string]bool{
	"requirement.no_parent": true, "requirement.unsatisfied": true, "link.aou_unverified": true,
}

// tierTable is the engine tier policy (ADR-EMG-031, first pass of the
// tiered-development guidance §6.2 adapted to v0.10.0, ADR-EMG-036).
var tierTable = map[string]tierRow{
	"requirement.orphan":                                 {base: rowDebtToProduct},
	"link.claimed_only":                                  {base: rowDebtToProduct},
	"verification.unlinked":                              {base: rowDebtToProduct},
	"threat.verification_missing":                        {base: rowDebtToProduct},
	"requirement.no_parent":                              {base: rowLinksStrictFromMVP, note: "an error at every tier with requirementLinks: strict; strict from mvp"},
	"requirement.unsatisfied":                            {base: rowLinksStrictFromMVP, note: "an error at every tier with requirementLinks: strict; strict from mvp"},
	"link.aou_unverified":                                {base: rowLinksStrictFromMVP, note: "an error at every tier with requirementLinks: strict; strict from mvp"},
	"lifecycle.requirement_unapproved":                   {base: rowDebtToProduct, note: "requirement status draft or proposed"},
	"lifecycle.requirement_unverified":                   {base: rowDebtToOperational, note: "requirement status not verified (rejected and retired excepted)"},
	"verification.failed":                                {base: rowDebtToOperational, note: "a linked test result failed"},
	"verification.gated_only":                            {base: rowDebtToOperational, note: "every linked test is environment gated"},
	"architecture.dependency_without_interface":          {base: rowTopTwoTiers, note: "an architectural dependency (depends_on, calls, publishes, subscribes, reads, writes, streams, implements or interacts_with between functional units, actors, referenced elements, composed alias::ID elements or hardware items) that names no interface: neither end is an interface (a local one needs an owner), and two hardware items are joined by no hardware interface; self dependencies, containment and relationships to data objects or deployment targets are not asked (ADR-EMG-085)"},
	"qualification.part_temperature_outside_environment": {base: rowQualification, note: "a part whose temperature range does not cover the operating profile of a basis (ADR-EMG-338)"},
	"qualification.item_suspect":                         {base: rowQualification, note: "a qualification item whose configuration differs from the current one (ADR-EMG-338)"},
	"qualification.requirement_unqualified":              {base: rowQualification, note: "a requirement under a basis with no item passed on the current configuration (ADR-EMG-338)"},
	"qualification.condition_uncovered":                  {base: rowQualification, note: "a profile condition neither covered nor tailored out (ADR-EMG-338)"},
	"qualification.part_not_approved":                    {base: rowQualification, note: "a part not approved against the parts policy of a basis (ADR-EMG-338)"},
	"qualification.part_source_unauthorised":             {base: rowQualification, note: "a part from an unauthorised source (ADR-EMG-338)"},
	"qualification.export_class_exceeds_product":         {base: rowQualification, note: "a part export class above the product's (ADR-EMG-338)"},
	"architecture.interface_one_sided":                   {base: rowTopTwoTiers, note: "a hardware interface of a model with an electronics document that only one side implements: a port or a symbol with EM_IF and no code with ENGMODEL-LINKS to it, or the reverse (ADR-EMG-310)"},
	"architecture.interface_data_unlinked":               {base: rowTopTwoTiers, note: "a data object a hardware interface carries (dataObjects) that no hand-written code of a unit on the interface links with ENGMODEL-LINKS (ADR-EMG-328)"},
	"architecture.interface_data_undeclared":             {base: rowTopTwoTiers, note: "hand-written code that links a hardware interface and a data object the interface does not carry (ADR-EMG-328)"},
	"electronics.drc_violation":                          {base: "WWWEE", note: "a DRC item of severity error in `violations` (clearance, track width, hole, courtyard, silkscreen and the others KiCad checks) that no waiver of the drc verification accepts. A waiver accepts the items of its `type` whose text holds `match` (ADR-EMG-323)"},
	"electronics.drc_unrouted":                           {base: "WWWEE", note: "an `unconnected_items` entry of severity error (an unrouted connection) without a waiver (ADR-EMG-323)"},
	"electronics.drc_parity":                             {base: "WWWEE", note: "a `schematic_parity` entry of severity error (a footprint or net the schematic and the board disagree on; DRC run with `--schematic-parity`) without a waiver (ADR-EMG-323)"},
	"electronics.drc_report_missing":                     {base: "WWWEE", note: "a board with a board file but no drc verification with a readable kicad-cli JSON report as its evidence (ADR-EMG-323)"},
	"electronics.bom_incomplete":                         {base: "WWWEE", note: "a variant whose kicad-cli BOM export cannot be read, or a fitted reference in it without MPN or Manufacturer (ADR-EMG-323)"},
	"electronics.bom_inconsistent":                       {base: "WWWEE", note: "one MPN with several values or footprints among the fitted references (ADR-EMG-323)"},
	"electronics.part_eol":                               {base: "WWWEE", note: "a part with lifecycle `eol` or `obsolete` without a `lifecycleDecision` that names an accepted decision (ADR-EMG-323)"},
	"electronics.pullup_missing":                         {base: "WWWEE", note: "an open-drain net (an I2C SDA or SCL, or a signal with `openDrain: true`) that a board has and that no board pulls up with a fitted two-pin R from the net to a rail; or a net with open-collector pins of two parts and no pull-up on the board (ADR-EMG-323)"},
	"electronics.decoupling_missing":                     {base: "WWWEE", note: "a fitted IC (reference U or IC) whose `power_in` pin on a rail has no fitted two-pin C from that net to a ground net on the IC's sheet (ADR-EMG-323)"},
	"electronics.regulator_dropout":                      {base: "WWEEE", note: "an LDO whose lowest input (input band low) less the nominal output is below the part's `regulator.dropoutV` (ADR-EMG-323)"},
	"electronics.regulator_thermal":                      {base: "WWEEE", note: "a regulator whose junction temperature Ta + P·thetaJA exceeds the part's `thermal.maxTjC`: P = (Vin − Vout)·I + Vin·Iq for an LDO and Pout·(1/η − 1) for a switching supply, I the rail's demand with margin through the power tree, Ta the board's `ambientC` (default 25) (ADR-EMG-323)"},
	"electronics.simulator_missing":                      {base: rowDebtToProduct, note: "a board of the electronics document that no entry of `electronics.simulators` names: neither a firmware emulator nor a host board model. Not asked at poc and prototype (deferred), a warning at mvp and an error from product (ADR-EMG-330)"},
	"electronics.simulator_part_uncovered":               {base: rowDebtToProduct, note: "a fitted part of a board with a simulator that the firmware sees (an IC, reference U or IC, that is no rail regulator and whose EM_IF names a hardware interface, whose part has an I2C address or that shares a signal net with another such IC; or a part with `firmwareVisible: true`) and that no ENGMODEL-SIMULATES marker of an in-project simulator and no `covers` of an external one names (ADR-EMG-330, ADR-EMG-331)"},
	"electronics.simulator_unit_missing":                 {base: rowDebtToProduct, note: "an in-project simulator whose unit owns no source file with an `ENGMODEL-SIMULATES: <board>: ...` marker of its board (ADR-EMG-331)"},
	"electronics.simulator_config_missing":               {base: rowDebtToProduct, note: "an external simulator without `config`, or a simulator whose `config` is no readable regular file inside the model folder (ADR-EMG-331)"},
	"electronics.simulator_external_unpinned":            {base: rowTopTwoTiers, note: "an external simulator whose `tool.version` is no exact release version (empty, latest, a range or a wildcard), or whose `tool.digest` is no sha256:<64 hex> or sha512:<128 hex> (ADR-EMG-331)"},
	"electronics.port_designator_unowned":                {base: rowTopTwoTiers, note: "a port whose connector no block of its board states in designators, on a board where a block states designators (ADR-EMG-333)"},
	"electronics.connector_pin_unmapped":                 {base: "WWWWW", note: "a fitted connector (reference J, P or CN) with a port on the board that has a used pin (not on an unconnected-* net, a rail or ground) without a port (ADR-EMG-323)"},
	"architecture.interface_without_data":                {base: rowTopTwoTiers, note: "a local software interface that no flow step names in interfaceRef together with a data object in dataRefs, dataIn or dataOut (a composed alias::IF-* interface is checked in its own model; ADR-EMG-086)"},
	"behavior.state_unreachable":                         {base: rowHygiene},
	"behavior.machine_deadlock":                          {base: rowHygiene, note: "a non-final machine state without outgoing transition"},
	"behavior.transition_nondeterministic":               {base: rowHygiene, note: "two transitions from one state on one trigger without distinguishing guards"},
	"behavior.transition_no_trigger":                     {base: rowHygiene, note: "a transition without on and without guard"},
	"behavior.invariant_unlinked":                        {base: rowHygiene, note: "a machine invariant linked to no existing requirement"},
	"behavior.event_unused":                              {base: rowHygiene},
	"behavior.flow_step_no_onerror":                      {base: rowHygiene},
	"contract.unrealized":                                {base: rowHygiene},
	"verification.status_stale":                          {base: rowHygiene},
	"code.missing_trlc_link":                             {base: rowStrictCoverage, note: "strict code linking (coverage.strictStatus); an error without lifecycle"},
	"code.invalid_trlc_link":                             {base: rowStrictCoverage, note: "strict code linking (coverage.strictStatus); an error without lifecycle"},
	"code.scan_failed":                                   {base: rowStrictCoverage, note: "strict code linking (coverage.strictStatus)"},
	"code.owner_unresolved":                              {base: rowStrictCoverage, note: "a source file whose ENGMODEL-OWNER-UNIT marker is missing or names no functional unit (test and generated files excepted)"},
	"code.model_link_kind_mismatch":                      {base: rowStrictCoverage, note: "an ENGMODEL-LINKS target that exists but is a requirement or a catalog term, not a model element"},
	"code.trace_unattached":                              {base: rowStrictCoverage, note: "a trace marker block not attached to any declaration"},
	"behavior.requirement_unmodeled":                     {base: rowHygiene, note: "an event-driven or state-driven requirement that no machine invariant lists and whose appliesTo names no machine, state, transition, event or flow (only in a model with a machine; retired, rejected and derived requirements excepted), and a requirement of kind invariant that no machine invariant lists; a relational requirement is not asked (ADR-EMG-275)"},
	"ownership.owner_missing":                            {base: rowOwnership, note: "a business capability of level 1 or 2, a value stream, an application, an obligation, a principle, a policy, a guardrail or a standard of origin organisation without owner, or a business capability below level 2 whose parents name none (ADR-EMG-295)"},
	"ownership.owner_unresolved":                         {base: rowOwnership, note: "an owner of such a record written as text, not as the ID of a role, org unit, team, actor or stakeholder (ADR-EMG-295)"},
	"decision.superseded_by_missing":                     {base: rowDecisionChain, note: "a decision with status superseded that names no supersededBy (ADR-EMG-298)"},
	"decision.supersede_unlinked":                        {base: rowDecisionChain, note: "a decision supersededBy that names no decision of the model, or one whose supersedes does not list it (ADR-EMG-298)"},
	// The accountability fields (ADR-EMG-299, REQ-EMG-354).
	"process.decider_missing":                     {base: rowOwnership, note: "a decision or checkpoint step without a Decide role (rapid.D); a warning below mvp, so a process converted from another tool is held at prototype (ADR-EMG-299)"},
	"process.standard_edition_missing":            {base: rowOwnership, note: "a standard without edition (ADR-EMG-299)"},
	"process.flow_version_missing":                {base: rowOwnership, note: "a process flow without version (ADR-EMG-299)"},
	"process.flow_owner_missing":                  {base: rowOwnership, note: "a process flow without owner (ADR-EMG-299)"},
	"strategy.initiative_owner_missing":           {base: rowOwnership, note: "an initiative without owner (ADR-EMG-299)"},
	"decision.draft":                              {base: rowOwnership, note: "a decision with status draft (ADR-EMG-299)"},
	"decision.draft_incomplete":                   {base: rowOwnership, note: "a draft decision without date, context, decision text or consequences (ADR-EMG-299)"},
	"capability.fit_missing":                      {base: rowOwnership, note: "a trace link to a business capability (BCAP-) without fit; an application's supports may state a fit but need none (ADR-EMG-296)"},
	"requirement.kind_unknown":                    {base: rowRequirementKind, note: "a requirement kind that is not reaction, invariant, bounded-response, liveness, relational or parametric (ADR-EMG-275, ADR-EMG-310)"},
	"requirement.quantity_missing":                {base: rowRequirementKind, note: "a parametric requirement without quantity (ADR-EMG-310)"},
	"requirement.deadline_missing":                {base: rowRequirementKind, note: "a bounded-response requirement without deadline (ADR-EMG-275)"},
	"requirement.deadline_invalid":                {base: rowRequirementKind, note: "a requirement deadline whose bound is not positive, whose unit is not a catalog term or whose clock is not an Integer variable of a local machine (ADR-EMG-275)"},
	"requirement.order_unresolved":                {base: rowRequirementKind, note: "a requirement until or after that names no catalog or behavior event (ADR-EMG-275)"},
	"requirement.foreach_unresolved":              {base: rowRequirementKind, note: "a requirement forEach that names no catalog term (ADR-EMG-275)"},
	"requirement.relational_evidence_missing":     {base: rowRequirementKind, note: "a relational requirement without evidence (test, translation-validation or analysis; ADR-EMG-275)"},
	"requirement.kind_mismatch_hint":              {base: rowHint, note: "a requirement without kind whose text says always, never, shall not, eventually or within; an explicit kind, reaction included, answers it (ADR-EMG-275)"},
	"behavior.machine_unverified":                 {base: rowHygiene, note: "a machine with no invariant, or an invariant with no current formal result when a formal evidence file exists"},
	"behavior.state_unlinked":                     {base: rowHygiene, note: "a state of a machine that lists no requirement in its own requirements (only in a model with a machine; imported alias::ID machines excepted)"},
	"behavior.transition_unlinked":                {base: rowHygiene, note: "a transition of a machine that lists no requirement in its own requirements (only in a model with a machine; imported alias::ID machines excepted)"},
	"behavior.event_unlinked":                     {base: rowHygiene, note: "an event that a machine transition triggers on and that lists no requirement in its own requirements (only in a model with a machine)"},
	"code.unit_unlinked":                          {base: rowDebtToProduct, note: "a functional unit that no scanned non-test source names in ENGMODEL-OWNER-UNIT or ENGMODEL-LINKS (only with scanned source; an element in codeCoverage.exempt excepted)"},
	"code.machine_unlinked":                       {base: rowDebtToProduct, note: "a machine whose owner unit, own ID, state IDs and transition IDs no scanned non-test source names"},
	"code.interface_unlinked":                     {base: rowDebtToProduct, note: "a software interface owned by a local functional unit that no scanned non-test source names in ENGMODEL-LINKS"},
	"code.state_unlinked":                         {base: rowHygiene, note: "a state of a machine owned by a local functional unit that no scanned non-test source names in ENGMODEL-LINKS"},
	"code.transition_unlinked":                    {base: rowHygiene, note: "a transition of a machine owned by a local functional unit that no scanned non-test source names in ENGMODEL-LINKS"},
	"code.event_unlinked":                         {base: rowHygiene, note: "an event that a transition of a machine owned by a local functional unit triggers on and that no scanned non-test source names in ENGMODEL-LINKS"},
	"code.flow_unlinked":                          {base: rowDebtToOperational, note: "a flow that touches a software interface owned by a local functional unit and that no scanned non-test source names in ENGMODEL-LINKS"},
	"code.data_unlinked":                          {base: rowDebtToOperational, note: "a data object that a flow touching a local software interface carries and that no scanned non-test source names in ENGMODEL-LINKS"},
	"code.exemption_unused":                       {base: rowStaleEntry, note: "a codeCoverage.exempt entry that matches no unlinked element, so it can be removed (only with scanned source)"},
	"code.state_candidate_unlinked":               {base: rowHygiene, note: "a Go named type with three or more constants, a struct field of that type and an assignment to a field of that name in non-test source, linked to no machine and not marked ENGMODEL-NOT-A-STATE (ADR-EMG-070); names ending in Kind, Severity, Format, Type, Reason, Mode or Option are not asked; the error at operational is provisional and the narrow name rule (State, Status, Phase, Stage, Lifecycle) is not tiered separately"},
	"code.state_suppression_unused":               {base: rowStaleEntry, note: "an ENGMODEL-NOT-A-STATE comment on a declaration that is not a state-like candidate or that already links a machine, so it can be removed (only with scanned Go source)"},
	"gemara.control_needs_review":                 {base: rowDebtToOperational, note: "the Gemara evaluation log marks the control Needs Review"},
	"lifecycle.aviation_profile_missing":          {base: rowSafetyFromMVP, bundle: model.BundleSafety},
	"lifecycle.software_level_missing":            {base: rowSafetyFromMVP, bundle: model.BundleSafety},
	"aviation.state_below_tier":                   {base: rowSafetyFromMVP, note: "evidence state below the tier floor (none below mvp)"},
	"aviation.lifecycle.missing_category":         {base: rowSafetyFromMVP, note: "load-fatal without lifecycle"},
	"aviation.tool.incomplete_credit_assessment":  {base: rowSafetyFromMVP, note: "load-fatal without lifecycle"},
	"aviation.derived.incomplete_safety_feedback": {base: rowSafetyFromMVP, note: "load-fatal without lifecycle"},
	"catalog.term_unreferenced":                   {base: rowStrictCoverage, note: "a catalog term referenced nowhere in the model (only with lintRun.mode: strict)"},
	"composition.dependency_below_tier":           {base: rowDebtToProduct, note: "unless a risk with recorded acceptance names the dependency alias in dependencies (or the composing subsystem in appliesTo)"},
	// Code health (ADR-EMG-052, ADR-EMG-057): debt is a warning up to mvp and an
	// error at product and operational (from mvp with the safety bundle);
	// lifecycle.raise: [health.*] makes it an error at any tier. A regression, a
	// new or worsened high finding against the base revision, has the same row.
	"health.complex_method":             {base: rowHealthDebt, safety: rowHealthDebtSafety, note: rowHealthDebtNote},
	"health.large_method":               {base: rowHealthDebt, safety: rowHealthDebtSafety, note: rowHealthDebtNote},
	"health.deep_nesting":               {base: rowHealthDebt, safety: rowHealthDebtSafety, note: rowHealthDebtNote},
	"health.bumpy_road":                 {base: rowHealthDebt, safety: rowHealthDebtSafety, note: rowHealthDebtNote},
	"health.complex_conditional":        {base: rowHealthDebt, safety: rowHealthDebtSafety, note: rowHealthDebtNote},
	"health.excess_arguments":           {base: rowHealthDebt, safety: rowHealthDebtSafety, note: rowHealthDebtNote},
	"health.primitive_obsession":        {base: rowHealthDebt, safety: rowHealthDebtSafety, note: rowHealthDebtNote},
	"health.brain_method":               {base: rowHealthDebt, safety: rowHealthDebtSafety, note: rowHealthDebtNote},
	"health.large_assertion_block":      {base: rowHealthDebt, safety: rowHealthDebtSafety, note: rowHealthDebtNote},
	"health.duplicated_assertion_block": {base: rowHealthDebt, safety: rowHealthDebtSafety, note: rowHealthDebtNote},
	"health.waiver_unused":              {base: rowHealthDebt, safety: rowHealthDebtSafety, note: "a health waiver that matches no finding (only with a health block); a stale waiver hides debt, so it is an error where the debt is an error"},
	// A stale baseline entry is a debt that was paid but not removed from the
	// file: a warning up to mvp and an error at product and operational, where
	// the debt is zero or accepted (the baseline can only shrink, ADR-EMG-059,
	// ADR-EMG-263).
	"health.baseline_stale": {base: rowStaleEntry, note: "a health baseline entry that matches no finding, so it can be removed (only with a health baseline)"},
	"health.regression":     {base: "WWWEE", safety: "WWEEE", note: "a new or worsened high health finding against the baseline (only with a health block)"},
	// A source file whose score is below the floor (10.0) and that no baseline
	// entry covers (ADR-EMG-087): the baseline is the explicit, shrinking list of
	// exceptions, so a new file or a file with no entry has to be clean at once.
	"health.file_below_floor": {base: "WWWEE", safety: "WWEEE", note: "a source file whose code health score is below the floor (10.0, health.floor) and that no baseline entry covers; the scan and enghealth check report it (ADR-EMG-087)"},
	// A change that weakens the policy it is measured by (a higher limit, a
	// wider exclude or override, a lower tier) is reported against the base
	// revision by enghealth check; a policyDecision records it.
	"health.policy_weakened": {base: "WWWEE", safety: "WWEEE", note: "a change that raises a health limit, widens health.exclude or an override or lowers the tier against the base revision, without an accepted health.policyDecision (only with a health block)"},
}

// coreCodes are the rank-0 code patterns: never tier keyed and never
// deferred by a POA&M item. The list is closed (TestCoreCodesAreClosed...).
var coreCodes = []string{
	"model.duplicate_id", "model.broken_reference", "model.invalid_*", "model.missing_*",
	"code.dangling_*", "composition.cycle", "composition.lock_*",
	"link.version_mismatch", "link.broken", "link.parent_unknown", "link.parent_missing", "link.child_unpublished",
	"link.review_unrecorded", "link.invalid_status", "contract.realizer_unpublished", "requirement.realizes_unknown",
	"risk.acceptance_unrecorded", "acceptance.actor_not_person",
	"lifecycle.invalid_tier", "lifecycle.invalid_bundle", "lifecycle.tier_decision_mismatch",
	"lifecycle.requirement_links_conflict", "lifecycle.poam_defers_core",
	"lifecycle.missing", "lifecycle.bundles_missing", "lifecycle.tier_decision_missing",
	"model.requirement_links_missing", "model.unsupported_schema_version", "model.id_missing",
	"lint.mode_missing", "lint.mode_invalid", "lint.mode_guided_at_tier", "health.block_missing",
	"aviation.ai_actor_as_credit", "aviation.authority_state_unevidenced",
	"composition.dependency_tier_unknown",
}

// CoreCodes returns the rank-0 code patterns (a trailing * matches a code
// prefix): integrity rules that are errors at every tier, are never keyed by
// the tier policy and that no POA&M item can defer.
// TRLC-LINKS: REQ-EMG-125
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func CoreCodes() []string {
	return append([]string(nil), coreCodes...)
}

// nonDeferrable are codes that stay tier keyed (or tiered by their own rule)
// but that no POA&M item may defer: they report that the gate itself is being
// weakened or that evidence failed, so a defer would hide the thing the item
// is meant to be measured by. They are not core: core codes are errors at
// every tier and never tier keyed, whereas these keep their severity by tier
// (health.regression is WWWEE, verification.failed is DDDWE) and only the
// POA&M defer is refused. ApplyTierPolicy ignores a defer for them, and a
// defers entry that names one is lifecycle.poam_defers_core. The list is closed (TestNonDeferrableCodes...).
var nonDeferrable = []string{
	"health.policy_weakened", "health.regression", "health.baseline_stale", "health.waiver_unused", "health.file_below_floor",
	"verification.failed", "lifecycle.poam_overdue", "lifecycle.poam_defers_unused", "lifecycle.poam_defers_undated",
	"lifecycle.poam_defers_unreasoned", "lifecycle.poam_defers_pattern",
}

// NonDeferrableCodes returns the codes no POA&M item can defer although the
// tier policy keys their severity.
// TRLC-LINKS: REQ-EMG-129
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func NonDeferrableCodes() []string {
	return append([]string(nil), nonDeferrable...)
}

// IsNonDeferrable reports whether a code is one no POA&M item can defer.
// TRLC-LINKS: REQ-EMG-129
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func IsNonDeferrable(code string) bool {
	for _, c := range nonDeferrable {
		if c == code {
			return true
		}
	}
	return false
}

// IsCoreCode reports whether a code is a rank-0 core code.
// TRLC-LINKS: REQ-EMG-125, REQ-EMG-129
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func IsCoreCode(code string) bool {
	for _, p := range coreCodes {
		if matchCodePattern(p, code) {
			return true
		}
	}
	return false
}

// matchCodePattern matches a code against an exact code or a pattern ending
// in * (a prefix).
// TRLC-LINKS: REQ-EMG-125
func matchCodePattern(pattern, code string) bool {
	pattern = strings.TrimSpace(pattern)
	if prefix, ok := strings.CutSuffix(pattern, "*"); ok {
		return strings.HasPrefix(code, prefix)
	}
	return pattern == code
}

// letterSeverity maps a table letter to its severity name.
// TRLC-LINKS: REQ-EMG-125
func letterSeverity(letter byte) string {
	switch letter {
	case 'E':
		return tierError
	case 'W':
		return tierWarning
	}
	return tierDeferred
}

// rowSeverities expands a row string to the five severity names.
// TRLC-LINKS: REQ-EMG-125
func rowSeverities(row string) [5]string {
	var out [5]string
	for i := range out {
		out[i] = letterSeverity(row[i])
	}
	return out
}

// requiredFrom returns the first tier at which a row is an error.
// TRLC-LINKS: REQ-EMG-125
func requiredFrom(row [5]string) string {
	for i, s := range row {
		if s == tierError {
			return model.Tiers[i]
		}
	}
	return ""
}

// TierPolicy returns the tier-keyed codes with their severity per tier,
// sorted by code. It is the table ApplyTierPolicy applies; engineering-flow
// renders it as "Severity by tier" in MODEL-RULES.md.
// TRLC-LINKS: REQ-EMG-125
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, DO-MODEL-AUTHORING-CONTRACT
func TierPolicy() []TierRule {
	out := make([]TierRule, 0, len(tierTable))
	for code, row := range tierTable {
		safety := row.safety
		if safety == "" {
			safety = row.base
		}
		r := TierRule{Code: code, Severities: rowSeverities(row.base), SafetySeverities: rowSeverities(safety), Bundle: row.bundle, Note: row.note}
		r.RequiredFrom, r.RequiredFromSafety = requiredFrom(r.Severities), requiredFrom(r.SafetySeverities)
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out
}

// TierPolicyMarkdown renders TierPolicy as a Markdown table: one row per
// code, D (deferred), W (warning) or E (error) per tier, with the safety
// row where it differs.
// TRLC-LINKS: REQ-EMG-125
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, DO-MODEL-AUTHORING-CONTRACT
func TierPolicyMarkdown() string {
	letter := map[string]string{tierDeferred: "D", tierWarning: "W", tierError: "E"}
	var b strings.Builder
	b.WriteString("| Code | poc | prototype | mvp | product | operational |\n|---|---|---|---|---|---|\n")
	row := func(label string, severities [5]string) {
		b.WriteString("| " + label + " |")
		for _, s := range severities {
			b.WriteString(" " + letter[s] + " |")
		}
		b.WriteString("\n")
	}
	for _, r := range TierPolicy() {
		label := "`" + r.Code + "`"
		if r.Bundle != "" {
			label += " (" + r.Bundle + " bundle)"
		}
		row(label, r.Severities)
		if r.SafetySeverities != r.Severities {
			row("`"+r.Code+"` with safety", r.SafetySeverities)
		}
	}
	return b.String()
}

// TierKeyed reports whether the tier policy sets a code's severity.
// TRLC-LINKS: REQ-EMG-125, REQ-EMG-130
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func TierKeyed(code string) bool {
	_, ok := tierTable[code]
	return ok
}

// EffectiveTier returns the project tier of a model (lowercased) and its
// rank 1..5; ok is false without lifecycle or with an unknown tier, and then
// no tier rule applies.
// TRLC-LINKS: REQ-EMG-124, REQ-EMG-125
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func EffectiveTier(b model.Bundle) (string, int, bool) {
	if b.Manifest.Lifecycle == nil {
		return "", 0, false
	}
	rank := model.TierRank(b.Manifest.Lifecycle.Tier)
	if rank == 0 {
		return "", 0, false
	}
	return model.Tiers[rank-1], rank, true
}

// EffectiveRequirementLinkMode returns the requirement link strictness that
// applies: the declared requirementLinks, raised to strict from tier mvp
// (the effective maximum of ADR-EMG-031).
// TRLC-LINKS: REQ-EMG-127
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func EffectiveRequirementLinkMode(b model.Bundle) string {
	if _, rank, ok := EffectiveTier(b); ok && rank >= model.TierRank(model.TierMVP) {
		return model.RequirementLinksStrict
	}
	return model.RequirementLinkMode(b.Manifest)
}

// raised reports whether lifecycle.raise names a code (exactly or by a
// family.* pattern).
// TRLC-LINKS: REQ-EMG-125
func raised(b model.Bundle, code string) bool {
	if b.Manifest.Lifecycle == nil {
		return false
	}
	for _, p := range b.Manifest.Lifecycle.Raise {
		if matchCodePattern(p, code) {
			return true
		}
	}
	return false
}

// RendersDespite reports whether an error diagnostic lets the AsciiDoc
// document render in a model with lifecycle (D15 extended, ADR-EMG-032): a
// code whose severity the tier policy sets (a tier-keyed code or one
// lifecycle.raise names) fails the check but not the render; every other
// error, the rank-0 core codes included, stops it as before.
// TRLC-LINKS: REQ-EMG-130
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, FU-ASCIIDOC-GENERATOR
func RendersDespite(b model.Bundle, code string) bool {
	if _, _, ok := EffectiveTier(b); !ok || IsCoreCode(code) {
		return false
	}
	return TierKeyed(code) || raised(b, code)
}

// asOfOverride is the date SetAsOf pins; asOfMu guards it.
var (
	asOfMu       sync.RWMutex
	asOfOverride time.Time
)

// asOfEnv names the environment variable that pins the date POA&M expiry is
// measured at (YYYY-MM-DD), for reproducible runs and tests.
const asOfEnv = "ENGMOD_AS_OF"

// SetAsOf pins the date AsOf returns; the zero time clears the pin. The CLIs
// need not call it: AsOf falls back to ENGMOD_AS_OF and then to today.
// TRLC-LINKS: REQ-EMG-129
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func SetAsOf(t time.Time) {
	asOfMu.Lock()
	defer asOfMu.Unlock()
	asOfOverride = t
}

// AsOf returns the date POA&M expiry is measured at, the edge of the
// otherwise clock-free engine: the date SetAsOf pinned, else ENGMOD_AS_OF
// (YYYY-MM-DD; an unparsable value is ignored, never read as "no expiry"),
// else today's UTC date. ApplyTierPolicy and Bundle use it; the pure
// ApplyTierPolicyAt takes the date as a parameter, and the zero time means
// that no item expires.
// TRLC-LINKS: REQ-EMG-129
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func AsOf() time.Time {
	asOfMu.RLock()
	pinned := asOfOverride
	asOfMu.RUnlock()
	if !pinned.IsZero() {
		return pinned
	}
	if v := strings.TrimSpace(os.Getenv(asOfEnv)); v != "" {
		if t, err := time.Parse(time.DateOnly, v); err == nil {
			return t
		}
	}
	now := time.Now().UTC()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

// ApplyTierPolicy is ApplyTierPolicyAt at AsOf(): the form every entry point
// calls on the merged list, with POA&M expiry measured at the CLI date.
// TRLC-LINKS: REQ-EMG-125, REQ-EMG-126, REQ-EMG-127, REQ-EMG-129
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func ApplyTierPolicy(b model.Bundle, diags []Diagnostic) []Diagnostic {
	return ApplyTierPolicyAt(b, diags, AsOf())
}

// ApplyTierPolicyAt returns the diagnostics with the severities of the
// project tier and the maturity of the engine rules in rollout. It is
// ApplyTierPolicyWithAt without rules of the caller.
// TRLC-LINKS: REQ-EMG-125, REQ-EMG-126, REQ-EMG-127, REQ-EMG-129, REQ-EMG-220, REQ-EMG-221
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func ApplyTierPolicyAt(b model.Bundle, diags []Diagnostic, asOf time.Time) []Diagnostic {
	return applyTierPolicy(b, diags, policyOptions{asOf: asOf})
}

// policyOptions are the date of a policy run and the caller's own rules in
// rollout.
type policyOptions struct {
	asOf  time.Time
	extra []RuleRollout
}

// applyTierPolicy returns the diagnostics with the severities of the project
// tier and of the rules in rollout (the engine table and the caller's own
// rules, opts.extra) at opts.asOf:
//
//   - Tier: each tier-keyed code gets RequiredFrom and the severity of its row
//     (deferred is a warning with Deferred set); a requirement link rule stays
//     an error with requirementLinks: strict declared; rank-0 core codes and
//     codes the table does not key keep their severity.
//   - Deferred set: an honoured POA&M item (open, milestone tier:<project
//     tier>, dueDate not before asOf; the zero asOf expires nothing) with a
//     defers entry that names the finding defers it to a warning with
//     PoamRef. An entry names a finding by its exact code and its path or
//     stable location, or the ID of an item on that location (ref); a code
//     pattern or an entry without a location names none, except that it
//     defers as ADR-EMG-033 did (the pattern as a code prefix) while
//     lifecycle.poam_defers_pattern is staged at warn. It defers a
//     tier-keyed code or a warning; an untiered error and a non-deferrable
//     code are never deferred.
//   - Raise: lifecycle.raise makes a code an error.
//   - Maturity: the effective severity is the lower of the tier result and the
//     rule's maturity. A rule that is off reports nothing. At warn an error is a
//     warning, unless lifecycle.raise names the code. At enforce-new the tier
//     result holds, except that the entries of the rule defer an untiered
//     error too: a finding is an error only outside the deferred set.
//     At enforce, the default of every rule the tables do not list, nothing
//     changes. A finding of a rule at warn or enforce-new carries its Maturity
//     and stable Location; an uncovered error at enforce-new names in its
//     remedy the defers entry that would cover it.
//
// Without lifecycle only the maturity applies. It is idempotent and does not
// modify its input.
// TRLC-LINKS: REQ-EMG-125, REQ-EMG-126, REQ-EMG-127, REQ-EMG-129, REQ-EMG-220, REQ-EMG-221, REQ-EMG-222
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func applyTierPolicy(b model.Bundle, diags []Diagnostic, opts policyOptions) []Diagnostic {
	run := newTierPolicyRun(b, opts)
	out := make([]Diagnostic, 0, len(diags))
	for _, d := range diags {
		if run.apply(&d) {
			out = append(out, d)
		}
	}
	return out
}

// tierPolicyRun is the context applyTierPolicy applies to each diagnostic.
type tierPolicyRun struct {
	b              model.Bundle
	tiered         bool
	rank           int
	safety         bool
	declaredStrict bool
	defers         deferIndex
	match          *deferMatcher
	rules          map[string]RuleRollout
}

// newTierPolicyRun prepares the run of a bundle with the options.
// TRLC-LINKS: REQ-EMG-125, REQ-EMG-220
func newTierPolicyRun(b model.Bundle, opts policyOptions) *tierPolicyRun {
	rules := rolloutIndex(opts.extra)
	run := &tierPolicyRun{b: b, match: newDeferMatcher(b, rules), rules: rules}
	tier, rank, ok := EffectiveTier(b)
	if !ok {
		return run
	}
	run.tiered, run.rank = true, rank
	run.safety = b.Manifest.Lifecycle.HasBundle(model.BundleSafety)
	run.declaredStrict = model.RequirementLinkMode(b.Manifest) == model.RequirementLinksStrict
	run.defers = deferIndex{items: activePoamItems(b, tier, opts.asOf), match: run.match}
	return run
}

// apply sets the tier severity, the POA&M defer, the raise and the maturity of
// one diagnostic and reports whether it is kept (a rule that is off drops it);
// a rank-0 core code keeps its tier severity.
// TRLC-LINKS: REQ-EMG-125, REQ-EMG-126, REQ-EMG-127, REQ-EMG-129, REQ-EMG-220
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (r *tierPolicyRun) apply(d *Diagnostic) bool {
	rule := r.rules[d.Code]
	if rule.Maturity == MaturityOff {
		return false
	}
	if r.tiered && !IsCoreCode(d.Code) {
		r.applyRow(d)
		r.applyDefer(d, rule)
		if raised(r.b, d.Code) {
			d.Severity, d.Deferred, d.PoamRef = SeverityError, false, ""
		}
	}
	r.applyMaturity(d, rule)
	return true
}

// applyRow gives a tier-keyed code the severity of its row at the tier.
// TRLC-LINKS: REQ-EMG-125, REQ-EMG-127
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (r *tierPolicyRun) applyRow(d *Diagnostic) {
	row, keyed := tierTable[d.Code]
	if !keyed {
		return
	}
	severities := rowSeverities(row.line(r.safety))
	severity := severities[r.rank-1]
	d.RequiredFrom = requiredFrom(severities)
	if r.declaredStrict && requirementLinkCodes[d.Code] {
		severity, d.RequiredFrom = tierError, model.TierPoC
	}
	d.Severity, d.Deferred, d.PoamRef = SeverityWarning, severity == tierDeferred, ""
	if severity == tierError {
		d.Severity = SeverityError
	}
}

// line returns the row of the tier table for a model with or without the
// safety bundle.
// TRLC-LINKS: REQ-EMG-125
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (row tierRow) line(safety bool) string {
	if safety && row.safety != "" {
		return row.safety
	}
	return row.base
}

// applyDefer defers a diagnostic named by an honoured POA&M item. A defer
// covers tier-keyed codes and warnings; an untiered error keeps its severity
// (the engine never lowers it outside the table), and a non-deferrable code
// keeps its tier severity. A finding of a rule at enforce-new is deferred
// whatever its severity: its deferred set is the exact entries that name it
// (an entry that names a rule, honoured while lifecycle.poam_defers_pattern is
// staged, defers only what ADR-EMG-033 deferred).
// TRLC-LINKS: REQ-EMG-129, REQ-EMG-221, REQ-EMG-246
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (r *tierPolicyRun) applyDefer(d *Diagnostic, rule RuleRollout) {
	ordinary := deferrable(d)
	if rule.Maturity != MaturityEnforceNew && !ordinary {
		return
	}
	if ref := r.defers.find(*d, !ordinary); ref != "" {
		d.Severity, d.Deferred, d.PoamRef = SeverityWarning, true, ref
	}
}

// deferrable reports whether a POA&M item may defer a diagnostic.
// TRLC-LINKS: REQ-EMG-129
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func deferrable(d *Diagnostic) bool {
	return !IsNonDeferrable(d.Code) && (TierKeyed(d.Code) || d.Severity != SeverityError)
}

// activePoamItem is an open POA&M item of the project tier that carries
// defers and is not overdue, with its index in poamItems.
type activePoamItem struct {
	index int
	item  model.POAMItem
}

// activePoamItems returns the POA&M items whose defers are honoured at the
// tier and date: milestone tier:<tier>, a status other than completed, at
// least one defers entry, and no dueDate before asOf.
// TRLC-LINKS: REQ-EMG-129
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func activePoamItems(b model.Bundle, tier string, asOf time.Time) []activePoamItem {
	milestone := "tier:" + tier
	var items []activePoamItem
	for i, p := range b.Architecture.AuthoredArchitecture.POAMItems {
		if honoursDefers(p, milestone, asOf) {
			items = append(items, activePoamItem{index: i, item: p})
		}
	}
	return items
}

// honoursDefers reports whether an item is open at the milestone, carries
// defers and is not overdue at asOf.
// TRLC-LINKS: REQ-EMG-129
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func honoursDefers(p model.POAMItem, milestone string, asOf time.Time) bool {
	if !strings.EqualFold(strings.TrimSpace(p.Milestone), milestone) || poamCompleted(p) {
		return false
	}
	return len(p.Defers) > 0 && !poamOverdue(p, asOf)
}

// poamCompleted reports whether an item's status is completed.
// TRLC-LINKS: REQ-EMG-129
func poamCompleted(p model.POAMItem) bool {
	return strings.EqualFold(strings.TrimSpace(p.Status), "completed")
}

// poamOverdue reports whether an open item's dueDate (YYYY-MM-DD; a longer
// timestamp is read by its date) is before asOf. An unparsable dueDate or the
// zero asOf is never overdue.
// TRLC-LINKS: REQ-EMG-129
func poamOverdue(p model.POAMItem, asOf time.Time) bool {
	if asOf.IsZero() || poamCompleted(p) {
		return false
	}
	due := strings.TrimSpace(p.DueDate)
	if len(due) > len(time.DateOnly) {
		due = due[:len(time.DateOnly)]
	}
	t, err := time.Parse(time.DateOnly, due)
	if err != nil {
		return false
	}
	y, m, d := asOf.UTC().Date()
	return t.Before(time.Date(y, m, d, 0, 0, 0, 0, time.UTC))
}
