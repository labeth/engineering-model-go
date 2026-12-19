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
they are out of date. [docs/data-model-full.md](docs/data-model-full.md) draws every kind and
every link in one diagram, and [docs/data-model.md](docs/data-model.md) has every kind and
reference field as tables.

How to read the family pictures:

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

The amber boxes are families, not record kinds. An arrow means a record of one family links
to a record of the other, labelled with the most common link names; *contains* is nesting in
the YAML.

<!-- BEGIN GENERATED: data-model overview -->
```mermaid
flowchart LR
  family_documents["<b>Model documents</b>"]
  family_vocabulary["<b>Vocabulary</b>"]
  family_strategy["<b>Strategy</b>"]
  family_enterprise["<b>Enterprise architecture</b>"]
  family_requirements["<b>Needs and requirements</b>"]
  family_architecture["<b>Architecture</b>"]
  family_behavior["<b>Behavior and formal<br/>verification</b>"]
  family_evidence["<b>Code and verification<br/>evidence</b>"]
  family_assurance["<b>Assurance and security</b>"]
  family_compliance["<b>Compliance</b>"]
  family_governance["<b>Decisions and governance</b>"]
  family_process["<b>Process and method</b>"]
  family_composition["<b>Composition across<br/>repositories</b>"]
  family_views["<b>Views and documents</b>"]
  family_aviation["<b>Airborne evidence</b>"]
  family_electronics["<b>Electronics</b>"]
  family_qualification["<b>Hardware qualification</b>"]
  family_composition -->|"contains"| family_documents
  family_documents -->|"contains"| family_architecture
  family_documents -->|"contains"| family_composition
  family_documents -->|"contains"| family_requirements
  family_documents -->|"contains"| family_assurance
  family_documents -->|"contains"| family_aviation
  family_documents -->|"contains"| family_behavior
  family_documents -->|"contains"| family_strategy
  family_documents -->|"contains"| family_vocabulary
  family_documents -->|"contains"| family_compliance
  family_documents -->|"contains"| family_governance
  family_documents -->|"contains"| family_electronics
  family_composition -->|"contains"| family_governance
  family_documents -->|"contains"| family_enterprise
  family_documents -->|"contains"| family_process
  family_documents -->|"contains"| family_qualification
  family_documents -->|"contains"| family_views
  family_requirements -->|"kind, after, deadline.clock<br/>+1 more"| family_behavior
  family_requirements -->|"appliesTo, sourceRefs"| family_architecture
  family_requirements -->|"after, until"| family_vocabulary
  family_architecture -->|"termRef"| family_vocabulary
  family_architecture -->|"triggers"| family_behavior
  family_behavior -->|"requirements, pass or fail<br/>per requirement"| family_requirements
  family_behavior -->|"dataRefs, from, sourceRef +7<br/>more"| family_architecture
  family_behavior -->|"to, from, threats +1 more"| family_assurance
  family_behavior -->|"raises"| family_vocabulary
  family_assurance -->|"owner, acceptedBy.actor,<br/>appliesTo +3 more"| family_architecture
  family_assurance -->|"flowRefs"| family_behavior
  family_assurance -->|"acceptedBy.decisionRef"| family_governance
  family_assurance -->|"verificationRefs"| family_requirements
  family_assurance -->|"verificationRefs"| family_evidence
  family_assurance -->|"dependencies"| family_composition
  family_compliance -->|"modelControlRef"| family_assurance
  family_compliance -->|"responsibleRoles"| family_architecture
  family_governance -->|"acceptedBy.actor,<br/>authority.decider"| family_architecture
  family_composition -->|"child, by, evidence +3 more"| family_requirements
  family_composition -->|"by, reviewedBy"| family_architecture
  family_requirements -->|"catalogRef"| family_documents
  family_composition -->|"views"| family_views
  family_composition -->|"method, process"| family_process
  family_composition -->|"strategy"| family_strategy
  family_composition -->|"evidence"| family_assurance
  family_composition -->|"evidence"| family_evidence
  family_views -->|"id, actorRef, group +3 more"| family_architecture
  family_aviation -->|"parentRefs, requirementId,<br/>requirementRefs"| family_requirements
  family_aviation -->|"target, architectureRefs"| family_architecture
  family_aviation -->|"codeRefs"| family_evidence
  family_electronics -->|"interface, realizes,<br/>hardwareItem +2 more"| family_architecture
  family_electronics -->|"requirements, reasons"| family_requirements
  family_electronics -->|"lifecycleDecision, reasons"| family_governance
  family_strategy -->|"scope.subject, capability,<br/>about +4 more"| family_requirements
  family_strategy -->|"owner, from"| family_process
  family_strategy -->|"owner, motivatedBy, to +5<br/>more"| family_enterprise
  family_strategy -->|"owner, actor, reviewedBy"| family_architecture
  family_strategy -->|"decision"| family_governance
  family_enterprise -->|"owner, provenance.sources,<br/>evidencedBy +4 more"| family_strategy
  family_enterprise -->|"scope.subject, createdBy,<br/>enforcedBy +1 more"| family_requirements
  family_enterprise -->|"owner, enforcedBy, catalog<br/>+3 more"| family_process
  family_enterprise -->|"owner, collaborators, roles"| family_architecture
  family_architecture -->|"domain"| family_enterprise
  family_composition -->|"enterprise, governance"| family_enterprise
  family_enterprise -->|"enforcedBy"| family_assurance
  family_governance -->|"authority.decider,<br/>authority.level"| family_enterprise
  family_governance -->|"authority.decider"| family_process
  family_governance -->|"authority.decider"| family_strategy
  family_process -->|"follows, owner, realizes +1<br/>more"| family_enterprise
  family_process -->|"owner"| family_strategy
  family_process -->|"owner"| family_architecture
  family_process -->|"uses"| family_requirements
  family_qualification -->|"appliesTo, conditions.ports,<br/>configuration.item +2 more"| family_architecture
  family_qualification -->|"obligation"| family_enterprise
  family_qualification -->|"conditions.decision,<br/>derating,<br/>partsPolicy.decision"| family_governance
  family_qualification -->|"standards.standard"| family_process
  family_qualification -->|"appliesTo, board"| family_electronics
  family_qualification -->|"conditions.requirements,<br/>requirements"| family_requirements
  family_evidence -->|"ENGMODEL-OWNER-UNIT"| family_architecture
  family_evidence -->|"TRLC-LINKS (implements),<br/>TRLC-LINKS (proves),<br/>TRLC-LINKS (verifies) +1<br/>more"| family_requirements
  family_evidence -->|"reads"| family_behavior
  family_behavior -->|"analysis or test, no<br/>machine, evidence, no<br/>machine"| family_evidence
  family_vocabulary -->|"same ID"| family_architecture
  family_vocabulary -->|"same ID"| family_assurance
  family_vocabulary -->|"same ID"| family_behavior
  classDef family fill:#fff4d6,stroke:#9a6700,stroke-width:2px,color:#1a1a1a
  class family_documents,family_vocabulary,family_strategy,family_enterprise,family_requirements,family_architecture,family_behavior,family_evidence,family_assurance,family_compliance,family_governance,family_process,family_composition,family_views,family_aviation,family_electronics,family_qualification family
```

Each box is a family of record kinds. See the full data model, all 213 kinds and 968 links between them: [docs/data-model-full.md](docs/data-model-full.md).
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
  doc_catalog["<b>Catalog document</b><br/>catalog"]
  requirements_requirements["<b>Requirement</b><br/>requirements[] · REQ-…<br/><i>Needs and requirements</i>"]
  ANY_TERM[["Any catalog term"]]
  architecture_architecture_dataObjects["<b>Data object</b><br/>dataObjects[] · DO-…<br/><i>Architecture</i>"]
  behavior_behavior_flows_steps["<b>Flow step</b><br/>steps[]<br/><i>Behavior and formal<br/>verification</i>"]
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
  behavior_behavior_flows_steps -->|"raises"| catalog_catalog_events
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
  class doc_catalog,requirements_requirements,architecture_architecture_dataObjects,behavior_behavior_flows_steps,architecture_architecture_functionalGroups,architecture_architecture_functionalUnits,architecture_architecture_referencedElements,architecture_architecture_actors,assurance_assurance_attackVectors,behavior_behavior_events,behavior_behavior_machines_states other
```
<!-- END GENERATED: data-model vocabulary/terms -->

### Strategy

Seven optional documents hold the strategy of a module as checked records: `needs`,
`intelligence`, `strategy`, `measures`, `roadmap`, `capacity` and `traceLinks`. A module of
`kind: strategy` needs only the catalog, the decisions and the strategy document. Its records
link to the capabilities that the system models publish (`alias::CAP-…`), and trace links say
which initiative delivers which capability. Every record also has an information class and the
common fields `source`, `evidencedBy`, `provenance`, `scope` and `horizon`. The pictures leave
the links of those fields out; [the full data model](docs/data-model-full.md) draws them.

#### Stakeholders, needs and intelligence

<!-- BEGIN GENERATED: data-model strategy/needs -->
```mermaid
flowchart LR
  intelligence_evidence["<b>Evidence item</b><br/>evidence[] · EVD-…<br/>(required)"]
  intelligence_scenarios["<b>Scenario</b><br/>scenarios[] · SCN-…<br/>(required)"]
  intelligence_signals["<b>Signal</b><br/>signals[] · SIG-… (required)"]
  intelligence_sources["<b>Source</b><br/>sources[] · SRC-… (required)"]
  intelligence_trends["<b>Trend</b><br/>trends[] · TRD-… (required)"]
  needs_gaps["<b>Capability gap</b><br/>gaps[] · GAP-… (required)"]
  needs_needs["<b>Stakeholder need</b><br/>needs[] · SN-… (required)"]
  needs_stakeholders["<b>Stakeholder</b><br/>stakeholders[] · STK-…<br/>(required)"]
  process_process_roles["<b>Role</b><br/>roles[] · ROLE-… (required)<br/><i>Process and method</i>"]
  enterprise_orgUnits["<b>Org unit</b><br/>orgUnits[] · ORG-…<br/>(required)<br/><i>Enterprise architecture</i>"]
  capacity_teams["<b>Team</b><br/>teams[] · TEAM-… (required)"]
  architecture_architecture_actors["<b>Actor</b><br/>actors[] · ACT-…<br/><i>Architecture</i>"]
  strategy_visions["<b>Vision</b><br/>visions[] · VIS-… (required)"]
  strategy_missions["<b>Mission</b><br/>missions[] · MSN-…<br/>(required)"]
  strategy_goals["<b>Goal</b><br/>goals[] · GOAL-… (required)"]
  strategy_objectives["<b>Objective</b><br/>objectives[] · OBJ-…<br/>(required)"]
  measures_measures["<b>Measure</b><br/>measures[] · MEAS-…<br/>(required)"]
  architecture_architecture_contract_provides["<b>Provided item (capability)</b><br/>provides[] · CAP-…<br/><i>Needs and requirements</i>"]
  roadmap_bets["<b>Bet</b><br/>bets[] · BET-… (required)"]
  roadmap_initiatives["<b>Initiative</b><br/>initiatives[] · INI-…<br/>(required)"]
  strategy_diagnoses["<b>Diagnosis</b><br/>diagnoses[] · DIAG-…<br/>(required)"]
  governance_obligations["<b>Obligation</b><br/>obligations[] · OBL-…<br/>(required)<br/><i>Enterprise architecture</i>"]
  needs_stakeholders -->|"owner"| process_process_roles
  needs_stakeholders -->|"owner"| enterprise_orgUnits
  needs_stakeholders -->|"owner"| capacity_teams
  needs_stakeholders -->|"owner, actor"| architecture_architecture_actors
  needs_stakeholders -->|"owner"| needs_stakeholders
  needs_needs -->|"source"| intelligence_sources
  needs_needs -->|"owner"| process_process_roles
  needs_needs -->|"owner"| enterprise_orgUnits
  needs_needs -->|"owner"| capacity_teams
  needs_needs -->|"owner"| architecture_architecture_actors
  needs_needs -->|"owner, heldBy"| needs_stakeholders
  needs_gaps -->|"owner"| process_process_roles
  needs_gaps -->|"owner"| enterprise_orgUnits
  needs_gaps -->|"owner"| capacity_teams
  needs_gaps -->|"owner"| architecture_architecture_actors
  needs_gaps -->|"owner"| needs_stakeholders
  intelligence_sources -->|"owner"| process_process_roles
  intelligence_sources -->|"owner"| enterprise_orgUnits
  intelligence_sources -->|"owner"| capacity_teams
  intelligence_sources -->|"owner"| architecture_architecture_actors
  intelligence_sources -->|"owner"| needs_stakeholders
  intelligence_evidence -->|"source"| intelligence_sources
  intelligence_evidence -->|"owner"| process_process_roles
  intelligence_evidence -->|"owner"| enterprise_orgUnits
  intelligence_evidence -->|"owner"| capacity_teams
  intelligence_evidence -->|"owner"| architecture_architecture_actors
  intelligence_evidence -->|"owner"| needs_stakeholders
  intelligence_signals -->|"source"| intelligence_sources
  intelligence_signals -->|"owner"| process_process_roles
  intelligence_signals -->|"owner"| enterprise_orgUnits
  intelligence_signals -->|"owner"| capacity_teams
  intelligence_signals -->|"owner"| architecture_architecture_actors
  intelligence_signals -->|"owner"| needs_stakeholders
  intelligence_trends -->|"owner"| process_process_roles
  intelligence_trends -->|"owner"| enterprise_orgUnits
  intelligence_trends -->|"owner"| capacity_teams
  intelligence_trends -->|"owner"| architecture_architecture_actors
  intelligence_trends -->|"owner"| needs_stakeholders
  intelligence_scenarios -->|"owner"| process_process_roles
  intelligence_scenarios -->|"owner"| enterprise_orgUnits
  intelligence_scenarios -->|"owner"| capacity_teams
  intelligence_scenarios -->|"owner"| architecture_architecture_actors
  intelligence_scenarios -->|"owner"| needs_stakeholders
  needs_needs -->|"contributesTo"| strategy_visions
  needs_needs -->|"contributesTo"| strategy_missions
  needs_needs -->|"contributesTo"| strategy_goals
  needs_needs -->|"contributesTo"| strategy_objectives
  needs_needs -->|"refines, mergedInto"| needs_needs
  needs_needs -->|"measuredBy.measure"| measures_measures
  needs_gaps -->|"capability"| architecture_architecture_contract_provides
  needs_gaps -->|"needs"| needs_needs
  intelligence_trends -->|"signals"| intelligence_signals
  intelligence_scenarios -->|"robust"| roadmap_bets
  intelligence_scenarios -->|"robust"| roadmap_initiatives
  strategy_diagnoses -->|"motivatedBy"| needs_needs
  strategy_diagnoses -->|"motivatedBy"| needs_gaps
  strategy_diagnoses -->|"motivatedBy"| intelligence_trends
  strategy_diagnoses -->|"motivatedBy"| intelligence_evidence
  strategy_diagnoses -->|"motivatedBy"| intelligence_signals
  strategy_diagnoses -->|"motivatedBy"| intelligence_scenarios
  strategy_diagnoses -->|"motivatedBy"| strategy_diagnoses
  strategy_diagnoses -->|"motivatedBy"| governance_obligations
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class process_process_roles,enterprise_orgUnits,capacity_teams,architecture_architecture_actors,strategy_visions,strategy_missions,strategy_goals,strategy_objectives,measures_measures,architecture_architecture_contract_provides,roadmap_bets,roadmap_initiatives,strategy_diagnoses,governance_obligations other
```
<!-- END GENERATED: data-model strategy/needs -->

#### Vision, mission and strategy kernel

<!-- BEGIN GENERATED: data-model strategy/kernel -->
```mermaid
flowchart LR
  strategy_assessments["<b>Assessment</b><br/>assessments[] · ASMT-…<br/>(required)"]
  strategy_diagnoses["<b>Diagnosis</b><br/>diagnoses[] · DIAG-…<br/>(required)"]
  strategy_missions["<b>Mission</b><br/>missions[] · MSN-…<br/>(required)"]
  strategy_options["<b>Option</b><br/>options[] · OPT-… (required)"]
  strategy_policies["<b>Guiding policy</b><br/>policies[] · GPOL-…<br/>(required)"]
  strategy_policies_choices["<b>Strategic choice</b><br/>choices[] · CH-… (required)"]
  strategy_strategies["<b>Strategy</b><br/>strategies[] · STRAT-…<br/>(required)"]
  strategy_visions["<b>Vision</b><br/>visions[] · VIS-… (required)"]
  process_process_roles["<b>Role</b><br/>roles[] · ROLE-… (required)<br/><i>Process and method</i>"]
  enterprise_orgUnits["<b>Org unit</b><br/>orgUnits[] · ORG-…<br/>(required)<br/><i>Enterprise architecture</i>"]
  capacity_teams["<b>Team</b><br/>teams[] · TEAM-… (required)"]
  architecture_architecture_actors["<b>Actor</b><br/>actors[] · ACT-…<br/><i>Architecture</i>"]
  needs_stakeholders["<b>Stakeholder</b><br/>stakeholders[] · STK-…<br/>(required)"]
  needs_needs["<b>Stakeholder need</b><br/>needs[] · SN-… (required)"]
  needs_gaps["<b>Capability gap</b><br/>gaps[] · GAP-… (required)"]
  intelligence_trends["<b>Trend</b><br/>trends[] · TRD-… (required)"]
  intelligence_evidence["<b>Evidence item</b><br/>evidence[] · EVD-…<br/>(required)"]
  intelligence_signals["<b>Signal</b><br/>signals[] · SIG-… (required)"]
  intelligence_scenarios["<b>Scenario</b><br/>scenarios[] · SCN-…<br/>(required)"]
  governance_obligations["<b>Obligation</b><br/>obligations[] · OBL-…<br/>(required)<br/><i>Enterprise architecture</i>"]
  architecture_architecture_contract_provides["<b>Provided item (capability)</b><br/>provides[] · CAP-…<br/><i>Needs and requirements</i>"]
  ANY_ELEMENT[["Any model element"]]
  strategy_goals["<b>Goal</b><br/>goals[] · GOAL-… (required)"]
  roadmap_initiatives["<b>Initiative</b><br/>initiatives[] · INI-…<br/>(required)"]
  decisions_decisions["<b>Decision</b><br/>decisions[] · ADR-…, DEC-…<br/><i>Decisions and governance</i>"]
  strategy_policies --o|"choices[]"| strategy_policies_choices
  strategy_visions -->|"owner"| process_process_roles
  strategy_visions -->|"owner"| enterprise_orgUnits
  strategy_visions -->|"owner"| capacity_teams
  strategy_visions -->|"owner"| architecture_architecture_actors
  strategy_visions -->|"owner"| needs_stakeholders
  strategy_missions -->|"owner"| process_process_roles
  strategy_missions -->|"owner"| enterprise_orgUnits
  strategy_missions -->|"owner"| capacity_teams
  strategy_missions -->|"owner"| architecture_architecture_actors
  strategy_missions -->|"owner"| needs_stakeholders
  strategy_diagnoses -->|"owner"| process_process_roles
  strategy_diagnoses -->|"owner"| enterprise_orgUnits
  strategy_diagnoses -->|"owner"| capacity_teams
  strategy_diagnoses -->|"owner"| architecture_architecture_actors
  strategy_diagnoses -->|"owner"| needs_stakeholders
  strategy_policies -->|"owner"| process_process_roles
  strategy_policies -->|"owner"| enterprise_orgUnits
  strategy_policies -->|"owner"| capacity_teams
  strategy_policies -->|"owner"| architecture_architecture_actors
  strategy_policies -->|"owner"| needs_stakeholders
  strategy_options -->|"owner"| process_process_roles
  strategy_options -->|"owner"| enterprise_orgUnits
  strategy_options -->|"owner"| capacity_teams
  strategy_options -->|"owner"| architecture_architecture_actors
  strategy_options -->|"owner"| needs_stakeholders
  strategy_assessments -->|"owner"| process_process_roles
  strategy_assessments -->|"owner"| enterprise_orgUnits
  strategy_assessments -->|"owner"| capacity_teams
  strategy_assessments -->|"owner"| architecture_architecture_actors
  strategy_assessments -->|"owner"| needs_stakeholders
  strategy_strategies -->|"owner"| process_process_roles
  strategy_strategies -->|"owner"| enterprise_orgUnits
  strategy_strategies -->|"owner"| capacity_teams
  strategy_strategies -->|"owner"| architecture_architecture_actors
  strategy_strategies -->|"owner"| needs_stakeholders
  strategy_missions -->|"serves"| strategy_visions
  strategy_missions -->|"pillars.choice"| strategy_policies_choices
  strategy_diagnoses -->|"motivatedBy"| needs_needs
  strategy_diagnoses -->|"motivatedBy"| needs_gaps
  strategy_diagnoses -->|"motivatedBy"| intelligence_trends
  strategy_diagnoses -->|"motivatedBy"| intelligence_evidence
  strategy_diagnoses -->|"motivatedBy"| intelligence_signals
  strategy_diagnoses -->|"motivatedBy"| intelligence_scenarios
  strategy_diagnoses -->|"motivatedBy"| strategy_diagnoses
  strategy_diagnoses -->|"motivatedBy"| governance_obligations
  strategy_policies -->|"addresses"| strategy_diagnoses
  strategy_policies -->|"serves"| strategy_missions
  strategy_policies -->|"serves"| strategy_visions
  strategy_assessments -->|"about"| strategy_options
  strategy_assessments -->|"about"| architecture_architecture_contract_provides
  strategy_assessments -->|"about"| ANY_ELEMENT
  strategy_strategies -->|"serves"| strategy_strategies
  strategy_strategies -->|"serves"| strategy_missions
  strategy_strategies -->|"serves"| strategy_visions
  strategy_strategies -->|"serves"| strategy_goals
  strategy_options -->|"about"| ANY_ELEMENT
  strategy_strategies -->|"diagnosis"| strategy_diagnoses
  strategy_strategies -->|"policy"| strategy_policies
  strategy_strategies -->|"choices"| strategy_policies_choices
  strategy_strategies -->|"choices"| strategy_options
  strategy_strategies -->|"actions"| roadmap_initiatives
  strategy_strategies -->|"decision"| decisions_decisions
  classDef any fill:#ffffff,stroke:#888888,color:#444444
  class ANY_ELEMENT any
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class process_process_roles,enterprise_orgUnits,capacity_teams,architecture_architecture_actors,needs_stakeholders,needs_needs,needs_gaps,intelligence_trends,intelligence_evidence,intelligence_signals,intelligence_scenarios,governance_obligations,architecture_architecture_contract_provides,strategy_goals,roadmap_initiatives,decisions_decisions other
```
<!-- END GENERATED: data-model strategy/kernel -->

#### Goals, key results and measures

<!-- BEGIN GENERATED: data-model strategy/goals -->
```mermaid
flowchart LR
  measures_measures["<b>Measure</b><br/>measures[] · MEAS-…<br/>(required)"]
  strategy_goals["<b>Goal</b><br/>goals[] · GOAL-… (required)"]
  strategy_increments["<b>Capability increment</b><br/>increments[] · CINC-…<br/>(required)"]
  strategy_keyResults["<b>Key result</b><br/>keyResults[] · KR-…<br/>(required)"]
  strategy_objectives["<b>Objective</b><br/>objectives[] · OBJ-…<br/>(required)"]
  strategy_phases["<b>Capability phase</b><br/>phases[] · CPH-… (required)"]
  process_process_roles["<b>Role</b><br/>roles[] · ROLE-… (required)<br/><i>Process and method</i>"]
  enterprise_orgUnits["<b>Org unit</b><br/>orgUnits[] · ORG-…<br/>(required)<br/><i>Enterprise architecture</i>"]
  capacity_teams["<b>Team</b><br/>teams[] · TEAM-… (required)"]
  architecture_architecture_actors["<b>Actor</b><br/>actors[] · ACT-…<br/><i>Architecture</i>"]
  needs_stakeholders["<b>Stakeholder</b><br/>stakeholders[] · STK-…<br/>(required)"]
  strategy_visions["<b>Vision</b><br/>visions[] · VIS-… (required)"]
  strategy_missions["<b>Mission</b><br/>missions[] · MSN-…<br/>(required)"]
  needs_needs["<b>Stakeholder need</b><br/>needs[] · SN-… (required)"]
  needs_gaps["<b>Capability gap</b><br/>gaps[] · GAP-… (required)"]
  intelligence_trends["<b>Trend</b><br/>trends[] · TRD-… (required)"]
  intelligence_evidence["<b>Evidence item</b><br/>evidence[] · EVD-…<br/>(required)"]
  intelligence_signals["<b>Signal</b><br/>signals[] · SIG-… (required)"]
  intelligence_scenarios["<b>Scenario</b><br/>scenarios[] · SCN-…<br/>(required)"]
  strategy_diagnoses["<b>Diagnosis</b><br/>diagnoses[] · DIAG-…<br/>(required)"]
  governance_obligations["<b>Obligation</b><br/>obligations[] · OBL-…<br/>(required)<br/><i>Enterprise architecture</i>"]
  architecture_architecture_contract_provides["<b>Provided item (capability)</b><br/>provides[] · CAP-…<br/><i>Needs and requirements</i>"]
  enterprise_businessCapabilities["<b>Business capability</b><br/>businessCapabilities[] ·<br/>BCAP-… (required)<br/><i>Enterprise architecture</i>"]
  governance_policies["<b>Directive policy</b><br/>policies[] · POL-…<br/>(required)<br/><i>Enterprise architecture</i>"]
  roadmap_bets["<b>Bet</b><br/>bets[] · BET-… (required)"]
  strategy_goals -->|"owner"| process_process_roles
  strategy_goals -->|"owner"| enterprise_orgUnits
  strategy_goals -->|"owner"| capacity_teams
  strategy_goals -->|"owner"| architecture_architecture_actors
  strategy_goals -->|"owner"| needs_stakeholders
  strategy_objectives -->|"owner"| process_process_roles
  strategy_objectives -->|"owner"| enterprise_orgUnits
  strategy_objectives -->|"owner"| capacity_teams
  strategy_objectives -->|"owner"| architecture_architecture_actors
  strategy_objectives -->|"owner"| needs_stakeholders
  strategy_keyResults -->|"owner"| process_process_roles
  strategy_keyResults -->|"owner"| enterprise_orgUnits
  strategy_keyResults -->|"owner"| capacity_teams
  strategy_keyResults -->|"owner"| architecture_architecture_actors
  strategy_keyResults -->|"owner"| needs_stakeholders
  strategy_increments -->|"owner"| process_process_roles
  strategy_increments -->|"owner"| enterprise_orgUnits
  strategy_increments -->|"owner"| capacity_teams
  strategy_increments -->|"owner"| architecture_architecture_actors
  strategy_increments -->|"owner"| needs_stakeholders
  strategy_phases -->|"owner"| process_process_roles
  strategy_phases -->|"owner"| enterprise_orgUnits
  strategy_phases -->|"owner"| capacity_teams
  strategy_phases -->|"owner"| architecture_architecture_actors
  strategy_phases -->|"owner"| needs_stakeholders
  measures_measures -->|"owner"| process_process_roles
  measures_measures -->|"owner"| enterprise_orgUnits
  measures_measures -->|"owner"| capacity_teams
  measures_measures -->|"owner"| architecture_architecture_actors
  measures_measures -->|"owner"| needs_stakeholders
  strategy_goals -->|"drives.to"| strategy_visions
  strategy_goals -->|"drives.to"| strategy_missions
  strategy_goals -->|"drives.to, refines"| strategy_goals
  strategy_goals -->|"drives.to"| strategy_objectives
  strategy_goals -->|"motivatedBy"| needs_needs
  strategy_goals -->|"motivatedBy"| needs_gaps
  strategy_goals -->|"motivatedBy"| intelligence_trends
  strategy_goals -->|"motivatedBy"| intelligence_evidence
  strategy_goals -->|"motivatedBy"| intelligence_signals
  strategy_goals -->|"motivatedBy"| intelligence_scenarios
  strategy_goals -->|"motivatedBy"| strategy_diagnoses
  strategy_goals -->|"motivatedBy"| governance_obligations
  strategy_goals -->|"dependsOn"| architecture_architecture_contract_provides
  strategy_goals -->|"dependsOn"| enterprise_businessCapabilities
  strategy_goals -->|"realizedBy"| governance_policies
  strategy_goals -->|"measuredBy.measure"| measures_measures
  strategy_objectives -->|"drives.to"| strategy_visions
  strategy_objectives -->|"drives.to"| strategy_missions
  strategy_objectives -->|"drives.to"| strategy_goals
  strategy_objectives -->|"drives.to"| strategy_objectives
  strategy_objectives -->|"motivatedBy"| needs_needs
  strategy_objectives -->|"motivatedBy"| needs_gaps
  strategy_objectives -->|"motivatedBy"| intelligence_trends
  strategy_objectives -->|"motivatedBy"| intelligence_evidence
  strategy_objectives -->|"motivatedBy"| intelligence_signals
  strategy_objectives -->|"motivatedBy"| intelligence_scenarios
  strategy_objectives -->|"motivatedBy"| strategy_diagnoses
  strategy_objectives -->|"motivatedBy"| governance_obligations
  strategy_objectives -->|"targets.capability"| architecture_architecture_contract_provides
  strategy_objectives -->|"targets.capability"| enterprise_businessCapabilities
  strategy_keyResults -->|"of"| strategy_goals
  strategy_keyResults -->|"of"| strategy_objectives
  strategy_keyResults -->|"of"| roadmap_bets
  strategy_keyResults -->|"target.measure"| measures_measures
  strategy_keyResults -->|"baseline.evidence"| intelligence_evidence
  strategy_increments -->|"capability"| architecture_architecture_contract_provides
  strategy_increments -->|"phase"| strategy_phases
  strategy_increments -->|"gap"| needs_gaps
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class process_process_roles,enterprise_orgUnits,capacity_teams,architecture_architecture_actors,needs_stakeholders,strategy_visions,strategy_missions,needs_needs,needs_gaps,intelligence_trends,intelligence_evidence,intelligence_signals,intelligence_scenarios,strategy_diagnoses,governance_obligations,architecture_architecture_contract_provides,enterprise_businessCapabilities,governance_policies,roadmap_bets other
```
<!-- END GENERATED: data-model strategy/goals -->

#### Roadmap and trace links

<!-- BEGIN GENERATED: data-model strategy/roadmap -->
```mermaid
flowchart LR
  roadmap_bets["<b>Bet</b><br/>bets[] · BET-… (required)"]
  roadmap_bets_indicators["<b>Leading indicator</b><br/>indicators[]"]
  roadmap_buckets["<b>Horizon bucket</b><br/>buckets[]"]
  roadmap_handoffs["<b>Hand-off</b><br/>handoffs[] · HO-… (required)"]
  roadmap_initiatives["<b>Initiative</b><br/>initiatives[] · INI-…<br/>(required)"]
  roadmap_milestones["<b>Milestone</b><br/>milestones[] · MS-…<br/>(required)"]
  roadmap_workPackages["<b>Work package</b><br/>workPackages[] · WP-…<br/>(required)"]
  roadmap_workPackages_demand["<b>Work package demand</b><br/>demand"]
  traceLinks_traceLinks["<b>Trace link</b><br/>traceLinks[] · LNK-…<br/>(required)<br/>type: delivers, providedBy,<br/>advances, contributesTo,<br/>supports, evidences,<br/>implements, respondsTo"]
  process_process_roles["<b>Role</b><br/>roles[] · ROLE-… (required)<br/><i>Process and method</i>"]
  enterprise_orgUnits["<b>Org unit</b><br/>orgUnits[] · ORG-…<br/>(required)<br/><i>Enterprise architecture</i>"]
  capacity_teams["<b>Team</b><br/>teams[] · TEAM-… (required)"]
  architecture_architecture_actors["<b>Actor</b><br/>actors[] · ACT-…<br/><i>Architecture</i>"]
  needs_stakeholders["<b>Stakeholder</b><br/>stakeholders[] · STK-…<br/>(required)"]
  strategy_objectives["<b>Objective</b><br/>objectives[] · OBJ-…<br/>(required)"]
  strategy_goals["<b>Goal</b><br/>goals[] · GOAL-… (required)"]
  strategy_policies_choices["<b>Strategic choice</b><br/>choices[] · CH-… (required)"]
  strategy_options["<b>Option</b><br/>options[] · OPT-… (required)"]
  measures_measures["<b>Measure</b><br/>measures[] · MEAS-…<br/>(required)"]
  capacity_skills["<b>Skill</b><br/>skills[] · SKILL-…<br/>(required)"]
  ANY_ELEMENT[["Any model element"]]
  architecture_architecture_contract_provides["<b>Provided item (capability)</b><br/>provides[] · CAP-…<br/><i>Needs and requirements</i>"]
  needs_needs["<b>Stakeholder need</b><br/>needs[] · SN-… (required)"]
  process_process_flows["<b>Process flow</b><br/>flows[] · PROC-… (required)<br/><i>Process and method</i>"]
  enterprise_applications["<b>Application</b><br/>applications[] · APP-…<br/>(required)<br/><i>Enterprise architecture</i>"]
  enterprise_businessCapabilities["<b>Business capability</b><br/>businessCapabilities[] ·<br/>BCAP-… (required)<br/><i>Enterprise architecture</i>"]
  governance_guardrails["<b>Guardrail</b><br/>guardrails[] · GR-…<br/>(required)<br/><i>Enterprise architecture</i>"]
  governance_obligations["<b>Obligation</b><br/>obligations[] · OBL-…<br/>(required)<br/><i>Enterprise architecture</i>"]
  roadmap_bets --o|"indicators[]"| roadmap_bets_indicators
  roadmap_workPackages --o|"demand"| roadmap_workPackages_demand
  roadmap_initiatives -->|"horizon"| roadmap_buckets
  roadmap_initiatives -->|"owner"| process_process_roles
  roadmap_initiatives -->|"owner"| enterprise_orgUnits
  roadmap_initiatives -->|"owner"| capacity_teams
  roadmap_initiatives -->|"owner"| architecture_architecture_actors
  roadmap_initiatives -->|"owner"| needs_stakeholders
  roadmap_bets -->|"horizon"| roadmap_buckets
  roadmap_bets -->|"owner"| process_process_roles
  roadmap_bets -->|"owner"| enterprise_orgUnits
  roadmap_bets -->|"owner"| capacity_teams
  roadmap_bets -->|"owner"| architecture_architecture_actors
  roadmap_bets -->|"owner"| needs_stakeholders
  roadmap_milestones -->|"owner"| process_process_roles
  roadmap_milestones -->|"owner"| enterprise_orgUnits
  roadmap_milestones -->|"owner"| capacity_teams
  roadmap_milestones -->|"owner"| architecture_architecture_actors
  roadmap_milestones -->|"owner"| needs_stakeholders
  roadmap_workPackages -->|"owner"| process_process_roles
  roadmap_workPackages -->|"owner"| enterprise_orgUnits
  roadmap_workPackages -->|"owner"| capacity_teams
  roadmap_workPackages -->|"owner"| architecture_architecture_actors
  roadmap_workPackages -->|"owner"| needs_stakeholders
  roadmap_handoffs -->|"owner"| process_process_roles
  roadmap_handoffs -->|"owner"| enterprise_orgUnits
  roadmap_handoffs -->|"owner, team"| capacity_teams
  roadmap_handoffs -->|"owner"| architecture_architecture_actors
  roadmap_handoffs -->|"owner"| needs_stakeholders
  roadmap_initiatives -->|"advances.ref"| strategy_objectives
  roadmap_initiatives -->|"advances.ref"| strategy_goals
  roadmap_initiatives -->|"enables"| strategy_policies_choices
  roadmap_initiatives -->|"enables"| strategy_options
  roadmap_bets -->|"partOf"| roadmap_initiatives
  roadmap_bets -->|"goal"| strategy_goals
  roadmap_bets -->|"goal"| strategy_objectives
  roadmap_bets -->|"dependsOn"| roadmap_bets
  roadmap_bets -->|"enables"| strategy_policies_choices
  roadmap_bets -->|"enables"| strategy_options
  roadmap_bets_indicators -->|"measuredBy.measure"| measures_measures
  roadmap_workPackages -->|"partOf"| roadmap_bets
  roadmap_workPackages -->|"milestone"| roadmap_milestones
  roadmap_workPackages_demand -->|"hours.skill"| capacity_skills
  roadmap_workPackages -->|"acceptance.refs"| ANY_ELEMENT
  roadmap_handoffs -->|"workPackage"| roadmap_workPackages
  roadmap_handoffs -->|"trace"| architecture_architecture_contract_provides
  roadmap_handoffs -->|"trace, acceptance.refs"| ANY_ELEMENT
  traceLinks_traceLinks -->|"from"| roadmap_initiatives
  traceLinks_traceLinks -->|"from"| roadmap_bets
  traceLinks_traceLinks -->|"from"| needs_needs
  traceLinks_traceLinks -->|"from"| process_process_flows
  traceLinks_traceLinks -->|"from"| enterprise_applications
  traceLinks_traceLinks -->|"from, to"| ANY_ELEMENT
  traceLinks_traceLinks -->|"to"| architecture_architecture_contract_provides
  traceLinks_traceLinks -->|"to"| enterprise_businessCapabilities
  traceLinks_traceLinks -->|"to"| governance_guardrails
  traceLinks_traceLinks -->|"to"| governance_obligations
  traceLinks_traceLinks -->|"reviewedBy"| architecture_architecture_actors
  traceLinks_traceLinks -->|"reviewedBy"| needs_stakeholders
  classDef any fill:#ffffff,stroke:#888888,color:#444444
  class ANY_ELEMENT any
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class process_process_roles,enterprise_orgUnits,capacity_teams,architecture_architecture_actors,needs_stakeholders,strategy_objectives,strategy_goals,strategy_policies_choices,strategy_options,measures_measures,capacity_skills,architecture_architecture_contract_provides,needs_needs,process_process_flows,enterprise_applications,enterprise_businessCapabilities,governance_guardrails,governance_obligations other
```
<!-- END GENERATED: data-model strategy/roadmap -->

#### Teams, skills and capacity

<!-- BEGIN GENERATED: data-model strategy/capacity -->
```mermaid
flowchart LR
  capacity_intervals["<b>Planning interval</b><br/>intervals[] · PI-…<br/>(required)"]
  capacity_plans["<b>Capacity plan</b><br/>plans[] · CAPP-… (required)"]
  capacity_skills["<b>Skill</b><br/>skills[] · SKILL-…<br/>(required)"]
  capacity_teams["<b>Team</b><br/>teams[] · TEAM-… (required)"]
  process_process_roles["<b>Role</b><br/>roles[] · ROLE-… (required)<br/><i>Process and method</i>"]
  enterprise_orgUnits["<b>Org unit</b><br/>orgUnits[] · ORG-…<br/>(required)<br/><i>Enterprise architecture</i>"]
  architecture_architecture_actors["<b>Actor</b><br/>actors[] · ACT-…<br/><i>Architecture</i>"]
  needs_stakeholders["<b>Stakeholder</b><br/>stakeholders[] · STK-…<br/>(required)"]
  capacity_teams -->|"owner"| process_process_roles
  capacity_teams -->|"owner, parent"| enterprise_orgUnits
  capacity_teams -->|"owner, parent"| capacity_teams
  capacity_teams -->|"owner"| architecture_architecture_actors
  capacity_teams -->|"owner"| needs_stakeholders
  capacity_skills -->|"owner"| process_process_roles
  capacity_skills -->|"owner"| enterprise_orgUnits
  capacity_skills -->|"owner"| capacity_teams
  capacity_skills -->|"owner"| architecture_architecture_actors
  capacity_skills -->|"owner"| needs_stakeholders
  capacity_intervals -->|"owner"| process_process_roles
  capacity_intervals -->|"owner"| enterprise_orgUnits
  capacity_intervals -->|"owner"| capacity_teams
  capacity_intervals -->|"owner"| architecture_architecture_actors
  capacity_intervals -->|"owner"| needs_stakeholders
  capacity_plans -->|"owner"| process_process_roles
  capacity_plans -->|"owner"| enterprise_orgUnits
  capacity_plans -->|"owner, unit"| capacity_teams
  capacity_plans -->|"owner"| architecture_architecture_actors
  capacity_plans -->|"owner"| needs_stakeholders
  capacity_plans -->|"interval"| capacity_intervals
  capacity_plans -->|"hours"| capacity_skills
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class process_process_roles,enterprise_orgUnits,architecture_architecture_actors,needs_stakeholders other
```
<!-- END GENERATED: data-model strategy/capacity -->

### Enterprise architecture

Two optional documents hold the enterprise architecture of a module as checked records:
`enterprise` (capability maps, business capabilities, value streams, data domains, org units
and applications) and `governance` (obligations, principles, policies, guardrails and decision
levels). A module of `kind: library` needs only the catalog and the decisions; it is reference
data that other modules depend on and link to with pinned trace links, and it never names them.
A stage or a clause is a part of its record (`VS-X/STAGE`, `POL-X/1`). A record keeps its
identity in its source tool as `extRef`, and names one accountable owner, a role, org unit,
team, actor or stakeholder. The pictures leave the owner and the common fields out;
[the full data model](docs/data-model-full.md) draws them.

#### Capabilities, value streams and applications

<!-- BEGIN GENERATED: data-model enterprise/capabilities -->
```mermaid
flowchart LR
  enterprise_applications["<b>Application</b><br/>applications[] · APP-…<br/>(required)"]
  enterprise_businessCapabilities["<b>Business capability</b><br/>businessCapabilities[] ·<br/>BCAP-… (required)"]
  enterprise_capabilityMaps["<b>Capability map</b><br/>capabilityMaps[] · BCM-…<br/>(required)"]
  enterprise_dataDomains["<b>Data domain</b><br/>dataDomains[] · DD-…<br/>(required)"]
  enterprise_orgUnits["<b>Org unit</b><br/>orgUnits[] · ORG-…<br/>(required)"]
  enterprise_valueStreams["<b>Value stream</b><br/>valueStreams[] · VS-…<br/>(required)"]
  enterprise_valueStreams_stages["<b>Value stage</b><br/>stages[]"]
  extensions_extensions["<b>Extension</b><br/>extensions[]"]
  process_process_roles["<b>Role</b><br/>roles[] · ROLE-… (required)<br/><i>Process and method</i>"]
  capacity_teams["<b>Team</b><br/>teams[] · TEAM-… (required)<br/><i>Strategy</i>"]
  architecture_architecture_actors["<b>Actor</b><br/>actors[] · ACT-…<br/><i>Architecture</i>"]
  needs_stakeholders["<b>Stakeholder</b><br/>stakeholders[] · STK-…<br/>(required)<br/><i>Strategy</i>"]
  architecture_architecture_contract_provides["<b>Provided item (capability)</b><br/>provides[] · CAP-…<br/><i>Needs and requirements</i>"]
  architecture_architecture_dataObjects["<b>Data object</b><br/>dataObjects[] · DO-…<br/><i>Architecture</i>"]
  ANY_ELEMENT[["Any model element"]]
  enterprise_valueStreams --o|"stages[]"| enterprise_valueStreams_stages
  enterprise_dataDomains -->|"owner"| process_process_roles
  enterprise_dataDomains -->|"owner"| enterprise_orgUnits
  enterprise_dataDomains -->|"owner"| capacity_teams
  enterprise_dataDomains -->|"owner"| architecture_architecture_actors
  enterprise_dataDomains -->|"owner"| needs_stakeholders
  enterprise_businessCapabilities -->|"map"| enterprise_capabilityMaps
  enterprise_businessCapabilities -->|"parent"| enterprise_businessCapabilities
  enterprise_businessCapabilities -->|"collaborators"| process_process_roles
  enterprise_businessCapabilities -->|"collaborators"| enterprise_orgUnits
  enterprise_businessCapabilities -->|"collaborators"| capacity_teams
  enterprise_businessCapabilities -->|"collaborators"| architecture_architecture_actors
  enterprise_businessCapabilities -->|"collaborators"| needs_stakeholders
  enterprise_valueStreams -->|"specialises"| enterprise_valueStreams
  enterprise_valueStreams_stages -->|"enabledBy"| enterprise_businessCapabilities
  enterprise_valueStreams_stages -->|"refines"| enterprise_valueStreams_stages
  enterprise_dataDomains -->|"createdBy, usedBy"| architecture_architecture_contract_provides
  enterprise_dataDomains -->|"createdBy, usedBy"| enterprise_businessCapabilities
  enterprise_orgUnits -->|"parent"| enterprise_orgUnits
  enterprise_applications -->|"usedBy"| enterprise_orgUnits
  enterprise_applications -->|"supports.capability"| enterprise_businessCapabilities
  architecture_architecture_dataObjects -->|"domain"| enterprise_dataDomains
  extensions_extensions -->|"records"| enterprise_businessCapabilities
  extensions_extensions -->|"records"| enterprise_valueStreams
  extensions_extensions -->|"records"| enterprise_valueStreams_stages
  extensions_extensions -->|"records"| enterprise_dataDomains
  extensions_extensions -->|"records"| ANY_ELEMENT
  classDef any fill:#ffffff,stroke:#888888,color:#444444
  class ANY_ELEMENT any
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class process_process_roles,capacity_teams,architecture_architecture_actors,needs_stakeholders,architecture_architecture_contract_provides,architecture_architecture_dataObjects other
```
<!-- END GENERATED: data-model enterprise/capabilities -->

#### Obligations, policies and guardrails

<!-- BEGIN GENERATED: data-model enterprise/rules -->
```mermaid
flowchart LR
  governance_decisionLevels["<b>Decision level</b><br/>decisionLevels[] · DRL-…<br/>(required)"]
  governance_guardrails["<b>Guardrail</b><br/>guardrails[] · GR-…<br/>(required)"]
  governance_obligations["<b>Obligation</b><br/>obligations[] · OBL-…<br/>(required)"]
  governance_policies["<b>Directive policy</b><br/>policies[] · POL-…<br/>(required)"]
  governance_policies_clauses["<b>Policy clause</b><br/>clauses[]"]
  governance_principles["<b>Principle</b><br/>principles[] · PRIN-…<br/>(required)"]
  process_process_roles["<b>Role</b><br/>roles[] · ROLE-… (required)<br/><i>Process and method</i>"]
  enterprise_orgUnits["<b>Org unit</b><br/>orgUnits[] · ORG-…<br/>(required)"]
  capacity_teams["<b>Team</b><br/>teams[] · TEAM-… (required)<br/><i>Strategy</i>"]
  architecture_architecture_actors["<b>Actor</b><br/>actors[] · ACT-…<br/><i>Architecture</i>"]
  needs_stakeholders["<b>Stakeholder</b><br/>stakeholders[] · STK-…<br/>(required)<br/><i>Strategy</i>"]
  process_process_standards["<b>Standard</b><br/>standards[] · STD-…<br/>(required)<br/><i>Process and method</i>"]
  enterprise_businessCapabilities["<b>Business capability</b><br/>businessCapabilities[] ·<br/>BCAP-… (required)"]
  enterprise_valueStreams_stages["<b>Value stage</b><br/>stages[]"]
  enterprise_dataDomains["<b>Data domain</b><br/>dataDomains[] · DD-…<br/>(required)"]
  enterprise_valueStreams["<b>Value stream</b><br/>valueStreams[] · VS-…<br/>(required)"]
  process_process_flows["<b>Process flow</b><br/>flows[] · PROC-… (required)<br/><i>Process and method</i>"]
  process_process_flows_steps["<b>Process step</b><br/>steps[]<br/><i>Process and method</i>"]
  assurance_assurance_controls["<b>Control</b><br/>controls[] · CTRL-…<br/><i>Assurance and security</i>"]
  requirements_requirements["<b>Requirement</b><br/>requirements[] · REQ-…<br/><i>Needs and requirements</i>"]
  ANY_ELEMENT[["Any model element"]]
  decisions_decisions["<b>Decision</b><br/>decisions[] · ADR-…, DEC-…<br/><i>Decisions and governance</i>"]
  governance_policies --o|"clauses[]"| governance_policies_clauses
  governance_guardrails -->|"owner"| process_process_roles
  governance_guardrails -->|"owner"| enterprise_orgUnits
  governance_guardrails -->|"owner"| capacity_teams
  governance_guardrails -->|"owner"| architecture_architecture_actors
  governance_guardrails -->|"owner"| needs_stakeholders
  governance_obligations -->|"catalog"| process_process_standards
  governance_obligations -->|"bindings.capability"| enterprise_businessCapabilities
  governance_obligations -->|"bindings.stage,<br/>inheritedBy.stage,<br/>notInheritedBy.stage"| enterprise_valueStreams_stages
  governance_obligations -->|"dataEffects.dataDomain"| enterprise_dataDomains
  governance_obligations -->|"inheritedBy.valueStream,<br/>notInheritedBy.valueStream"| enterprise_valueStreams
  governance_policies -->|"principles"| governance_principles
  governance_guardrails -->|"implements"| governance_policies
  governance_guardrails -->|"implements"| governance_policies_clauses
  governance_guardrails -->|"standards"| process_process_standards
  governance_guardrails -->|"enforcedBy"| process_process_flows
  governance_guardrails -->|"enforcedBy"| process_process_flows_steps
  governance_guardrails -->|"enforcedBy"| assurance_assurance_controls
  governance_guardrails -->|"enforcedBy"| requirements_requirements
  governance_guardrails -->|"enforcedBy"| ANY_ELEMENT
  governance_decisionLevels -->|"roles"| process_process_roles
  governance_decisionLevels -->|"roles"| enterprise_orgUnits
  governance_decisionLevels -->|"roles"| capacity_teams
  governance_decisionLevels -->|"roles"| architecture_architecture_actors
  governance_decisionLevels -->|"roles"| needs_stakeholders
  decisions_decisions -->|"authority.level"| governance_decisionLevels
  classDef any fill:#ffffff,stroke:#888888,color:#444444
  class ANY_ELEMENT any
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class process_process_roles,enterprise_orgUnits,capacity_teams,architecture_architecture_actors,needs_stakeholders,process_process_standards,enterprise_businessCapabilities,enterprise_valueStreams_stages,enterprise_dataDomains,enterprise_valueStreams,process_process_flows,process_process_flows_steps,assurance_assurance_controls,requirements_requirements,decisions_decisions other
```
<!-- END GENERATED: data-model enterprise/rules -->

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
  doc_requirements["<b>Requirements document</b><br/>requirements"]
  architecture_architecture_functionalUnits["<b>Functional unit</b><br/>functionalUnits[] · FU-…<br/><i>Architecture</i>"]
  ANY_ELEMENT[["Any model element"]]
  architecture_architecture_referencedElements["<b>Referenced element</b><br/>referencedElements[] · REF-…<br/><i>Architecture</i>"]
  ANY_TERM[["Any catalog term"]]
  behavior_behavior_machines_variables["<b>Machine variable</b><br/>variables[]<br/><i>Behavior and formal<br/>verification</i>"]
  behavior_behavior_events["<b>Event</b><br/>events[] · EVT-…<br/><i>Behavior and formal<br/>verification</i>"]
  catalog_catalog_events["<b>Event term</b><br/>events[] · EVT-…<br/><i>Vocabulary</i>"]
  architecture_architecture_composition_satisfactions["<b>Satisfaction</b><br/>satisfactions[]<br/><i>Composition across<br/>repositories</i>"]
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
  architecture_architecture_composition_satisfactions -->|"need (alias::ID)"| architecture_architecture_contract_requires
  architecture_architecture_composition_satisfactions -->|"by (alias::ID)"| architecture_architecture_contract_provides
  requirements_requirements -->|"text names terms (EARS lint)"| ANY_TERM
  classDef any fill:#ffffff,stroke:#888888,color:#444444
  class ANY_ELEMENT,ANY_TERM any
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class doc_requirements,architecture_architecture_functionalUnits,architecture_architecture_referencedElements,behavior_behavior_machines_variables,behavior_behavior_events,catalog_catalog_events,architecture_architecture_composition_satisfactions other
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
  catalog_catalog_dataTerms["<b>Data term</b><br/>dataTerms[] · DATA-…<br/><i>Vocabulary</i>"]
  architecture_architecture_hardwareInterfaces["<b>Hardware interface</b><br/>hardwareInterfaces[] ·<br/>HWIF-…"]
  behavior_behavior_relationships["<b>Typed relationship</b><br/>relationships[]<br/><i>Behavior and formal<br/>verification</i>"]
  enterprise_dataDomains["<b>Data domain</b><br/>dataDomains[] · DD-…<br/>(required)<br/><i>Enterprise architecture</i>"]
  architecture_architecture_functionalUnits -->|"group"| architecture_architecture_functionalGroups
  architecture_architecture_interfaces -->|"owner"| architecture_architecture_functionalUnits
  architecture_architecture_interfaces -->|"owner"| architecture_architecture_referencedElements
  architecture_architecture_dataObjects -.->|"termRef (not checked)"| catalog_catalog_dataTerms
  architecture_architecture_interfaces -->|"carriedBy"| architecture_architecture_hardwareInterfaces
  behavior_behavior_relationships -->|"from"| architecture_architecture_functionalUnits
  behavior_behavior_relationships -->|"from"| architecture_architecture_actors
  behavior_behavior_relationships -->|"to"| architecture_architecture_interfaces
  behavior_behavior_relationships -->|"to"| architecture_architecture_dataObjects
  architecture_architecture_dataObjects -->|"domain"| enterprise_dataDomains
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class catalog_catalog_dataTerms,architecture_architecture_hardwareInterfaces,behavior_behavior_relationships,enterprise_dataDomains other
```
<!-- END GENERATED: data-model architecture/structure -->

#### Deployment and hardware

<!-- BEGIN GENERATED: data-model architecture/deployment -->
```mermaid
flowchart LR
  architecture_architecture_deployment_placements["<b>Placement</b><br/>placements[]"]
  architecture_architecture_deployment_variants["<b>Deployment variant</b><br/>variants[]"]
  architecture_architecture_deploymentTargets["<b>Deployment target</b><br/>deploymentTargets[] · DEP-…"]
  architecture_architecture_hardwareInterfaces["<b>Hardware interface</b><br/>hardwareInterfaces[] ·<br/>HWIF-…"]
  architecture_architecture_hardwareItems["<b>Hardware item</b><br/>hardwareItems[] · HW-…"]
  architecture_architecture_functionalUnits["<b>Functional unit</b><br/>functionalUnits[] · FU-…"]
  ANY_ELEMENT[["Any model element"]]
  architecture_architecture_interfaces["<b>Interface</b><br/>interfaces[] · IF-…"]
  architecture_architecture_dataObjects["<b>Data object</b><br/>dataObjects[] · DO-…"]
  architecture_architecture_functionalGroups["<b>Functional group</b><br/>functionalGroups[] · FG-…"]
  architecture_architecture_deployment_variants --o|"placements[]"| architecture_architecture_deployment_placements
  architecture_architecture_hardwareItems -->|"hosts"| architecture_architecture_functionalUnits
  architecture_architecture_hardwareItems -->|"hosts"| architecture_architecture_deploymentTargets
  architecture_architecture_hardwareItems -->|"hosts"| ANY_ELEMENT
  architecture_architecture_hardwareInterfaces -->|"from, to"| architecture_architecture_hardwareItems
  architecture_architecture_hardwareInterfaces -->|"softwareInterfaceRef"| architecture_architecture_interfaces
  architecture_architecture_hardwareInterfaces -->|"dataObjects"| architecture_architecture_dataObjects
  architecture_architecture_deployment_placements -->|"place,<br/>architecture:architecture.<br/>deployment.variants.<br/>placements.place"| architecture_architecture_functionalUnits
  architecture_architecture_deployment_placements -->|"place,<br/>architecture:architecture.<br/>deployment.variants.<br/>placements.place"| architecture_architecture_functionalGroups
  architecture_architecture_deployment_placements -->|"on,<br/>architecture:architecture.<br/>deployment.variants.<br/>placements.on"| architecture_architecture_deploymentTargets
  architecture_architecture_deployment_placements -->|"on,<br/>architecture:architecture.<br/>deployment.variants.<br/>placements.on"| architecture_architecture_hardwareItems
  classDef any fill:#ffffff,stroke:#888888,color:#444444
  class ANY_ELEMENT any
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class architecture_architecture_functionalUnits,architecture_architecture_interfaces,architecture_architecture_dataObjects,architecture_architecture_functionalGroups other
```
<!-- END GENERATED: data-model architecture/deployment -->

**Layers and placement.** A product states on each functional unit what is
its own: `stackLayer` (hardware, hal, os, middleware or application), the
continuum tiers it can run on (`deployableTo`: constrained-device,
smart-device, on-prem-dc, access-edge, regional-edge, central-dc, the LF Edge
continuum) and a `defaultContinuum`. Where a unit runs is the deployment of
the project: hosts state their `continuum`, and `architecture.deployment`
places units, or every unit of a group, on hosts, outside a variant or per
named variant (on-prem, cloud). A composing project places the units of the
products it composes (`alias::FG-*`) on its own hosts;
`engmodel.UnitPlacements(bundle, variant)` composes the bundle and gives each
unit's hosts, tiers and where the answer comes from (ADR-EMG-335).

```yaml
# product: architecture.functionalUnits
- {id: FU-FLEET-API, group: FG-FLEET, stackLayer: application, deployableTo: [on-prem-dc, central-dc], defaultContinuum: central-dc}
# project: architecture.deployment
variants:
- id: on-prem
  default: true
  placements:
  - {place: fleet::FG-FLEET, on: DEP-SITE-SERVER}
- id: cloud
  placements:
  - {place: fleet::FG-FLEET, on: DEP-CLOUD-EU}
  - {place: fleet::FU-FLEET-UI, on: [DEP-KIOSK, DEP-CLOUD-EU]}
```

#### SysML v2 semantic content

<!-- BEGIN GENERATED: data-model architecture/semantics -->
```mermaid
flowchart LR
  architecture_architecture_semantics_elements["<b>Semantic element</b><br/>elements[]"]
  architecture_architecture_semantics_imports["<b>Semantic import</b><br/>imports[]"]
  architecture_architecture_semantics_relationships["<b>Semantic relationship</b><br/>relationships[]"]
  doc_architecture["<b>Architecture document</b><br/>architecture"]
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
  requirements_requirements["<b>Requirement</b><br/>requirements[] · REQ-…<br/><i>Needs and requirements</i>"]
  architecture_architecture_actors["<b>Actor</b><br/>actors[] · ACT-…<br/><i>Architecture</i>"]
  architecture_architecture_functionalUnits["<b>Functional unit</b><br/>functionalUnits[] · FU-…<br/><i>Architecture</i>"]
  ANY_ELEMENT[["Any model element"]]
  architecture_architecture_dataObjects["<b>Data object</b><br/>dataObjects[] · DO-…<br/><i>Architecture</i>"]
  assurance_assurance_threatScenarios["<b>Threat scenario</b><br/>threatScenarios[] · TS-…<br/><i>Assurance and security</i>"]
  architecture_architecture_interfaces["<b>Interface</b><br/>interfaces[] · IF-…<br/><i>Architecture</i>"]
  assurance_assurance_trustBoundaries["<b>Trust boundary</b><br/>trustBoundaries[] · TB-…<br/><i>Assurance and security</i>"]
  catalog_catalog_events["<b>Event term</b><br/>events[] · EVT-…<br/><i>Vocabulary</i>"]
  behavior_behavior_flows --o|"steps[]"| behavior_behavior_flows_steps
  behavior_behavior_events -->|"requirements"| requirements_requirements
  behavior_behavior_flows -->|"sourceRef"| architecture_architecture_actors
  behavior_behavior_flows -->|"sourceRef, destinationRef"| architecture_architecture_functionalUnits
  behavior_behavior_flows -->|"sourceRef, destinationRef"| ANY_ELEMENT
  behavior_behavior_flows -->|"dataRefs"| architecture_architecture_dataObjects
  behavior_behavior_flows -->|"threats"| assurance_assurance_threatScenarios
  behavior_behavior_flows -->|"entry, exits"| behavior_behavior_flows_steps
  behavior_behavior_flows_steps -->|"ref"| architecture_architecture_functionalUnits
  behavior_behavior_flows_steps -->|"ref, raises"| behavior_behavior_events
  behavior_behavior_flows_steps -->|"ref, sourceRef,<br/>destinationRef"| ANY_ELEMENT
  behavior_behavior_flows_steps -->|"interfaceRef"| architecture_architecture_interfaces
  behavior_behavior_flows_steps -->|"dataRefs"| architecture_architecture_dataObjects
  behavior_behavior_flows_steps -.->|"dataIn, dataOut (not<br/>checked)"| architecture_architecture_dataObjects
  behavior_behavior_flows_steps -->|"trustBoundaryRef"| assurance_assurance_trustBoundaries
  behavior_behavior_flows_steps -->|"next, onError"| behavior_behavior_flows_steps
  behavior_behavior_flows_steps -->|"raises"| catalog_catalog_events
  classDef any fill:#ffffff,stroke:#888888,color:#444444
  class ANY_ELEMENT any
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class requirements_requirements,architecture_architecture_actors,architecture_architecture_functionalUnits,architecture_architecture_dataObjects,assurance_assurance_threatScenarios,architecture_architecture_interfaces,assurance_assurance_trustBoundaries,catalog_catalog_events other
```
<!-- END GENERATED: data-model behavior/flows -->

**Conditions of a fork.** A `next` entry is a step ID or a way with its
condition, so a reader of a fork sees which way is taken when (ADR-EMG-334):

```yaml
next:
- {to: led-switched, when: led on or led off}
- {to: button-read, when: button}
- {to: line-answered, otherwise: true}
```

A condition on the one way out of a step is `flow_condition_single_way`, two
ways with the same condition `flow_condition_duplicate`, and a way without a
condition at a fork whose other ways have one `flow_condition_partial`.

**Events a step raises.** A step lists in `raises` the events (`EVT-*`, of
`behavior.events` or `catalog.events`) that happen with it, so the state
machines can follow a scenario (ADR-EMG-336):

```yaml
- id: alarm
  ref: FU-ALARM
  raises: [EVT-TEMP-HIGH]
  next: [ack]
```

`engmodel.FlowPath(bundle, flow, choices)` gives the path of the ways chosen
at the forks, and `engmodel.ReplayFlow(bundle, flow, path)` replays the
machines along it: per step, the state of every machine before and after, the
transitions taken (guards are not evaluated) and the events no machine
handles in its state. A raises entry that names no event is
`raises_unknown_event`, a raised event no transition has as `on`
`raised_event_unhandled`, and, once a model writes raises, a transition on an
event no step raises `transition_unreached`; the three are warnings in v0.22.

#### Typed relationships

<!-- BEGIN GENERATED: data-model behavior/relationships -->
```mermaid
flowchart LR
  behavior_behavior_relationships["<b>Typed relationship</b><br/>relationships[]<br/>type: contains, calls,<br/>publishes, subscribes,<br/>reads, writes, streams,<br/>allocated_to, deployed_to,<br/>satisfies, verified_by,<br/>depends_on, interacts_with,<br/>targets, implements,<br/>guarded_by, mitigated_by,<br/>bounded_by"]
  architecture_architecture_functionalUnits["<b>Functional unit</b><br/>functionalUnits[] · FU-…<br/><i>Architecture</i>"]
  architecture_architecture_actors["<b>Actor</b><br/>actors[] · ACT-…<br/><i>Architecture</i>"]
  assurance_assurance_attackVectors["<b>Attack vector</b><br/>attackVectors[] · AV-…<br/><i>Assurance and security</i>"]
  behavior_behavior_machines_states["<b>State</b><br/>states[] · STATE-…"]
  ANY_ELEMENT[["Any model element"]]
  architecture_architecture_interfaces["<b>Interface</b><br/>interfaces[] · IF-…<br/><i>Architecture</i>"]
  architecture_architecture_dataObjects["<b>Data object</b><br/>dataObjects[] · DO-…<br/><i>Architecture</i>"]
  assurance_assurance_controls["<b>Control</b><br/>controls[] · CTRL-…<br/><i>Assurance and security</i>"]
  assurance_assurance_trustBoundaries["<b>Trust boundary</b><br/>trustBoundaries[] · TB-…<br/><i>Assurance and security</i>"]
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
  class architecture_architecture_functionalUnits,architecture_architecture_actors,assurance_assurance_attackVectors,behavior_behavior_machines_states,architecture_architecture_interfaces,architecture_architecture_dataObjects,assurance_assurance_controls,assurance_assurance_trustBoundaries other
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
  requirements_requirements["<b>Requirement</b><br/>requirements[] · REQ-…<br/><i>Needs and requirements</i>"]
  behavior_behavior_relationships["<b>Typed relationship</b><br/>relationships[]"]
  architecture_architecture_functionalUnits["<b>Functional unit</b><br/>functionalUnits[] · FU-…<br/><i>Architecture</i>"]
  behavior_behavior_events["<b>Event</b><br/>events[] · EVT-…"]
  derived_quint_module(["<b>Quint module</b><br/>engquint generate,<br/>generated/quint/"])
  catalog_catalog_states["<b>State term</b><br/>states[] · STATE-…<br/><i>Vocabulary</i>"]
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
  class requirements_requirements,behavior_behavior_relationships,architecture_architecture_functionalUnits,behavior_behavior_events,derived_quint_module,catalog_catalog_states other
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
  kind_parametric{{"<b>kind: parametric</b><br/>a quantity with limits;<br/>needs quantity"}}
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
  requirements_requirements -->|"kind"| kind_parametric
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
  kind_parametric -->|"analysis or test, no machine"| derived_test
  classDef any fill:#ffffff,stroke:#888888,color:#444444
  class ANY_TERM any
  classDef derived fill:#e3eefb,stroke:#3d6fb0,color:#111111
  class derived_quint_module,derived_quint_results,derived_formal_evidence,kind_reaction,kind_invariant,kind_bounded_response,kind_liveness,kind_relational,kind_parametric derived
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
  architecture_architecture_interfaces["<b>Interface</b><br/>interfaces[] · IF-…<br/><i>Architecture</i>"]
  ANY_ELEMENT[["Any model element"]]
  architecture_architecture_functionalUnits["<b>Functional unit</b><br/>functionalUnits[] · FU-…<br/><i>Architecture</i>"]
  behavior_behavior_flows["<b>Flow</b><br/>flows[] · FLOW-…<br/><i>Behavior and formal<br/>verification</i>"]
  assurance_assurance_risks["<b>Risk</b><br/>risks[] · RISK-…"]
  architecture_architecture_actors["<b>Actor</b><br/>actors[] · ACT-…<br/><i>Architecture</i>"]
  decisions_decisions["<b>Decision</b><br/>decisions[] · ADR-…, DEC-…<br/><i>Decisions and governance</i>"]
  requirements_requirements["<b>Requirement</b><br/>requirements[] · REQ-…<br/><i>Needs and requirements</i>"]
  derived_test(["<b>Test</b><br/>code scan, CODE-PATH--NAME<br/><i>Code and verification<br/>evidence</i>"])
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
  assurance_assurance_threatScenarios -->|"owner, acceptedBy.actor"| architecture_architecture_actors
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
  class architecture_architecture_interfaces,architecture_architecture_functionalUnits,behavior_behavior_flows,assurance_assurance_risks,architecture_architecture_actors,decisions_decisions,requirements_requirements,derived_test other
```
<!-- END GENERATED: data-model assurance/threats -->

#### Risks, plans and trust boundaries

<!-- BEGIN GENERATED: data-model assurance/risks -->
```mermaid
flowchart LR
  assurance_assurance_poamItems["<b>POA&M item</b><br/>poamItems[] · POAM-…"]
  assurance_assurance_risks["<b>Risk</b><br/>risks[] · RISK-…"]
  assurance_assurance_trustBoundaries["<b>Trust boundary</b><br/>trustBoundaries[] · TB-…"]
  ANY_ELEMENT[["Any model element"]]
  assurance_assurance_controls["<b>Control</b><br/>controls[] · CTRL-…"]
  assurance_assurance_attackVectors["<b>Attack vector</b><br/>attackVectors[] · AV-…"]
  assurance_assurance_threatScenarios["<b>Threat scenario</b><br/>threatScenarios[] · TS-…"]
  engmod_yml_dependencies["<b>Dependency</b><br/>dependencies[]<br/><i>Composition across<br/>repositories</i>"]
  architecture_architecture_actors["<b>Actor</b><br/>actors[] · ACT-…<br/><i>Architecture</i>"]
  decisions_decisions["<b>Decision</b><br/>decisions[] · ADR-…, DEC-…<br/><i>Decisions and governance</i>"]
  architecture_architecture_functionalUnits["<b>Functional unit</b><br/>functionalUnits[] · FU-…<br/><i>Architecture</i>"]
  assurance_assurance_risks -->|"appliesTo"| ANY_ELEMENT
  assurance_assurance_risks -->|"relatedControls"| assurance_assurance_controls
  assurance_assurance_risks -->|"attackVectors"| assurance_assurance_attackVectors
  assurance_assurance_risks -->|"threatScenarios"| assurance_assurance_threatScenarios
  assurance_assurance_risks -->|"dependencies"| engmod_yml_dependencies
  assurance_assurance_risks -->|"owner, acceptedBy.actor"| architecture_architecture_actors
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
  class assurance_assurance_controls,assurance_assurance_attackVectors,assurance_assurance_threatScenarios,engmod_yml_dependencies,architecture_architecture_actors,decisions_decisions,architecture_architecture_functionalUnits other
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
  assurance_assurance_controls["<b>Control</b><br/>controls[] · CTRL-…<br/><i>Assurance and security</i>"]
  ANY_ELEMENT[["Any model element"]]
  architecture_architecture_actors["<b>Actor</b><br/>actors[] · ACT-…<br/><i>Architecture</i>"]
  compliance_compliance_mappings -->|"profileRef"| compliance_compliance_profiles
  compliance_compliance_mappings -->|"modelControlRef"| assurance_assurance_controls
  compliance_compliance_mappings -->|"appliesTo"| ANY_ELEMENT
  compliance_compliance_mappings -->|"responsibleRoles"| architecture_architecture_actors
  classDef any fill:#ffffff,stroke:#888888,color:#444444
  class ANY_ELEMENT any
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class assurance_assurance_controls,architecture_architecture_actors other
```
<!-- END GENERATED: data-model compliance/compliance -->

### Decisions and governance

This records who decided what, and on which evidence. An acceptance is a person's own words
in an `acceptedBy` record. The engine's editing tool refuses to write one, and an acceptance
by an AI agent or a bot is an error, unless the owner turns on the AI decides option for
decisions (ADR-EMG-301). The life-cycle tier sets how strict the checks are: at `poc` many
rules only warn, and at `product` and `operational` most of them are errors.

<!-- BEGIN GENERATED: data-model governance/governance -->
```mermaid
flowchart LR
  decisions_decisions["<b>Decision</b><br/>decisions[] · ADR-…, DEC-…"]
  engmod_yml_codeCoverage_exempt["<b>Code coverage exemption</b><br/>exempt[]"]
  engmod_yml_health["<b>Code health policy</b><br/>health"]
  engmod_yml_health_waivers["<b>Health waiver</b><br/>waivers[]"]
  engmod_yml_lifecycle["<b>Life-cycle tier</b><br/>lifecycle<br/>tier: poc, prototype, mvp,<br/>product, operational"]
  file_engmod_yml["<b>Manifest</b><br/>yml<br/><i>Composition across<br/>repositories</i>"]
  assurance_assurance_threatScenarios["<b>Threat scenario</b><br/>threatScenarios[] · TS-…<br/><i>Assurance and security</i>"]
  assurance_assurance_risks["<b>Risk</b><br/>risks[] · RISK-…<br/><i>Assurance and security</i>"]
  architecture_architecture_actors["<b>Actor</b><br/>actors[] · ACT-…<br/><i>Architecture</i>"]
  ANY_ELEMENT[["Any model element"]]
  electronics_electronics_constraints["<b>Layout constraint</b><br/>constraints[] · CON-…<br/>(required)<br/><i>Electronics</i>"]
  electronics_electronics_parts["<b>Part</b><br/>parts[] · PART-… (required)<br/><i>Electronics</i>"]
  strategy_strategies["<b>Strategy</b><br/>strategies[] · STRAT-…<br/>(required)<br/><i>Strategy</i>"]
  governance_decisionLevels["<b>Decision level</b><br/>decisionLevels[] · DRL-…<br/>(required)<br/><i>Enterprise architecture</i>"]
  process_process_roles["<b>Role</b><br/>roles[] · ROLE-… (required)<br/><i>Process and method</i>"]
  enterprise_orgUnits["<b>Org unit</b><br/>orgUnits[] · ORG-…<br/>(required)<br/><i>Enterprise architecture</i>"]
  capacity_teams["<b>Team</b><br/>teams[] · TEAM-… (required)<br/><i>Strategy</i>"]
  needs_stakeholders["<b>Stakeholder</b><br/>stakeholders[] · STK-…<br/>(required)<br/><i>Strategy</i>"]
  qualification_qualification_bases["<b>Certification basis</b><br/>bases[] · CB-… (required)<br/><i>Hardware qualification</i>"]
  qualification_qualification_profiles["<b>Environment profile</b><br/>profiles[] · ENV-…<br/>(required)<br/><i>Hardware qualification</i>"]
  file_engmod_yml --o|"codeCoverage.exempt[]"| engmod_yml_codeCoverage_exempt
  file_engmod_yml --o|"health"| engmod_yml_health
  file_engmod_yml --o|"lifecycle"| engmod_yml_lifecycle
  engmod_yml_health --o|"waivers[]"| engmod_yml_health_waivers
  assurance_assurance_threatScenarios -->|"acceptedBy.decisionRef"| decisions_decisions
  assurance_assurance_risks -->|"acceptedBy.decisionRef"| decisions_decisions
  decisions_decisions -->|"acceptedBy.decisionRef,<br/>supersededBy"| decisions_decisions
  decisions_decisions -->|"acceptedBy.actor,<br/>authority.decider"| architecture_architecture_actors
  engmod_yml_lifecycle -->|"tierDecision"| decisions_decisions
  engmod_yml_health -->|"policyDecision,<br/>baseline.decision"| decisions_decisions
  engmod_yml_health_waivers -->|"decision"| decisions_decisions
  engmod_yml_codeCoverage_exempt -->|"decision"| decisions_decisions
  engmod_yml_codeCoverage_exempt -->|"id"| ANY_ELEMENT
  electronics_electronics_constraints -->|"reasons"| decisions_decisions
  electronics_electronics_parts -->|"lifecycleDecision"| decisions_decisions
  strategy_strategies -->|"decision"| decisions_decisions
  decisions_decisions -->|"authority.level"| governance_decisionLevels
  decisions_decisions -->|"authority.decider"| process_process_roles
  decisions_decisions -->|"authority.decider"| enterprise_orgUnits
  decisions_decisions -->|"authority.decider"| capacity_teams
  decisions_decisions -->|"authority.decider"| needs_stakeholders
  decisions_decisions -.->|"supersedes (not checked)"| decisions_decisions
  qualification_qualification_bases -->|"derating,<br/>partsPolicy.decision"| decisions_decisions
  qualification_qualification_profiles -->|"conditions.decision"| decisions_decisions
  classDef any fill:#ffffff,stroke:#888888,color:#444444
  class ANY_ELEMENT any
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class file_engmod_yml,assurance_assurance_threatScenarios,assurance_assurance_risks,architecture_architecture_actors,electronics_electronics_constraints,electronics_electronics_parts,strategy_strategies,governance_decisionLevels,process_process_roles,enterprise_orgUnits,capacity_teams,needs_stakeholders,qualification_qualification_bases,qualification_qualification_profiles other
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
  process_process_flows_steps_standards["<b>Standard mapping</b><br/>standards[]"]
  enterprise_valueStreams_stages["<b>Value stage</b><br/>stages[]<br/><i>Enterprise architecture</i>"]
  architecture_architecture_contract_provides["<b>Provided item (capability)</b><br/>provides[] · CAP-…<br/><i>Needs and requirements</i>"]
  enterprise_businessCapabilities["<b>Business capability</b><br/>businessCapabilities[] ·<br/>BCAP-… (required)<br/><i>Enterprise architecture</i>"]
  governance_guardrails["<b>Guardrail</b><br/>guardrails[] · GR-…<br/>(required)<br/><i>Enterprise architecture</i>"]
  process_process_standards["<b>Standard</b><br/>standards[] · STD-…<br/>(required)"]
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
  process_process_flows -->|"realizes"| enterprise_valueStreams_stages
  process_process_flows_steps -->|"uses"| architecture_architecture_contract_provides
  process_process_flows_steps -->|"uses"| enterprise_businessCapabilities
  process_process_flows_steps -->|"follows"| governance_guardrails
  process_process_flows_steps -->|"cites"| process_process_standards
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class process_process_flows_steps_standards,enterprise_valueStreams_stages,architecture_architecture_contract_provides,enterprise_businessCapabilities,governance_guardrails,process_process_standards other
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
  process_process_flows_steps["<b>Process step</b><br/>steps[]"]
  process_process_artifactTypes["<b>Artifact type</b><br/>artifactTypes[] · ATY-…<br/>(required)"]
  process_process_roles["<b>Role</b><br/>roles[] · ROLE-… (required)"]
  process_process_flows["<b>Process flow</b><br/>flows[] · PROC-… (required)"]
  process_process_tools["<b>Tool</b><br/>tools[] · TOOL-… (required)"]
  enterprise_orgUnits["<b>Org unit</b><br/>orgUnits[] · ORG-…<br/>(required)<br/><i>Enterprise architecture</i>"]
  capacity_teams["<b>Team</b><br/>teams[] · TEAM-… (required)<br/><i>Strategy</i>"]
  architecture_architecture_actors["<b>Actor</b><br/>actors[] · ACT-…<br/><i>Architecture</i>"]
  needs_stakeholders["<b>Stakeholder</b><br/>stakeholders[] · STK-…<br/>(required)<br/><i>Strategy</i>"]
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
  process_process_standards -->|"owner"| process_process_roles
  process_process_standards -->|"owner"| enterprise_orgUnits
  process_process_standards -->|"owner"| capacity_teams
  process_process_standards -->|"owner"| architecture_architecture_actors
  process_process_standards -->|"owner"| needs_stakeholders
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class process_process_flows_steps,process_process_artifactTypes,process_process_roles,process_process_flows,process_process_tools,enterprise_orgUnits,capacity_teams,architecture_architecture_actors,needs_stakeholders other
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
  engmod_yml_codeCoverage_exempt["<b>Code coverage exemption</b><br/>exempt[]<br/><i>Decisions and governance</i>"]
  engmod_yml_health["<b>Code health policy</b><br/>health<br/><i>Decisions and governance</i>"]
  engmod_yml_lifecycle["<b>Life-cycle tier</b><br/>lifecycle<br/><i>Decisions and governance</i>"]
  architecture_architecture_contract_requires["<b>Required item</b><br/>requires[] · NEED-…<br/><i>Needs and requirements</i>"]
  architecture_architecture_contract_provides["<b>Provided item (capability)</b><br/>provides[] · CAP-…<br/><i>Needs and requirements</i>"]
  architecture_architecture_hardwareItems["<b>Hardware item</b><br/>hardwareItems[] · HW-…<br/><i>Architecture</i>"]
  ANY_ELEMENT[["Any model element"]]
  requirements_requirements["<b>Requirement</b><br/>requirements[] · REQ-…<br/><i>Needs and requirements</i>"]
  views_views["<b>View</b><br/>views[] · VIEW-…<br/><i>Views and documents</i>"]
  process_process_flows["<b>Process flow</b><br/>flows[] · PROC-… (required)<br/><i>Process and method</i>"]
  method_method_bindings["<b>Method binding</b><br/>bindings[] · MB-… (required)<br/><i>Process and method</i>"]
  strategy_goals["<b>Goal</b><br/>goals[] · GOAL-… (required)<br/><i>Strategy</i>"]
  strategy_objectives["<b>Objective</b><br/>objectives[] · OBJ-…<br/>(required)<br/><i>Strategy</i>"]
  roadmap_initiatives["<b>Initiative</b><br/>initiatives[] · INI-…<br/>(required)<br/><i>Strategy</i>"]
  architecture_architecture_contract_assumptions["<b>Assumption of use</b><br/>assumptions[] · AOU-…<br/>(required)<br/><i>Needs and requirements</i>"]
  assurance_assurance_controls["<b>Control</b><br/>controls[] · CTRL-…<br/><i>Assurance and security</i>"]
  assurance_assurance_controlVerifications["<b>Control verification</b><br/>controlVerifications[] ·<br/>CV-…<br/><i>Assurance and security</i>"]
  derived_test(["<b>Test</b><br/>code scan, CODE-PATH--NAME<br/><i>Code and verification<br/>evidence</i>"])
  architecture_architecture_actors["<b>Actor</b><br/>actors[] · ACT-…<br/><i>Architecture</i>"]
  enterprise_businessCapabilities["<b>Business capability</b><br/>businessCapabilities[] ·<br/>BCAP-… (required)<br/><i>Enterprise architecture</i>"]
  enterprise_valueStreams["<b>Value stream</b><br/>valueStreams[] · VS-…<br/>(required)<br/><i>Enterprise architecture</i>"]
  enterprise_dataDomains["<b>Data domain</b><br/>dataDomains[] · DD-…<br/>(required)<br/><i>Enterprise architecture</i>"]
  enterprise_applications["<b>Application</b><br/>applications[] · APP-…<br/>(required)<br/><i>Enterprise architecture</i>"]
  governance_obligations["<b>Obligation</b><br/>obligations[] · OBL-…<br/>(required)<br/><i>Enterprise architecture</i>"]
  governance_policies["<b>Directive policy</b><br/>policies[] · POL-…<br/>(required)<br/><i>Enterprise architecture</i>"]
  governance_guardrails["<b>Guardrail</b><br/>guardrails[] · GR-…<br/>(required)<br/><i>Enterprise architecture</i>"]
  governance_decisionLevels["<b>Decision level</b><br/>decisionLevels[] · DRL-…<br/>(required)<br/><i>Enterprise architecture</i>"]
  file_engmod_work_yml --o|"replacements[]"| engmod_work_yml_replacements
  file_engmod_yml --o|"codeCoverage.exempt[]"| engmod_yml_codeCoverage_exempt
  file_engmod_yml --o|"dependencies[]"| engmod_yml_dependencies
  file_engmod_yml --o|"health"| engmod_yml_health
  file_engmod_yml --o|"lifecycle"| engmod_yml_lifecycle
  file_engmod_yml --o|"module"| engmod_yml_module
  file_engmod_yml --o|"publications[]"| engmod_yml_publications
  architecture_architecture_composition_subsystems -->|"dependency (alias::ID)"| engmod_yml_dependencies
  architecture_architecture_composition_subsystems -->|"publication (alias::ID)"| engmod_yml_publications
  architecture_architecture_composition_satisfactions -->|"need (alias::ID)"| architecture_architecture_contract_requires
  architecture_architecture_composition_satisfactions -->|"by (alias::ID)"| architecture_architecture_contract_provides
  architecture_architecture_composition_satisfactions -->|"by (alias::ID)"| architecture_architecture_hardwareItems
  engmod_yml_dependencies -->|"publications (alias::ID)"| engmod_yml_publications
  engmod_work_yml_replacements -->|"module (alias::ID)"| engmod_yml_dependencies
  engmod_yml_publications -->|"architecture, behavior,<br/>assurance, compliance,<br/>requirements, views,<br/>process, strategy,<br/>enterprise, governance<br/>(alias::ID)"| ANY_ELEMENT
  engmod_yml_publications -->|"requirements (alias::ID)"| requirements_requirements
  engmod_yml_publications -->|"views (alias::ID)"| views_views
  engmod_yml_publications -->|"process (alias::ID)"| process_process_flows
  engmod_yml_publications -->|"method (alias::ID)"| method_method_bindings
  engmod_yml_publications -->|"strategy (alias::ID)"| strategy_goals
  engmod_yml_publications -->|"strategy (alias::ID)"| strategy_objectives
  engmod_yml_publications -->|"strategy (alias::ID)"| roadmap_initiatives
  reqLinks_reqLinks -->|"parent, evidence"| requirements_requirements
  reqLinks_reqLinks -->|"child"| architecture_architecture_contract_provides
  reqLinks_reqLinks -->|"child"| architecture_architecture_contract_assumptions
  reqLinks_reqLinks -->|"evidence"| assurance_assurance_controls
  reqLinks_reqLinks -->|"evidence"| assurance_assurance_controlVerifications
  reqLinks_reqLinks -->|"evidence"| derived_test
  reqLinks_reqLinks -->|"reviewedBy"| architecture_architecture_actors
  engmod_yml_publications -->|"enterprise (alias::ID)"| enterprise_businessCapabilities
  engmod_yml_publications -->|"enterprise (alias::ID)"| enterprise_valueStreams
  engmod_yml_publications -->|"enterprise (alias::ID)"| enterprise_dataDomains
  engmod_yml_publications -->|"enterprise (alias::ID)"| enterprise_applications
  engmod_yml_publications -->|"governance (alias::ID)"| governance_obligations
  engmod_yml_publications -->|"governance (alias::ID)"| governance_policies
  engmod_yml_publications -->|"governance (alias::ID)"| governance_guardrails
  engmod_yml_publications -->|"governance (alias::ID)"| governance_decisionLevels
  derived_lock -->|"pins"| engmod_yml_dependencies
  classDef any fill:#ffffff,stroke:#888888,color:#444444
  class ANY_ELEMENT any
  classDef derived fill:#e3eefb,stroke:#3d6fb0,color:#111111
  class derived_lock derived
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class engmod_yml_codeCoverage_exempt,engmod_yml_health,engmod_yml_lifecycle,architecture_architecture_contract_requires,architecture_architecture_contract_provides,architecture_architecture_hardwareItems,requirements_requirements,views_views,process_process_flows,method_method_bindings,strategy_goals,strategy_objectives,roadmap_initiatives,architecture_architecture_contract_assumptions,assurance_assurance_controls,assurance_assurance_controlVerifications,derived_test,architecture_architecture_actors,enterprise_businessCapabilities,enterprise_valueStreams,enterprise_dataDomains,enterprise_applications,governance_obligations,governance_policies,governance_guardrails,governance_decisionLevels other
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
  architecture_architecture_functionalUnits["<b>Functional unit</b><br/>functionalUnits[] · FU-…<br/><i>Architecture</i>"]
  ANY_ELEMENT[["Any model element"]]
  architecture_architecture_actors["<b>Actor</b><br/>actors[] · ACT-…<br/><i>Architecture</i>"]
  architecture_architecture_functionalGroups["<b>Functional group</b><br/>functionalGroups[] · FG-…<br/><i>Architecture</i>"]
  architecture_architecture_referencedElements["<b>Referenced element</b><br/>referencedElements[] · REF-…<br/><i>Architecture</i>"]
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
  class architecture_architecture_functionalUnits,architecture_architecture_actors,architecture_architecture_functionalGroups,architecture_architecture_referencedElements other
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
  requirements_requirements["<b>Requirement</b><br/>requirements[] · REQ-…<br/><i>Needs and requirements</i>"]
  architecture_architecture_functionalUnits["<b>Functional unit</b><br/>functionalUnits[] · FU-…<br/><i>Architecture</i>"]
  ANY_ELEMENT[["Any model element"]]
  derived_source_file(["<b>Source file</b><br/>code scan, CODE-PATH<br/><i>Code and verification<br/>evidence</i>"])
  aviation_aviation_approvals["<b>Approval</b><br/>approvals[]"]
  architecture_architecture_hardwareItems["<b>Hardware item</b><br/>hardwareItems[] · HW-…<br/><i>Architecture</i>"]
  aviation_aviation_lifecycleData["<b>Life-cycle data item</b><br/>lifecycleData[]"]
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
  class requirements_requirements,architecture_architecture_functionalUnits,derived_source_file,aviation_aviation_approvals,architecture_architecture_hardwareItems,aviation_aviation_lifecycleData other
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
  doc_aviation["<b>Aviation document</b><br/>aviation"]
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

### Electronics

An optional electronics document models a KiCad design: boards, the blocks
that own its sheets, the connector ports of each hardware interface, power
rails with their load budgets, net classes and layout constraints, parts and
the checks (ERC, DRC, netlist, bring-up) that verify them. `engkicad check`
reads the schematic and its netlist and reports each finding as a diagnostic.

#### Boards, blocks, ports and rails

<!-- BEGIN GENERATED: data-model electronics/boards -->
```mermaid
flowchart LR
  electronics_electronics_blocks["<b>Block</b><br/>blocks[] · BLK-… (required)"]
  electronics_electronics_boards["<b>Board</b><br/>boards[] · BRD-… (required)"]
  electronics_electronics_mates["<b>Board mate</b><br/>mates[] · MATE-… (required)"]
  electronics_electronics_ports["<b>Port</b><br/>ports[] · PORT-… (required)"]
  electronics_electronics_rails["<b>Rail</b><br/>rails[] · RAIL-… (required)"]
  architecture_architecture_hardwareInterfaces["<b>Hardware interface</b><br/>hardwareInterfaces[] ·<br/>HWIF-…<br/><i>Architecture</i>"]
  architecture_architecture_hardwareItems["<b>Hardware item</b><br/>hardwareItems[] · HW-…<br/><i>Architecture</i>"]
  architecture_architecture_functionalUnits["<b>Functional unit</b><br/>functionalUnits[] · FU-…<br/><i>Architecture</i>"]
  requirements_requirements["<b>Requirement</b><br/>requirements[] · REQ-…<br/><i>Needs and requirements</i>"]
  electronics_electronics_verifications["<b>Electronics verification</b><br/>verifications[] · VER-…<br/>(required)"]
  electronics_electronics_parts["<b>Part</b><br/>parts[] · PART-… (required)"]
  electronics_electronics_simulators["<b>Board simulator</b><br/>simulators[] · SIM-…<br/>(required)"]
  qualification_qualification_profiles["<b>Environment profile</b><br/>profiles[] · ENV-…<br/>(required)<br/><i>Hardware qualification</i>"]
  qualification_qualification_items["<b>Qualification item</b><br/>items[] · QI-… (required)<br/><i>Hardware qualification</i>"]
  architecture_architecture_hardwareInterfaces -->|"from, to"| architecture_architecture_hardwareItems
  electronics_electronics_boards -->|"hardwareItem"| architecture_architecture_hardwareItems
  electronics_electronics_blocks -->|"board"| electronics_electronics_boards
  electronics_electronics_blocks -->|"realizes"| architecture_architecture_functionalUnits
  electronics_electronics_blocks -->|"realizes"| architecture_architecture_hardwareItems
  electronics_electronics_blocks -->|"requirements"| requirements_requirements
  electronics_electronics_ports -->|"interface"| architecture_architecture_hardwareInterfaces
  electronics_electronics_rails -->|"source, loads.block"| electronics_electronics_blocks
  electronics_electronics_verifications -->|"board"| electronics_electronics_boards
  electronics_electronics_ports -->|"board"| electronics_electronics_boards
  electronics_electronics_rails -->|"board"| electronics_electronics_boards
  electronics_electronics_rails -->|"supply.from"| electronics_electronics_rails
  electronics_electronics_rails -->|"supply.part"| electronics_electronics_parts
  electronics_electronics_mates -->|"interface"| architecture_architecture_hardwareInterfaces
  electronics_electronics_mates -->|"a.board, b.board"| electronics_electronics_boards
  electronics_electronics_simulators -->|"board"| electronics_electronics_boards
  qualification_qualification_profiles -->|"appliesTo"| electronics_electronics_boards
  qualification_qualification_items -->|"board"| electronics_electronics_boards
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class architecture_architecture_hardwareInterfaces,architecture_architecture_hardwareItems,architecture_architecture_functionalUnits,requirements_requirements,electronics_electronics_verifications,electronics_electronics_parts,electronics_electronics_simulators,qualification_qualification_profiles,qualification_qualification_items other
```
<!-- END GENERATED: data-model electronics/boards -->

#### Parts, layout rules and verification

<!-- BEGIN GENERATED: data-model electronics/layout -->
```mermaid
flowchart LR
  electronics_electronics_constraints["<b>Layout constraint</b><br/>constraints[] · CON-…<br/>(required)"]
  electronics_electronics_datasheets["<b>Datasheet</b><br/>datasheets[] · DS-…<br/>(required)"]
  electronics_electronics_netClasses["<b>Net class</b><br/>netClasses[] · NC-…<br/>(required)"]
  electronics_electronics_parts["<b>Part</b><br/>parts[] · PART-… (required)"]
  electronics_electronics_verifications["<b>Electronics verification</b><br/>verifications[] · VER-…<br/>(required)"]
  doc_electronics["<b>Electronics document</b><br/>electronics"]
  requirements_requirements["<b>Requirement</b><br/>requirements[] · REQ-…<br/><i>Needs and requirements</i>"]
  decisions_decisions["<b>Decision</b><br/>decisions[] · ADR-…, DEC-…<br/><i>Decisions and governance</i>"]
  architecture_architecture_hardwareInterfaces["<b>Hardware interface</b><br/>hardwareInterfaces[] ·<br/>HWIF-…<br/><i>Architecture</i>"]
  electronics_electronics_boards["<b>Board</b><br/>boards[] · BRD-… (required)"]
  doc_electronics --o|"electronics.constraints[]"| electronics_electronics_constraints
  doc_electronics --o|"electronics.datasheets[]"| electronics_electronics_datasheets
  doc_electronics --o|"electronics.netClasses[]"| electronics_electronics_netClasses
  doc_electronics --o|"electronics.parts[]"| electronics_electronics_parts
  doc_electronics --o|"electronics.verifications[]"| electronics_electronics_verifications
  electronics_electronics_constraints -->|"netClass"| electronics_electronics_netClasses
  electronics_electronics_constraints -->|"reasons"| requirements_requirements
  electronics_electronics_constraints -->|"reasons"| decisions_decisions
  electronics_electronics_parts -->|"i2c.interface"| architecture_architecture_hardwareInterfaces
  electronics_electronics_verifications -->|"requirements"| requirements_requirements
  electronics_electronics_verifications -->|"board"| electronics_electronics_boards
  electronics_electronics_parts -->|"lifecycleDecision"| decisions_decisions
  electronics_electronics_parts -->|"datasheet, docs"| electronics_electronics_datasheets
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class doc_electronics,requirements_requirements,decisions_decisions,architecture_architecture_hardwareInterfaces,electronics_electronics_boards other
```
<!-- END GENERATED: data-model electronics/layout -->

#### Designing a board

The checks follow a board from its schematic to a released design package.
They read only files KiCad writes; `engkicad release` is the one command
that runs `kicad-cli`.

**Symbol properties.** Each sheet names its block with `EM_BLOCK`. A symbol
names its interface with `EM_IF` and the requirements it serves with
`EM_REQ`. `EM_PART` names its PART record, and `MPN` and `Manufacturer`
identify it. Its `Footprint` must be the `footprint` of that part and the
footprint of the same reference on the board file (`footprint_mismatch`,
`footprint_missing`). A footprint without a symbol must be marked board-only
(`footprint_extra`).

**Designators.** A block may list the reference designators of the parts it
owns in `designators` (U1, J4, R1), so a reader of the model finds the block
of a part, and of the connector a port names, without reading KiCad. A
designator belongs to one block of its board (`designator_duplicate`), and the
schematic must have it as a symbol of that block (`designator_block_mismatch`).
A connector designator that no port names is `designator_unused`. Once a block
of a board lists designators, a port whose connector no block lists is
`port_designator_unowned`.

**Datasheets.** The numbers the power, thermal and bus checks read come from
datasheets, so the model says which one and where (ADR-EMG-337). A
`datasheets` record (`DS-*`) pins a document: its kind, title, revision, URL
or file and the MPNs it covers. A part names its `datasheet` and other `docs`,
and each value group (a `supplyPins` entry, `thermal`, `regulator`, `i2c`)
says in `source` where it was read and who read it:

```yaml
datasheet: DS-TEMP-I2C-01
supplyPins:
- pin: VDD
  minV: 1.4
  maxV: 3.6
  source: {page: 2, ref: Table 6.3 Recommended operating conditions, row: Supply voltage,
           quote: "VDD Supply voltage 1.4 3.6 V", by: ai, agent: example-model 1.0}
```

`page` is the PDF page index, `quote` the row as printed, and `verified`
`{by, on}` the person who checked the value against the page: an agent never
writes it. `engmodel.PartValueSources` lists every value with its record and
evidence (verified, unverified or assumed) for a review tool. A part with
limits and no datasheet is `datasheet_missing`, an unsourced value of a part
with one `value_unsourced`, a part outside its datasheet's `covers` or a
symbol whose `Datasheet` is not its part's `datasheet_mismatch`, and an AI
value without a quote `source_quote_missing`; the four are warnings in v0.22.

**Board file, rules and DRC.** A board with `pcb` is held to its schematic.
Its stackup must have the model's copper layers and an outline on
Edge.Cuts. Each pad must be on the net the netlist gives it, and the title
block must carry the board's `revision`. The net classes of the `.kicad_pro`
file must be the NC records, with the same patterns and nothing below their
widths and clearances (`netclass_drift`). `engkicad rules` writes the
constraints to the `.kicad_dru` file KiCad reads. Each constraint names its
`reasons` (`constraint_unreasoned`) and is a `kicad_rule` trace item at its
rule. The drc verification's evidence is the kicad-cli DRC JSON report. Each
violation, unrouted connection and schematic parity item is a finding,
unless a waiver of that verification accepts its `type` and `match`.

**Parts, BOM and variants.** A part has `footprint`, `value` and
`lifecycle`. An `eol` part needs a `lifecycleDecision`, an accepted decision
that keeps it (`part_eol`). `alternates` list the parts that may replace it.
Each variant of `variants` (one is `default`) lists its `dnp` references and
its `substitutions`. `bom` names the kicad-cli BOM export of each variant
(`{variant}` in the path). Each fitted reference there must have an MPN and a
Manufacturer (`bom_incomplete`), and one MPN must have one value and one
footprint (`bom_inconsistent`). The export must fit what the variant leaves
out and replaces (`variant_mismatch`). `engkicad bom` writes the normalized
BOM of each variant, `<variant>.bom.json` and `.bom.csv` (format
`engkicad-bom/1`). It has one line per MPN and variant, with the fitted
references in natural order, the quantity, the part, the alternates and the
life cycle.

**Analyses.** A rail's `supply` names the rail it draws from and its
regulator part. The tree must have no loops (`power_tree_invalid`). An LDO
must keep its dropout (`regulator_dropout`) and stay under its maximum
junction temperature at `ambientC`, from its `thermal` data
(`regulator_thermal`). From the netlist the checks report an open-drain or
I2C net without a pull-up (`pullup_missing`), an IC supply pin without a
capacitor to ground on its sheet (`decoupling_missing`) and a used
connector pin with no port (`connector_pin_unmapped`). A simulation
verification with a `measure` passes when the ngspice value is within
`min` and `max`. Each entry of `mates` joins the ports of two boards, and the mated
pins must carry the same interface and rail (`mate_pin_mismatch`).

**Severities.** The design codes rise with the tier. DRC items, BOM
completeness, end-of-life parts, pull-ups and decoupling are warnings
up to mvp and errors from product. Regulator dropout and heat are errors
from mvp. Unmapped connector pins stay warnings. The table of every code
per tier is in [docs/reference.md](docs/reference.md).

**Release.** For revision A:

1. Set `revision: A` on the board and in the title blocks. Then run
   `engkicad check` and the ERC and DRC verifications.
2. Run `engkicad release --board BRD-… --out release/A`. It runs the
   kicad-cli exports into the folder:
   - the schematic PDF;
   - Gerbers and drill files;
   - per variant, positions and the BOM;
   - STEP, the fabrication and assembly PDFs;
   - the ERC and DRC reports.

   It writes the normalized BOMs and `manifest.json` (format
   `engkicad-release/2`). The manifest holds the sha256 of every output
   and source, of each variant of the board and of each part its BOM
   lines name, the KiCad version and the commit. A package of format
   `engkicad-release/1`, without the part and variant hashes, is still
   read. The package is made in a
   staging folder and swapped in when it is complete, so a run that fails
   before the swap leaves the previous package and can be rerun. The swap removes only the
   files that the previous manifest of the same board lists. The command
   refuses the model folder, a folder that holds a source of the board, a
   folder that holds files but no manifest and a file the manifest does not
   list.
3. Record `release: {status: released, dir: release/A}` on the board and
   add a `release` verification. From then on the checks hold the package
   to the manifest: a missing output or variant is `release_incomplete`,
   a changed output, source, variant or part is `release_stale`, and a
   missing or failing ERC or DRC is `release_unclean`.

#### Board simulators

<!-- BEGIN GENERATED: data-model electronics/simulators -->
```mermaid
flowchart LR
  electronics_electronics_simulators["<b>Board simulator</b><br/>simulators[] · SIM-…<br/>(required)"]
  electronics_electronics_boards["<b>Board</b><br/>boards[] · BRD-… (required)"]
  architecture_architecture_functionalUnits["<b>Functional unit</b><br/>functionalUnits[] · FU-…<br/><i>Architecture</i>"]
  electronics_electronics_simulators -->|"board"| electronics_electronics_boards
  electronics_electronics_simulators -->|"unit"| architecture_architecture_functionalUnits
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class electronics_electronics_boards,architecture_architecture_functionalUnits other
```
<!-- END GENERATED: data-model electronics/simulators -->

Each board has simulators in `simulators` (`SIM-`), so firmware and
application code run without the hardware. A simulator has one of two
levels (`kind`):

- `firmware_emulator` runs the real firmware binary on an emulated MCU with
  simulated peripherals, for example Renode.
- `host_model` runs the application on the host against simulated devices
  behind the HAL.

A simulator in the project (`source: project`) is code of a functional
unit (`unit`). Its files carry `ENGMODEL-OWNER-UNIT` of that unit and a
marker that names the board and each part they simulate, by reference
designator or PART record:

```c
// ENGMODEL-OWNER-UNIT: FU-NODE-SIM
// ENGMODEL-SIMULATES: BRD-NODE: U2, PART-EEPROM
```

An external simulator (`source: external`) names its `tool` with an exact
`version` (and a `digest` such as `sha256:...` where the tool publishes
one), its platform or configuration file in the repository (`config`) and
the parts it `covers`:

```yaml
simulators:
- id: SIM-NODE-RENODE
  board: BRD-NODE
  kind: firmware_emulator
  source: external
  tool: {name: renode, version: 1.15.3, digest: "sha256:..."}
  config: sim/node.repl
  covers: [U2]
- id: SIM-NODE-HOST
  board: BRD-NODE
  kind: host_model
  source: project
  unit: FU-NODE-SIM
```

The checks report:

- a board without a simulator (`simulator_missing`);
- a part the firmware sees that no simulator of its board covers
  (`simulator_part_uncovered`);
- an in-project simulator whose unit has no marker of its board
  (`simulator_unit_missing`);
- an external simulator without a readable `config`
  (`simulator_config_missing`) or without an exact version
  (`simulator_external_unpinned`);
- a marker or a `covers` entry that names an unknown board or part
  (`simulator_marker_unknown`).

The firmware sees the active parts with a firmware-visible interface. Such
a part is an IC (reference U or IC) that does not regulate a rail and that
meets one of these:

- its `EM_IF` names a hardware interface;
- its part has an I2C address;
- it shares a signal net with another such IC, such as an SPI bus, a chip
  select, an interrupt or a GPIO line.

Passives, connectors and power parts need no simulator. A part's
`firmwareVisible` overrides the rule for its symbols: `false` for an
analog IC, `true` for an LED or a button on a GPIO.

A board without a simulator, an uncovered part and a simulator without
its code or configuration are not asked at poc and prototype. They are
warnings at mvp and errors from product. An unpinned tool is a warning up
to mvp and an error from product. An unknown marker is an error at every
tier. The trace matrix has one row per simulator (`simulators`), with the
parts it covers and the markers or configuration file that record it.

### Hardware qualification

An optional qualification document (`documents.qualification`, ADR-EMG-338)
says what a product must be qualified to and what was shown on which
configuration. It holds the skeleton that the design checks and change
decisions read, and links the rest by document number, revision and
checksum. The model is not the record of qualified status: the record is
the product life-cycle system, the signed reports and the authority's
acceptance; the model mirrors them so that design work and review see the
status.

- A certification basis (`CB-`) per product: the hardware item (normally of
  `kind: lru`, which `contains` the hardware items of its boards), the
  contract obligation, the domain, the authority, the standards with their
  editions (`#Standard` catalogs of clause IDs and short titles of ours,
  never the text, often a shared module: `quals::STD-MIL-STD-810H`), the
  safety level, the workmanship class, the derating and parts policies, the
  product's export determination and its current `baseline` (product
  revision, firmware versions).
- Environment, EMC and power profiles (`ENV-`) with conditions per standard
  clause (`ENV-X/TEMP-OP-LOW`): the procedure, category, phase and the
  requirements derived from it. A number is held only for a quantity a check
  reads (temperature, altitude, supply transients); a tailored level is a
  `levelRef` to its document, an `xref` when it is restricted. A condition
  tailored out has `notApplicable` with its reason.
- Qualification items (`QI-`), one row of the matrix each: the condition and
  requirements, the method, the configuration it ran on (product revision,
  each board's revision and release manifest sha256, firmware versions), the
  evidence pinned by revision, and the state `not-started`, `claimed` (what
  an agent writes), `passed` or `failed` (only with a person's `acceptedBy`)
  or `tailored-out` (with a reason). `suspect` is never written: the engine
  derives it when the configuration an item names is no longer the current
  one.

A part takes `tempRangeC` (its operating range and where it was read; it
moves onto the datasheet operating values of ADR-EMG-337), `qualification`
(grade, standard, screening, approval, source channel, finish) and a
structured `export`; a hardware interface that leaves the product takes
`external: true`, and an EMC or power condition names it in `ports`.

#### Certification basis and profiles

<!-- BEGIN GENERATED: data-model qualification/basis -->
```mermaid
flowchart LR
  qualification_qualification_bases["<b>Certification basis</b><br/>bases[] · CB-… (required)"]
  qualification_qualification_profiles["<b>Environment profile</b><br/>profiles[] · ENV-…<br/>(required)"]
  doc_qualification["<b>Qualification document</b><br/>qualification"]
  architecture_architecture_hardwareItems["<b>Hardware item</b><br/>hardwareItems[] · HW-…<br/><i>Architecture</i>"]
  governance_obligations["<b>Obligation</b><br/>obligations[] · OBL-…<br/>(required)<br/><i>Enterprise architecture</i>"]
  decisions_decisions["<b>Decision</b><br/>decisions[] · ADR-…, DEC-…<br/><i>Decisions and governance</i>"]
  process_process_standards["<b>Standard</b><br/>standards[] · STD-…<br/>(required)<br/><i>Process and method</i>"]
  electronics_electronics_boards["<b>Board</b><br/>boards[] · BRD-… (required)<br/><i>Electronics</i>"]
  architecture_architecture_hardwareInterfaces["<b>Hardware interface</b><br/>hardwareInterfaces[] ·<br/>HWIF-…<br/><i>Architecture</i>"]
  requirements_requirements["<b>Requirement</b><br/>requirements[] · REQ-…<br/><i>Needs and requirements</i>"]
  doc_qualification --o|"qualification.bases[]"| qualification_qualification_bases
  doc_qualification --o|"qualification.profiles[]"| qualification_qualification_profiles
  qualification_qualification_bases -->|"product"| architecture_architecture_hardwareItems
  qualification_qualification_bases -->|"obligation"| governance_obligations
  qualification_qualification_bases -->|"derating,<br/>partsPolicy.decision"| decisions_decisions
  qualification_qualification_bases -->|"standards.standard"| process_process_standards
  qualification_qualification_bases -->|"standards.profile"| qualification_qualification_profiles
  qualification_qualification_profiles -->|"basis"| qualification_qualification_bases
  qualification_qualification_profiles -->|"appliesTo"| architecture_architecture_hardwareItems
  qualification_qualification_profiles -->|"appliesTo"| electronics_electronics_boards
  qualification_qualification_profiles -->|"appliesTo, conditions.ports"| architecture_architecture_hardwareInterfaces
  qualification_qualification_profiles -->|"conditions.requirements"| requirements_requirements
  qualification_qualification_profiles -->|"conditions.decision"| decisions_decisions
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class doc_qualification,architecture_architecture_hardwareItems,governance_obligations,decisions_decisions,process_process_standards,electronics_electronics_boards,architecture_architecture_hardwareInterfaces,requirements_requirements other
```
<!-- END GENERATED: data-model qualification/basis -->

#### Qualification matrix

<!-- BEGIN GENERATED: data-model qualification/matrix -->
```mermaid
flowchart LR
  qualification_qualification_deltas["<b>Qualification delta</b><br/>deltas[] · DELTA-…<br/>(required)"]
  qualification_qualification_items["<b>Qualification item</b><br/>items[] · QI-… (required)"]
  qualification_qualification_items_runs["<b>Qualification run</b><br/>runs[]"]
  qualification_qualification_profiles["<b>Environment profile</b><br/>profiles[] · ENV-…<br/>(required)"]
  requirements_requirements["<b>Requirement</b><br/>requirements[] · REQ-…<br/><i>Needs and requirements</i>"]
  electronics_electronics_boards["<b>Board</b><br/>boards[] · BRD-… (required)<br/><i>Electronics</i>"]
  architecture_architecture_hardwareInterfaces["<b>Hardware interface</b><br/>hardwareInterfaces[] ·<br/>HWIF-…<br/><i>Architecture</i>"]
  architecture_architecture_hardwareItems["<b>Hardware item</b><br/>hardwareItems[] · HW-…<br/><i>Architecture</i>"]
  qualification_qualification_items --o|"runs[]"| qualification_qualification_items_runs
  qualification_qualification_items -->|"condition"| qualification_qualification_profiles
  qualification_qualification_items -->|"requirements"| requirements_requirements
  qualification_qualification_items -->|"board"| electronics_electronics_boards
  qualification_qualification_items -->|"port"| architecture_architecture_hardwareInterfaces
  qualification_qualification_items -->|"similarTo"| qualification_qualification_items
  qualification_qualification_items_runs -->|"configuration.item"| architecture_architecture_hardwareItems
  qualification_qualification_deltas -->|"dispositions.item"| qualification_qualification_items
  classDef other fill:#eeeeee,stroke:#888888,color:#222222
  class qualification_qualification_profiles,requirements_requirements,electronics_electronics_boards,architecture_architecture_hardwareInterfaces,architecture_architecture_hardwareItems other
```
<!-- END GENERATED: data-model qualification/matrix -->

The checks report (each at warn in v0.22; a warning up to mvp and an error
from product once promoted, unless noted):

- a part whose temperature range does not cover the operating temperature
  of a profile, with the derived envelope of the parts ("0 to 85 °C, limited
  by PART-LDO (low) and PART-MCU (high)": `part_temperature_outside_environment`);
- a claimed, passed or failed item whose configuration differs from the
  current one (`item_suspect`), with what changed;
- a requirement verified by test or analysis with no item passed on the
  current configuration (`requirement_unqualified`);
- a condition neither covered by an item nor tailored out
  (`condition_uncovered`);
- a part not approved or bought from a broker the policy does not allow
  (`part_not_approved`, `part_source_unauthorised`);
- a record or piece of evidence held above the model's information class
  (the `Information class:` line of DEC-INFO-CLASS, ordered by
  `qualification.ladders.infoClass`) instead of as an `xref`
  (`evidence_class_exceeds_model`, an error at every tier);
- a part's export class above the product's (`ladders.exportClass`) and, at
  tier product, an export class still pending (`export_class_exceeds_product`,
  `export_pending`, a warning: trade compliance determines it).

A reference that names nothing (`qualification.reference_unknown`) and a
passed or failed item without the acceptance of a person
(`qualification.result_unaccepted`, `acceptance.actor_not_person`) are errors
at every tier. `engmodel.BuildQualificationMatrix` gives the rows with their state
on the current configuration and the derived envelopes, for the matrix and
coverage views. `examples/qualification` holds a small qualified unit and a
shared module of standard catalogs (MIL-STD-810H, MIL-STD-461G,
MIL-STD-1275E, IEC 60068-2) with clause IDs only.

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
| **Validation** | Every file is checked against a strict schema, and every ID and link is checked across files. | [Diagnostics](docs/reference.md#diagnostics) |
| **Requirement lint** | Requirement sentences are linted in the EARS style against your catalog of terms. | [Lint run](docs/data-model.md#lint-run) |
| **Trace matrix** | One table shows, per requirement, the code that implements it and the tests that verify it. | [Trace markers](internal/codemap/doc.go), [`engtrace`](docs/reference.md#engtrace) |
| **MCP server for agents** | 60+ tools let an agent look up records, see the impact of a change and edit the model safely. | [`engmcp`](docs/reference.md#engmcp), [MCP tools](docs/reference.md#mcp-tools) |
| **Docs and views** | Generate AsciiDoc documents, Mermaid and SVG views, Structurizr, SysML v2, OSCAL, Gemara, Threat Dragon, NAF and TRLC/LOBSTER files. | [Commands](docs/reference.md#commands) |
| **Code health** | Scores how easy each function is to change, and can fail a pull request that makes it worse. | [`enghealth`](docs/reference.md#enghealth) |
| **Formal behavior checks** | Checks state machine invariants with Quint, and records Rust proofs from Kani as evidence. | [`engquint`](docs/reference.md#engquint), [`engkani`](docs/reference.md#engkani) |
| **Life-cycle tiers** | Pick a tier from `poc` to `operational`; the checks grow stricter as the project grows up. | [Severity by tier](docs/reference.md#severity-by-life-cycle-tier) |
| **Composition** | Compose models from many repositories at exact versions, and link requirements across them. | [Composition](docs/data-model.md#composition-across-repositories), [`engws`](docs/reference.md#engws) |
| **Process models** | Describe flows, roles and standard clauses, and see which clauses your process covers. | [Process and method](docs/data-model.md#process-and-method) |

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

- [The reference](docs/reference.md), generated from the code: every rule with its severity by tier and
  remedy, every command with its `-h` text and every MCP tool.
- The fields and rules of every document, from the schema comments:
  [docs/data-model.md](docs/data-model.md). Process and method: `engprocess -h` and
  `go doc ./internal/process`; requirement kinds and their checks: `go doc ./internal/export/quint`;
  Kani proofs: `go doc ./internal/kani`; trace markers: `go doc ./internal/codemap`; the rule
  rollout convention: `engineRollouts` in `internal/validate/rollout.go`.
- Exports: each export command (`engdoc`, `engoscal`, `enggemara`, `engstruct`, `engdragon`,
  `engtrlc`, `englobster`) says with `-h` what it writes and how to check its output; the
  Gemara field mapping is `go doc ./internal/export/gemara`, and the SysML v2 rules are the
  decisions ADR-EMG-015 and ADR-EMG-017.
- The agent workflow for AI agents using the MCP server: the OpenCode skill
  [.opencode/skills/engineering-model-architecture-ai](.opencode/skills/engineering-model-architecture-ai/SKILL.md),
  with adapter prompts for other agent frameworks in its `references/`.
- Examples: [payments](examples/payments-engineering-sample),
  [coffee fleet](examples/coffee-fleet-ota-cloud-sample),
  [flight control](examples/dal-c-flight-control-sample),
  [a company of seven repositories](examples/atlas-industries),
  [requirement links](examples/requirement-links) and [a process family](examples/process-family).
  This repository also models itself: see [`engmod.yml`](engmod.yml) and [`model/`](model).
- [Contributing](CONTRIBUTING.md) and the [MIT license](LICENSE).
