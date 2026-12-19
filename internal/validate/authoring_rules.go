// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

import (
	"reflect"
	"sort"
	"strconv"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// Rules is the machine-readable subset of the validation rules that agents
// need before authoring YAML: controlled vocabularies, allowed relationship
// kind pairs and cross-reference field rules. It is derived from the same
// tables Bundle uses, so it cannot drift from validation.
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, DO-MODEL-AUTHORING-CONTRACT
type Rules struct {
	Enums             map[string][]string `json:"enums"`
	RelationshipPairs []RelationshipPair  `json:"relationshipPairs"`
	FieldRules        []string            `json:"fieldRules"`
	// FieldSets lists, per entity kind, the YAML fields strict decoding
	// accepts, in declaration order; any other field is rejected.
	FieldSets map[string][]string `json:"fieldSets"`
	// FieldTypes gives, per entity kind and in the order of FieldSets, each
	// field's YAML type: string, bool, int, list<string>, list<object>,
	// object or map<string,string>; Of names the fieldSets kind of an object
	// or list<object> field when it has one.
	FieldTypes map[string][]FieldType `json:"fieldTypes"`
	// PublicationSections are the manifest publication sections that may
	// export stable IDs. Decisions cannot be published.
	PublicationSections []string `json:"publicationSections"`
	// TierPolicy is the severity of each tier-keyed code per life-cycle
	// tier (engmod.yml lifecycle.tier); engineering-flow renders it as the
	// "Severity by tier" table of MODEL-RULES.md.
	TierPolicy []TierRule `json:"tierPolicy"`
	// RuleRollouts lists the rules below enforce with their maturity and the
	// minor release that set it (ADR-EMG-095); every other rule is enforced.
	RuleRollouts []RuleRollout `json:"ruleRollouts"`
	// Required lists the switches whose absence is an error (ADR-EMG-061):
	// the switch, the code reported and the remedy (the skill to run or the
	// command to execute).
	Required []RequiredSwitch `json:"required"`
}

// FieldType is the YAML type of one field of an entity kind.
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, DO-MODEL-AUTHORING-CONTRACT
type FieldType struct {
	Name string `json:"name"`
	Type string `json:"type"`
	Of   string `json:"of,omitempty"`
}

// RelationshipPair is one allowed authoredArchitecture.mappings type with
// the entity kinds of its from and to ends.
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, DO-MODEL-AUTHORING-CONTRACT
type RelationshipPair struct {
	Type string `json:"type"`
	From string `json:"from"`
	To   string `json:"to"`
}

// enumTables maps each authoring field key to the validation table that checks it.
var enumTables = map[string]map[string]bool{
	"requirement.status":                     allowedRequirementStatus,
	"requirement.verificationMethods":        allowedRequirementVerificationMethods,
	"decision.status":                        allowedDecisionStatus,
	"document.control.status":                allowedDocumentStatus,
	"relationship.type":                      allowedMappingTypes,
	"view.kind":                              allowedViewKinds,
	"view.includeKinds":                      allowedViewEntityKinds,
	"view.includeMappings":                   allowedViewMappingTypes,
	"risk.status":                            allowedRiskStatus,
	"risk.level":                             allowedRiskLevel,
	"risk.response":                          allowedRiskResponse,
	"poamItem.status":                        allowedPOAMStatus,
	"flow.kind":                              allowedFlowKinds,
	"flow.direction":                         allowedFlowDirection,
	"flow.frequency":                         allowedFlowFrequency,
	"flowStep.kind":                          allowedFlowStepKinds,
	"flowStep.flowType":                      allowedFlowTypes,
	"threatScenario.status":                  allowedThreatScenarioStatus,
	"threatAssumption.status":                allowedThreatAssumptionStatus,
	"threatOutOfScope.status":                allowedThreatOutOfScopeStatus,
	"threatMitigation.status":                allowedThreatMitigationStatus,
	"threatMitigation.effectiveness":         allowedThreatMitigationEffectiveness,
	"controlVerification.method":             allowedControlVerificationMethod,
	"controlVerification.status":             allowedControlVerificationStatus,
	"complianceMapping.implementationType":   allowedControlImplementationTypes,
	"complianceMapping.implementationStatus": allowedControlImplementationStatuses,
	"lifecycle.tier":                         allowedTiers,
	"lifecycle.bundles":                      allowedBundles,
	"acceptanceRecord.independence":          allowedAcceptanceIndependence,
	"actor.kind":                             setOf(model.ActorKinds),
	"requirement.kind":                       setOf(model.RequirementKinds),
	"requirement.evidence":                   setOf(model.RequirementEvidenceKinds),
	// The stack layers and continuum tiers (ADR-EMG-335); a referenced
	// element may also be with-users.
	"functionalUnit.stackLayer":       setOf(model.StackLayers),
	"functionalUnit.deployableTo":     setOf(model.ContinuumTiers),
	"functionalUnit.defaultContinuum": setOf(model.ContinuumTiers),
	"hardwareItem.stackLayer":         setOf(model.StackLayers),
	"hardwareItem.continuum":          setOf(model.ContinuumTiers),
	"deploymentTarget.continuum":      setOf(model.ContinuumTiers),
	"referencedElement.continuum":     setOf(append([]string{model.ContinuumWithUsers}, model.ContinuumTiers...)),
}

// allowedTiers and allowedBundles are the lifecycle vocabularies.
var (
	allowedTiers   = setOf(model.Tiers)
	allowedBundles = setOf(model.Bundles)
)

// setOf returns a set of the values.
// TRLC-LINKS: REQ-EMG-131
func setOf(values []string) map[string]bool {
	out := make(map[string]bool, len(values))
	for _, v := range values {
		out[v] = true
	}
	return out
}

var authoringFieldRules = []string{
	"Required switches (ADR-EMG-061, no backwards compatibility): the required section lists each switch whose absence is an error, its code and its remedy. Every such error carries the remedy in its remedy field (the CLIs print it as a fix: line): lifecycle with bundles and an accepted tierDecision, requirementLinks, requirements lintRun.mode, the health block from tier product, schemaVersion " + strconv.Itoa(model.CurrentSchemaVersion) + " in every document and the model id. They are rank-0 core codes: no tier, lifecycle.raise or POA&M item changes them. The loader (LoadBundle) stays lenient so that tools can report; ValidateBundle and every CLI error.",
	"Split documents (ADR-EMG-212): engmod.yml documents.<kind> is a list of paths or globs (* ? [ ] within one path segment, no **, inside the model directory), for example requirements: [model/requirements/*.yml]; a document in one file is a list of one path. The files are read as one document in list order, sorted within one glob: every file declares schemaVersion, mappings merge key by key, lists concatenate, a scalar key is set in one file only and an id is defined in one file only (both are load errors naming the two files and lines). Edit an entity in the file that defines it (the authoring contract lists the files of each document); a new requirement goes into the file a requirements delta names in file:, else into the file of its first appliesTo unit; engws normalize --ref REF proves a split loses nothing.",
	"Enum keys name the field; risk.level applies to risk likelihood, impact and residualRisk and to threatScenario likelihood, impact and severity. view.includeKinds also governs excludeKinds and view.includeMappings also governs excludeMappings.",
	"Status, level, response, method, effectiveness, direction, frequency, flowType and implementation values are trimmed and compared lowercase; relationship.type, view.kind, view entity kinds, view mapping types and flowStep.kind are compared exactly.",
	"Owner fields must be actor (ACT-*) IDs: risk.owner, threatScenario.owner, threatAssumption.owner, threatOutOfScope.owner, threatMitigation.owner, controlVerification.owner, poamItem.responsibleRole and every complianceMapping.responsibleRoles entry. Functional units, systems and free-text team names are rejected.",
	"interface.owner must be a functional unit (FU-*) ID, or a referenced element (REF-*) ID for an interface that an external element offers.",
	"Dependencies need an interface (ADR-EMG-085, tier keyed: a warning up to mvp, an error at product and operational): a relationship of type depends_on, calls, publishes, subscribes, reads, writes, streams, implements or interacts_with between two architectural elements (functional unit, functional group, actor, referenced element, hardware item, alias::ID element of a composed dependency) is architecture.dependency_without_interface unless one of its ends is an interface: a local interface with an owner (interface.owner, else the functional unit that contains it) or a published alias::IF-*, and two hardware items count as joined by an interface when a hardwareInterfaces entry connects them. Write the dependency as unit to interface (calls FU-A to IF-B), as actor to interface (interacts_with ACT-X to IF-CLI) or as unit to an interface a referenced element owns; an interface end stands for its owner. A relationship from an element to itself, contains and every other relationship type, and an end that is a data object or a deployment target are not asked.",
	"Interfaces need data (ADR-EMG-086, same tier row): a local software interface is architecture.interface_without_data unless at least one flow step names it in interfaceRef and lists at least one data object (DO-*) in the step's dataRefs, dataIn or dataOut. The flow's own dataRefs, relationships, schemaRef, names and prose do not count, an interface no flow or relationship uses is asked all the same, and a composed alias::IF-* interface is checked in the model that declares it.",
	"appliesTo on risks, threat scenarios, threat assumptions, threat out-of-scope entries and compliance mappings accepts any ID declared as a model element (architecture, behavior, assurance, compliance, views, decisions, requirements or semantics.elements). Catalog-only entries are not elements: SYS-* system IDs from catalog.systems, and catalog terms without a matching authored element, are rejected as unknown appliesTo IDs; scope to the functional units, groups or interfaces instead.",
	"A threat scenario needs at least one appliesTo or flowRefs entry; flowRefs must be FLOW-* IDs, relatedControls CTRL-* IDs.",
	"threatMitigation needs threatScenarioRef (an existing threat scenario) and controlRef (an existing control).",
	"A compliance mapping needs profileRef, modelControlRef, at least one OSCAL-style controlIds entry (for example ac-2 or ac-2(1)) and at least one appliesTo ID.",
	"Dates (decision.date, poamItem.dueDate, threatOutOfScope.expiresOn, controlVerification.lastTested, document control issueDate) use YYYY-MM-DD.",
	"A requirement with verificationMethods must set verificationCriteria; a derived requirement must set derivedRationale. decision.status, decision.date, context and decision text are required; a decision with status draft is asked for them by decision.draft_incomplete, a tier-keyed warning below mvp.",
	"Authored mappings must not reference inferred RT-* or CODE-* IDs; when both ends are known, the (type, from kind, to kind) triple must appear in relationshipPairs.",
	"controlVerification.verificationRefs entries name the tests that verify the control: inferred CODE-<PATH>--<NAME> IDs of test declarations or REQ-* IDs whose linked tests verify it. verification.status_stale warns while a referenced test exists and the status is unset or not-run (threatMitigation: unset or planned); the status itself stays authored.",
	"State behavior is modeled with behavior.machines only (ADR-EMG-038). behavior.states, transitions_to and the state triggered_by were removed in v0.11.0: the schema does not allow them, like any other unknown field. A machine has id (SM-*), owner (a functional unit), initial (one of its states), variables (name, type Integer, Boolean or String, initial literal), states (id STATE-*, optional name and description, optional final: true, requirements), transitions (id TR-*, from, to, optional on naming a behavior.events event, optional guard, optional effect, requirements) and invariants (id INV-*, requirements, expr). A state, a transition and a behavior event also list in requirements the REQ-* IDs they realize; run the ef-behavior skill to fill them. Every state belongs to exactly one machine and keeps its STATE-* ID. A guard and an invariant are Boolean expressions and an effect is a list of assignments separated by semicolons, in the operators and, or, not, implies, ==, !=, <, <=, >, >=, +, -, *, := and in_state(STATE-ID); arithmetic and ordering need Integer operands and == and != need operands of one type. guarded_by (protected by a control, trust boundary or referenced element) keeps its meaning; its source is a machine state or a machine.",
	"Assurance links: a threat scenario's verificationRefs list every control verification that its mitigations reference or that names it in threatScenarioRefs (warning threat.verification_missing); a threatMitigation verificationRefs entry names a control verification of the mitigation's own controlRef (error mitigation.verification_control_mismatch); a controlVerification with method test and status pass or partial names its tests in verificationRefs (warning verification.unlinked); every control has a control verification with its controlRef, else the Gemara evaluation log marks it Needs Review (warning gemara.control_needs_review). Consistency: one (likelihood, impact) pair maps to one severity across the threat scenarios (warning risk.severity_inconsistent; risks have residualRisk, no severity); a risk in a controlVerification riskRefs lists that verification's controlRef in relatedControls (warning controlVerification.risk_control_unlinked); once one threat scenario names attackVectorRef, every one does (warning threat.attack_vector_missing).",
	"fieldSets lists the fields each entity kind accepts; strict decoding rejects any other field (for example control takes only id, name, category and description). evidence applies to every evidence, artifact list entry (path, description). fieldTypes gives each field's YAML type in the same order (string, bool, int, list<string>, list<object>, object, map<string,string>) and, in of, the fieldSets kind of an object or list<object> field: for example threatScenario stride is one string while preconditions, exploitPath and detection, and controlVerification findings, are lists of strings; flow steps is a list<object> of flowStep; risk and decision acceptedBy an object of acceptanceRecord.",
	"Flows: every flow step needs ref, an authored ID the step acts on (model.missing_flow_step_ref, error; model.broken_flow_reference when it does not resolve); a step needs id, and step IDs are unique across all flows, not only within one, because each step becomes a model element (a repeat within a flow is model.duplicate_flow_step_id, across flows semantic.duplicate_identity, both errors): prefix them with the flow, for example checkout-submit.",
	"catalog.term_unreferenced (tier keyed: a warning below product and an error from product, only with lintRun.mode: strict) names an actor, event, state, feature, mode, condition or data catalog term (and a system) that is referenced nowhere in the model: a term counts as referenced when a requirement text names it (its name or an alias, on word boundaries), when its ID appears in any string of the architecture, behavior, assurance, compliance, views, decisions, design or aviation documents (for example a flow step ref or a state ID), or when its name or alias appears in other authored text (requirement notes or criteria, another catalog entry, any document string). A behavior state with the same ID as the catalog term references it.",
	"Code scope: the module root is scanned minus git-ignored files, nested modules and inferenceHints.exclude. exclude entries are relative to the module root: dir, dir/, dir/* or dir/** each leave the whole directory out, ./dir is the same, a file path leaves that file out, and a glob with * ? [...] matches within one path segment (*.gen.go); an absolute path, .., ** other than a trailing /** and a malformed glob are model.invalid_exclude_pattern (error). The MCP code tools use the same scope.",
	"Publications: a manifest publications entry has an id and the sections architecture, behavior, assurance, compliance, requirements, views, process, method, strategy, enterprise and governance (publicationSections), each a list of stable IDs from that document; process lists flows (with their steps), roles, tools, artifact types, standards (with their clauses) and phases, method lists method bindings (ADR-EMG-264), strategy lists strategy records (ADR-EMG-293), and enterprise and governance list their records, a value stream with its stages and a policy with its clauses (ADR-EMG-294). Decisions cannot be published, so a consumer cannot reference alias::DEC-*; keep a shared decision in the repository that owns it and quote it in the consumer.",
	"A flow step with boundaryCrossing: true needs trustBoundaryRef naming an existing trust boundary (error model.missing_flow_boundary_ref), and should name an onError step (warning behavior.flow_step_no_onerror).",
	"Layers and deployment (ADR-EMG-335): what is intrinsic to a product is on its functionalUnit: stackLayer (hardware, hal, os, middleware or application, bottom to top; the cloud side reads them as hardware, IaaS, PaaS, services and SaaS; a driver is hal wherever it runs), deployableTo (the continuum tiers it can run on) and defaultContinuum (the tier it runs on when nothing places it). The continuum tiers are constrained-device, smart-device, on-prem-dc, access-edge, regional-edge and central-dc (LF Edge, device to data center). A product never states where it is deployed: the continuum is on the host (deploymentTarget.continuum, hardwareItem.continuum), and the project that deploys the units writes architecture.deployment {placements, variants [{id (lowercase), title, description, default, placements}]}, each placement {place: unit or group IDs (a group places every unit of it, a unit named itself wins over its group), on: deployment target or hardware item IDs}, one ID or a list each. Placements outside a variant, the deployed_to relationships and the hosts lists hold in every variant; a variant's own win. A composing project places alias::FU-* and alias::FG-* of a composed publication on its own hosts; an alias::ID no publication shows is composition.unpublished_reference. A referenced element states continuum, or with-users for a library or SDK that runs where its users run; a software interface names the hardware interfaces (buses or network links, a network one with a busType such as ethernet or cellular) that carry it in carriedBy. An unknown tier or layer is model.invalid_continuum or model.invalid_stack_layer, a carriedBy entry that is no hardware interface model.invalid_interface_carrier, a placement of an unknown unit or group architecture.placement_unknown and on an unknown host architecture.placement_host_unknown, a variant ID given twice architecture.variant_duplicate and a second default variant architecture.variant_default_multiple (errors); a unit placed on a host, or defaulting to a tier, outside its deployableTo is architecture.placement_not_deployable, a functional unit of layer hardware architecture.layer_hardware_unit and a hardware item above hal architecture.hardware_item_above_hal (warnings).",
	"Conditions of a fork (ADR-EMG-334): each flowStep next entry is a way out, a step ID or a flowWay object {to, when} (when: a short label of the condition under which the way is taken, for example led on or led off) or {to, otherwise: true} (the way taken when no other condition of the step holds); a way has when or otherwise, never both, and a when is not blank. A condition on the one way out of a step is behavior.flow_condition_single_way (warning); two ways of a step with the same when (compared without case and with runs of spaces as one) or two otherwise ways are behavior.flow_condition_duplicate (error); at a step with several ways where one has when or otherwise, a way with neither is behavior.flow_condition_partial (warning). Write the condition in when instead of in the action text of the next step.",
	"Datasheets (ADR-EMG-337): electronics.datasheets lists the documents part values come from, {id DS-*, kind (datasheet, errata, reference_manual, app_note, standard or tool_export), title, manufacturer, number, revision (as printed), date (YYYY-MM-DD), url (http or https) and/or file (a path inside the model folder), sha256 (of that file), covers (the MPNs or patterns with * and ? it covers)}; a part names its datasheet (DS-*) and docs. Each supplyPins entry, thermal, regulator and i2c of a part takes source {doc (DS-*, default the part's datasheet), page (the 1-based PDF page index, not the printed page number, which goes in label), ref (the table or figure as printed), row (the row label), quote (the row text verbatim), fromGraph (true for a value read off a curve), by (human, ai or tool), agent (the model or tool and version that extracted it)}. An agent that extracts a value reads it from the text of the given page, keeps min, typ and max as the columns show them, writes by: ai, its agent and the quote, and never writes verified {by, on}: only a person verifies a value against the page (electronics.source_verified_not_person, an error; model.patch refuses it). A part with supply pin, thermal or regulator values and no datasheet is electronics.datasheet_missing, a value group of a part with a datasheet without a source electronics.value_unsourced, a part outside its datasheet's covers or a KiCad symbol whose Datasheet property is not its part's record electronics.datasheet_mismatch, and an AI source without a quote electronics.source_quote_missing (warnings, at warn in v0.22, enforce-new planned for v0.23).",
	"Events a flow step raises (ADR-EMG-336): flowStep raises lists the events (EVT-*, of behavior.events or catalog.events) that happen with the step, usually one, in the order they happen; a machine transition whose on is one of them is taken from the machine's current state when the flow plays (engmodel.ReplayFlow replays the machines along a path, engmodel.FlowPath gives the path of the ways chosen at the forks; guards are not evaluated). A raises entry that names no event is behavior.raises_unknown_event (an error at every tier), a raised event that no transition has as on behavior.raised_event_unhandled (a warning), and, in a model with a raises entry, a transition whose on no flow step raises behavior.transition_unreached (a warning); the three are at warn in v0.22 (rollout), enforce-new planned for v0.23. An alias::EVT entry is checked by the composition, and an imported alias:: flow or machine in its own model.",
	"behavior.event_unused counts as a use of an event: the on of a machine transition; the source, target or a triggers entry of an architecture.semantics.relationships entry; the sourceRef or destinationRef of a flow; and the ref, sourceRef, destinationRef or a raises entry of a flow step. Flow or step properties, descriptions and other prose do not count.",
	"Kani proofs (ADR-EMG-252): a Rust function with #[kani::proof] or #[kani::proof_for_contract(f)] (also through #[cfg_attr(kani, ..)]) is a harness, verification of kind proof, never implementation; put // TRLC-LINKS: REQ-... directly above it as above a test, state its property with assert! or kani::assert and show the code under proof is reached with kani::cover!, and bound its loops with #[kani::unwind(N)]. Items under #[cfg(kani)] or in a #![cfg(kani)] scope are test-only; kani::requires, ensures and modifies of a production function are its contracts. A requirement a harness links is proof-linked; it is proved (analysis evidence) only by a row of generated/kani/results.json (engkani record --model engmod.yml --crate <dir> --log <cargo kani output>) whose sha256 of the crate sources is current and whose verdict is successful, and only when the harness states a property and the run is not vacuous (result vacuous otherwise). Rules, at warn in v0.14, at enforce-new in v0.15 and enforced from v0.16: verification.proof_unrecorded, proof_stale, proof_failed (the record), proof_missing (a requirement with analysis realized in Rust that no harness links; a machine invariant does not count), proof_vacuous (no assertion or cover, or an unsatisfiable cover or unreachable own assertion in the run), proof_unbounded (a loop without a stated bound), proof_stub_unreasoned (a #[kani::stub] without a soundness comment on its line or the line above), proof_unsafe_unproved (an unsafe fn of a crate with harnesses that no harness reaches) and proof_contract_unchecked (contracts that no proof_for_contract checks).",
	"Requirement kinds (ADR-EMG-275; the fields are commented in internal/model/schema/requirements.cue and listed in docs/data-model.md, the Quint checks in the package documentation of internal/export/quint): the EARS text stays the source and optional fields say what property a requirement states. kind is reaction (the default when absent: one reaction a machine transition or appliesTo element models), invariant (holds in every state; behavior.requirement_unmodeled unless a machine invariant lists the requirement in its requirements, appliesTo does not count), bounded-response (needs deadline), liveness (eventually; checked in verify mode only) or relational (two runs; exempt from behavior.requirement_unmodeled, needs evidence). forEach names a catalog term the requirement quantifies over; deadline {bound: a positive number, unit: a catalog term ID, clock: an Integer machine variable, MACHINE-ID.variable or the name of the one machine variable that has it}; until and after name a catalog or behavior event (the end of the While scope, the event that has to happen first); evidence lists test, translation-validation or analysis (requirement.evidence, checked by the schema). Diagnostics, enforced since v0.18 (warnings in v0.16, at enforce-new in v0.17) with tier row WWWEE, errors at product and operational unless a located POA&M defers entry defers them (as for every tier-keyed code): requirement.kind_unknown, requirement.deadline_missing, requirement.deadline_invalid, requirement.order_unresolved (until or after), requirement.foreach_unresolved, requirement.relational_evidence_missing and requirement.kind_mismatch_hint (a requirement without kind whose text says always, never, shall not, eventually or within; an explicit kind, reaction included, answers it). An alias::ID reference is not resolved locally.",
	"Acceptance: a risk with status accepted or response accept, and a threat scenario with status accepted, needs acceptedBy with actor (the person who accepted: an ACT-* actor of the model, an @login or a name), date (a YYYY-MM-DD calendar date), statement (the owner's own words) or decisionRef (a DEC-* decision with status accepted whose context quotes the owner) and independence (author: the accepting person wrote it; other-person: a person other than its author accepts it; same-model and other-model describe a review by an AI model and are model.invalid_acceptance in an acceptance); role (the RAPID or life-cycle role) and revision (the full 40 or 64 hexadecimal git commit or tree SHA the acceptance applies to) are optional; without actor, date, or statement and decisionRef validation reports risk.acceptance_unrecorded (error), without independence acceptance.independence_missing (an error: at warn in v0.13 and v0.14, at enforce-new in v0.15, enforced from v0.16 at every tier, so no defers entry defers it), and an ACT-* actor that is no actor, a date, a decisionRef, an independence or a revision that does not resolve is model.invalid_acceptance (error). An actor that is an AI model id (claude-*, gpt-*, opus, qwen, o3, a provider/model form), a bot account (*[bot]) or an @login with a bot or agent word (@ci-bot), an engineering-flow agent (also as @login), an AI agent actor ID (ACT-AI-*) or an ACT-* actor of kind agent or system (actor kind: person, agent or system) is acceptance.actor_not_person (error, rank 0): a model id goes in a review, never in an acceptance, and an agent never accepts on the owner's behalf. The one exception is the AI decides option (ADR-EMG-301): when the accepted tier decision that lifecycle.tierDecision names has the lines AI decides: yes and AI decides risk: RISK-<ID>, and that risk is accepted by a person (status accepted or response accept with a complete, resolving acceptedBy), an AI agent (a model id, a provider/model id, an engineering-flow agent, an ACT-* actor of kind agent or with an AI or agent word; not a bot account or an actor of kind system) may accept a decision with acceptedBy {actor: the agent, date, statement: the rationale and the options considered, role: ai-decides, independence: same-model or other-model} and approve a requirement (status approved with a notes line AI approved: <agent> <YYYY-MM-DD>); each is acceptance.ai_decided (warning), the list a person audits. Even with the option on, an AI agent never accepts a risk, a threat scenario, a DEC-TIER-* or DEC-INFO-CLASS decision or a decision whose text has an AI decides line, and an AI acceptance without role ai-decides, with a person's independence (model.invalid_acceptance) or, while the option is not on, does not count (acceptance.actor_not_person; for a requirement lifecycle.requirement_unapproved). The option has three states: on (as above); turned off, by an explicit AI decides: no line, under which a record dated on or before the acceptance date of the tier decision was made while the option was on and is acceptance.ai_decided_while_off (warning): a person reviews it and records their own, and a later or undated one does not count; and never on (AI decides: missing or another value, or yes with a risk that is not, or no longer, accepted by a person), under which no record of an AI agent counts, whatever its date. To turn the option off and keep the records made while it was on, write AI decides: no and have the person accept the tier decision again. A decisionRef to a decision an AI agent accepted resolves no risk acceptance. A decision takes the same acceptedBy; an accepted DEC-TIER-* or DEC-INFO-CLASS decision without a complete one is decision.acceptance_unrecorded (an error: its rule was at warn in v0.13 and v0.14 and at enforce-new in v0.15, and is enforced from v0.16 at every tier, so no defers entry defers it). A risk with acceptsFindings (the blocking findings, by code, that the owner accepts as the risk, for example a missing human review or a pull request over its size limit) accepts them for acceptedBy.revision only, which is then required (risk.acceptance_unrecorded names revision). An acceptedBy actor other than the risk's owner is risk.acceptance_not_owner (warning). response accept with status open is risk.accept_while_open (warning). A record with decisionRef but no statement is risk.acceptance_by_decision_only (warning): put the owner's own words accepting this risk in statement. The Gemara policy lists a risk under risks.accepted only with a complete, resolving acceptedBy (accepted by its owner when it has one, with a revision when it has acceptsFindings, and through a decisionRef only when that decision has its own resolving acceptedBy) and status accepted, or response accept with a status other than open. Tools never write an acceptance: model.patch refuses to set acceptedBy or to set a status accepted or a response accept, at any depth and on any entity. Authored risk and threat scenario IDs must not contain :: (reserved for imported alias::ID entities). Never record an acceptance the owner did not give.",
	"lint.multiple_responses exempts a single response with a field list: the text has exactly one shall and no semicolon, the list opens at the response's first with, including or of, no and, or or comma comes before it, the list holds no then, and no list item after the first has the, a, an, its, their, each, every or all as its second word (that reads as a verb with its object). Passes: 'The flight logger shall publish one record with UTC time, latitude and altitude.' Reported: 'The flight logger shall store the record and notify the operator.'",
	"In strict EARS mode (lintRun.mode: strict) the system term of a requirement (the words before shall) must be the name or an alias of a catalog system, functional group or functional unit, written as in the catalog (for example 'the engineering model go shall ...'); a repository slug such as sim-interface is not a catalog name unless the catalog names it so.",
	"Requirement links, upward trace: a requirement names in realizes the local contract items it exists to deliver or make true, a contract.provides entry of kind capability (CAP-*) or a contract.assumptions assumption of use (AOU-*); never a requirement, an imported alias::ID or an interface entry (requirement.realizes_unknown, error). No model can know it is top level, because any system may later be used by one above, so every requirement traces through a capability: it satisfies the upward trace iff (a) it realizes a local capability or assumption of use, (b) it is the parent of a reqLinks entry to a dependency's capability, or (c) it is derived: true with derivedRationale; otherwise requirement.no_parent. Stakeholder sourceRefs do not count. A system publishes its own capabilities so a system above can link to them. A child never names its users or a system requirement.",
	"Contract items: contract.assumptions entries have id (AOU-*), text and optional verificationCriteria and are published in the architecture list like capabilities, imported as alias::AOU-*. A published capability no requirement realizes is contract.unrealized (warning). Every requirement that realizes a published contract item must be in the requirements list of that publication (contract.realizer_unpublished, error), because a using system compares the item with its realizers between versions.",
	"Requirement link file (documents.reqLinks, usually model/req-links.yml): reqLinks entries {id (LNK-*), parent (a local requirement), child (alias::CAP-* or alias::AOU-* of a composed dependency), evidence (local requirement, control, verification or test IDs; required for an assumption of use), pinned {version (the published dependency version the link was reviewed at; equal to the dependency version in engmod.yml once reviewed)}, status (claimed or accepted), rationale, reviewedBy, reviewedOn (YYYY-MM-DD)}. Write a new link with engws link add (--parent REQ for a capability, --evidence REQ for an assumption of use); record a review with engws review-links --accept. Validation reports link.parent_unknown, link.child_unpublished, link.version_mismatch (errors; review the link at the new version with engws review-links) and link.claimed_only (warning); the composed check reports link.broken (the item does not exist at the published dependency pin) and link.aou_unverified (a dependency assumption of use with no evidence link). No item content is compared at check time and a workspace checkout raises no link finding: engws bump compares each linked item's meaning (item kind, text and verificationCriteria; realizer text and verificationCriteria; not status or notes) between versions and moves the pin only when it is the same; a capability's note is its text, so editing it needs a review in every user. requirement.unsatisfied is a system requirement with no code, test or link and not derived.",
	"requirementLinks in engmod.yml is required and is strict or guided (empty: model.requirement_links_missing; any other value: model.invalid_requirement_links; guided is allowed only below mvp). strict: requirement.no_parent, link.aou_unverified and requirement.unsatisfied are errors in every model. guided: they are warnings, and only in a model that publishes contract items or has reqLinks. The other link and contract rules have the same severity in both modes. A dependency version is a release tag or a Go-style pseudo-version (v1.2.4-0.20261102103400-abcdef123456).",
	"Life-cycle tier: engmod.yml lifecycle {tier (poc < prototype < mvp < product < operational), bundles (foundation, safety, security), tierDecision, raise} is required: without it the model is lifecycle.missing, an error that no tier, raise or POA&M item changes. bundles must be written (lifecycle.bundles_missing; there is no default) and tierDecision must be named (lifecycle.tier_decision_missing). tierPolicy gives each tier-keyed code its severity at the project tier: deferred (a warning with deferred: true and requiredFrom, evidence debt that never fails a check), warning or error. tierDecision names an accepted DEC-TIER-* decision whose Tier: line and Bundles: line (comma separated, read case-insensitively, required: there is no default) agree with lifecycle (lifecycle.tier_decision_mismatch, error). lifecycle.raise lists codes (or family.* patterns) raised to error regardless of tier; it never lowers. From tier mvp requirement links are strict whatever requirementLinks says; requirementLinks: guided at mvp or above is lifecycle.requirement_links_conflict (error). With lifecycle, lifecycle.requirement_unapproved reports requirements with status draft or proposed (and an approved one whose AI approved: line does not count, ADR-EMG-301) and lifecycle.requirement_unverified those not verified (rejected and retired excepted). The safety bundle needs documents.aviation (lifecycle.aviation_profile_missing) with aviation.profile.softwareLevel (lifecycle.software_level_missing), and makes aviation.ai_actor_as_credit an error: an aviation review reviewer, independence or execution producer or verifier, or approval approver names a registered engineering-flow agent (people hold assurance credit, AI agents never). Rank-0 core codes (model.duplicate_id, model.broken_reference, model.invalid_*, model.missing_*, code.dangling_*, composition.cycle, composition.lock_*, the link integrity codes, risk.acceptance_unrecorded, acceptance.actor_not_person, the structural lifecycle.* codes and the required-switch codes of the required section) are errors at every tier and are never deferred.",
	"Composition tier: with lifecycle in a composing system, a composed dependency whose own lifecycle tier is below the system tier is composition.dependency_below_tier (tier keyed) and one without lifecycle composition.dependency_tier_unknown (a core error at every tier: ask the dependency's owner to declare lifecycle and release it). To accept a below-tier dependency, record a risk with status accepted (or response accept) and a complete, resolving acceptedBy that names the dependency alias in dependencies (risk.dependencies: engmod.yml dependencies[].alias values; preferred), or the composition subsystem that composes it in appliesTo (older form). A dependencies entry that is no declared alias is model.invalid_risk_dependency (error).",
	"POA&M binding: a poamItem with defers [{code, path?, ref?}], a reason and a dueDate accepts the findings it names; the defers entries are the one baseline of accepted existing findings (ADR-EMG-095). While the item's status is not completed, its milestone is tier:<project tier> (for example tier:product) and its dueDate has not passed, each diagnostic with the entry's exact code and its path or stable location (the path with list positions replaced by item IDs and no line number, the location field of a diagnostic in rollout), or with ref the ID of an item on that location, is reported as a warning with deferred: true and poamRef naming the item: the finding is still reported, never exempted. An entry needs the exact code and a path or ref; a code pattern (family.*) or an entry without a location names a rule, not findings, and is lifecycle.poam_defers_pattern (at warn in v0.13 and v0.14, when it still deferred the tier-keyed codes and warnings it covers as before; enforced from v0.15: it defers nothing and is an error). Naming a rank-0 core code, or a non-deferrable gate code (health.policy_weakened, health.regression, health.baseline_stale, health.waiver_unused, health.file_below_floor, verification.failed, lifecycle.poam_overdue, lifecycle.poam_defers_unused, lifecycle.poam_defers_undated, lifecycle.poam_defers_unreasoned, lifecycle.poam_defers_pattern), is lifecycle.poam_defers_core (error) and defers nothing. Only tier-keyed codes and warnings are deferred; an untiered error keeps its severity, except a finding of a rule at enforce-new (ruleRollouts), which an entry defers whatever its severity. Every error is at every tier: an entry that matches no diagnostic of the complete check is lifecycle.poam_defers_unused and an item whose dueDate is past defers nothing and is lifecycle.poam_overdue; an item with defers and no dueDate is lifecycle.poam_defers_undated and one without a reason is lifecycle.poam_defers_unreasoned (both at warn in v0.13 and v0.14, errors at every tier from v0.15); the clock is the date given to ApplyTierPolicyAt, ENGMOD_AS_OF, or today (UTC). Adding a defers entry or moving a dueDate later is health.policy_weakened in enghealth check, so the deferred set can only shrink without a policyDecision.",
	"Machine errors, never tier keyed: behavior.transition_unknown_event (on names no behavior event), behavior.expression_unknown_variable (a guard, effect or invariant reads or assigns an undeclared variable), behavior.expression_type (an operand or result type the operator table rejects; guards and invariants must be Boolean and := needs the variable's type), behavior.in_state_foreign (in_state names a state of another machine or no state) and behavior.final_state_has_transitions (a final state has an outgoing transition). A missing or unresolved initial state (initial is a single field), unresolved transition ends, duplicate variables and expression syntax errors are reported by projection as semantic.invalid_machine and semantic.invalid_expression. Machine, state, transition and invariant IDs are unique across the model (model.duplicate_id).",
	"Warnings: behavior.event_unused (a behavior event in no machine transition on, transition trigger or flow), behavior.state_unreachable (a machine state no path of transitions reaches from the initial state), behavior.flow_step_no_onerror (a boundaryCrossing step without onError) and catalog.name_has_operator (a clause-term catalog name or alias with a standalone and, or, not, a comma or a parenthesis, which EARS reads as operators). Tier keyed with the hygiene row (deferred at poc and prototype, warning at mvp and product, error at operational): behavior.state_unlinked, behavior.transition_unlinked and behavior.event_unlinked (a state, a transition, or an event that a machine transition names in on, whose own requirements list is empty; the machine's invariants do not count; only a model that declares a machine is asked, imported alias::ID machines and events are skipped; the remedy is the ef-behavior skill; an unknown requirement ID in the list is semantic.dangling_reference, an error), behavior.state_unreachable, behavior.machine_deadlock (a non-final state without outgoing transition), behavior.transition_nondeterministic (two transitions from one state on one event, or both without, with no guards or the same guard), behavior.transition_no_trigger (a transition without on and without guard) and behavior.invariant_unlinked (an invariant linked to no existing requirement).",
	"Code health: engmod.yml health {exclude, thresholds, overrides, waivers, baseline, policyDecision} (fieldSets health, healthThreshold, healthOverride, healthWaiver, healthBaseline; the health section of the contract lists the codes) configures the code health report; the block is required from tier product (health.block_missing; an empty block {} is complete when there is no debt) and below product a model without it reports nothing about health. exclude entries and overrides[].path use the inferenceHints.exclude pattern dialect (model.invalid_health_exclude, model.invalid_health_override). thresholds and overrides[].thresholds are keyed by health.complex_method, health.large_method, health.deep_nesting, health.bumpy_road, health.complex_conditional, health.excess_arguments or health.large_assertion_block with warn at least 1 and high at least warn (model.invalid_health_threshold). A waiver {code, path, function, decision} names a health smell code (model.invalid_health_waiver), the file, the function and a decision: health.waiver_unjustified (error, untiered, never deferred) when that decision does not exist or is not accepted. health.waiver_unused (a waiver that matches no finding) comes from the health report. Baseline: health.baseline {file, decision} accepts existing debt; file is a path relative to the manifest directory (no absolute path, no .., model.invalid_health_baseline) of the JSON file {schema: engmod-health-baseline/1, entries: [{path, function, code, value}]} that enghealth baseline write creates (health.baseline_unreadable, error and untiered, when it is missing, not valid JSON, of another schema or holds an invalid entry); decision must exist and be accepted (health.waiver_unjustified, the same untiered error, naming the baseline when it is not, and then the baseline suppresses nothing). A baselined finding stays in the score but is neither an error nor counted by the gate while its value is at most the recorded value; health.baseline_stale (an entry that matches no finding) is a warning from poc to mvp and an error at product and operational, so the baseline only shrinks; a regression is never baselined. Tier keyed: every health smell code and health.waiver_unused are warnings up to mvp and errors at product and operational (from mvp with the safety bundle; lifecycle.raise: [health.*] makes debt an error at any tier); health.regression (a new or worsened high finding) and health.policy_weakened are warnings at poc to mvp and errors from product, and from mvp with the safety bundle. policyDecision names an accepted decision that records a weakening of the block (a higher limit, a new exclude, an override that raises a limit, a lower tier, a lower floor) against the base revision; enghealth check reports the weakening as health.policy_weakened unless the head names a policyDecision the base did not (health.waiver_unjustified when it does not exist or is not accepted). Floor (ADR-EMG-087): every source file, tests included, has to score 10.0, the highest score, in the scan; health.file_below_floor reports a file below the floor that no baseline entry covers, with its score, the floor, the three largest deductions with function and line and the fix, in the health report and, for the changed files, in enghealth check. A file is covered when a baseline entry names a finding of it that the scan found (a stale entry covers nothing); a file whose every finding is waived scores 10.0 and needs no cover. So a new file, or a file with no baseline entry, has to be clean at once, and with an empty baseline every file does. health.floor (a number from 1.0 to 10.0, model.invalid_health_floor outside it; default 10.0) lowers the floor and is a policy weakening reported by health.policy_weakened, a warning below product and an error from product unless a policyDecision records it. health.file_below_floor has the row WWWEE (a warning at poc, prototype and mvp, an error at product and operational, WWEEE with the safety bundle, a warning without a tier) and no POA&M item can defer it, like health.regression.",
	"Element to code coverage (ADR-EMG-069): when non-test source was scanned, a functional unit, machine, software interface, state, transition, event, flow or data object that no ENGMODEL-OWNER-UNIT or ENGMODEL-LINKS marker names is code.unit_unlinked, code.machine_unlinked, code.interface_unlinked, code.state_unlinked, code.transition_unlinked, code.event_unlinked, code.flow_unlinked or code.data_unlinked (tier keyed; a model with no scanned source is not asked; actors, attack vectors, trust boundaries, threat scenarios, assumptions, risks, POA&M items, deployment targets, decisions, catalog terms, views and imported alias::ID entities are never asked). engmod.yml codeCoverage {exempt: [{id, reason, decision}]} (fieldSets codeCoverage, codeExemption) lists a model element that is deliberately not implemented here: id is a model element (model.invalid_code_exemption otherwise), reason has at least 20 characters, decision is an accepted decision (code.exemption_unjustified, error, untiered, when it does not exist or is not accepted, and then the element is not exempt); an exemption that matches no unlinked element is code.exemption_unused (a warning, an error at product and operational).",
	"Process and method (ADR-EMG-264; the fields are commented in internal/model/schema/process.cue and method.cue and listed in docs/data-model.md, the projection and coverage in the package documentation of internal/process and engprocess -h): documents.process and documents.method are optional for every module kind; module.kind process requires only catalog, decisions and process and has no requirement switches (requirementLinks, lintRun.mode). process {phases, roles, tools, artifactTypes, standards, applicability, flows} and method {bindings} (fieldSets processPhase ... guidanceLink) hold definitions only: no run of a flow, no measurement and no product identifier; a step names start and end event types only. IDs: PROC- flows, steps local to the flow (FLOW/STEP, alias::FLOW/STEP), ROLE-, TOOL-, ATY-, STD- (clause IDs in the standard's own form, alias::CLAUSE or alias::STD-ID/CLAUSE), PH-, MB-. Errors: process.role_unknown, process.phase_unknown, process.tool_unknown, process.artifact_type_unknown, process.standard_unknown, process.flow_unknown, process.step_unknown, method.step_unknown, process.clause_unknown, process.clause_ambiguous, process.dependency_undeclared (an alias:: that names no dependency), process.reference_unpublished (an entity no selected publication exposes), process.duplicate_id, process.decider_missing and process.decider_multiple (a decision or checkpoint without exactly one rapid.D), process.rapid_not_person (an agent or ci role in rapid.D or rapid.A), process.accepted_by_missing (A2 without performer.acceptedBy), process.reverse_missing (A3 without performer.reverse), process.target_missing (a subflow or hand-off without target), process.artifact_type_unowned, process.artifact_type_unlinkable (no openIn and no notLinkable), process.not_applicable_unreasoned, process.mapping_confirmed_by_agent, process.mapping_confirmation_incomplete (status confirmed without confirmed {by, on, flowVersion, edition}), process.mapping_confirmation_stale (confirmed for another major flow version or edition), process.flow_version_unbumped (engprocess versions and engws release-check) and process.module_version_too_small (engws release-check); warning: process.mapping_without_evidence (satisfies without evidence). They fire only on the opt-in documents and need no rollout, except process.decider_missing, which follows tier row WWEEE (a warning below mvp), and the accountability rules of the Enterprise architecture rule (process.standard_edition_missing, process.flow_version_missing, process.flow_owner_missing, process.step_group_unknown), which were warnings in v0.20, at enforce-new in v0.21 and are enforced since v0.22 (ADR-EMG-299, ADR-EMG-305).",
	"Strategy documents (ADR-EMG-293; the fields are commented in internal/model/schema/needs.cue, intelligence.cue, strategy.cue, measures.cue, roadmap.cue, capacity.cue and tracelinks.cue and listed in docs/data-model.md, the rules in docs/reference.md): documents.needs, intelligence, strategy, measures, roadmap, capacity and traceLinks are optional for every module kind; module.kind strategy requires only catalog, decisions and strategy, has no requirement switches and resolves every dependency it declares. Every record has id and infoClass {level} and the common fields title, statement, owner, source, when, evidencedBy (EVD-), provenance {createdBy, onBehalfOf, agentRole, run, sources}, scope {subject, level, repo}, horizon (a roadmap bucket), notes and status. The prefix registry (stableIdentifiers.registry) gives each record kind its prefix and document: needs STK- SN- GAP-; intelligence SRC- EVD- SIG- TRD- SCN-; strategy VIS- MSN- DIAG- GPOL- CH- (choices of a policy) OPT- ASMT- STRAT- GOAL- OBJ- KR- CINC- CPH-; measures MEAS-; roadmap INI- BET- MS- WP- HO- (buckets have free IDs); capacity TEAM- SKILL- PI- CAPP-; traceLinks and reqLinks LNK-; enterprise BCM- BCAP- VS- DD- ORG- APP-; governance OBL- PRIN- POL- GR- DRL-; NSET-, MIS-, CRD-, CMP-, CMO-, TEC-, OPP-, THEME-, INT- and WS- are reserved. An ID with a registry prefix outside its document is model.prefix_reserved (a warning in v0.17, at enforce-new in v0.18 and enforced since v0.19: an error at every tier that no POA&M defers entry defers). A reference names a record of the prefix its field takes, local or alias::ID of a dependency (CAP- capabilities of a system model); a trace link {id LNK-, type delivers|providedBy|advances|contributesTo|supports|evidences|implements|respondsTo, from, to, fit, status claimed|accepted, pinned {version}, reviewedBy, reviewedOn} to a dependency is pinned to its version. Errors: strategy.duplicate_id, strategy.reference_unknown (a wrong prefix or an ID nothing defines), strategy.dependency_undeclared, strategy.reference_unpublished (no selected publication exposes it; the strategy: publication facet exposes strategy records), strategy.link_type_mismatch (delivers joins INI-/BET- to CAP-, providedBy SN- to CAP-), strategy.link_version_mismatch, strategy.link_review_unrecorded; warnings: strategy.link_claimed_only, statement.verb_first (a vision, mission, goal or objective statement, or an initiative, bet, work package or hand-off title, that does not start with a verb) and coherence.means_end (a goal or objective that drives a record that is not broader, or repeats it). They fire only on the opt-in documents and need no rollout.",
	"Enterprise architecture (ADR-EMG-294 to ADR-EMG-298; the fields are commented in internal/model/schema/enterprise.cue, governance.cue, common.cue, process.cue and decisions.cue and listed in docs/data-model.md): documents.enterprise {capabilityMaps BCM-, businessCapabilities BCAP- (map, level 1..6, parent, statement, capabilityType, operatingModel centralized|federated|decentralized, collaborators), valueStreams VS- (statement, stages [{id, title, enabledBy BCAP-, entry, exit, value}], specialises), dataDomains DD-, orgUnits ORG- (parent, code, level), applications APP- (applicationType, usedBy ORG-, supports [{capability BCAP-, fit, status claimed|accepted}])} and documents.governance {obligations OBL- (class law|certification|contract, catalog STD-, bindings [{capability, stage VS-X/STAGE, requirement, status}], dataEffects [{dataDomain, effect restricts|records|reports}], inheritedBy, notInheritedBy), principles PRIN-, policies POL- (clauses [{id, text}] addressed POL-X/1, principles), guardrails GR- (implements POL-X or POL-X/1, standards STD-, evidence, enforcedBy: a flow, step PROC-X/STEP, control or any entity), decisionLevels DRL- (order, roles, appliesWhen)} are optional for every module kind; their records embed #RecordCore and use #DefinitionStatus. module.kind library requires only catalog and decisions, has no requirement switches and resolves every dependency it declares. Every #RecordCore record may carry extRef {system, kind, ref, version, uri}, its identity in its source system, and xrefs [{env, id}], opaque references to another environment. #Standard gains origin external|organisation, owner, status, standardisation and extRef; #Decision gains authority {level DRL-, decider}, supersedes [DEC-], supersededBy and extRef; a data object names its domain DD-; a team's parent may be an ORG-; an objective may target a BCAP-. Owners (#OwnerRef) name a ROLE-, ORG-, TEAM-, ACT- or STK- record. References are the strategy reference rules (strategy.reference_unknown, strategy.dependency_undeclared, strategy.reference_unpublished, strategy.duplicate_id); publications gain the enterprise: and governance: facets, and a published value stream or policy publishes its stages or clauses. Rules, tier row WWEEE, a warning in v0.20, at enforce-new in v0.21 and enforced since v0.22: ownership.owner_missing (a business capability of level 1 or 2, a value stream, an application, an obligation, a principle, a policy, a guardrail or a standard of origin organisation without owner; a business capability below level 2 inherits the owner of its nearest parent that has one), ownership.owner_unresolved (an owner written as text, not an ID) and capability.fit_missing (a trace link to a business capability without fit; an application's supports may state a fit but need none). Tier row WWWEE, a warning in v0.20, at enforce-new in v0.21 and enforced since v0.22: decision.superseded_by_missing (status superseded without supersededBy) and decision.supersede_unlinked (a supersededBy that names no decision of the model, or one whose supersedes does not list it). Links of other documents (ADR-EMG-299): strategy serves takes one ID or a list; option about; goal dependsOn CAP-/BCAP- and realizedBy POL-; motivatedBy takes OBL-; objective measure (text); flow realizes VS-X/STAGE; step uses CAP-/BCAP-, follows GR-, cites STD-; value stage entry, exit and value take one text or a list; decisions and process records take infoClass; an owner written as an ID is a reference on every record. Accountability fields (ADR-EMG-299), tier row WWEEE, the new codes a warning in v0.20, at enforce-new in v0.21 and enforced since v0.22: process.standard_edition_missing, process.flow_version_missing, process.flow_owner_missing and strategy.initiative_owner_missing (the schema no longer requires these fields), decision.draft and decision.draft_incomplete (decision.status draft, without the core date, context, text and consequences errors), and process.decider_missing (now tier keyed).",
	"State-like code (ADR-EMG-058, ADR-EMG-070, Go only): a named Go type in non-test, non-generated source with three or more constants of that type, a struct field of that type and an assignment to a field of that name (x.f = v; a composite literal does not count) that no machine models is code.state_candidate_unlinked at the type declaration (tier keyed: deferred below mvp, a warning at mvp and product, an error at operational). A type whose name ends in Kind, Severity, Format, Type, Reason, Mode or Option is never asked. Clear it in the code, next to the declaration: model it (ef-behavior) and link it, with an ENGMODEL-LINKS marker that names an SM-*, STATE-* or TR-* ID of the model above the declaration (stacked marker lines accumulate); or, when the type is not a state, write the comment ENGMODEL-NOT-A-STATE: followed by a reason of at least 20 characters on the declaration line or within three lines above it. A suppression with no reason, a short one or a placeholder (todo, tbd, n/a, none, fixme, xxx, not a state, ignore, later, wip) is code.state_suppression_unreasoned (an error, untiered) and clears nothing; a suppression on a type that is not a candidate, or that is linked, is code.state_suppression_unused (a warning, an error at product and operational).",
}

// fieldSetTypes maps each entity kind of fieldSets to the strict-decoding Go
// type whose yaml tags are the accepted fields.
var fieldSetTypes = map[string]any{
	"acceptanceRecord":    model.AcceptanceRecord{},
	"actor":               model.Actor{},
	"attackVector":        model.AttackVector{},
	"catalogEntry":        model.CatalogEntry{},
	"codeCoverage":        model.CodeCoverage{},
	"codeExemption":       model.CodeExemption{},
	"complianceMapping":   model.ComplianceMapping{},
	"complianceProfile":   model.ComplianceProfile{},
	"contractAssumption":  model.ContractAssumption{},
	"contractEntry":       model.ContractEntry{},
	"control":             model.Control{},
	"controlVerification": model.ControlVerification{},
	"dataObject":          model.DataObject{},
	"decision":            model.Decision{},
	"dependency":          model.ManifestDependency{},
	"deploymentModel":     model.DeploymentModel{},
	"deploymentTarget":    model.DeploymentTarget{},
	"deploymentVariant":   model.DeploymentVariant{},
	"event":               model.Event{},
	"evidence":            model.RiskEvidence{},
	"flow":                model.Flow{},
	"flowStep":            model.FlowStep{},
	"flowWay":             model.FlowWay{},
	"placement":           model.Placement{},
	"functionalGroup":     model.FunctionalGroup{},
	"functionalUnit":      model.FunctionalUnit{},
	"hardwareInterface":   model.HardwareInterface{},
	"hardwareItem":        model.HardwareItem{},
	"health":              model.ManifestHealth{},
	"healthBaseline":      model.HealthBaseline{},
	"healthOverride":      model.HealthOverride{},
	"healthThreshold":     model.HealthThreshold{},
	"healthWaiver":        model.HealthWaiver{},
	"interface":           model.Interface{},
	"lifecycle":           model.ManifestLifecycle{},
	"lintWaiver":          model.LintWaiver{},
	"mapping":             model.Mapping{},
	"poamDefer":           model.POAMDefer{},
	"poamItem":            model.POAMItem{},
	"publication":         model.ManifestPublication{},
	"referencedElement":   model.ReferencedElement{},
	"reqLink":             model.ReqLink{},
	"reqLinkPin":          model.ReqLinkPin{},
	"requirement":         model.Requirement{},
	"requirementDeadline": model.RequirementDeadline{},
	"risk":                model.Risk{},
	"machine":             model.Machine{},
	"machineInvariant":    model.MachineInvariant{},
	"machineState":        model.MachineState{},
	"machineTransition":   model.MachineTransition{},
	"machineVariable":     model.MachineVariable{},
	"subsystem":           model.Subsystem{},
	"threatAssumption":    model.ThreatAssumption{},
	"threatMitigation":    model.ThreatMitigation{},
	"threatOutOfScope":    model.ThreatOutOfScope{},
	"threatScenario":      model.ThreatScenario{},
	"trustBoundary":       model.TrustBoundary{},
	"view":                model.View{},
	// The process and method documents (ADR-EMG-264).
	"processPhase":          model.ProcessPhase{},
	"processRole":           model.ProcessRole{},
	"processTool":           model.ProcessTool{},
	"artifactType":          model.ArtifactType{},
	"artifactLink":          model.ArtifactLink{},
	"standard":              model.Standard{},
	"standardClause":        model.StandardClause{},
	"standardApplicability": model.StandardApplicability{},
	"clauseNotApplicable":   model.ClauseNotApplicable{},
	"clauseExternal":        model.ClauseExternal{},
	"processFlow":           model.ProcessFlow{},
	"processStep":           model.ProcessStep{},
	"stepPerformer":         model.StepPerformer{},
	"stepRapid":             model.StepRAPID{},
	"stepCriterion":         model.StepCriterion{},
	"criterionCheck":        model.CriterionCheck{},
	"stepBranch":            model.StepBranch{},
	"stepEvents":            model.StepEvents{},
	"applies":               model.Applies{},
	"standardMapping":       model.StandardMapping{},
	"mappingConfirmation":   model.MappingConfirmation{},
	"methodBinding":         model.MethodBinding{},
	"guidanceLink":          model.GuidanceLink{},
}

// publicationSections returns the manifest publication sections in schema
// order: the yaml fields of model.ManifestPublication after id.
// TRLC-LINKS: REQ-EMG-087
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, DO-MODEL-AUTHORING-CONTRACT
func publicationSections() []string {
	var out []string
	for _, field := range yamlFields(reflect.TypeOf(model.ManifestPublication{})) {
		if field != "id" {
			out = append(out, field)
		}
	}
	return out
}

// yamlFields returns the yaml field names of a struct type in declaration
// order.
// TRLC-LINKS: REQ-EMG-087
func yamlFields(t reflect.Type) []string {
	fields := make([]string, 0, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		name, _, _ := strings.Cut(t.Field(i).Tag.Get("yaml"), ",")
		if name != "" && name != "-" {
			fields = append(fields, name)
		}
	}
	return fields
}

// fieldSets returns the yaml field names of every fieldSetTypes entry.
// TRLC-LINKS: REQ-EMG-087
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, DO-MODEL-AUTHORING-CONTRACT
func fieldSets() map[string][]string {
	out := make(map[string][]string, len(fieldSetTypes))
	for kind, value := range fieldSetTypes {
		out[kind] = yamlFields(reflect.TypeOf(value))
	}
	return out
}

// scalarYAMLTypes names the YAML type of each scalar Go kind a strict-decoding field may have.
var scalarYAMLTypes = map[reflect.Kind]string{
	reflect.String: "string", reflect.Bool: "bool",
	reflect.Int: "int", reflect.Int64: "int", reflect.Int32: "int",
	reflect.Uint: "int", reflect.Uint64: "int", reflect.Uint32: "int",
	reflect.Float32: "number", reflect.Float64: "number",
	reflect.Interface: "any",
}

// yamlType returns the YAML type name of a strict-decoding Go field type and,
// for a struct element, the fieldSets kind of that struct. A way out of a
// flow step is a step ID or an object (string|object, ADR-EMG-334).
// TRLC-LINKS: REQ-EMG-115, REQ-EMG-362
func yamlType(t reflect.Type, kinds map[reflect.Type]string) (string, string) {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if name, ok := scalarYAMLTypes[t.Kind()]; ok {
		return name, ""
	}
	if t == reflect.TypeOf(model.FlowWay{}) {
		return "string|object", kinds[t]
	}
	switch t.Kind() {
	case reflect.Struct:
		return "object", kinds[t]
	case reflect.Map:
		elem, of := yamlType(t.Elem(), kinds)
		return "map<string," + elem + ">", of
	case reflect.Slice, reflect.Array:
		elem, of := yamlType(t.Elem(), kinds)
		return "list<" + elem + ">", of
	}
	return t.Kind().String(), ""
}

// fieldTypes returns, per fieldSetTypes kind, each yaml field with its type,
// in declaration order. Every evidence and artifact struct maps to the kind
// evidence.
// TRLC-LINKS: REQ-EMG-115
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, DO-MODEL-AUTHORING-CONTRACT
func fieldTypes() map[string][]FieldType {
	kinds := fieldSetKinds()
	out := make(map[string][]FieldType, len(fieldSetTypes))
	for kind, value := range fieldSetTypes {
		out[kind] = typedFields(reflect.TypeOf(value), kinds)
	}
	return out
}

// fieldSetKinds maps each fieldSetTypes struct to its kind and each evidence
// or artifact struct they hold to the kind evidence.
// TRLC-LINKS: REQ-EMG-115
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, DO-MODEL-AUTHORING-CONTRACT
func fieldSetKinds() map[reflect.Type]string {
	kinds := map[reflect.Type]string{}
	for kind, value := range fieldSetTypes {
		kinds[reflect.TypeOf(value)] = kind
	}
	for _, value := range fieldSetTypes {
		markEvidenceFields(kinds, reflect.TypeOf(value))
	}
	return kinds
}

// markEvidenceFields maps the struct types of the fields of t that are named
// ...Evidence or ...Artifact to the kind evidence, unless they have a kind.
// TRLC-LINKS: REQ-EMG-115
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, DO-MODEL-AUTHORING-CONTRACT
func markEvidenceFields(kinds map[reflect.Type]string, t reflect.Type) {
	for i := 0; i < t.NumField(); i++ {
		ft := t.Field(i).Type
		for ft.Kind() == reflect.Pointer || ft.Kind() == reflect.Slice {
			ft = ft.Elem()
		}
		if _, ok := kinds[ft]; !ok && isEvidenceStruct(ft) {
			kinds[ft] = "evidence"
		}
	}
}

// isEvidenceStruct reports whether a type is a struct named ...Evidence or ...Artifact.
// TRLC-LINKS: REQ-EMG-115
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, DO-MODEL-AUTHORING-CONTRACT
func isEvidenceStruct(t reflect.Type) bool {
	return t.Kind() == reflect.Struct && (strings.HasSuffix(t.Name(), "Evidence") || strings.HasSuffix(t.Name(), "Artifact"))
}

// typedFields lists the yaml fields of a struct with their types, in declaration order.
// TRLC-LINKS: REQ-EMG-115
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, DO-MODEL-AUTHORING-CONTRACT
func typedFields(t reflect.Type, kinds map[reflect.Type]string) []FieldType {
	fields := []FieldType{}
	for i := 0; i < t.NumField(); i++ {
		name, _, _ := strings.Cut(t.Field(i).Tag.Get("yaml"), ",")
		if name == "" || name == "-" {
			continue
		}
		typ, of := yamlType(t.Field(i).Type, kinds)
		fields = append(fields, FieldType{Name: name, Type: typ, Of: of})
	}
	return fields
}

// AuthoringRules returns the validation vocabularies and relationship pairs as
// sorted, deterministic data for the model authoring contract.
// TRLC-LINKS: REQ-EMG-045, REQ-EMG-009, REQ-EMG-082, REQ-EMG-083, REQ-EMG-085, REQ-EMG-087, REQ-EMG-099, REQ-EMG-124, REQ-EMG-125, REQ-EMG-131, REQ-EMG-220
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, DO-MODEL-AUTHORING-CONTRACT
func AuthoringRules() Rules {
	enums := make(map[string][]string, len(enumTables))
	for key, table := range enumTables {
		enums[key] = sortedKeys(table)
	}
	return Rules{
		Enums: enums, RelationshipPairs: relationshipPairs(), FieldRules: append([]string(nil), authoringFieldRules...),
		FieldSets: fieldSets(), FieldTypes: fieldTypes(), PublicationSections: publicationSections(),
		TierPolicy: TierPolicy(), RuleRollouts: RuleRollouts(), Required: RequiredSwitches(),
	}
}

// relationshipPairs lists the allowed relationship kind pairs sorted by type, from and to.
// TRLC-LINKS: REQ-EMG-045, REQ-EMG-009
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, DO-MODEL-AUTHORING-CONTRACT
func relationshipPairs() []RelationshipPair {
	pairs := []RelationshipPair{}
	for mappingType, kinds := range mappingPairs {
		pairs = append(pairs, pairsOfType(mappingType, kinds)...)
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].Type != pairs[j].Type {
			return pairs[i].Type < pairs[j].Type
		}
		if pairs[i].From != pairs[j].From {
			return pairs[i].From < pairs[j].From
		}
		return pairs[i].To < pairs[j].To
	})
	return pairs
}

// pairsOfType lists the allowed from:to kind pairs of one mapping type.
// TRLC-LINKS: REQ-EMG-045, REQ-EMG-009
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, DO-MODEL-AUTHORING-CONTRACT
func pairsOfType(mappingType string, kinds map[string]bool) []RelationshipPair {
	var pairs []RelationshipPair
	for key, ok := range kinds {
		if ok {
			from, to, _ := strings.Cut(key, ":")
			pairs = append(pairs, RelationshipPair{Type: mappingType, From: from, To: to})
		}
	}
	return pairs
}

// TRLC-LINKS: REQ-EMG-045
func sortedKeys(table map[string]bool) []string {
	out := make([]string, 0, len(table))
	for key, ok := range table {
		if ok {
			out = append(out, key)
		}
	}
	sort.Strings(out)
	return out
}
