# engineering-model-go

**Structured, linked engineering data for agentic engineering.**

Your needs, requirements, architecture, behavior, risks, decisions and process live as
typed, checked records next to your code. Humans and AI agents can then find, change and
trace them quickly: from a need to the code and tests that meet it, and back again.

It is a Go library and a set of small command-line tools. You write plain YAML. The engine
checks it, links it to your code and turns it into documents, diagrams and answers.

## Why

AI agents write code fast. But they lose the "why" just as fast.

- Documents rot. Nobody updates the Word file after the third sprint.
- Spreadsheets don't link. A requirement in row 42 knows nothing about the code that meets it.
- An agent that greps prose guesses. It finds words, not facts.

This project gives every piece of engineering data a home:

- **Every record has a stable ID**, like `REQ-PAY-001` or `FU-CHECKOUT`.
- **Every link is checked.** A link to something that does not exist is an error, not a surprise.
- **Code and tests point back** with one-line trace comments, so the engine knows which code
  meets which requirement and which test checks it.
- **Agents ask instead of guess.** An MCP server answers questions such as "what does this
  change affect?" or "which requirements have no test?" straight from the model.

```mermaid
flowchart LR
  N["A need"] --> R["Requirement<br/>REQ-PAY-001"]
  R -->|applies to| U["Functional unit<br/>FU-CHECKOUT"]
  C["Code<br/>// TRLC-LINKS: REQ-PAY-001"] -->|implements| R
  T["Test<br/>// TRLC-LINKS: REQ-PAY-001"] -->|verifies| R
  R --> M["Trace matrix:<br/>implemented, tested, passed"]
```

## The big picture: the data model

Everything in the model is a typed record in a YAML document: the catalog, requirements,
architecture, behavior, assurance, compliance, decisions, process, views and a few more. The
pictures below are generated from the CUE schema the loader checks every document against, so
they cannot drift from it: `go run ./cmd/engdatamodel` rewrites them, and a test fails when
they are out of date. [docs/data-model.md](docs/data-model.md) has every kind and reference
field as tables.

How to read them:

- Each box is one record kind: its name, the YAML list it lives in, and its ID prefix.
  *(required)* means the schema enforces the prefix; every other prefix is a convention.
- A solid arrow is a reference field the validator resolves: an ID that names nothing is an
  error. A dotted arrow marked *(not checked)* is a convention nothing resolves. *(alias::ID)*
  names a record of another repository, which composition resolves.
- A line that ends in a circle is nesting in the YAML (a state inside its machine).
- A dotted line marked *same ID* joins a catalog term and the authored record with that ID:
  the engine treats them as one element.
- Rounded boxes are records the tools find or produce (the code scan, engquint, engtrace).
  Hexagons are requirement kinds. Grey boxes belong to another family; their family is named
  in italics.

### Overview

The families and the links between them that matter most.

<!-- BEGIN GENERATED: data-model overview -->
```mermaid
flowchart LR
  subgraph F_vocabulary["Vocabulary"]
    catalog_catalog_actors["<b>Actor term</b><br/>ACT-…"]
    catalog_catalog_attackVectors["<b>Attack vector term</b><br/>AV-…"]
    catalog_catalog_conditions["<b>Condition term</b><br/>COND-…"]
    catalog_catalog_dataTerms["<b>Data term</b><br/>DATA-…"]
    catalog_catalog_events["<b>Event term</b><br/>EVT-…"]
    catalog_catalog_features["<b>Feature term</b><br/>FEAT-…"]
    catalog_catalog_functionalGroups["<b>Functional group term</b><br/>FG-…"]
    catalog_catalog_functionalUnits["<b>Functional unit term</b><br/>FU-…"]
    catalog_catalog_modes["<b>Mode term</b><br/>MODE-…"]
    catalog_catalog_referencedElements["<b>Referenced element term</b><br/>REF-…"]
    catalog_catalog_states["<b>State term</b><br/>STATE-…"]
    catalog_catalog_systems["<b>System term</b><br/>SYS-…"]
  end
  subgraph F_requirements["Needs and requirements"]
    architecture_architecture_contract_assumptions["<b>Assumption of use</b><br/>AOU-… (required)"]
    architecture_architecture_contract_provides["<b>Provided item (capability)</b><br/>CAP-…"]
    architecture_architecture_contract_requires["<b>Required item</b><br/>NEED-…"]
    requirements_expected["<b>Expected requirement</b>"]
    requirements_lintRun["<b>Lint run</b>"]
    requirements_requirements["<b>Requirement</b><br/>REQ-…"]
  end
  subgraph F_architecture["Architecture"]
    architecture_architecture_actors["<b>Actor</b><br/>ACT-…"]
    architecture_architecture_dataObjects["<b>Data object</b><br/>DO-…"]
    architecture_architecture_deploymentTargets["<b>Deployment target</b><br/>DEP-…"]
    architecture_architecture_functionalGroups["<b>Functional group</b><br/>FG-…"]
    architecture_architecture_functionalUnits["<b>Functional unit</b><br/>FU-…"]
    architecture_architecture_hardwareInterfaces["<b>Hardware interface</b><br/>HWIF-…"]
    architecture_architecture_hardwareItems["<b>Hardware item</b><br/>HW-…"]
    architecture_architecture_interfaces["<b>Interface</b><br/>IF-…"]
    architecture_architecture_referencedElements["<b>Referenced element</b><br/>REF-…"]
    architecture_architecture_semantics_elements["<b>Semantic element</b><br/>↻ owner, typeRef,<br/>specializes, subsets,<br/>redefines, references"]
    architecture_architecture_semantics_imports["<b>Semantic import</b>"]
    architecture_architecture_semantics_relationships["<b>Semantic relationship</b>"]
  end
  subgraph F_behavior["Behavior and formal<br/>verification"]
    behavior_behavior_events["<b>Event</b><br/>EVT-…"]
    behavior_behavior_flows["<b>Flow</b><br/>FLOW-…"]
    behavior_behavior_flows_steps["<b>Flow step</b><br/>↻ next, onError"]
    behavior_behavior_machines["<b>State machine</b><br/>SM-… (required)"]
    behavior_behavior_machines_invariants["<b>Invariant</b><br/>INV-…"]
    behavior_behavior_machines_states["<b>State</b><br/>STATE-…"]
    behavior_behavior_machines_transitions["<b>Transition</b><br/>TR-…"]
    behavior_behavior_machines_variables["<b>Machine variable</b>"]
    behavior_behavior_relationships["<b>Typed relationship</b>"]
    derived_quint_module(["<b>Quint module</b>"])
    derived_quint_results(["<b>Quint check results</b>"])
    derived_formal_evidence(["<b>Formal evidence</b>"])
    kind_reaction{{"<b>kind: reaction</b>"}}
    kind_invariant{{"<b>kind: invariant</b>"}}
    kind_bounded_response{{"<b>kind: bounded-response</b>"}}
    kind_liveness{{"<b>kind: liveness</b>"}}
    kind_relational{{"<b>kind: relational</b>"}}
  end
  subgraph F_evidence["Code and verification<br/>evidence"]
    derived_source_file(["<b>Source file</b>"])
    derived_declaration(["<b>Declaration</b>"])
    derived_test(["<b>Test</b>"])
    derived_kani_harness(["<b>Kani proof harness</b>"])
    derived_test_results(["<b>Test results</b>"])
    derived_kani_results(["<b>Kani results</b>"])
    derived_trace_matrix(["<b>Trace matrix</b>"])
    derived_health_report(["<b>Code health report</b>"])
  end
  subgraph F_assurance["Assurance and security"]
    assurance_assurance_attackVectors["<b>Attack vector</b><br/>AV-…"]
    assurance_assurance_controlVerifications["<b>Control verification</b><br/>CV-…"]
    assurance_assurance_controls["<b>Control</b><br/>CTRL-…"]
    assurance_assurance_poamItems["<b>POA&M item</b><br/>POAM-…"]
    assurance_assurance_risks["<b>Risk</b><br/>RISK-…"]
    assurance_assurance_threatAssumptions["<b>Threat assumption</b><br/>ASM-…"]
    assurance_assurance_threatMitigations["<b>Threat mitigation</b><br/>MIT-…"]
    assurance_assurance_threatOutOfScope["<b>Threat out of scope</b><br/>OOS-…"]
    assurance_assurance_threatScenarios["<b>Threat scenario</b><br/>TS-…"]
    assurance_assurance_trustBoundaries["<b>Trust boundary</b><br/>TB-…<br/>↻ parentRef"]
  end
  subgraph F_compliance["Compliance"]
    compliance_compliance_mappings["<b>Compliance mapping</b><br/>MAP-…"]
    compliance_compliance_profiles["<b>Compliance profile</b><br/>PROF-…"]
  end
  subgraph F_governance["Decisions and governance"]
    decisions_decisions["<b>Decision</b><br/>ADR-…, DEC-…<br/>↻ acceptedBy.decisionRef"]
    engmod_yml_codeCoverage_exempt["<b>Code coverage exemption</b>"]
    engmod_yml_health["<b>Code health policy</b>"]
    engmod_yml_health_waivers["<b>Health waiver</b>"]
    engmod_yml_lifecycle["<b>Life-cycle tier</b>"]
  end
  subgraph F_process["Process and method"]
    method_method_bindings["<b>Method binding</b><br/>MB-… (required)"]
    process_process_applicability["<b>Statement of applicability</b>"]
    process_process_artifactTypes["<b>Artifact type</b><br/>ATY-… (required)"]
    process_process_flows["<b>Process flow</b><br/>PROC-… (required)"]
    process_process_flows_steps["<b>Process step</b><br/>↻ next, branches.next,<br/>target"]
    process_process_flows_steps_entry["<b>Step criterion</b>"]
    process_process_flows_steps_standards["<b>Standard mapping</b>"]
    process_process_phases["<b>Phase</b><br/>PH-… (required)"]
    process_process_roles["<b>Role</b><br/>ROLE-… (required)"]
    process_process_standards["<b>Standard</b><br/>STD-… (required)"]
    process_process_standards_clauses["<b>Standard clause</b><br/>↻ previous"]
    process_process_tools["<b>Tool</b><br/>TOOL-… (required)"]
  end
  subgraph F_composition["Composition across<br/>repositories"]
    architecture_architecture_composition_satisfactions["<b>Satisfaction</b>"]
    architecture_architecture_composition_subsystems["<b>Subsystem</b><br/>SUB-…"]
    engmod_work_yml_replacements["<b>Workspace replacement</b>"]
    engmod_yml_dependencies["<b>Dependency</b>"]
    engmod_yml_module["<b>Module</b>"]
    engmod_yml_publications["<b>Publication</b>"]
    reqLinks_reqLinks["<b>Requirement link</b><br/>LNK-…"]
    file_engmod_yml["<b>Manifest</b>"]
    file_engmod_work_yml["<b>Workspace file</b>"]
    doc_catalog["<b>Catalog document</b>"]
    doc_requirements["<b>Requirements document</b>"]
    doc_architecture["<b>Architecture document</b>"]
    doc_behavior["<b>Behavior document</b>"]
    doc_assurance["<b>Assurance document</b>"]
    doc_compliance["<b>Compliance document</b>"]
    doc_views["<b>Views document</b>"]
    doc_decisions["<b>Decisions document</b>"]
    doc_aviation["<b>Aviation document</b>"]
    doc_reqLinks["<b>Req links document</b>"]
    doc_process["<b>Process document</b>"]
    doc_method["<b>Method document</b>"]
    derived_lock(["<b>Lock file</b>"])
  end
  subgraph F_views["Views and documents"]
    views_design_functionalGroups["<b>Group design</b>"]
    views_design_functionalUnits["<b>Unit design</b>"]
    views_documents["<b>Document</b><br/>DOC-…"]
    views_documents_sections["<b>Document section</b>"]
    views_naf["<b>NAF profile</b>"]
    views_naf_concerns["<b>NAF concern</b><br/>NAF-…"]
    views_naf_products["<b>NAF product</b><br/>NAF-…"]
    views_naf_stakeholders["<b>NAF stakeholder</b>"]
    views_views["<b>View</b><br/>VIEW-…"]
  end
  subgraph F_aviation["Airborne evidence"]
    aviation_aviation_approvals["<b>Approval</b>"]
    aviation_aviation_baselines["<b>Configuration baseline</b>"]
    aviation_aviation_builds["<b>Build</b>"]
    aviation_aviation_coverage["<b>Structural coverage</b>"]
    aviation_aviation_coverage_dispositions["<b>Coverage disposition</b>"]
    aviation_aviation_executions["<b>Execution</b>"]
    aviation_aviation_independence["<b>Independence record</b>"]
    aviation_aviation_liaison["<b>Authority liaison</b>"]
    aviation_aviation_lifecycleData["<b>Life-cycle data item</b>"]
    aviation_aviation_objectives["<b>Objective</b>"]
    aviation_aviation_problemReports["<b>Problem report</b>"]
    aviation_aviation_procedures["<b>Procedure</b>"]
    aviation_aviation_profile["<b>Aviation profile</b>"]
    aviation_aviation_requirementAssurance["<b>Requirement assurance</b>"]
    aviation_aviation_reviews["<b>Review</b>"]
    aviation_aviation_sqaAudits["<b>SQA audit</b>"]
    aviation_aviation_tools["<b>Tool assessment</b>"]
    aviation_aviation_verificationCases["<b>Verification case</b>"]
  end
  file_engmod_yml --o|"documents.catalog"| doc_catalog
  file_engmod_yml --o|"documents.requirements"| doc_requirements
  file_engmod_yml --o|"documents.architecture"| doc_architecture
  file_engmod_yml --o|"documents.behavior"| doc_behavior
  file_engmod_yml --o|"documents.assurance"| doc_assurance
  file_engmod_yml --o|"documents.compliance"| doc_compliance
  file_engmod_yml --o|"documents.views"| doc_views
  file_engmod_yml --o|"documents.decisions"| doc_decisions
  file_engmod_yml --o|"documents.aviation"| doc_aviation
  file_engmod_yml --o|"documents.reqLinks"| doc_reqLinks
  file_engmod_yml --o|"documents.process"| doc_process
  file_engmod_yml --o|"documents.method"| doc_method
  doc_architecture --o|"architecture.actors[]"| architecture_architecture_actors
  doc_architecture --o|"architecture.composition.<br/>satisfactions[]"| architecture_architecture_composition_satisfactions
  doc_architecture --o|"architecture.composition.<br/>subsystems[]"| architecture_architecture_composition_subsystems
  doc_architecture --o|"architecture.contract.<br/>assumptions[]"| architecture_architecture_contract_assumptions
  doc_architecture --o|"architecture.contract.<br/>provides[]"| architecture_architecture_contract_provides
  doc_architecture --o|"architecture.contract.<br/>requires[]"| architecture_architecture_contract_requires
  doc_architecture --o|"architecture.dataObjects[]"| architecture_architecture_dataObjects
  doc_architecture --o|"architecture.<br/>deploymentTargets[]"| architecture_architecture_deploymentTargets
  doc_architecture --o|"architecture.<br/>functionalGroups[]"| architecture_architecture_functionalGroups
  doc_architecture --o|"architecture.<br/>functionalUnits[]"| architecture_architecture_functionalUnits
  doc_architecture --o|"architecture.<br/>hardwareInterfaces[]"| architecture_architecture_hardwareInterfaces
  doc_architecture --o|"architecture.hardwareItems[]"| architecture_architecture_hardwareItems
  doc_architecture --o|"architecture.interfaces[]"| architecture_architecture_interfaces
  doc_architecture --o|"architecture.<br/>referencedElements[]"| architecture_architecture_referencedElements
  doc_architecture --o|"architecture.semantics.<br/>elements[]"| architecture_architecture_semantics_elements
  doc_architecture --o|"architecture.semantics.<br/>imports[]"| architecture_architecture_semantics_imports
  doc_architecture --o|"architecture.semantics.<br/>relationships[]"| architecture_architecture_semantics_relationships
  doc_assurance --o|"assurance.attackVectors[]"| assurance_assurance_attackVectors
  doc_assurance --o|"assurance.<br/>controlVerifications[]"| assurance_assurance_controlVerifications
  doc_assurance --o|"assurance.controls[]"| assurance_assurance_controls
  doc_assurance --o|"assurance.poamItems[]"| assurance_assurance_poamItems
  doc_assurance --o|"assurance.risks[]"| assurance_assurance_risks
  doc_assurance --o|"assurance.<br/>threatAssumptions[]"| assurance_assurance_threatAssumptions
  doc_assurance --o|"assurance.<br/>threatMitigations[]"| assurance_assurance_threatMitigations
  doc_assurance --o|"assurance.threatOutOfScope[]"| assurance_assurance_threatOutOfScope
  doc_assurance --o|"assurance.threatScenarios[]"| assurance_assurance_threatScenarios
  doc_assurance --o|"assurance.trustBoundaries[]"| assurance_assurance_trustBoundaries
  doc_aviation --o|"aviation.approvals[]"| aviation_aviation_approvals
  doc_aviation --o|"aviation.baselines[]"| aviation_aviation_baselines
  doc_aviation --o|"aviation.builds[]"| aviation_aviation_builds
  doc_aviation --o|"aviation.coverage[]"| aviation_aviation_coverage
  doc_aviation --o|"aviation.executions[]"| aviation_aviation_executions
  doc_aviation --o|"aviation.independence[]"| aviation_aviation_independence
  doc_aviation --o|"aviation.liaison[]"| aviation_aviation_liaison
  doc_aviation --o|"aviation.lifecycleData[]"| aviation_aviation_lifecycleData
  doc_aviation --o|"aviation.objectives[]"| aviation_aviation_objectives
  doc_aviation --o|"aviation.problemReports[]"| aviation_aviation_problemReports
  doc_aviation --o|"aviation.procedures[]"| aviation_aviation_procedures
  doc_aviation --o|"aviation.profile"| aviation_aviation_profile
  doc_aviation --o|"aviation.<br/>requirementAssurance[]"| aviation_aviation_requirementAssurance
  doc_aviation --o|"aviation.reviews[]"| aviation_aviation_reviews
  doc_aviation --o|"aviation.sqaAudits[]"| aviation_aviation_sqaAudits
  doc_aviation --o|"aviation.tools[]"| aviation_aviation_tools
  doc_aviation --o|"aviation.verificationCases[]"| aviation_aviation_verificationCases
  doc_behavior --o|"behavior.events[]"| behavior_behavior_events
  doc_behavior --o|"behavior.flows[]"| behavior_behavior_flows
  doc_behavior --o|"behavior.machines[]"| behavior_behavior_machines
  doc_behavior --o|"behavior.relationships[]"| behavior_behavior_relationships
  doc_catalog --o|"catalog.actors[]"| catalog_catalog_actors
  doc_catalog --o|"catalog.attackVectors[]"| catalog_catalog_attackVectors
  doc_catalog --o|"catalog.conditions[]"| catalog_catalog_conditions
  doc_catalog --o|"catalog.dataTerms[]"| catalog_catalog_dataTerms
  doc_catalog --o|"catalog.events[]"| catalog_catalog_events
  doc_catalog --o|"catalog.features[]"| catalog_catalog_features
  doc_catalog --o|"catalog.functionalGroups[]"| catalog_catalog_functionalGroups
  doc_catalog --o|"catalog.functionalUnits[]"| catalog_catalog_functionalUnits
  doc_catalog --o|"catalog.modes[]"| catalog_catalog_modes
  doc_catalog --o|"catalog.referencedElements[]"| catalog_catalog_referencedElements
  doc_catalog --o|"catalog.states[]"| catalog_catalog_states
  doc_catalog --o|"catalog.systems[]"| catalog_catalog_systems
  doc_compliance --o|"compliance.mappings[]"| compliance_compliance_mappings
  doc_compliance --o|"compliance.profiles[]"| compliance_compliance_profiles
  doc_decisions --o|"decisions[]"| decisions_decisions
  file_engmod_work_yml --o|"replacements[]"| engmod_work_yml_replacements
  file_engmod_yml --o|"codeCoverage.exempt[]"| engmod_yml_codeCoverage_exempt
  file_engmod_yml --o|"dependencies[]"| engmod_yml_dependencies
  file_engmod_yml --o|"health"| engmod_yml_health
  file_engmod_yml --o|"lifecycle"| engmod_yml_lifecycle
  file_engmod_yml --o|"module"| engmod_yml_module
  file_engmod_yml --o|"publications[]"| engmod_yml_publications
  doc_method --o|"method.bindings[]"| method_method_bindings
  doc_process --o|"process.applicability[]"| process_process_applicability
  doc_process --o|"process.artifactTypes[]"| process_process_artifactTypes
  doc_process --o|"process.flows[]"| process_process_flows
  doc_process --o|"process.phases[]"| process_process_phases
  doc_process --o|"process.roles[]"| process_process_roles
  doc_process --o|"process.standards[]"| process_process_standards
  doc_process --o|"process.tools[]"| process_process_tools
  doc_reqLinks --o|"reqLinks[]"| reqLinks_reqLinks
  doc_requirements --o|"expected[]"| requirements_expected
  doc_requirements --o|"lintRun"| requirements_lintRun
  doc_requirements --o|"requirements[]"| requirements_requirements
  doc_views --o|"design.functionalGroups[]"| views_design_functionalGroups
  doc_views --o|"design.functionalUnits[]"| views_design_functionalUnits
  doc_views --o|"documents[]"| views_documents
  doc_views --o|"naf"| views_naf
  doc_views --o|"views[]"| views_views
  requirements_requirements -->|"kind"| kind_reaction
  requirements_requirements -->|"kind"| kind_invariant
  requirements_requirements -->|"kind"| kind_bounded_response
  requirements_requirements -->|"kind"| kind_liveness
  requirements_requirements -->|"kind"| kind_relational
  aviation_aviation_coverage --o|"dispositions[]"| aviation_aviation_coverage_dispositions
  behavior_behavior_flows --o|"steps[]"| behavior_behavior_flows_steps
  behavior_behavior_machines --o|"invariants[]"| behavior_behavior_machines_invariants
  behavior_behavior_machines --o|"states[]"| behavior_behavior_machines_states
  behavior_behavior_machines --o|"transitions[]"| behavior_behavior_machines_transitions
  behavior_behavior_machines --o|"variables[]"| behavior_behavior_machines_variables
  engmod_yml_health --o|"waivers[]"| engmod_yml_health_waivers
  method_method_bindings --o|"standards[]"| process_process_flows_steps_standards
  process_process_flows --o|"steps[]"| process_process_flows_steps
  process_process_flows_steps --o|"entry[], exit[]"| process_process_flows_steps_entry
  process_process_flows_steps --o|"standards[]"| process_process_flows_steps_standards
  process_process_standards --o|"clauses[]"| process_process_standards_clauses
  views_documents --o|"sections[]"| views_documents_sections
  views_naf --o|"concerns[]"| views_naf_concerns
  views_naf --o|"products[]"| views_naf_products
  views_naf --o|"stakeholders[]"| views_naf_stakeholders
  requirements_requirements -->|"appliesTo"| architecture_architecture_functionalUnits
  requirements_requirements -->|"sourceRefs"| architecture_architecture_referencedElements
  requirements_requirements -->|"realizes"| architecture_architecture_contract_provides
  requirements_requirements -->|"realizes"| architecture_architecture_contract_assumptions
  requirements_requirements -->|"deadline.clock"| behavior_behavior_machines_variables
  requirements_requirements -->|"until, after"| behavior_behavior_events
  requirements_requirements -->|"until, after"| catalog_catalog_events
  architecture_architecture_functionalUnits -->|"group"| architecture_architecture_functionalGroups
  architecture_architecture_interfaces -->|"owner"| architecture_architecture_functionalUnits
  architecture_architecture_interfaces -->|"owner"| architecture_architecture_referencedElements
  architecture_architecture_dataObjects -.->|"termRef (not checked)"| catalog_catalog_dataTerms
  architecture_architecture_hardwareItems -->|"hosts"| architecture_architecture_functionalUnits
  architecture_architecture_hardwareItems -->|"hosts"| architecture_architecture_deploymentTargets
  architecture_architecture_hardwareInterfaces -->|"from, to"| architecture_architecture_hardwareItems
  architecture_architecture_hardwareInterfaces -->|"softwareInterfaceRef"| architecture_architecture_interfaces
  architecture_architecture_semantics_relationships -->|"source, target, owner,<br/>itemRef"| architecture_architecture_semantics_elements
  architecture_architecture_semantics_relationships -->|"triggers"| behavior_behavior_events
  behavior_behavior_events -->|"requirements"| requirements_requirements
  behavior_behavior_flows -->|"sourceRef"| architecture_architecture_actors
  behavior_behavior_flows -->|"sourceRef, destinationRef"| architecture_architecture_functionalUnits
  behavior_behavior_flows -->|"dataRefs"| architecture_architecture_dataObjects
  behavior_behavior_flows -->|"threats"| assurance_assurance_threatScenarios
  behavior_behavior_flows -->|"entry, exits"| behavior_behavior_flows_steps
  behavior_behavior_flows_steps -->|"ref"| architecture_architecture_functionalUnits
  behavior_behavior_flows_steps -->|"ref"| behavior_behavior_events
  behavior_behavior_flows_steps -->|"interfaceRef"| architecture_architecture_interfaces
  behavior_behavior_flows_steps -->|"dataRefs"| architecture_architecture_dataObjects
  behavior_behavior_flows_steps -.->|"dataIn, dataOut (not<br/>checked)"| architecture_architecture_dataObjects
  behavior_behavior_flows_steps -->|"trustBoundaryRef"| assurance_assurance_trustBoundaries
  behavior_behavior_relationships -->|"from"| architecture_architecture_functionalUnits
  behavior_behavior_relationships -->|"from"| architecture_architecture_actors
  behavior_behavior_relationships -->|"from"| assurance_assurance_attackVectors
  behavior_behavior_relationships -->|"from"| behavior_behavior_machines_states
  behavior_behavior_relationships -->|"to"| architecture_architecture_interfaces
  behavior_behavior_relationships -->|"to"| architecture_architecture_dataObjects
  behavior_behavior_relationships -->|"to"| assurance_assurance_controls
  behavior_behavior_relationships -->|"to"| assurance_assurance_trustBoundaries
  behavior_behavior_machines -->|"owner"| architecture_architecture_functionalUnits
  behavior_behavior_machines -->|"initial"| behavior_behavior_machines_states
  behavior_behavior_machines_transitions -->|"from, to"| behavior_behavior_machines_states
  behavior_behavior_machines_transitions -->|"on"| behavior_behavior_events
  behavior_behavior_machines_transitions -->|"guard, effect"| behavior_behavior_machines_variables
  behavior_behavior_machines_invariants -->|"expr"| behavior_behavior_machines_variables
  behavior_behavior_machines_states -->|"requirements"| requirements_requirements
  behavior_behavior_machines_transitions -->|"requirements"| requirements_requirements
  behavior_behavior_machines_invariants -->|"requirements"| requirements_requirements
  assurance_assurance_threatScenarios -->|"attackVectorRef"| assurance_assurance_attackVectors
  assurance_assurance_threatScenarios -.->|"entryPoint (not checked)"| architecture_architecture_interfaces
  assurance_assurance_threatScenarios -->|"appliesTo"| architecture_architecture_functionalUnits
  assurance_assurance_threatScenarios -->|"flowRefs"| behavior_behavior_flows
  assurance_assurance_threatScenarios -->|"riskRef"| assurance_assurance_risks
  assurance_assurance_threatScenarios -->|"relatedControls"| assurance_assurance_controls
  assurance_assurance_threatScenarios -->|"assumptionRefs"| assurance_assurance_threatAssumptions
  assurance_assurance_threatScenarios -->|"outOfScopeRefs"| assurance_assurance_threatOutOfScope
  assurance_assurance_threatScenarios -->|"mitigationRefs"| assurance_assurance_threatMitigations
  assurance_assurance_threatScenarios -->|"verificationRefs"| assurance_assurance_controlVerifications
  assurance_assurance_threatScenarios -->|"owner"| architecture_architecture_actors
  assurance_assurance_threatScenarios -->|"acceptedBy.decisionRef"| decisions_decisions
  assurance_assurance_threatAssumptions -->|"owner"| architecture_architecture_actors
  assurance_assurance_threatOutOfScope -->|"owner"| architecture_architecture_actors
  assurance_assurance_threatMitigations -->|"threatScenarioRef"| assurance_assurance_threatScenarios
  assurance_assurance_threatMitigations -->|"controlRef"| assurance_assurance_controls
  assurance_assurance_threatMitigations -->|"verificationRefs"| assurance_assurance_controlVerifications
  assurance_assurance_threatMitigations -->|"owner"| architecture_architecture_actors
  assurance_assurance_controlVerifications -->|"controlRef"| assurance_assurance_controls
  assurance_assurance_controlVerifications -->|"threatScenarioRefs"| assurance_assurance_threatScenarios
  assurance_assurance_controlVerifications -->|"riskRefs"| assurance_assurance_risks
  assurance_assurance_controlVerifications -->|"verificationRefs"| requirements_requirements
  assurance_assurance_controlVerifications -->|"verificationRefs"| derived_test
  assurance_assurance_controlVerifications -->|"owner"| architecture_architecture_actors
  assurance_assurance_risks -->|"relatedControls"| assurance_assurance_controls
  assurance_assurance_risks -->|"attackVectors"| assurance_assurance_attackVectors
  assurance_assurance_risks -->|"threatScenarios"| assurance_assurance_threatScenarios
  assurance_assurance_risks -->|"dependencies"| engmod_yml_dependencies
  assurance_assurance_risks -->|"owner"| architecture_architecture_actors
  assurance_assurance_risks -->|"acceptedBy.decisionRef"| decisions_decisions
  assurance_assurance_poamItems -->|"riskRef"| assurance_assurance_risks
  assurance_assurance_poamItems -->|"responsibleRole"| architecture_architecture_actors
  assurance_assurance_trustBoundaries -->|"members"| architecture_architecture_functionalUnits
  compliance_compliance_mappings -->|"profileRef"| compliance_compliance_profiles
  compliance_compliance_mappings -->|"modelControlRef"| assurance_assurance_controls
  compliance_compliance_mappings -->|"responsibleRoles"| architecture_architecture_actors
  engmod_yml_lifecycle -->|"tierDecision"| decisions_decisions
  engmod_yml_health -->|"policyDecision,<br/>baseline.decision"| decisions_decisions
  engmod_yml_health_waivers -->|"decision"| decisions_decisions
  engmod_yml_codeCoverage_exempt -->|"decision"| decisions_decisions
  process_process_flows -->|"owner"| process_process_roles
  process_process_flows -->|"phases"| process_process_phases
  process_process_flows_steps -->|"performer.role,<br/>performer.acceptedBy,<br/>accountable, rapid.R,<br/>rapid.A, rapid.P, rapid.I,<br/>rapid.D"| process_process_roles
  process_process_flows_steps -->|"inputs, outputs"| process_process_artifactTypes
  process_process_flows_steps -->|"target"| process_process_flows
  process_process_flows_steps_entry -->|"check.role"| process_process_roles
  process_process_flows_steps_entry -->|"evidence,<br/>process:process.flows.steps.<br/>exit.evidence"| process_process_artifactTypes
  process_process_flows_steps_standards -->|"clause"| process_process_standards_clauses
  process_process_flows_steps_standards -->|"evidence"| process_process_artifactTypes
  process_process_flows_steps_standards -->|"confirmed.by"| process_process_roles
  process_process_applicability -->|"standard"| process_process_standards
  process_process_applicability -->|"notApplicable.owner,<br/>external.owner"| process_process_roles
  process_process_applicability -->|"external.flow"| process_process_flows
  process_process_applicability -->|"notApplicable.clauses,<br/>external.clauses"| process_process_standards_clauses
  process_process_artifactTypes -->|"owner, openIn.tool"| process_process_tools
  method_method_bindings -->|"step"| process_process_flows_steps
  method_method_bindings -->|"guidance.tool"| process_process_tools
  method_method_bindings -->|"guidance.type"| process_process_artifactTypes
  architecture_architecture_composition_subsystems -->|"dependency (alias::ID)"| engmod_yml_dependencies
  architecture_architecture_composition_subsystems -->|"publication (alias::ID)"| engmod_yml_publications
  architecture_architecture_composition_satisfactions -->|"need (alias::ID)"| architecture_architecture_contract_requires
  architecture_architecture_composition_satisfactions -->|"by (alias::ID)"| architecture_architecture_contract_provides
  architecture_architecture_composition_satisfactions -->|"by (alias::ID)"| architecture_architecture_hardwareItems
  engmod_yml_dependencies -->|"publications (alias::ID)"| engmod_yml_publications
  engmod_work_yml_replacements -->|"module (alias::ID)"| engmod_yml_dependencies
  requirements_lintRun -.->|"catalogRef (not checked)"| doc_catalog
  engmod_yml_publications -->|"requirements (alias::ID)"| requirements_requirements
  engmod_yml_publications -->|"views (alias::ID)"| views_views
  engmod_yml_publications -->|"process (alias::ID)"| process_process_flows
  engmod_yml_publications -->|"method (alias::ID)"| method_method_bindings
  reqLinks_reqLinks -->|"parent, evidence"| requirements_requirements
  reqLinks_reqLinks -->|"child"| architecture_architecture_contract_provides
  reqLinks_reqLinks -->|"child"| architecture_architecture_contract_assumptions
  reqLinks_reqLinks -->|"evidence"| assurance_assurance_controls
  reqLinks_reqLinks -->|"evidence"| assurance_assurance_controlVerifications
  reqLinks_reqLinks -->|"evidence"| derived_test
  reqLinks_reqLinks -->|"reviewedBy"| architecture_architecture_actors
  views_views -->|"roots"| architecture_architecture_functionalUnits
  views_naf_stakeholders -->|"actorRef"| architecture_architecture_actors
  views_naf_concerns -->|"stakeholderRefs"| views_naf_stakeholders
  views_naf_products -->|"viewRef"| views_views
  views_naf_products -->|"concernRefs"| views_naf_concerns
  views_design_functionalGroups -->|"id"| architecture_architecture_functionalGroups
  views_design_functionalUnits -->|"id"| architecture_architecture_functionalUnits
  views_design_functionalUnits -.->|"group (not checked)"| architecture_architecture_functionalGroups
  views_documents -->|"stakeholderRefs"| architecture_architecture_actors
  views_documents -->|"referenceRefs"| architecture_architecture_referencedElements
  aviation_aviation_requirementAssurance -->|"requirementId, parentRefs"| requirements_requirements
  aviation_aviation_requirementAssurance -->|"architectureRefs"| architecture_architecture_functionalUnits
  aviation_aviation_requirementAssurance -.->|"codeRefs (not checked)"| derived_source_file
  aviation_aviation_requirementAssurance -->|"baseline"| aviation_aviation_baselines
  aviation_aviation_verificationCases -->|"requirementRefs"| requirements_requirements
  aviation_aviation_verificationCases -->|"procedureRef"| aviation_aviation_procedures
  aviation_aviation_procedures -->|"caseRefs"| aviation_aviation_verificationCases
  aviation_aviation_procedures -->|"baseline"| aviation_aviation_baselines
  aviation_aviation_executions -->|"procedureRef"| aviation_aviation_procedures
  aviation_aviation_executions -->|"caseRefs"| aviation_aviation_verificationCases
  aviation_aviation_executions -->|"baseline"| aviation_aviation_baselines
  aviation_aviation_executions -->|"build"| aviation_aviation_builds
  aviation_aviation_executions -->|"approvalRefs"| aviation_aviation_approvals
  aviation_aviation_builds -->|"baseline"| aviation_aviation_baselines
  aviation_aviation_builds -.->|"target (not checked)"| architecture_architecture_hardwareItems
  aviation_aviation_executions -.->|"target (not checked)"| architecture_architecture_hardwareItems
  aviation_aviation_procedures -.->|"target (not checked)"| architecture_architecture_hardwareItems
  aviation_aviation_executions -->|"evidence"| aviation_aviation_lifecycleData
  aviation_aviation_coverage -->|"evidence"| aviation_aviation_lifecycleData
  aviation_aviation_reviews -->|"evidence"| aviation_aviation_lifecycleData
  aviation_aviation_approvals -->|"evidence"| aviation_aviation_lifecycleData
  aviation_aviation_independence -->|"evidence"| aviation_aviation_lifecycleData
  aviation_aviation_problemReports -->|"evidence"| aviation_aviation_lifecycleData
  aviation_aviation_sqaAudits -->|"evidence"| aviation_aviation_lifecycleData
  aviation_aviation_tools -->|"assessment.evidence"| aviation_aviation_lifecycleData
  aviation_aviation_requirementAssurance -->|"safetyFeedbackEvidence"| aviation_aviation_lifecycleData
  aviation_aviation_coverage -->|"baseline"| aviation_aviation_baselines
  aviation_aviation_coverage -->|"build"| aviation_aviation_builds
  aviation_aviation_coverage -->|"toolRefs"| aviation_aviation_tools
  aviation_aviation_tools -->|"baseline"| aviation_aviation_baselines
  aviation_aviation_lifecycleData -->|"baseline"| aviation_aviation_baselines
  aviation_aviation_lifecycleData -->|"approvals"| aviation_aviation_approvals
  aviation_aviation_lifecycleData -->|"objectiveRefs"| aviation_aviation_objectives
  aviation_aviation_objectives -->|"evidenceRefs"| aviation_aviation_lifecycleData
  aviation_aviation_independence -->|"approvalRef"| aviation_aviation_approvals
  derived_source_file -->|"ENGMODEL-OWNER-UNIT"| architecture_architecture_functionalUnits
  derived_source_file -->|"TRLC-LINKS (implements)"| requirements_requirements
  derived_source_file -->|"declares"| derived_declaration
  derived_declaration -->|"TRLC-LINKS (implements)"| requirements_requirements
  derived_test -->|"TRLC-LINKS (verifies)"| requirements_requirements
  derived_kani_harness -->|"TRLC-LINKS (proves)"| requirements_requirements
  derived_test_results -->|"pass or fail of"| derived_test
  derived_kani_results -->|"verdict of"| derived_kani_harness
  derived_trace_matrix -->|"one row per"| requirements_requirements
  derived_trace_matrix -->|"reads"| derived_test_results
  derived_trace_matrix -->|"reads"| derived_kani_results
  derived_trace_matrix -->|"reads"| derived_formal_evidence
  derived_health_report -->|"scores"| derived_source_file
  derived_quint_module -->|"generated from"| behavior_behavior_machines
  derived_quint_module -->|"checks (invariant val)"| behavior_behavior_machines_invariants
  derived_quint_results -->|"verdicts of (qnt sha256)"| derived_quint_module
  derived_formal_evidence -->|"pass or fail per requirement"| requirements_requirements
  derived_formal_evidence -->|"qntFile, qntSha256"| derived_quint_module
  derived_lock -->|"pins"| engmod_yml_dependencies
  kind_reaction -->|"modeled by a transition that<br/>lists it"| behavior_behavior_machines_transitions
  kind_invariant -->|"modeled by an invariant that<br/>lists it"| behavior_behavior_machines_invariants
  kind_bounded_response -->|"deadline.clock counts on"| behavior_behavior_machines_variables
  kind_bounded_response -->|"deadline check"| derived_quint_module
  kind_liveness -->|"temporal check, verify mode"| derived_quint_module
  kind_relational -->|"evidence, no machine"| derived_test
  catalog_catalog_functionalGroups -.-|"same ID"| architecture_architecture_functionalGroups
  catalog_catalog_functionalUnits -.-|"same ID"| architecture_architecture_functionalUnits
  catalog_catalog_referencedElements -.-|"same ID"| architecture_architecture_referencedElements
  catalog_catalog_actors -.-|"same ID"| architecture_architecture_actors
  catalog_catalog_attackVectors -.-|"same ID"| assurance_assurance_attackVectors
  catalog_catalog_events -.-|"same ID"| behavior_behavior_events
  catalog_catalog_states -.-|"same ID"| behavior_behavior_machines_states
  classDef derived fill:#e3eefb,stroke:#3d6fb0,color:#111111
  class derived_source_file,derived_declaration,derived_test,derived_kani_harness,derived_test_results,derived_kani_results,derived_trace_matrix,derived_health_report,derived_quint_module,derived_quint_results,derived_formal_evidence,derived_lock,kind_reaction,kind_invariant,kind_bounded_response,kind_liveness,kind_relational derived
```
<!-- END GENERATED: data-model overview -->

### Vocabulary

The catalog is the vocabulary that requirement sentences use. Each of its twelve groups is
its own kind. The EARS lint matches the words of a clause against the groups in this order:

| Clause | Matched first against |
|---|---|
| `When …`, `If …` | events, then conditions, states, modes, actors, features, data terms |
| `While …` | states, then conditions, modes, data terms, actors, events, features |
| `Where …` | features, then modes, conditions, data terms |
| the system before `shall` | systems, functional groups, functional units |

A term is not required for every unit, event or state. When a term and an authored record
share an ID, they are one element. In strict mode the lint warns about a term that nothing
uses.

<!-- BEGIN GENERATED: data-model vocabulary/terms -->
```mermaid
flowchart LR
  catalog_catalog_actors["<b>Actor term</b><br/>actors[] · ACT-…"]
  catalog_catalog_attackVectors["<b>Attack vector term</b><br/>attackVectors[] · AV-…"]
  catalog_catalog_conditions["<b>Condition term</b><br/>conditions[] · COND-…"]
  catalog_catalog_dataTerms["<b>Data term</b><br/>dataTerms[] · DATA-…"]
  catalog_catalog_events["<b>Event term</b><br/>events[] · EVT-…"]
  catalog_catalog_features["<b>Feature term</b><br/>features[] · FEAT-…"]
  catalog_catalog_functionalGroups["<b>Functional group term</b><br/>functionalGroups[] · FG-…"]
  catalog_catalog_functionalUnits["<b>Functional unit term</b><br/>functionalUnits[] · FU-…"]
  catalog_catalog_modes["<b>Mode term</b><br/>modes[] · MODE-…"]
  catalog_catalog_referencedElements["<b>Referenced element term</b><br/>referencedElements[] · REF-…"]
  catalog_catalog_states["<b>State term</b><br/>states[] · STATE-…"]
  catalog_catalog_systems["<b>System term</b><br/>systems[] · SYS-…"]
  doc_catalog["<b>Catalog document</b><br/>catalog<br/><i>Composition across<br/>repositories</i>"]
  requirements_requirements["<b>Requirement</b><br/>requirements[] · REQ-…<br/><i>Needs and requirements</i>"]
  ANY_TERM[["Any catalog term"]]
  architecture_architecture_dataObjects["<b>Data object</b><br/>dataObjects[] · DO-…<br/><i>Architecture</i>"]
  architecture_architecture_functionalGroups["<b>Functional group</b><br/>functionalGroups[] · FG-…<br/><i>Architecture</i>"]
  architecture_architecture_functionalUnits["<b>Functional unit</b><br/>functionalUnits[] · FU-…<br/><i>Architecture</i>"]
  architecture_architecture_referencedElements["<b>Referenced element</b><br/>referencedElements[] · REF-…<br/><i>Architecture</i>"]
  architecture_architecture_actors["<b>Actor</b><br/>actors[] · ACT-…<br/><i>Architecture</i>"]
  assurance_assurance_attackVectors["<b>Attack vector</b><br/>attackVectors[] · AV-…<br/><i>Assurance and security</i>"]
  behavior_behavior_events["<b>Event</b><br/>events[] · EVT-…<br/><i>Behavior and formal<br/>verification</i>"]
  behavior_behavior_machines_states["<b>State</b><br/>states[] · STATE-…<br/><i>Behavior and formal<br/>verification</i>"]
  doc_catalog --o|"catalog.actors[]"| catalog_catalog_actors
  doc_catalog --o|"catalog.attackVectors[]"| catalog_catalog_attackVectors
  doc_catalog --o|"catalog.conditions[]"| catalog_catalog_conditions
  doc_catalog --o|"catalog.dataTerms[]"| catalog_catalog_dataTerms
  doc_catalog --o|"catalog.events[]"| catalog_catalog_events
  doc_catalog --o|"catalog.features[]"| catalog_catalog_features
  doc_catalog --o|"catalog.functionalGroups[]"| catalog_catalog_functionalGroups
  doc_catalog --o|"catalog.functionalUnits[]"| catalog_catalog_functionalUnits
  doc_catalog --o|"catalog.modes[]"| catalog_catalog_modes
  doc_catalog --o|"catalog.referencedElements[]"| catalog_catalog_referencedElements
  doc_catalog --o|"catalog.states[]"| catalog_catalog_states
  doc_catalog --o|"catalog.systems[]"| catalog_catalog_systems
  requirements_requirements -->|"forEach, deadline.unit"| ANY_TERM
  requirements_requirements -->|"until, after"| catalog_catalog_events
  architecture_architecture_dataObjects -.->|"termRef (not checked)"| catalog_catalog_dataTerms
  requirements_requirements -->|"text names terms (EARS lint)"| ANY_TERM
  catalog_catalog_functionalGroups -.-|"same ID"| architecture_architecture_functionalGroups
  catalog_catalog_functionalUnits -.-|"same ID"| architecture_architecture_functionalUnits
  catalog_catalog_referencedElements -.-|"same ID"| architecture_architecture_referencedElements
  catalog_catalog_actors -.-|"same ID"| architecture_architecture_actors
  catalog_catalog_attackVectors -.-|"same ID"| assurance_assurance_attackVectors
  catalog_catalog_events -.-|"same ID"| behavior_behavior_events
  catalog_catalog_states -.-|"same ID"| behavior_behavior_machines_states
  classDef any fill:#ffffff,stroke:#888888,color:#444444
  class ANY_TERM any
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class doc_catalog,requirements_requirements,architecture_architecture_dataObjects,architecture_architecture_functionalGroups,architecture_architecture_functionalUnits,architecture_architecture_referencedElements,architecture_architecture_actors,assurance_assurance_attackVectors,behavior_behavior_events,behavior_behavior_machines_states other
```
<!-- END GENERATED: data-model vocabulary/terms -->

### Strategy (planned)

Vision, mission, goals, objectives and initiatives are not in the schema yet. When they are
added, the generator draws them here.

```mermaid
flowchart LR
  subgraph PLANNED["Strategy (planned, not in the schema yet)"]
    V["Vision<br/>(planned)"]:::planned
    MI["Mission<br/>(planned)"]:::planned
    G["Goal<br/>(planned)"]:::planned
    O["Objective<br/>(planned)"]:::planned
    I["Initiative<br/>(planned)"]:::planned
  end
  classDef planned stroke-dasharray: 5 5
```

<!-- BEGIN GENERATED: data-model strategy/strategy -->
<!-- END GENERATED: data-model strategy/strategy -->

### Needs and requirements

A requirement is one sentence in the EARS style ("When X, the system shall Y"). Its `kind`
says how the requirement is modeled and checked (see
[the formal checks](#requirement-kinds-and-formal-checks)). The architecture's contract (what
it provides, what it requires, its assumptions of use) is what requirements realize. It is also
what other repositories link to.

<!-- BEGIN GENERATED: data-model requirements/requirements -->
```mermaid
flowchart LR
  architecture_architecture_contract_assumptions["<b>Assumption of use</b><br/>assumptions[] · AOU-…<br/>(required)"]
  architecture_architecture_contract_provides["<b>Provided item (capability)</b><br/>provides[] · CAP-…"]
  architecture_architecture_contract_requires["<b>Required item</b><br/>requires[] · NEED-…"]
  requirements_expected["<b>Expected requirement</b><br/>expected[]"]
  requirements_lintRun["<b>Lint run</b><br/>lintRun"]
  requirements_requirements["<b>Requirement</b><br/>requirements[] · REQ-…"]
  doc_architecture["<b>Architecture document</b><br/>architecture<br/><i>Composition across<br/>repositories</i>"]
  doc_requirements["<b>Requirements document</b><br/>requirements<br/><i>Composition across<br/>repositories</i>"]
  architecture_architecture_functionalUnits["<b>Functional unit</b><br/>functionalUnits[] · FU-…<br/><i>Architecture</i>"]
  ANY_ELEMENT[["Any model element"]]
  architecture_architecture_referencedElements["<b>Referenced element</b><br/>referencedElements[] · REF-…<br/><i>Architecture</i>"]
  ANY_TERM[["Any catalog term"]]
  behavior_behavior_machines_variables["<b>Machine variable</b><br/>variables[]<br/><i>Behavior and formal<br/>verification</i>"]
  behavior_behavior_events["<b>Event</b><br/>events[] · EVT-…<br/><i>Behavior and formal<br/>verification</i>"]
  catalog_catalog_events["<b>Event term</b><br/>events[] · EVT-…<br/><i>Vocabulary</i>"]
  doc_architecture --o|"architecture.contract.<br/>assumptions[]"| architecture_architecture_contract_assumptions
  doc_architecture --o|"architecture.contract.<br/>provides[]"| architecture_architecture_contract_provides
  doc_architecture --o|"architecture.contract.<br/>requires[]"| architecture_architecture_contract_requires
  doc_requirements --o|"expected[]"| requirements_expected
  doc_requirements --o|"lintRun"| requirements_lintRun
  doc_requirements --o|"requirements[]"| requirements_requirements
  requirements_requirements -->|"appliesTo"| architecture_architecture_functionalUnits
  requirements_requirements -->|"appliesTo, sourceRefs"| ANY_ELEMENT
  requirements_requirements -->|"sourceRefs"| architecture_architecture_referencedElements
  requirements_requirements -->|"realizes"| architecture_architecture_contract_provides
  requirements_requirements -->|"realizes"| architecture_architecture_contract_assumptions
  requirements_requirements -->|"forEach, deadline.unit"| ANY_TERM
  requirements_requirements -->|"deadline.clock"| behavior_behavior_machines_variables
  requirements_requirements -->|"until, after"| behavior_behavior_events
  requirements_requirements -->|"until, after"| catalog_catalog_events
  requirements_requirements -->|"text names terms (EARS lint)"| ANY_TERM
  classDef any fill:#ffffff,stroke:#888888,color:#444444
  class ANY_ELEMENT,ANY_TERM any
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class doc_architecture,doc_requirements,architecture_architecture_functionalUnits,architecture_architecture_referencedElements,behavior_behavior_machines_variables,behavior_behavior_events,catalog_catalog_events other
```
<!-- END GENERATED: data-model requirements/requirements -->

### Architecture

The parts of the system, their interfaces and data, where they run, and optional SysML v2
semantic content.

#### Structure, interfaces and data

<!-- BEGIN GENERATED: data-model architecture/structure -->
```mermaid
flowchart LR
  architecture_architecture_actors["<b>Actor</b><br/>actors[] · ACT-…"]
  architecture_architecture_dataObjects["<b>Data object</b><br/>dataObjects[] · DO-…"]
  architecture_architecture_functionalGroups["<b>Functional group</b><br/>functionalGroups[] · FG-…"]
  architecture_architecture_functionalUnits["<b>Functional unit</b><br/>functionalUnits[] · FU-…"]
  architecture_architecture_interfaces["<b>Interface</b><br/>interfaces[] · IF-…"]
  architecture_architecture_referencedElements["<b>Referenced element</b><br/>referencedElements[] · REF-…"]
  doc_architecture["<b>Architecture document</b><br/>architecture<br/><i>Composition across<br/>repositories</i>"]
  catalog_catalog_dataTerms["<b>Data term</b><br/>dataTerms[] · DATA-…<br/><i>Vocabulary</i>"]
  doc_architecture --o|"architecture.actors[]"| architecture_architecture_actors
  doc_architecture --o|"architecture.dataObjects[]"| architecture_architecture_dataObjects
  doc_architecture --o|"architecture.<br/>functionalGroups[]"| architecture_architecture_functionalGroups
  doc_architecture --o|"architecture.<br/>functionalUnits[]"| architecture_architecture_functionalUnits
  doc_architecture --o|"architecture.interfaces[]"| architecture_architecture_interfaces
  doc_architecture --o|"architecture.<br/>referencedElements[]"| architecture_architecture_referencedElements
  architecture_architecture_functionalUnits -->|"group"| architecture_architecture_functionalGroups
  architecture_architecture_interfaces -->|"owner"| architecture_architecture_functionalUnits
  architecture_architecture_interfaces -->|"owner"| architecture_architecture_referencedElements
  architecture_architecture_dataObjects -.->|"termRef (not checked)"| catalog_catalog_dataTerms
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class doc_architecture,catalog_catalog_dataTerms other
```
<!-- END GENERATED: data-model architecture/structure -->

#### Deployment and hardware

<!-- BEGIN GENERATED: data-model architecture/deployment -->
```mermaid
flowchart LR
  architecture_architecture_deploymentTargets["<b>Deployment target</b><br/>deploymentTargets[] · DEP-…"]
  architecture_architecture_hardwareInterfaces["<b>Hardware interface</b><br/>hardwareInterfaces[] ·<br/>HWIF-…"]
  architecture_architecture_hardwareItems["<b>Hardware item</b><br/>hardwareItems[] · HW-…"]
  doc_architecture["<b>Architecture document</b><br/>architecture<br/><i>Composition across<br/>repositories</i>"]
  architecture_architecture_functionalUnits["<b>Functional unit</b><br/>functionalUnits[] · FU-…"]
  ANY_ELEMENT[["Any model element"]]
  architecture_architecture_interfaces["<b>Interface</b><br/>interfaces[] · IF-…"]
  doc_architecture --o|"architecture.<br/>deploymentTargets[]"| architecture_architecture_deploymentTargets
  doc_architecture --o|"architecture.<br/>hardwareInterfaces[]"| architecture_architecture_hardwareInterfaces
  doc_architecture --o|"architecture.hardwareItems[]"| architecture_architecture_hardwareItems
  architecture_architecture_hardwareItems -->|"hosts"| architecture_architecture_functionalUnits
  architecture_architecture_hardwareItems -->|"hosts"| architecture_architecture_deploymentTargets
  architecture_architecture_hardwareItems -->|"hosts"| ANY_ELEMENT
  architecture_architecture_hardwareInterfaces -->|"from, to"| architecture_architecture_hardwareItems
  architecture_architecture_hardwareInterfaces -->|"softwareInterfaceRef"| architecture_architecture_interfaces
  classDef any fill:#ffffff,stroke:#888888,color:#444444
  class ANY_ELEMENT any
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class doc_architecture,architecture_architecture_functionalUnits,architecture_architecture_interfaces other
```
<!-- END GENERATED: data-model architecture/deployment -->

#### SysML v2 semantic content

<!-- BEGIN GENERATED: data-model architecture/semantics -->
```mermaid
flowchart LR
  architecture_architecture_semantics_elements["<b>Semantic element</b><br/>elements[]"]
  architecture_architecture_semantics_imports["<b>Semantic import</b><br/>imports[]"]
  architecture_architecture_semantics_relationships["<b>Semantic relationship</b><br/>relationships[]"]
  doc_architecture["<b>Architecture document</b><br/>architecture<br/><i>Composition across<br/>repositories</i>"]
  ANY_ELEMENT[["Any model element"]]
  behavior_behavior_events["<b>Event</b><br/>events[] · EVT-…<br/><i>Behavior and formal<br/>verification</i>"]
  doc_architecture --o|"architecture.semantics.<br/>elements[]"| architecture_architecture_semantics_elements
  doc_architecture --o|"architecture.semantics.<br/>imports[]"| architecture_architecture_semantics_imports
  doc_architecture --o|"architecture.semantics.<br/>relationships[]"| architecture_architecture_semantics_relationships
  architecture_architecture_semantics_elements -->|"owner, references"| architecture_architecture_semantics_elements
  architecture_architecture_semantics_elements -->|"owner, references"| ANY_ELEMENT
  architecture_architecture_semantics_elements -.->|"typeRef, specializes,<br/>subsets, redefines (not<br/>checked)"| architecture_architecture_semantics_elements
  architecture_architecture_semantics_elements -.->|"typeRef, specializes,<br/>subsets, redefines (not<br/>checked)"| ANY_ELEMENT
  architecture_architecture_semantics_relationships -->|"source, target, owner,<br/>itemRef"| architecture_architecture_semantics_elements
  architecture_architecture_semantics_relationships -->|"source, target, owner,<br/>itemRef"| ANY_ELEMENT
  architecture_architecture_semantics_relationships -->|"triggers"| behavior_behavior_events
  classDef any fill:#ffffff,stroke:#888888,color:#444444
  class ANY_ELEMENT any
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class doc_architecture,behavior_behavior_events other
```
<!-- END GENERATED: data-model architecture/semantics -->

### Behavior and formal verification

How the system behaves and how that is checked. There are events, flows of steps, typed
relationships between elements, and state machines. A state machine has variables, states,
transitions and invariants. Requirements tie into machines through their `kind` and through
`forEach`, `deadline.clock`, `until` and `after`. engquint turns each machine into a Quint
module, checks it, and records the result per requirement as evidence.

#### Events, flows and steps

<!-- BEGIN GENERATED: data-model behavior/flows -->
```mermaid
flowchart LR
  behavior_behavior_events["<b>Event</b><br/>events[] · EVT-…"]
  behavior_behavior_flows["<b>Flow</b><br/>flows[] · FLOW-…"]
  behavior_behavior_flows_steps["<b>Flow step</b><br/>steps[]"]
  doc_behavior["<b>Behavior document</b><br/>behavior<br/><i>Composition across<br/>repositories</i>"]
  requirements_requirements["<b>Requirement</b><br/>requirements[] · REQ-…<br/><i>Needs and requirements</i>"]
  architecture_architecture_actors["<b>Actor</b><br/>actors[] · ACT-…<br/><i>Architecture</i>"]
  architecture_architecture_functionalUnits["<b>Functional unit</b><br/>functionalUnits[] · FU-…<br/><i>Architecture</i>"]
  ANY_ELEMENT[["Any model element"]]
  architecture_architecture_dataObjects["<b>Data object</b><br/>dataObjects[] · DO-…<br/><i>Architecture</i>"]
  assurance_assurance_threatScenarios["<b>Threat scenario</b><br/>threatScenarios[] · TS-…<br/><i>Assurance and security</i>"]
  architecture_architecture_interfaces["<b>Interface</b><br/>interfaces[] · IF-…<br/><i>Architecture</i>"]
  assurance_assurance_trustBoundaries["<b>Trust boundary</b><br/>trustBoundaries[] · TB-…<br/><i>Assurance and security</i>"]
  doc_behavior --o|"behavior.events[]"| behavior_behavior_events
  doc_behavior --o|"behavior.flows[]"| behavior_behavior_flows
  behavior_behavior_flows --o|"steps[]"| behavior_behavior_flows_steps
  behavior_behavior_events -->|"requirements"| requirements_requirements
  behavior_behavior_flows -->|"sourceRef"| architecture_architecture_actors
  behavior_behavior_flows -->|"sourceRef, destinationRef"| architecture_architecture_functionalUnits
  behavior_behavior_flows -->|"sourceRef, destinationRef"| ANY_ELEMENT
  behavior_behavior_flows -->|"dataRefs"| architecture_architecture_dataObjects
  behavior_behavior_flows -->|"threats"| assurance_assurance_threatScenarios
  behavior_behavior_flows -->|"entry, exits"| behavior_behavior_flows_steps
  behavior_behavior_flows_steps -->|"ref"| architecture_architecture_functionalUnits
  behavior_behavior_flows_steps -->|"ref"| behavior_behavior_events
  behavior_behavior_flows_steps -->|"ref, sourceRef,<br/>destinationRef"| ANY_ELEMENT
  behavior_behavior_flows_steps -->|"interfaceRef"| architecture_architecture_interfaces
  behavior_behavior_flows_steps -->|"dataRefs"| architecture_architecture_dataObjects
  behavior_behavior_flows_steps -.->|"dataIn, dataOut (not<br/>checked)"| architecture_architecture_dataObjects
  behavior_behavior_flows_steps -->|"trustBoundaryRef"| assurance_assurance_trustBoundaries
  behavior_behavior_flows_steps -->|"next, onError"| behavior_behavior_flows_steps
  classDef any fill:#ffffff,stroke:#888888,color:#444444
  class ANY_ELEMENT any
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class doc_behavior,requirements_requirements,architecture_architecture_actors,architecture_architecture_functionalUnits,architecture_architecture_dataObjects,assurance_assurance_threatScenarios,architecture_architecture_interfaces,assurance_assurance_trustBoundaries other
```
<!-- END GENERATED: data-model behavior/flows -->

#### Typed relationships

<!-- BEGIN GENERATED: data-model behavior/relationships -->
```mermaid
flowchart LR
  behavior_behavior_relationships["<b>Typed relationship</b><br/>relationships[]<br/>type: contains, calls,<br/>publishes, subscribes,<br/>reads, writes, streams,<br/>allocated_to, deployed_to,<br/>satisfies, verified_by,<br/>depends_on, interacts_with,<br/>targets, implements,<br/>guarded_by, mitigated_by,<br/>bounded_by"]
  doc_behavior["<b>Behavior document</b><br/>behavior<br/><i>Composition across<br/>repositories</i>"]
  architecture_architecture_functionalUnits["<b>Functional unit</b><br/>functionalUnits[] · FU-…<br/><i>Architecture</i>"]
  architecture_architecture_actors["<b>Actor</b><br/>actors[] · ACT-…<br/><i>Architecture</i>"]
  assurance_assurance_attackVectors["<b>Attack vector</b><br/>attackVectors[] · AV-…<br/><i>Assurance and security</i>"]
  behavior_behavior_machines_states["<b>State</b><br/>states[] · STATE-…"]
  ANY_ELEMENT[["Any model element"]]
  architecture_architecture_interfaces["<b>Interface</b><br/>interfaces[] · IF-…<br/><i>Architecture</i>"]
  architecture_architecture_dataObjects["<b>Data object</b><br/>dataObjects[] · DO-…<br/><i>Architecture</i>"]
  assurance_assurance_controls["<b>Control</b><br/>controls[] · CTRL-…<br/><i>Assurance and security</i>"]
  assurance_assurance_trustBoundaries["<b>Trust boundary</b><br/>trustBoundaries[] · TB-…<br/><i>Assurance and security</i>"]
  doc_behavior --o|"behavior.relationships[]"| behavior_behavior_relationships
  behavior_behavior_relationships -->|"from"| architecture_architecture_functionalUnits
  behavior_behavior_relationships -->|"from"| architecture_architecture_actors
  behavior_behavior_relationships -->|"from"| assurance_assurance_attackVectors
  behavior_behavior_relationships -->|"from"| behavior_behavior_machines_states
  behavior_behavior_relationships -->|"from, to"| ANY_ELEMENT
  behavior_behavior_relationships -->|"to"| architecture_architecture_interfaces
  behavior_behavior_relationships -->|"to"| architecture_architecture_dataObjects
  behavior_behavior_relationships -->|"to"| assurance_assurance_controls
  behavior_behavior_relationships -->|"to"| assurance_assurance_trustBoundaries
  classDef any fill:#ffffff,stroke:#888888,color:#444444
  class ANY_ELEMENT any
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class doc_behavior,architecture_architecture_functionalUnits,architecture_architecture_actors,assurance_assurance_attackVectors,behavior_behavior_machines_states,architecture_architecture_interfaces,architecture_architecture_dataObjects,assurance_assurance_controls,assurance_assurance_trustBoundaries other
```
<!-- END GENERATED: data-model behavior/relationships -->

#### State machines

<!-- BEGIN GENERATED: data-model behavior/machines -->
```mermaid
flowchart LR
  behavior_behavior_machines["<b>State machine</b><br/>machines[] · SM-… (required)"]
  behavior_behavior_machines_invariants["<b>Invariant</b><br/>invariants[] · INV-…"]
  behavior_behavior_machines_states["<b>State</b><br/>states[] · STATE-…"]
  behavior_behavior_machines_transitions["<b>Transition</b><br/>transitions[] · TR-…"]
  behavior_behavior_machines_variables["<b>Machine variable</b><br/>variables[]<br/>type: Integer, Boolean,<br/>String"]
  doc_behavior["<b>Behavior document</b><br/>behavior<br/><i>Composition across<br/>repositories</i>"]
  requirements_requirements["<b>Requirement</b><br/>requirements[] · REQ-…<br/><i>Needs and requirements</i>"]
  behavior_behavior_relationships["<b>Typed relationship</b><br/>relationships[]"]
  architecture_architecture_functionalUnits["<b>Functional unit</b><br/>functionalUnits[] · FU-…<br/><i>Architecture</i>"]
  behavior_behavior_events["<b>Event</b><br/>events[] · EVT-…"]
  derived_quint_module(["<b>Quint module</b><br/>engquint generate,<br/>generated/quint/"])
  catalog_catalog_states["<b>State term</b><br/>states[] · STATE-…<br/><i>Vocabulary</i>"]
  doc_behavior --o|"behavior.machines[]"| behavior_behavior_machines
  behavior_behavior_machines --o|"invariants[]"| behavior_behavior_machines_invariants
  behavior_behavior_machines --o|"states[]"| behavior_behavior_machines_states
  behavior_behavior_machines --o|"transitions[]"| behavior_behavior_machines_transitions
  behavior_behavior_machines --o|"variables[]"| behavior_behavior_machines_variables
  requirements_requirements -->|"deadline.clock"| behavior_behavior_machines_variables
  behavior_behavior_relationships -->|"from"| behavior_behavior_machines_states
  behavior_behavior_machines -->|"owner"| architecture_architecture_functionalUnits
  behavior_behavior_machines -->|"initial"| behavior_behavior_machines_states
  behavior_behavior_machines_transitions -->|"from, to"| behavior_behavior_machines_states
  behavior_behavior_machines_transitions -->|"on"| behavior_behavior_events
  behavior_behavior_machines_transitions -->|"guard, effect"| behavior_behavior_machines_variables
  behavior_behavior_machines_invariants -->|"expr"| behavior_behavior_machines_variables
  behavior_behavior_machines_states -->|"requirements"| requirements_requirements
  behavior_behavior_machines_transitions -->|"requirements"| requirements_requirements
  behavior_behavior_machines_invariants -->|"requirements"| requirements_requirements
  derived_quint_module -->|"generated from"| behavior_behavior_machines
  derived_quint_module -->|"checks (invariant val)"| behavior_behavior_machines_invariants
  catalog_catalog_states -.-|"same ID"| behavior_behavior_machines_states
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class doc_behavior,requirements_requirements,behavior_behavior_relationships,architecture_architecture_functionalUnits,behavior_behavior_events,derived_quint_module,catalog_catalog_states other
```
<!-- END GENERATED: data-model behavior/machines -->

#### Requirement kinds and formal checks

<!-- BEGIN GENERATED: data-model behavior/formal -->
```mermaid
flowchart LR
  derived_quint_module(["<b>Quint module</b><br/>engquint generate,<br/>generated/quint/"])
  derived_quint_results(["<b>Quint check results</b><br/>engquint check,<br/>generated/quint/results.json"])
  derived_formal_evidence(["<b>Formal evidence</b><br/>engquint check,<br/>test-results/quint-formal.<br/>json"])
  kind_reaction{{"<b>kind: reaction</b><br/>the default"}}
  kind_invariant{{"<b>kind: invariant</b><br/>always, never"}}
  kind_bounded_response{{"<b>kind: bounded-response</b><br/>within a bound; needs<br/>deadline"}}
  kind_liveness{{"<b>kind: liveness</b><br/>eventually"}}
  kind_relational{{"<b>kind: relational</b><br/>two runs; needs evidence"}}
  requirements_requirements["<b>Requirement</b><br/>requirements[] · REQ-…<br/><i>Needs and requirements</i>"]
  ANY_TERM[["Any catalog term"]]
  behavior_behavior_machines_variables["<b>Machine variable</b><br/>variables[]"]
  behavior_behavior_events["<b>Event</b><br/>events[] · EVT-…"]
  catalog_catalog_events["<b>Event term</b><br/>events[] · EVT-…<br/><i>Vocabulary</i>"]
  derived_trace_matrix(["<b>Trace matrix</b><br/>engtrace<br/><i>Code and verification<br/>evidence</i>"])
  behavior_behavior_machines["<b>State machine</b><br/>machines[] · SM-… (required)"]
  behavior_behavior_machines_invariants["<b>Invariant</b><br/>invariants[] · INV-…"]
  behavior_behavior_machines_transitions["<b>Transition</b><br/>transitions[] · TR-…"]
  derived_test(["<b>Test</b><br/>code scan, CODE-PATH--NAME<br/><i>Code and verification<br/>evidence</i>"])
  requirements_requirements -->|"kind"| kind_reaction
  requirements_requirements -->|"kind"| kind_invariant
  requirements_requirements -->|"kind"| kind_bounded_response
  requirements_requirements -->|"kind"| kind_liveness
  requirements_requirements -->|"kind"| kind_relational
  requirements_requirements -->|"forEach"| ANY_TERM
  requirements_requirements -->|"deadline.clock"| behavior_behavior_machines_variables
  requirements_requirements -->|"until, after"| behavior_behavior_events
  requirements_requirements -->|"until, after"| catalog_catalog_events
  derived_trace_matrix -->|"reads"| derived_formal_evidence
  derived_quint_module -->|"generated from"| behavior_behavior_machines
  derived_quint_module -->|"checks (invariant val)"| behavior_behavior_machines_invariants
  derived_quint_results -->|"verdicts of (qnt sha256)"| derived_quint_module
  derived_formal_evidence -->|"pass or fail per requirement"| requirements_requirements
  derived_formal_evidence -->|"qntFile, qntSha256"| derived_quint_module
  kind_reaction -->|"modeled by a transition that<br/>lists it"| behavior_behavior_machines_transitions
  kind_invariant -->|"modeled by an invariant that<br/>lists it"| behavior_behavior_machines_invariants
  kind_bounded_response -->|"deadline.clock counts on"| behavior_behavior_machines_variables
  kind_bounded_response -->|"deadline check"| derived_quint_module
  kind_liveness -->|"temporal check, verify mode"| derived_quint_module
  kind_relational -->|"evidence, no machine"| derived_test
  classDef any fill:#ffffff,stroke:#888888,color:#444444
  class ANY_TERM any
  classDef derived fill:#e3eefb,stroke:#3d6fb0,color:#111111
  class derived_quint_module,derived_quint_results,derived_formal_evidence,kind_reaction,kind_invariant,kind_bounded_response,kind_liveness,kind_relational derived
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class requirements_requirements,behavior_behavior_machines_variables,behavior_behavior_events,catalog_catalog_events,derived_trace_matrix,behavior_behavior_machines,behavior_behavior_machines_invariants,behavior_behavior_machines_transitions,derived_test other
```
<!-- END GENERATED: data-model behavior/formal -->

### Code and verification evidence

This is where the model meets the code. You add short comments to the code. The engine finds
them in Go, Python, JavaScript, TypeScript, Rust, C, C++ and Verilog sources, and in Markdown
files and Dockerfiles.

<!-- BEGIN GENERATED: data-model evidence/evidence -->
```mermaid
flowchart LR
  derived_source_file(["<b>Source file</b><br/>code scan, CODE-PATH"])
  derived_declaration(["<b>Declaration</b><br/>code scan, CODE-PATH--NAME"])
  derived_test(["<b>Test</b><br/>code scan, CODE-PATH--NAME"])
  derived_kani_harness(["<b>Kani proof harness</b><br/>code scan, #[kani::proof]"])
  derived_test_results(["<b>Test results</b><br/>test-results/"])
  derived_kani_results(["<b>Kani results</b><br/>generated/kani/results.json"])
  derived_trace_matrix(["<b>Trace matrix</b><br/>engtrace"])
  derived_health_report(["<b>Code health report</b><br/>enghealth"])
  architecture_architecture_functionalUnits["<b>Functional unit</b><br/>functionalUnits[] · FU-…<br/><i>Architecture</i>"]
  requirements_requirements["<b>Requirement</b><br/>requirements[] · REQ-…<br/><i>Needs and requirements</i>"]
  ANY_ELEMENT[["Any model element"]]
  derived_formal_evidence(["<b>Formal evidence</b><br/>engquint check,<br/>test-results/quint-formal.<br/>json<br/><i>Behavior and formal<br/>verification</i>"])
  derived_source_file -->|"ENGMODEL-OWNER-UNIT"| architecture_architecture_functionalUnits
  derived_source_file -->|"TRLC-LINKS (implements)"| requirements_requirements
  derived_source_file -->|"declares"| derived_declaration
  derived_declaration -->|"TRLC-LINKS (implements)"| requirements_requirements
  derived_declaration -->|"ENGMODEL-LINKS"| ANY_ELEMENT
  derived_test -->|"TRLC-LINKS (verifies)"| requirements_requirements
  derived_kani_harness -->|"TRLC-LINKS (proves)"| requirements_requirements
  derived_test_results -->|"pass or fail of"| derived_test
  derived_kani_results -->|"verdict of"| derived_kani_harness
  derived_trace_matrix -->|"one row per"| requirements_requirements
  derived_trace_matrix -->|"reads"| derived_test_results
  derived_trace_matrix -->|"reads"| derived_kani_results
  derived_trace_matrix -->|"reads"| derived_formal_evidence
  derived_health_report -->|"scores"| derived_source_file
  classDef any fill:#ffffff,stroke:#888888,color:#444444
  class ANY_ELEMENT any
  classDef derived fill:#e3eefb,stroke:#3d6fb0,color:#111111
  class derived_source_file,derived_declaration,derived_test,derived_kani_harness,derived_test_results,derived_kani_results,derived_trace_matrix,derived_health_report derived
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class architecture_architecture_functionalUnits,requirements_requirements,derived_formal_evidence other
```
<!-- END GENERATED: data-model evidence/evidence -->

### Assurance and security

What could go wrong, what you do about it, and how you show it.

#### Threats and mitigations

<!-- BEGIN GENERATED: data-model assurance/threats -->
```mermaid
flowchart LR
  assurance_assurance_attackVectors["<b>Attack vector</b><br/>attackVectors[] · AV-…"]
  assurance_assurance_controlVerifications["<b>Control verification</b><br/>controlVerifications[] ·<br/>CV-…"]
  assurance_assurance_controls["<b>Control</b><br/>controls[] · CTRL-…"]
  assurance_assurance_threatAssumptions["<b>Threat assumption</b><br/>threatAssumptions[] · ASM-…"]
  assurance_assurance_threatMitigations["<b>Threat mitigation</b><br/>threatMitigations[] · MIT-…"]
  assurance_assurance_threatOutOfScope["<b>Threat out of scope</b><br/>threatOutOfScope[] · OOS-…"]
  assurance_assurance_threatScenarios["<b>Threat scenario</b><br/>threatScenarios[] · TS-…"]
  doc_assurance["<b>Assurance document</b><br/>assurance<br/><i>Composition across<br/>repositories</i>"]
  architecture_architecture_interfaces["<b>Interface</b><br/>interfaces[] · IF-…<br/><i>Architecture</i>"]
  ANY_ELEMENT[["Any model element"]]
  architecture_architecture_functionalUnits["<b>Functional unit</b><br/>functionalUnits[] · FU-…<br/><i>Architecture</i>"]
  behavior_behavior_flows["<b>Flow</b><br/>flows[] · FLOW-…<br/><i>Behavior and formal<br/>verification</i>"]
  assurance_assurance_risks["<b>Risk</b><br/>risks[] · RISK-…"]
  architecture_architecture_actors["<b>Actor</b><br/>actors[] · ACT-…<br/><i>Architecture</i>"]
  decisions_decisions["<b>Decision</b><br/>decisions[] · ADR-…, DEC-…<br/><i>Decisions and governance</i>"]
  requirements_requirements["<b>Requirement</b><br/>requirements[] · REQ-…<br/><i>Needs and requirements</i>"]
  derived_test(["<b>Test</b><br/>code scan, CODE-PATH--NAME<br/><i>Code and verification<br/>evidence</i>"])
  doc_assurance --o|"assurance.attackVectors[]"| assurance_assurance_attackVectors
  doc_assurance --o|"assurance.<br/>controlVerifications[]"| assurance_assurance_controlVerifications
  doc_assurance --o|"assurance.controls[]"| assurance_assurance_controls
  doc_assurance --o|"assurance.<br/>threatAssumptions[]"| assurance_assurance_threatAssumptions
  doc_assurance --o|"assurance.<br/>threatMitigations[]"| assurance_assurance_threatMitigations
  doc_assurance --o|"assurance.threatOutOfScope[]"| assurance_assurance_threatOutOfScope
  doc_assurance --o|"assurance.threatScenarios[]"| assurance_assurance_threatScenarios
  assurance_assurance_threatScenarios -->|"attackVectorRef"| assurance_assurance_attackVectors
  assurance_assurance_threatScenarios -.->|"entryPoint (not checked)"| architecture_architecture_interfaces
  assurance_assurance_threatScenarios -.->|"entryPoint (not checked)"| ANY_ELEMENT
  assurance_assurance_threatScenarios -->|"appliesTo"| architecture_architecture_functionalUnits
  assurance_assurance_threatScenarios -->|"appliesTo"| ANY_ELEMENT
  assurance_assurance_threatScenarios -->|"flowRefs"| behavior_behavior_flows
  assurance_assurance_threatScenarios -->|"riskRef"| assurance_assurance_risks
  assurance_assurance_threatScenarios -->|"relatedControls"| assurance_assurance_controls
  assurance_assurance_threatScenarios -->|"assumptionRefs"| assurance_assurance_threatAssumptions
  assurance_assurance_threatScenarios -->|"outOfScopeRefs"| assurance_assurance_threatOutOfScope
  assurance_assurance_threatScenarios -->|"mitigationRefs"| assurance_assurance_threatMitigations
  assurance_assurance_threatScenarios -->|"verificationRefs"| assurance_assurance_controlVerifications
  assurance_assurance_threatScenarios -->|"owner"| architecture_architecture_actors
  assurance_assurance_threatScenarios -->|"acceptedBy.decisionRef"| decisions_decisions
  assurance_assurance_threatAssumptions -->|"appliesTo"| ANY_ELEMENT
  assurance_assurance_threatAssumptions -->|"owner"| architecture_architecture_actors
  assurance_assurance_threatOutOfScope -->|"appliesTo"| ANY_ELEMENT
  assurance_assurance_threatOutOfScope -->|"owner"| architecture_architecture_actors
  assurance_assurance_threatMitigations -->|"threatScenarioRef"| assurance_assurance_threatScenarios
  assurance_assurance_threatMitigations -->|"controlRef"| assurance_assurance_controls
  assurance_assurance_threatMitigations -->|"verificationRefs"| assurance_assurance_controlVerifications
  assurance_assurance_threatMitigations -->|"owner"| architecture_architecture_actors
  assurance_assurance_controlVerifications -->|"controlRef"| assurance_assurance_controls
  assurance_assurance_controlVerifications -->|"threatScenarioRefs"| assurance_assurance_threatScenarios
  assurance_assurance_controlVerifications -->|"riskRefs"| assurance_assurance_risks
  assurance_assurance_controlVerifications -->|"verificationRefs"| requirements_requirements
  assurance_assurance_controlVerifications -->|"verificationRefs"| derived_test
  assurance_assurance_controlVerifications -->|"owner"| architecture_architecture_actors
  classDef any fill:#ffffff,stroke:#888888,color:#444444
  class ANY_ELEMENT any
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class doc_assurance,architecture_architecture_interfaces,architecture_architecture_functionalUnits,behavior_behavior_flows,assurance_assurance_risks,architecture_architecture_actors,decisions_decisions,requirements_requirements,derived_test other
```
<!-- END GENERATED: data-model assurance/threats -->

#### Risks, plans and trust boundaries

<!-- BEGIN GENERATED: data-model assurance/risks -->
```mermaid
flowchart LR
  assurance_assurance_poamItems["<b>POA&M item</b><br/>poamItems[] · POAM-…"]
  assurance_assurance_risks["<b>Risk</b><br/>risks[] · RISK-…"]
  assurance_assurance_trustBoundaries["<b>Trust boundary</b><br/>trustBoundaries[] · TB-…"]
  doc_assurance["<b>Assurance document</b><br/>assurance<br/><i>Composition across<br/>repositories</i>"]
  ANY_ELEMENT[["Any model element"]]
  assurance_assurance_controls["<b>Control</b><br/>controls[] · CTRL-…"]
  assurance_assurance_attackVectors["<b>Attack vector</b><br/>attackVectors[] · AV-…"]
  assurance_assurance_threatScenarios["<b>Threat scenario</b><br/>threatScenarios[] · TS-…"]
  engmod_yml_dependencies["<b>Dependency</b><br/>dependencies[]<br/><i>Composition across<br/>repositories</i>"]
  architecture_architecture_actors["<b>Actor</b><br/>actors[] · ACT-…<br/><i>Architecture</i>"]
  decisions_decisions["<b>Decision</b><br/>decisions[] · ADR-…, DEC-…<br/><i>Decisions and governance</i>"]
  architecture_architecture_functionalUnits["<b>Functional unit</b><br/>functionalUnits[] · FU-…<br/><i>Architecture</i>"]
  doc_assurance --o|"assurance.poamItems[]"| assurance_assurance_poamItems
  doc_assurance --o|"assurance.risks[]"| assurance_assurance_risks
  doc_assurance --o|"assurance.trustBoundaries[]"| assurance_assurance_trustBoundaries
  assurance_assurance_risks -->|"appliesTo"| ANY_ELEMENT
  assurance_assurance_risks -->|"relatedControls"| assurance_assurance_controls
  assurance_assurance_risks -->|"attackVectors"| assurance_assurance_attackVectors
  assurance_assurance_risks -->|"threatScenarios"| assurance_assurance_threatScenarios
  assurance_assurance_risks -->|"dependencies"| engmod_yml_dependencies
  assurance_assurance_risks -->|"owner"| architecture_architecture_actors
  assurance_assurance_risks -->|"acceptedBy.decisionRef"| decisions_decisions
  assurance_assurance_poamItems -->|"riskRef"| assurance_assurance_risks
  assurance_assurance_poamItems -->|"defers.ref"| ANY_ELEMENT
  assurance_assurance_poamItems -->|"responsibleRole"| architecture_architecture_actors
  assurance_assurance_trustBoundaries -->|"parentRef"| assurance_assurance_trustBoundaries
  assurance_assurance_trustBoundaries -->|"members"| architecture_architecture_functionalUnits
  assurance_assurance_trustBoundaries -->|"members"| ANY_ELEMENT
  classDef any fill:#ffffff,stroke:#888888,color:#444444
  class ANY_ELEMENT any
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class doc_assurance,assurance_assurance_controls,assurance_assurance_attackVectors,assurance_assurance_threatScenarios,engmod_yml_dependencies,architecture_architecture_actors,decisions_decisions,architecture_architecture_functionalUnits other
```
<!-- END GENERATED: data-model assurance/risks -->

### Compliance

Compliance mappings tie the model's controls to the controls of a profile, such as NIST
800-53.

<!-- BEGIN GENERATED: data-model compliance/compliance -->
```mermaid
flowchart LR
  compliance_compliance_mappings["<b>Compliance mapping</b><br/>mappings[] · MAP-…"]
  compliance_compliance_profiles["<b>Compliance profile</b><br/>profiles[] · PROF-…"]
  doc_compliance["<b>Compliance document</b><br/>compliance<br/><i>Composition across<br/>repositories</i>"]
  assurance_assurance_controls["<b>Control</b><br/>controls[] · CTRL-…<br/><i>Assurance and security</i>"]
  ANY_ELEMENT[["Any model element"]]
  architecture_architecture_actors["<b>Actor</b><br/>actors[] · ACT-…<br/><i>Architecture</i>"]
  doc_compliance --o|"compliance.mappings[]"| compliance_compliance_mappings
  doc_compliance --o|"compliance.profiles[]"| compliance_compliance_profiles
  compliance_compliance_mappings -->|"profileRef"| compliance_compliance_profiles
  compliance_compliance_mappings -->|"modelControlRef"| assurance_assurance_controls
  compliance_compliance_mappings -->|"appliesTo"| ANY_ELEMENT
  compliance_compliance_mappings -->|"responsibleRoles"| architecture_architecture_actors
  classDef any fill:#ffffff,stroke:#888888,color:#444444
  class ANY_ELEMENT any
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class doc_compliance,assurance_assurance_controls,architecture_architecture_actors other
```
<!-- END GENERATED: data-model compliance/compliance -->

### Decisions and governance

This records who decided what, and on which evidence. An acceptance is a person's own words
in an `acceptedBy` record. The engine's editing tool refuses to write one, and an acceptance
by an AI agent or a bot is an error. The life-cycle tier sets how strict the checks are: at
`poc` many rules only warn, and at `product` and `operational` most of them are errors.

<!-- BEGIN GENERATED: data-model governance/governance -->
```mermaid
flowchart LR
  decisions_decisions["<b>Decision</b><br/>decisions[] · ADR-…, DEC-…"]
  engmod_yml_codeCoverage_exempt["<b>Code coverage exemption</b><br/>exempt[]"]
  engmod_yml_health["<b>Code health policy</b><br/>health"]
  engmod_yml_health_waivers["<b>Health waiver</b><br/>waivers[]"]
  engmod_yml_lifecycle["<b>Life-cycle tier</b><br/>lifecycle<br/>tier: poc, prototype, mvp,<br/>product, operational"]
  doc_decisions["<b>Decisions document</b><br/>decisions<br/><i>Composition across<br/>repositories</i>"]
  file_engmod_yml["<b>Manifest</b><br/>yml<br/><i>Composition across<br/>repositories</i>"]
  assurance_assurance_threatScenarios["<b>Threat scenario</b><br/>threatScenarios[] · TS-…<br/><i>Assurance and security</i>"]
  assurance_assurance_risks["<b>Risk</b><br/>risks[] · RISK-…<br/><i>Assurance and security</i>"]
  ANY_ELEMENT[["Any model element"]]
  doc_decisions --o|"decisions[]"| decisions_decisions
  file_engmod_yml --o|"codeCoverage.exempt[]"| engmod_yml_codeCoverage_exempt
  file_engmod_yml --o|"health"| engmod_yml_health
  file_engmod_yml --o|"lifecycle"| engmod_yml_lifecycle
  engmod_yml_health --o|"waivers[]"| engmod_yml_health_waivers
  assurance_assurance_threatScenarios -->|"acceptedBy.decisionRef"| decisions_decisions
  assurance_assurance_risks -->|"acceptedBy.decisionRef"| decisions_decisions
  decisions_decisions -->|"acceptedBy.decisionRef"| decisions_decisions
  engmod_yml_lifecycle -->|"tierDecision"| decisions_decisions
  engmod_yml_health -->|"policyDecision,<br/>baseline.decision"| decisions_decisions
  engmod_yml_health_waivers -->|"decision"| decisions_decisions
  engmod_yml_codeCoverage_exempt -->|"decision"| decisions_decisions
  engmod_yml_codeCoverage_exempt -->|"id"| ANY_ELEMENT
  classDef any fill:#ffffff,stroke:#888888,color:#444444
  class ANY_ELEMENT any
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class doc_decisions,file_engmod_yml,assurance_assurance_threatScenarios,assurance_assurance_risks other
```
<!-- END GENERATED: data-model governance/governance -->

### Process and method

How work gets done. A process flow has steps. Each step has a performer, which is a person,
an AI agent or CI. Each step also names the clauses of a standard it meets.

#### Process flows and steps

<!-- BEGIN GENERATED: data-model process/flows -->
```mermaid
flowchart LR
  process_process_artifactTypes["<b>Artifact type</b><br/>artifactTypes[] · ATY-…<br/>(required)"]
  process_process_flows["<b>Process flow</b><br/>flows[] · PROC-… (required)"]
  process_process_flows_steps["<b>Process step</b><br/>steps[]"]
  process_process_flows_steps_entry["<b>Step criterion</b><br/>entry[]"]
  process_process_phases["<b>Phase</b><br/>phases[] · PH-… (required)"]
  process_process_roles["<b>Role</b><br/>roles[] · ROLE-… (required)<br/>kind: person, agent, ci"]
  process_process_tools["<b>Tool</b><br/>tools[] · TOOL-… (required)"]
  doc_process["<b>Process document</b><br/>process<br/><i>Composition across<br/>repositories</i>"]
  process_process_flows_steps_standards["<b>Standard mapping</b><br/>standards[]"]
  doc_process --o|"process.artifactTypes[]"| process_process_artifactTypes
  doc_process --o|"process.flows[]"| process_process_flows
  doc_process --o|"process.phases[]"| process_process_phases
  doc_process --o|"process.roles[]"| process_process_roles
  doc_process --o|"process.tools[]"| process_process_tools
  process_process_flows --o|"steps[]"| process_process_flows_steps
  process_process_flows_steps --o|"entry[], exit[]"| process_process_flows_steps_entry
  process_process_flows_steps --o|"standards[]"| process_process_flows_steps_standards
  process_process_flows -->|"owner"| process_process_roles
  process_process_flows -->|"phases"| process_process_phases
  process_process_flows_steps -->|"performer.role,<br/>performer.acceptedBy,<br/>accountable, rapid.R,<br/>rapid.A, rapid.P, rapid.I,<br/>rapid.D"| process_process_roles
  process_process_flows_steps -->|"inputs, outputs"| process_process_artifactTypes
  process_process_flows_steps -->|"next, branches.next, target"| process_process_flows_steps
  process_process_flows_steps -->|"target"| process_process_flows
  process_process_flows_steps_entry -->|"check.role"| process_process_roles
  process_process_flows_steps_entry -->|"evidence,<br/>process:process.flows.steps.<br/>exit.evidence"| process_process_artifactTypes
  process_process_artifactTypes -->|"owner, openIn.tool"| process_process_tools
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class doc_process,process_process_flows_steps_standards other
```
<!-- END GENERATED: data-model process/flows -->

#### Standards and their mappings

<!-- BEGIN GENERATED: data-model process/standards -->
```mermaid
flowchart LR
  method_method_bindings["<b>Method binding</b><br/>bindings[] · MB-… (required)"]
  process_process_applicability["<b>Statement of applicability</b><br/>applicability[]"]
  process_process_flows_steps_standards["<b>Standard mapping</b><br/>standards[]<br/>relation: satisfies,<br/>contributes, evidences"]
  process_process_standards["<b>Standard</b><br/>standards[] · STD-…<br/>(required)"]
  process_process_standards_clauses["<b>Standard clause</b><br/>clauses[]"]
  doc_method["<b>Method document</b><br/>method<br/><i>Composition across<br/>repositories</i>"]
  doc_process["<b>Process document</b><br/>process<br/><i>Composition across<br/>repositories</i>"]
  process_process_flows_steps["<b>Process step</b><br/>steps[]"]
  process_process_artifactTypes["<b>Artifact type</b><br/>artifactTypes[] · ATY-…<br/>(required)"]
  process_process_roles["<b>Role</b><br/>roles[] · ROLE-… (required)"]
  process_process_flows["<b>Process flow</b><br/>flows[] · PROC-… (required)"]
  process_process_tools["<b>Tool</b><br/>tools[] · TOOL-… (required)"]
  doc_method --o|"method.bindings[]"| method_method_bindings
  doc_process --o|"process.applicability[]"| process_process_applicability
  doc_process --o|"process.standards[]"| process_process_standards
  method_method_bindings --o|"standards[]"| process_process_flows_steps_standards
  process_process_flows_steps --o|"standards[]"| process_process_flows_steps_standards
  process_process_standards --o|"clauses[]"| process_process_standards_clauses
  process_process_standards_clauses -.->|"previous (not checked)"| process_process_standards_clauses
  process_process_flows_steps_standards -->|"clause"| process_process_standards_clauses
  process_process_flows_steps_standards -->|"evidence"| process_process_artifactTypes
  process_process_flows_steps_standards -->|"confirmed.by"| process_process_roles
  process_process_applicability -->|"standard"| process_process_standards
  process_process_applicability -->|"notApplicable.owner,<br/>external.owner"| process_process_roles
  process_process_applicability -->|"external.flow"| process_process_flows
  process_process_applicability -->|"notApplicable.clauses,<br/>external.clauses"| process_process_standards_clauses
  method_method_bindings -->|"step"| process_process_flows_steps
  method_method_bindings -->|"guidance.tool"| process_process_tools
  method_method_bindings -->|"guidance.type"| process_process_artifactTypes
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class doc_method,doc_process,process_process_flows_steps,process_process_artifactTypes,process_process_roles,process_process_flows,process_process_tools other
```
<!-- END GENERATED: data-model process/standards -->

### Composition across repositories

A large system is spread over many repositories. Each repository publishes a slice of its
model. A system model above them picks those slices up at an exact version and links to them
as `alias::ID`.

<!-- BEGIN GENERATED: data-model composition/composition -->
```mermaid
flowchart LR
  architecture_architecture_composition_satisfactions["<b>Satisfaction</b><br/>satisfactions[]"]
  architecture_architecture_composition_subsystems["<b>Subsystem</b><br/>subsystems[] · SUB-…"]
  engmod_work_yml_replacements["<b>Workspace replacement</b><br/>replacements[]"]
  engmod_yml_dependencies["<b>Dependency</b><br/>dependencies[]"]
  engmod_yml_module["<b>Module</b><br/>module"]
  engmod_yml_publications["<b>Publication</b><br/>publications[]"]
  reqLinks_reqLinks["<b>Requirement link</b><br/>reqLinks[] · LNK-…"]
  file_engmod_yml["<b>Manifest</b><br/>yml"]
  file_engmod_work_yml["<b>Workspace file</b><br/>yml"]
  derived_lock(["<b>Lock file</b><br/>engws, engmod.lock.yml"])
  doc_architecture["<b>Architecture document</b><br/>architecture"]
  engmod_yml_codeCoverage_exempt["<b>Code coverage exemption</b><br/>exempt[]<br/><i>Decisions and governance</i>"]
  engmod_yml_health["<b>Code health policy</b><br/>health<br/><i>Decisions and governance</i>"]
  engmod_yml_lifecycle["<b>Life-cycle tier</b><br/>lifecycle<br/><i>Decisions and governance</i>"]
  doc_reqLinks["<b>Req links document</b><br/>reqLinks"]
  architecture_architecture_contract_requires["<b>Required item</b><br/>requires[] · NEED-…<br/><i>Needs and requirements</i>"]
  architecture_architecture_contract_provides["<b>Provided item (capability)</b><br/>provides[] · CAP-…<br/><i>Needs and requirements</i>"]
  architecture_architecture_hardwareItems["<b>Hardware item</b><br/>hardwareItems[] · HW-…<br/><i>Architecture</i>"]
  ANY_ELEMENT[["Any model element"]]
  requirements_requirements["<b>Requirement</b><br/>requirements[] · REQ-…<br/><i>Needs and requirements</i>"]
  views_views["<b>View</b><br/>views[] · VIEW-…<br/><i>Views and documents</i>"]
  process_process_flows["<b>Process flow</b><br/>flows[] · PROC-… (required)<br/><i>Process and method</i>"]
  method_method_bindings["<b>Method binding</b><br/>bindings[] · MB-… (required)<br/><i>Process and method</i>"]
  architecture_architecture_contract_assumptions["<b>Assumption of use</b><br/>assumptions[] · AOU-…<br/>(required)<br/><i>Needs and requirements</i>"]
  assurance_assurance_controls["<b>Control</b><br/>controls[] · CTRL-…<br/><i>Assurance and security</i>"]
  assurance_assurance_controlVerifications["<b>Control verification</b><br/>controlVerifications[] ·<br/>CV-…<br/><i>Assurance and security</i>"]
  derived_test(["<b>Test</b><br/>code scan, CODE-PATH--NAME<br/><i>Code and verification<br/>evidence</i>"])
  architecture_architecture_actors["<b>Actor</b><br/>actors[] · ACT-…<br/><i>Architecture</i>"]
  doc_architecture --o|"architecture.composition.<br/>satisfactions[]"| architecture_architecture_composition_satisfactions
  doc_architecture --o|"architecture.composition.<br/>subsystems[]"| architecture_architecture_composition_subsystems
  file_engmod_work_yml --o|"replacements[]"| engmod_work_yml_replacements
  file_engmod_yml --o|"codeCoverage.exempt[]"| engmod_yml_codeCoverage_exempt
  file_engmod_yml --o|"dependencies[]"| engmod_yml_dependencies
  file_engmod_yml --o|"health"| engmod_yml_health
  file_engmod_yml --o|"lifecycle"| engmod_yml_lifecycle
  file_engmod_yml --o|"module"| engmod_yml_module
  file_engmod_yml --o|"publications[]"| engmod_yml_publications
  doc_reqLinks --o|"reqLinks[]"| reqLinks_reqLinks
  architecture_architecture_composition_subsystems -->|"dependency (alias::ID)"| engmod_yml_dependencies
  architecture_architecture_composition_subsystems -->|"publication (alias::ID)"| engmod_yml_publications
  architecture_architecture_composition_satisfactions -->|"need (alias::ID)"| architecture_architecture_contract_requires
  architecture_architecture_composition_satisfactions -->|"by (alias::ID)"| architecture_architecture_contract_provides
  architecture_architecture_composition_satisfactions -->|"by (alias::ID)"| architecture_architecture_hardwareItems
  engmod_yml_dependencies -->|"publications (alias::ID)"| engmod_yml_publications
  engmod_work_yml_replacements -->|"module (alias::ID)"| engmod_yml_dependencies
  engmod_yml_publications -->|"architecture, behavior,<br/>assurance, compliance,<br/>requirements, views, process<br/>(alias::ID)"| ANY_ELEMENT
  engmod_yml_publications -->|"requirements (alias::ID)"| requirements_requirements
  engmod_yml_publications -->|"views (alias::ID)"| views_views
  engmod_yml_publications -->|"process (alias::ID)"| process_process_flows
  engmod_yml_publications -->|"method (alias::ID)"| method_method_bindings
  reqLinks_reqLinks -->|"parent, evidence"| requirements_requirements
  reqLinks_reqLinks -->|"child"| architecture_architecture_contract_provides
  reqLinks_reqLinks -->|"child"| architecture_architecture_contract_assumptions
  reqLinks_reqLinks -->|"evidence"| assurance_assurance_controls
  reqLinks_reqLinks -->|"evidence"| assurance_assurance_controlVerifications
  reqLinks_reqLinks -->|"evidence"| derived_test
  reqLinks_reqLinks -->|"reviewedBy"| architecture_architecture_actors
  derived_lock -->|"pins"| engmod_yml_dependencies
  classDef any fill:#ffffff,stroke:#888888,color:#444444
  class ANY_ELEMENT any
  classDef derived fill:#e3eefb,stroke:#3d6fb0,color:#111111
  class derived_lock derived
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class doc_architecture,engmod_yml_codeCoverage_exempt,engmod_yml_health,engmod_yml_lifecycle,doc_reqLinks,architecture_architecture_contract_requires,architecture_architecture_contract_provides,architecture_architecture_hardwareItems,requirements_requirements,views_views,process_process_flows,method_method_bindings,architecture_architecture_contract_assumptions,assurance_assurance_controls,assurance_assurance_controlVerifications,derived_test,architecture_architecture_actors other
```
<!-- END GENERATED: data-model composition/composition -->

### Views and documents

<!-- BEGIN GENERATED: data-model views/views -->
```mermaid
flowchart LR
  views_design_functionalGroups["<b>Group design</b><br/>functionalGroups[]"]
  views_design_functionalUnits["<b>Unit design</b><br/>functionalUnits[]"]
  views_documents["<b>Document</b><br/>documents[] · DOC-…"]
  views_documents_sections["<b>Document section</b><br/>sections[]"]
  views_naf["<b>NAF profile</b><br/>naf"]
  views_naf_concerns["<b>NAF concern</b><br/>concerns[] · NAF-…"]
  views_naf_products["<b>NAF product</b><br/>products[] · NAF-…"]
  views_naf_stakeholders["<b>NAF stakeholder</b><br/>stakeholders[]"]
  views_views["<b>View</b><br/>views[] · VIEW-…"]
  doc_views["<b>Views document</b><br/>views<br/><i>Composition across<br/>repositories</i>"]
  architecture_architecture_functionalUnits["<b>Functional unit</b><br/>functionalUnits[] · FU-…<br/><i>Architecture</i>"]
  ANY_ELEMENT[["Any model element"]]
  architecture_architecture_actors["<b>Actor</b><br/>actors[] · ACT-…<br/><i>Architecture</i>"]
  architecture_architecture_functionalGroups["<b>Functional group</b><br/>functionalGroups[] · FG-…<br/><i>Architecture</i>"]
  architecture_architecture_referencedElements["<b>Referenced element</b><br/>referencedElements[] · REF-…<br/><i>Architecture</i>"]
  doc_views --o|"design.functionalGroups[]"| views_design_functionalGroups
  doc_views --o|"design.functionalUnits[]"| views_design_functionalUnits
  doc_views --o|"documents[]"| views_documents
  doc_views --o|"naf"| views_naf
  doc_views --o|"views[]"| views_views
  views_documents --o|"sections[]"| views_documents_sections
  views_naf --o|"concerns[]"| views_naf_concerns
  views_naf --o|"products[]"| views_naf_products
  views_naf --o|"stakeholders[]"| views_naf_stakeholders
  views_views -->|"roots"| architecture_architecture_functionalUnits
  views_views -->|"roots"| ANY_ELEMENT
  views_naf_stakeholders -->|"actorRef"| architecture_architecture_actors
  views_naf_concerns -->|"stakeholderRefs"| views_naf_stakeholders
  views_naf_products -->|"viewRef"| views_views
  views_naf_products -->|"concernRefs"| views_naf_concerns
  views_design_functionalGroups -->|"id"| architecture_architecture_functionalGroups
  views_design_functionalUnits -->|"id"| architecture_architecture_functionalUnits
  views_design_functionalUnits -.->|"group (not checked)"| architecture_architecture_functionalGroups
  views_documents -->|"stakeholderRefs"| architecture_architecture_actors
  views_documents -->|"referenceRefs"| architecture_architecture_referencedElements
  views_documents -->|"contentRefs"| ANY_ELEMENT
  views_documents_sections -->|"includeRefs"| ANY_ELEMENT
  classDef any fill:#ffffff,stroke:#888888,color:#444444
  class ANY_ELEMENT any
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class doc_views,architecture_architecture_functionalUnits,architecture_architecture_actors,architecture_architecture_functionalGroups,architecture_architecture_referencedElements other
```
<!-- END GENERATED: data-model views/views -->

### Airborne evidence

An optional aviation document adds DO-178C evidence-readiness records. It never claims
certification.

#### Requirements to verification

<!-- BEGIN GENERATED: data-model aviation/verification -->
```mermaid
flowchart LR
  aviation_aviation_baselines["<b>Configuration baseline</b><br/>baselines[]"]
  aviation_aviation_builds["<b>Build</b><br/>builds[]"]
  aviation_aviation_coverage["<b>Structural coverage</b><br/>coverage[]"]
  aviation_aviation_coverage_dispositions["<b>Coverage disposition</b><br/>dispositions[]"]
  aviation_aviation_executions["<b>Execution</b><br/>executions[]"]
  aviation_aviation_procedures["<b>Procedure</b><br/>procedures[]"]
  aviation_aviation_requirementAssurance["<b>Requirement assurance</b><br/>requirementAssurance[]"]
  aviation_aviation_tools["<b>Tool assessment</b><br/>tools[]"]
  aviation_aviation_verificationCases["<b>Verification case</b><br/>verificationCases[]"]
  doc_aviation["<b>Aviation document</b><br/>aviation<br/><i>Composition across<br/>repositories</i>"]
  requirements_requirements["<b>Requirement</b><br/>requirements[] · REQ-…<br/><i>Needs and requirements</i>"]
  architecture_architecture_functionalUnits["<b>Functional unit</b><br/>functionalUnits[] · FU-…<br/><i>Architecture</i>"]
  ANY_ELEMENT[["Any model element"]]
  derived_source_file(["<b>Source file</b><br/>code scan, CODE-PATH<br/><i>Code and verification<br/>evidence</i>"])
  aviation_aviation_approvals["<b>Approval</b><br/>approvals[]"]
  architecture_architecture_hardwareItems["<b>Hardware item</b><br/>hardwareItems[] · HW-…<br/><i>Architecture</i>"]
  aviation_aviation_lifecycleData["<b>Life-cycle data item</b><br/>lifecycleData[]"]
  doc_aviation --o|"aviation.baselines[]"| aviation_aviation_baselines
  doc_aviation --o|"aviation.builds[]"| aviation_aviation_builds
  doc_aviation --o|"aviation.coverage[]"| aviation_aviation_coverage
  doc_aviation --o|"aviation.executions[]"| aviation_aviation_executions
  doc_aviation --o|"aviation.procedures[]"| aviation_aviation_procedures
  doc_aviation --o|"aviation.<br/>requirementAssurance[]"| aviation_aviation_requirementAssurance
  doc_aviation --o|"aviation.tools[]"| aviation_aviation_tools
  doc_aviation --o|"aviation.verificationCases[]"| aviation_aviation_verificationCases
  aviation_aviation_coverage --o|"dispositions[]"| aviation_aviation_coverage_dispositions
  aviation_aviation_requirementAssurance -->|"requirementId, parentRefs"| requirements_requirements
  aviation_aviation_requirementAssurance -->|"architectureRefs"| architecture_architecture_functionalUnits
  aviation_aviation_requirementAssurance -->|"architectureRefs,<br/>safetyFeedbackEvidence"| ANY_ELEMENT
  aviation_aviation_requirementAssurance -.->|"codeRefs (not checked)"| derived_source_file
  aviation_aviation_requirementAssurance -->|"baseline"| aviation_aviation_baselines
  aviation_aviation_verificationCases -->|"requirementRefs"| requirements_requirements
  aviation_aviation_verificationCases -->|"procedureRef"| aviation_aviation_procedures
  aviation_aviation_procedures -->|"caseRefs"| aviation_aviation_verificationCases
  aviation_aviation_procedures -->|"baseline"| aviation_aviation_baselines
  aviation_aviation_executions -->|"procedureRef"| aviation_aviation_procedures
  aviation_aviation_executions -->|"caseRefs"| aviation_aviation_verificationCases
  aviation_aviation_executions -->|"baseline"| aviation_aviation_baselines
  aviation_aviation_executions -->|"build"| aviation_aviation_builds
  aviation_aviation_executions -->|"approvalRefs"| aviation_aviation_approvals
  aviation_aviation_builds -->|"baseline"| aviation_aviation_baselines
  aviation_aviation_builds -.->|"target (not checked)"| architecture_architecture_hardwareItems
  aviation_aviation_executions -.->|"target (not checked)"| architecture_architecture_hardwareItems
  aviation_aviation_procedures -.->|"target (not checked)"| architecture_architecture_hardwareItems
  aviation_aviation_executions -->|"evidence"| aviation_aviation_lifecycleData
  aviation_aviation_executions -->|"evidence"| ANY_ELEMENT
  aviation_aviation_coverage -->|"evidence"| aviation_aviation_lifecycleData
  aviation_aviation_coverage -->|"evidence"| ANY_ELEMENT
  aviation_aviation_tools -->|"assessment.evidence"| aviation_aviation_lifecycleData
  aviation_aviation_tools -->|"assessment.evidence"| ANY_ELEMENT
  aviation_aviation_requirementAssurance -->|"safetyFeedbackEvidence"| aviation_aviation_lifecycleData
  aviation_aviation_coverage -->|"baseline"| aviation_aviation_baselines
  aviation_aviation_coverage -->|"build"| aviation_aviation_builds
  aviation_aviation_coverage -->|"toolRefs"| aviation_aviation_tools
  aviation_aviation_tools -->|"baseline"| aviation_aviation_baselines
  classDef any fill:#ffffff,stroke:#888888,color:#444444
  class ANY_ELEMENT any
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class doc_aviation,requirements_requirements,architecture_architecture_functionalUnits,derived_source_file,aviation_aviation_approvals,architecture_architecture_hardwareItems,aviation_aviation_lifecycleData other
```
<!-- END GENERATED: data-model aviation/verification -->

#### Life-cycle data and oversight

<!-- BEGIN GENERATED: data-model aviation/oversight -->
```mermaid
flowchart LR
  aviation_aviation_approvals["<b>Approval</b><br/>approvals[]"]
  aviation_aviation_independence["<b>Independence record</b><br/>independence[]"]
  aviation_aviation_liaison["<b>Authority liaison</b><br/>liaison[]"]
  aviation_aviation_lifecycleData["<b>Life-cycle data item</b><br/>lifecycleData[]"]
  aviation_aviation_objectives["<b>Objective</b><br/>objectives[]"]
  aviation_aviation_problemReports["<b>Problem report</b><br/>problemReports[]"]
  aviation_aviation_profile["<b>Aviation profile</b><br/>profile"]
  aviation_aviation_reviews["<b>Review</b><br/>reviews[]"]
  aviation_aviation_sqaAudits["<b>SQA audit</b><br/>sqaAudits[]"]
  doc_aviation["<b>Aviation document</b><br/>aviation<br/><i>Composition across<br/>repositories</i>"]
  ANY_ELEMENT[["Any model element"]]
  aviation_aviation_baselines["<b>Configuration baseline</b><br/>baselines[]"]
  doc_aviation --o|"aviation.approvals[]"| aviation_aviation_approvals
  doc_aviation --o|"aviation.independence[]"| aviation_aviation_independence
  doc_aviation --o|"aviation.liaison[]"| aviation_aviation_liaison
  doc_aviation --o|"aviation.lifecycleData[]"| aviation_aviation_lifecycleData
  doc_aviation --o|"aviation.objectives[]"| aviation_aviation_objectives
  doc_aviation --o|"aviation.problemReports[]"| aviation_aviation_problemReports
  doc_aviation --o|"aviation.profile"| aviation_aviation_profile
  doc_aviation --o|"aviation.reviews[]"| aviation_aviation_reviews
  doc_aviation --o|"aviation.sqaAudits[]"| aviation_aviation_sqaAudits
  aviation_aviation_reviews -->|"evidence"| aviation_aviation_lifecycleData
  aviation_aviation_reviews -->|"evidence, subjectRefs"| ANY_ELEMENT
  aviation_aviation_approvals -->|"evidence"| aviation_aviation_lifecycleData
  aviation_aviation_approvals -->|"evidence, subjectRefs"| ANY_ELEMENT
  aviation_aviation_independence -->|"evidence"| aviation_aviation_lifecycleData
  aviation_aviation_independence -->|"evidence, subjectRef"| ANY_ELEMENT
  aviation_aviation_problemReports -->|"evidence"| aviation_aviation_lifecycleData
  aviation_aviation_problemReports -->|"evidence, affectedRefs"| ANY_ELEMENT
  aviation_aviation_sqaAudits -->|"evidence"| aviation_aviation_lifecycleData
  aviation_aviation_sqaAudits -->|"evidence"| ANY_ELEMENT
  aviation_aviation_lifecycleData -->|"baseline"| aviation_aviation_baselines
  aviation_aviation_lifecycleData -->|"approvals"| aviation_aviation_approvals
  aviation_aviation_lifecycleData -->|"objectiveRefs"| aviation_aviation_objectives
  aviation_aviation_objectives -->|"evidenceRefs"| aviation_aviation_lifecycleData
  aviation_aviation_objectives -->|"evidenceRefs"| ANY_ELEMENT
  aviation_aviation_independence -->|"approvalRef"| aviation_aviation_approvals
  aviation_aviation_liaison -->|"submissionRefs"| ANY_ELEMENT
  classDef any fill:#ffffff,stroke:#888888,color:#444444
  class ANY_ELEMENT any
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class doc_aviation,aviation_aviation_baselines other
```
<!-- END GENERATED: data-model aviation/oversight -->

## A larger ecosystem

One repository with a model is useful. Many of them, composed, are the backbone of an
**agentic engineering factory**: a way of building systems of systems where AI agents do
much of the work, people decide, and one shared, checked model ties it all together.

The idea is simple: **the model defines; the world reports.** What you intend and decide
lives in the model, as reviewed code. What actually happens (test runs, scans, proofs)
comes back as linked evidence. Every tool is a view of the same records, so there is
nothing to copy and nothing to keep in sync.

```mermaid
flowchart TB
  STRAT["Strategy<br/>why, and what to bet on<br/>(in a separate tool today; planned in the engine)"]:::planned
  EA["Enterprise architecture data<br/>capability maps, value streams, obligations<br/>(possible, not built)"]:::planned
  SOS["System-of-systems model<br/>composes the subsystem models,<br/>links its requirements to their capabilities,<br/>pins their versions"]
  PM["Process and standards modules<br/>reusable roles and flows,<br/>catalogs of standard clauses"]
  REPOS["Each repository<br/>a model next to its code,<br/>requirements traced to code and tests<br/>(service A, service B, firmware …)"]
  AG["AI agents and tools<br/>read and write through MCP and the CLI"]
  CI["CI<br/>checks it all on every pull request"]

  STRAT -.-> SOS
  EA -.-> SOS
  PM --> SOS
  SOS -->|requirement links, pinned versions| REPOS
  PM -->|"alias::ROLE-…, alias::STD-…"| REPOS
  REPOS <-->|MCP and CLI| AG
  REPOS -->|validate, trace, code health| CI

  classDef planned stroke-dasharray: 5 5
```

- **Strategy** answers why, and what to bet on. A separate tool keeps it today.
- **The system-of-systems model** is a model like any other. Its subsystems are the other
  repositories' models, at exact versions, and its requirements link down to their
  published capabilities.
- **Each repository** keeps its own model next to its code, with every requirement traced
  to code and tests.
- **Process and standards modules** are models too: a library of roles, flows and standard
  clause catalogs that every repository can depend on.
- **Enterprise architecture data** (business capability maps, value streams, obligations)
  could join the same graph. That is an idea, not a feature.
- **AI agents and tools** work through the MCP server and the command line.
- **CI** runs the same checks on every pull request, in every repository.

### How one change flows

Agents do the work. People decide. Every step leaves a record that the next step can
check.

```mermaid
flowchart LR
  NEED["Need<br/>a person asks for it"]:::person --> REQ["Requirement<br/>agent drafts REQ-…"]:::agent
  REQ --> CODE["Code<br/>agent writes it,<br/>with TRLC-LINKS"]:::agent
  CODE --> TEST["Test<br/>agent writes it,<br/>with TRLC-LINKS"]:::agent
  TEST --> EV["Evidence<br/>CI validates, traces,<br/>runs tests"]:::ci
  EV --> REV["Review<br/>a person reads the trace<br/>and decides"]:::person
  REV -->|merge, or ask for more| NEED

  classDef person fill:#fde2c8,stroke:#b35c00,color:#000
  classDef agent fill:#d6e8ff,stroke:#1d5fb4,color:#000
  classDef ci fill:#dff3df,stroke:#2b7a2b,color:#000
```

The [`atlas-industries`](examples/atlas-industries) example shows the pattern in small: a
company portfolio composes two products, which reuse four shared modules, across seven
repositories.

## What you get

| | What it does | Learn more |
|---|---|---|
| **Validation** | Every file is checked against a strict schema, and every ID and link is checked across files. | [Diagnostics](docs/reference.md#model-link-and-acceptance-diagnostics) |
| **Requirement lint** | Requirement sentences are linted in the EARS style against your catalog of terms. | [Features](docs/reference.md#features) |
| **Trace matrix** | One table shows, per requirement, the code that implements it and the tests that verify it. | [Code trace markers](docs/reference.md#code-trace-markers) |
| **MCP server for agents** | 60+ tools let an agent look up records, see the impact of a change and edit the model safely. | [CLI usage](docs/reference.md#cli-usage) |
| **Docs and views** | Generate AsciiDoc documents, Mermaid and SVG views, Structurizr, SysML v2, OSCAL, Gemara, Threat Dragon, NAF and TRLC/LOBSTER files. | [CLI usage](docs/reference.md#cli-usage) |
| **Code health** | Scores how easy each function is to change, and can fail a pull request that makes it worse. | [Code health](docs/reference.md#code-health-enghealth) |
| **Formal behavior checks** | Checks state machine invariants with Quint, and records Rust proofs from Kani as evidence. | [Quint](docs/reference.md#formal-behavior-verification-engquint), [Kani](docs/reference.md#kani-proof-evidence-engkani) |
| **Life-cycle tiers** | Pick a tier from `poc` to `operational`; the checks grow stricter as the project grows up. | [Life-cycle tier](docs/reference.md#life-cycle-tier) |
| **Composition** | Compose models from many repositories at exact versions, and link requirements across them. | [Composition](docs/reference.md#system-of-systems-composition) |
| **Process models** | Describe flows, roles and standard clauses, and see which clauses your process covers. | [Process](docs/reference.md#process-and-method-documents) |

## Quick start

You need Go 1.25 or later and a C compiler (the code scanner uses tree-sitter through cgo).

**1. Install the tools.**

```bash
go install github.com/labeth/engineering-model-go/cmd/engtrace@latest
go install github.com/labeth/engineering-model-go/cmd/engdoc@latest
go install github.com/labeth/engineering-model-go/cmd/engmcp@latest
```

**2. Describe your project** in `engmod.yml`:

```yaml
schemaVersion: 3
module:
  path: example.com/hello@v0
  version: v0.1.0
  modelId: HELLO
  title: Hello
  introduction: A greeter service.
  kind: system
documents:
  catalog: [model/catalog.yml]
  requirements: [model/requirements.yml]
  architecture: [model/architecture.yml]
  behavior: [model/behavior.yml]
  assurance: [model/assurance.yml]
  compliance: [model/compliance.yml]
  views: [model/views.yml]
  decisions: [model/decisions.yml]
dependencies: []
publications: []
inferenceHints: {}
requirementLinks: guided
lifecycle:
  tier: poc
  bundles: [foundation]
  tierDecision: DEC-TIER-POC
```

**3. Write your first requirement** in `model/requirements.yml`:

```yaml
schemaVersion: 3
lintRun:
  mode: guided
requirements:
  - id: REQ-HELLO-001
    text: When a greeting request is received, the greeter shall reply with a greeting.
    appliesTo: [FU-GREETER]
    derived: true
    derivedRationale: The first need of the service.
```

<details>
<summary>The other model files (small, and you write them once)</summary>

`model/catalog.yml`, the words your requirements use:

```yaml
schemaVersion: 3
catalog:
  systems:
    - {id: SYS-GREETER, name: greeter, definition: The service that greets people.}
  events:
    - {id: EVT-REQUEST, name: a greeting request is received, definition: Someone asks for a greeting.}
```

`model/architecture.yml`, the parts of the system:

```yaml
schemaVersion: 3
architecture:
  functionalGroups:
    - id: FG-SERVICE
      name: Service
  functionalUnits:
    - id: FU-GREETER
      name: Greeter
      group: FG-SERVICE
```

`model/decisions.yml`, your decision to start at the `poc` tier:

```yaml
schemaVersion: 3
decisions:
  - id: DEC-TIER-POC
    title: Hello starts at the poc tier
    status: accepted
    date: 2026-12-08
    acceptedBy: {actor: "@you", date: "2026-12-08", statement: "Start as a proof of concept.", independence: author}
    context: We are trying the idea out.
    decision: |-
      Tier: PoC
      Bundles: foundation
    consequences: [Most rules warn instead of fail while we explore.]
```

The rest can start empty:

```bash
printf 'schemaVersion: 3\nbehavior: {}\n'   > model/behavior.yml
printf 'schemaVersion: 3\nassurance: {}\n'  > model/assurance.yml
printf 'schemaVersion: 3\ncompliance: {}\n' > model/compliance.yml
printf 'schemaVersion: 3\nviews: []\n'      > model/views.yml
```

</details>

**4. Point your code at the model.** In `src/greet.go`:

```go
// ENGMODEL-OWNER-UNIT: FU-GREETER
package hello

// TRLC-LINKS: REQ-HELLO-001
func Greet(name string) string { return "Hello, " + name }
```

And in `src/greet_test.go`:

```go
package hello

import "testing"

// TRLC-LINKS: REQ-HELLO-001
func TestGreet(t *testing.T) {
	if Greet("Ada") != "Hello, Ada" {
		t.Fatal("no greeting")
	}
}
```

**5. Check the model and see the trace.**

```bash
engtrace --model engmod.yml --format csv
```

```text
requirement,status,units,code,verifications,provenance,result
REQ-HELLO-001,implemented,FU-GREETER,src/greet.go:5,VER-INF-TEST-GREET_TEST-…,,not-run
```

The engine found your code and your test. The test shows `not-run` until you give it test
results; the warnings around the table tell you what to do next.

**6. Make a document**, and connect your agent:

```bash
mkdir -p generated
engdoc --model engmod.yml --out generated/ARCHITECTURE.adoc
engmcp
```

`engmcp` is an MCP server on stdin and stdout. Your agent's client starts it and names the
model in `initializationOptions.modelPath` (here `engmod.yml`); then the agent can call
tools such as `trace.matrix`, `requirements.impact` or `model.patch`.

## Learn more

- [The full reference](docs/reference.md): every document, field, rule, command and output.
- [Process and method documents](docs/process.md), [requirement kinds](docs/requirement-kinds.md),
  [requirement links](docs/requirement-links.md), [rule rollout](docs/rule-rollout.md) and
  [Kani proofs](docs/kani-proofs.md).
- Exports: [OSCAL](docs/oscal-compliance-mapping.md), [Gemara](docs/gemara-rendering.md),
  [SysML v2](docs/sysml-v2-superset-plan.md), [Structurizr](docs/structurizr-export-testing.md),
  [Threat Dragon](docs/threat-dragon-export-testing.md), [TRLC](docs/trlc-export-testing.md)
  and [LOBSTER](docs/lobster-traceability.md).
- [The agent workflow](docs/skills/architecture-mcp-workflow.md) for AI agents using the MCP server.
- Examples: [payments](examples/payments-engineering-sample),
  [coffee fleet](examples/coffee-fleet-ota-cloud-sample),
  [flight control](examples/dal-c-flight-control-sample),
  [a company of seven repositories](examples/atlas-industries),
  [requirement links](examples/requirement-links) and [a process family](examples/process-family).
  This repository also models itself: see [`engmod.yml`](engmod.yml) and [`model/`](model).
- [Contributing](CONTRIBUTING.md) and the [MIT license](LICENSE).
