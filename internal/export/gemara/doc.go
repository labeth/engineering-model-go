// ENGMODEL-OWNER-UNIT: FU-GEMARA-EXPORTER

// Package gemara renders the engineering model as OpenSSF Gemara documents
// (https://gemara.openssf.org). It builds the structs of the official
// github.com/gemaraproj/go-gemara SDK and writes them with the YAML codec the
// SDK uses, so every document loads back through the SDK and validates
// against the published Gemara CUE schemas.
//
// # Documents and their model data
//
//	Layer  Document           Model data
//	L1     Vector Catalog     attackVectors, with environment applicability from deploymentTargets
//	L1     Principle Catalog  standard governance principles (least privilege, defense in depth, ...)
//	L1     Guidance Catalog   one guideline per distinct control category; controls link back by guidelines
//	L2     Capability Catalog functionalUnits and a synthetic CAP-SYSTEM, grouped by functionalGroups
//	L2     Threat Catalog     threatScenarios: group from STRIDE or category, capabilities from appliesTo,
//	                          vectors from attackVectorRef, derived actors
//	L2     Control Catalog    controls and controlVerifications, with guideline and threat links
//	L3     Risk Catalog       risks, with a derived severity and a unique rank
//	L3     Policy             scope from data, actors and interfaces; imports the control and guidance
//	                          catalogs; mitigated and accepted risks; adherence from the verifications
//	L5     Evaluation Log     controlVerifications, pass and fail, with evidence, recommendation and
//	                          confidence level
//	L6     Enforcement Log    poamItems, as remediation actions
//	L7     Audit Log          controlVerifications and residual risks
//	-      Mapping Document   control to threat relationships
//	-      Lexicon            catalog terms
//
// The guidance catalog, policy, mapping document, audit log and enforcement
// log are written only when the model has their data; the vector,
// capability, control, threat, risk and principle catalogs and the lexicon
// are always written.
//
// # Control to #Control
//
//	id                                        id
//	name                                      title
//	description                               objective (required; falls back to name)
//	category                                  group, lifted into groups[]; default general
//	controlVerifications[*] (by controlRef)   assessment-requirements[], one per verification;
//	                                          a control without one gets a default requirement
//	controlVerification.findings              assessment-requirement.recommendation
//	threatMitigations, relatedControls        threats[] (a mapping to the threat catalog)
//	-                                         state, Active
//
// The applicability of an assessment requirement names applicability groups
// made from the functional units (plus an all-systems catch-all), resolved
// from compliance.mappings[].appliesTo.
//
// # Risk to #Risk
//
//	id, title                                 id, title
//	statement                                 description
//	likelihood x impact                       severity: Low, Medium, High or Critical
//	owner                                     owner (RACI responsible and accountable)
//	threatScenarios                           threats[]
//	rationale                                 impact (prose)
//
// Risks are grouped under the operational-risk category. The model has no
// risk appetite, so the required appetite is Low and the category says
// "Risk appetite not set in the model; default applied"; max-severity is
// left unset.
//
// # Policy
//
// The policy states only what the model records. Its responsible and
// accountable contacts are the distinct owner actors of the risks and control
// verifications, by actor name; without one it names a single contact "not
// set" and reports gemara.policy_contacts_not_set. Its evaluation methods are
// EM-INTENT (automated) when a control verification has method test or
// automated, and EM-MANUAL for analysis, inspection or review. It has one
// assessment plan per control verification, with frequency "not set in the
// model". Its enforcement method is ENM-REMEDIATION (manual) when the model
// has POA&M items; no automated change gate is claimed. No method is marked
// required, because the model does not say which methods the policy owner
// mandates. metadata.author is the generator (--author, default
// Engineering Model, typed Software), never a policy contact.
//
// The mitigated risks are those with status closed. The accepted risks are
// those with a complete owner acceptance (acceptedBy): a person (an actor of
// the model that is no agent or system, an @login or a name, never an AI
// model or agent) who is the owner of the risk when it has one, a
// YYYY-MM-DD date, independence author or other-person, a full git SHA as
// revision (required when the risk has acceptsFindings) and, if set, a
// decisionRef that names an accepted decision with its own acceptance; and
// status accepted, or response accept with a status other than open. Open
// and mitigating risks are in neither list, and gemara.policy_risks_untreated
// names them.
//
// # POA&M item to Enforcement Log action
//
// The disposition of an action follows the status of its POA&M item:
// completed is Enforced; accepted, risk-accepted, accept, waived or tolerated
// is Tolerated; planned, in-progress, deferred or no status is Undetermined.
// The disposition of the log is Undetermined while any action is, otherwise
// Enforced if any action is, otherwise Tolerated. Each action cites
// ENM-REMEDIATION; its justification cites the evaluation entries (control
// verifications) whose riskRefs include the riskRef of the item, with their
// result. An item without such a verification cites none and reports
// gemara.enforcement_unjustified. A missing milestone, due date, status or
// responsible role reads "not set". The policy and the evaluation log are
// referenced by their own metadata.id (<model-id>-POLICY,
// <model-id>-EVALUATION-LOG).
//
// # ThreatScenario to #Threat
//
//	id, title                                 id, title
//	summary                                   description
//	stride, category                          group
//	appliesTo                                 capabilities[] (required; falls back to CAP-SYSTEM)
//	attackVectorRef                           vectors[], when it names a vector
//
// Likelihood, impact, severity, status, exploit path and evidence are not
// put on the threat: Gemara keeps them in the L3 risk and the L5 evaluation
// log.
//
// # Checks
//
// CheckGemaraCrossReferences resolves every reference-id and entry-id of the
// rendered set against the declared mapping references, the metadata.id of
// the documents and the IDs in the target document. CheckGemaraModelConsistency
// compares the rendered dispositions and risk lists with the model by the
// rules above. The MCP tool gemara.validate returns both as
// crossReferenceErrors and modelConsistencyErrors. go test -run TestGemara
// ./... loads every document back through gemara.Load and checks its type;
// scripts/validate-gemara.sh runs cue vet against the official schemas. The
// evaluation log is not loaded back, because its AssessmentStep is a func
// type that the SDK writes as a name and cannot read.
//
// # OSCAL
//
// The SDK converts the control catalog to an OSCAL catalog and the
// evaluation log to OSCAL assessment results (enggemara --oscal-catalog-out
// and --oscal-ar-out). The SSP, assessment results and POA&M of engoscal stay:
// they carry system characteristics, POA&M items and the controls resolved
// through the compliance profile, with deterministic UUIDs, which Gemara does
// not represent.
package gemara
