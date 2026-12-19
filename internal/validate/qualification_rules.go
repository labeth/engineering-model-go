// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

// The remedies and reference rows of the qualification rules
// (ADR-EMG-338).

// qualificationRemedies are the remedies of the qualification rules.
var qualificationRemedies = map[string]string{
	codeQualReference:              "name a record of the kind the field takes (a hardware item, board, hardware interface with external: true, requirement, decision, functional unit, standard, obligation, basis, profile, ENV-ID/CONDITION-ID or STD-ID/CLAUSE), or alias::ID of a dependency",
	codeQualResultUnaccepted:       "a person records the result: acceptedBy {actor (the person: @login, name or an ACT-* person), date, statement (their words) or decisionRef, independence}; an agent writes state claimed and never passed or failed",
	codeQualPartTemperature:        "choose a part whose operating range covers the profile (an industrial, automotive or military grade), record the analysis or uprating that justifies it, or tailor the condition out with a reason if the environment does not apply",
	codeQualItemSuspect:            "run the item again on the current configuration and record the new configuration and result, or, when a person shows the change does not affect it, have that person record the item on the current configuration with their acceptance",
	codeQualRequirementUnqualified: "add a qualification item that names the requirement and record its result on the current configuration, or tailor its condition out with a reason",
	codeQualConditionUncovered:     "add a qualification item whose condition names it, or tailor the condition out: notApplicable {reason, decision}",
	codeQualPartNotApproved:        "record the part's approval against the approved parts list (qualification.approval {status, list}), the decision that approves a nonstandard part, or choose an approved part",
	codeQualPartSourceUnauthorised: "buy the part from its manufacturer or an authorised or franchised distributor, or record the decision that approves the broker part with its counterfeit-avoidance evidence in a basis whose parts policy allows brokers",
	codeQualEvidenceClass:          "replace the content with an xref {env, id} to the environment that holds it at its class (existence only), or ask the classification function to confirm a lower class",
	codeQualExportExceeds:          "ask trade compliance to determine the product's class with the part, or choose a part with a lower control; the engine never determines a class",
	codeQualExportPending:          "ask trade compliance for the determination and record it: export {jurisdiction, class, basis: trade_compliance, ref}",
}

// The severities of the qualification rules.
const (
	qualError    = "error, every tier"
	qualTierRow  = "warning up to mvp, error at product and operational (tier row WWWEE); at warn in v0.22"
	qualWarning  = "warning, at tier product and operational; at warn in v0.22"
	qualClassSev = "error, every tier; at warn in v0.22"
)

// qualificationRuleDocs describe the qualification rules for the
// reference.
var qualificationRuleDocs = []RuleDoc{
	{Code: codeQualReference, Severity: qualError, At: "`qualification.<list>[i].<field>`",
		Rule: "a field of the qualification document that names no record of a kind it takes: a basis's `product` (HW-*), `obligation` (OBL-*), `derating` and `partsPolicy.decision` (DEC-*), `standards[].standard` and `safety.standard` (STD-*), `standards[].profile` (ENV-*) and `baseline.firmware[].unit` (FU-*); a profile's `basis` and `appliesTo` (HW-*, BRD-*, HWIF-*); a condition's `requirements`, `notApplicable.decision`, `clause` (STD-ID/CLAUSE of a standard of the model) and `ports` (a hardware interface with `external: true`); an item's `condition` (ENV-ID/CONDITION-ID), `requirements`, `clause`, `similarTo` and its configuration's `item`, `boards[].board` and `firmware[].unit`. An alias::ID is left to the composition (ADR-EMG-338)"},
	{Code: codeQualResultUnaccepted, Severity: qualError, At: "`qualification.items[i].acceptedBy`",
		Rule: "an item with state `passed` or `failed` without a complete `acceptedBy` (actor, date, statement or decisionRef, independence): only a person sets a result, an agent writes `claimed`; an actor that names an AI model, a bot or an agent is `acceptance.actor_not_person` (ADR-EMG-338)"},
	{Code: codeQualPartTemperature, Severity: qualTierRow, At: "`electronics.parts[i].tempRangeC`",
		Rule: "a part whose `tempRangeC` does not cover the lowest `min` or the highest `max` of the applicable temperature conditions of phase operation (or without a phase) of the profiles of a basis; the message names the conditions and the derived envelope of the parts (the range every part with a range covers and the parts that limit each end) (ADR-EMG-338)"},
	{Code: codeQualItemSuspect, Severity: qualTierRow, At: "`qualification.items[i].configuration`",
		Rule: "a claimed, passed or failed item whose configuration differs from the current one: the product revision or a firmware version other than the `baseline` of its basis, a board revision other than the board's `revision`, or a release manifest sha256 other than that of the `manifest.json` of the board's `release.dir` now (none without a release); the engine reports the item suspect and never writes it (ADR-EMG-338)"},
	{Code: codeQualRequirementUnqualified, Severity: qualTierRow, At: "`requirements[i]`",
		Rule: "a requirement that an applicable condition or an item names, with `verificationMethods` test or analysis, and no item naming it that is passed on the current configuration (not suspect) or tailored out (ADR-EMG-338)"},
	{Code: codeQualConditionUncovered, Severity: qualTierRow, At: "`qualification.profiles[i].conditions[j]`",
		Rule: "a condition without `notApplicable` that no item names in its `condition` (ADR-EMG-338)"},
	{Code: codeQualPartNotApproved, Severity: qualTierRow, At: "`electronics.parts[i].qualification.approval`",
		Rule: "for each basis, a part whose approval is `prohibited` or `pending`, `nonstandard` without a `decision`, or missing when the basis has a `partsPolicy` (ADR-EMG-338)"},
	{Code: codeQualPartSourceUnauthorised, Severity: qualTierRow, At: "`electronics.parts[i].qualification.channel`",
		Rule: "for each basis, a part with the channel `broker` when the basis's parts policy does not have `brokerAllowed: true`, or whose approval names no `decision` (ADR-EMG-338)"},
	{Code: codeQualEvidenceClass, Severity: qualClassSev, At: "`qualification.<list>[i].infoClass`, `.evidence[j]`, `.conditions[j].levelRef`",
		Rule: "with `qualification.ladders.infoClass` and the `Information class:` line of the DEC-INFO-CLASS decision, a record of the document, or a piece of evidence or level reference with an `extRef` or a `path`, whose `infoClass.level` is above the class of the model or not on the ladder; an `xref` alone is existence only and is never reported (ADR-EMG-338)"},
	{Code: codeQualExportExceeds, Severity: qualTierRow, At: "`electronics.parts[i]`",
		Rule: "with `qualification.ladders.exportClass`, a part whose `export.class` (else `exportClass`) is above the `export.class` of a basis, both on the ladder (ADR-EMG-338)"},
	{Code: codeQualExportPending, Severity: qualWarning, At: "`qualification.bases[i].export`, `electronics.parts[i]`",
		Rule: "at tier product or operational, a basis without an export class or with `pending` or `not-set`, and a part whose export class is `pending` or `not-set`: trade compliance determines it (ADR-EMG-338)"},
}
