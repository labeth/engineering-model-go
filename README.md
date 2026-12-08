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

Everything in the model is a record of some kind. The kinds fall into seven families.
Here is the whole map at a glance; the smaller pictures below zoom into each family.

```mermaid
flowchart TB
  subgraph NEEDS["Needs and strategy"]
    STRAT["Vision, goals, initiatives<br/>(planned)"]:::planned
    REF["Source document<br/>REF"]
    TERM["Catalog term<br/>SYS, EVT, DATA"]
    REQ["Requirement<br/>REQ"]
  end
  subgraph SYSENG["Systems engineering"]
    FU["Functional unit<br/>FU"]
    CAP["Capability<br/>CAP"]
    IF["Interface<br/>IF"]
    SM["State machine<br/>SM"]
  end
  subgraph SWENG["Software engineering"]
    CODE["Code"]
    TEST["Tests and proofs"]
  end
  subgraph ASSURE["Assurance and compliance"]
    TS["Threat scenario<br/>TS"]
    CTRL["Control<br/>CTRL"]
    RISK["Risk<br/>RISK"]
  end
  subgraph GOV["Decisions and governance"]
    DEC["Decision<br/>ADR, DEC"]
    POAM["Plan of action<br/>POAM"]
  end
  subgraph PROC["Process and ways of working"]
    FLOW["Process flow<br/>PROC"]
    STD["Standard clause<br/>STD"]
  end
  subgraph COMPOSE["Composition across repositories"]
    LNK["Requirement link<br/>LNK"]
    OTHER["Capability of<br/>another model"]
  end

  STRAT -.->|planned| REQ
  REF -->|source of| REQ
  TERM -->|words of| REQ
  REQ -->|appliesTo| FU
  REQ -->|realizes| CAP
  FU -->|owns| IF
  SM -->|models| REQ
  CODE -->|implements| REQ
  TEST -->|verifies| REQ
  CTRL -->|mitigates| TS
  TS -->|appliesTo| FU
  RISK -->|relatedControls| CTRL
  POAM -->|riskRef| RISK
  RISK -->|decisionRef| DEC
  FLOW -->|satisfies| STD
  REQ -->|parent of| LNK
  LNK -->|links to| OTHER

  classDef planned stroke-dasharray: 5 5
```

The short codes (REQ, FU, CTRL …) are the ID prefixes you will see in a model. Dashed boxes are
on the roadmap, not in the engine yet.

### Needs and strategy

What you want and why. A requirement is one sentence in the EARS style
("When X, the system shall Y"). The engine lints that sentence and checks the terms it
uses against your catalog of terms.

```mermaid
flowchart LR
  subgraph PLANNED["Strategy (planned, not in the engine yet)"]
    direction TB
    V["Vision"]:::planned --> MI["Mission"]:::planned --> G["Goal"]:::planned --> O["Objective"]:::planned --> I["Initiative"]:::planned
  end
  I -.->|motivates| REQ["Requirement<br/>REQ<br/>reaction, invariant, bounded-response,<br/>liveness or relational"]
  REF["Source document,<br/>standard or spec<br/>REF"] -->|sourceRefs| REQ
  TERM["Catalog term<br/>SYS system, ACT actor, EVT event,<br/>STATE, MODE, FEAT feature,<br/>COND condition, DATA term"] -->|used in the text of| REQ

  classDef planned stroke-dasharray: 5 5
```

Strategy records (vision, mission, goals, objectives and initiatives) are kept by a
separate tool today. The engine plans to adopt them as model kinds; until then they are
not part of the schema.

### Systems engineering

What the system is made of, how the parts talk and how they behave.

```mermaid
flowchart LR
  REQ["Requirement<br/>REQ"]
  FG["Functional group<br/>FG"] -->|contains| FU["Functional unit<br/>FU"]
  REQ -->|appliesTo| FU
  REQ -->|realizes| CAP["Capability it provides<br/>CAP"]
  REQ -->|realizes| AOU["Assumption of use<br/>AOU"]
  FU -->|owns| IF["Interface<br/>IF"]
  DO["Data object<br/>DO"] -->|termRef| DATA["Data term"]
  FLOW["Flow and its steps<br/>FLOW"] -->|uses| IF
  FLOW -->|carries| DO
  ACT["Actor<br/>ACT"] -->|interacts_with| FU
  FU -->|deployed_to| DEP["Deployment target<br/>DEP"]
  HW["Hardware item<br/>HW"] -->|hosts| FU
  HWIF["Hardware interface<br/>HWIF"] -->|softwareInterfaceRef| IF
  SM["State machine<br/>SM: states, TR transitions,<br/>INV invariants"] -->|on| EVT["Event<br/>EVT"]
  SM -->|requirements| REQ
  VIEW["View<br/>VIEW"] -->|projects| FU
```

### Software engineering

Where the model meets the code. You add short comments to your code, and the engine finds
them in Go, Python, JavaScript, TypeScript, Rust, C, C++ and Verilog sources, and in
Markdown files and Dockerfiles.

```mermaid
flowchart LR
  FILE["Source file<br/>// ENGMODEL-OWNER-UNIT: FU-…"] -->|owned by| FU["Functional unit<br/>FU"]
  FN["Function<br/>// TRLC-LINKS: REQ-…"] -->|implements| REQ["Requirement<br/>REQ"]
  FN -->|"ENGMODEL-LINKS"| EL["Model element<br/>IF, DO, CTRL …"]
  TEST["Test<br/>// TRLC-LINKS: REQ-…"] -->|verifies| REQ
  RES["Test results<br/>test-results/"] -->|pass or fail for| REQ
  KANI["Rust proof harness<br/>(Kani)"] -->|proves| REQ
  QUINT["Quint check of a<br/>state machine"] -->|evidence for| REQ
  HEALTH["Code health scan"] -->|scores| FILE
  REQ --> MATRIX["Trace matrix"]
```

### Assurance and compliance

What could go wrong, what you do about it, and how you show it.

```mermaid
flowchart LR
  AV["Attack vector<br/>AV"] -->|used by| TS["Threat scenario<br/>TS"]
  TS -->|appliesTo| FU["Functional unit<br/>FU"]
  TS -->|flowRefs| FLOW["Flow<br/>FLOW"]
  TB["Trust boundary<br/>TB"] -->|members| FU
  MIT["Threat mitigation<br/>MIT"] -->|mitigates| TS
  MIT -->|controlRef| CTRL["Control<br/>CTRL"]
  CV["Control verification<br/>CV"] -->|verifies| CTRL
  CV -->|verificationRefs| TEST["Tests"]
  RISK["Risk<br/>RISK"] -->|threatScenarios| TS
  RISK -->|relatedControls| CTRL
  POAM["POA&M item<br/>POAM"] -->|riskRef| RISK
  MAP["Compliance mapping"] -->|maps| CTRL
  MAP -->|to a control of| PROF["OSCAL profile,<br/>for example NIST 800-53"]
```

Threat assumptions and out-of-scope records sit next to the threats. An optional airborne
document adds DO-178C evidence-readiness records (it never claims certification).

### Decisions and governance

Who decided what, and on which evidence. An acceptance is a person's own words in an
`acceptedBy` record. The engine's editing tool refuses to write one, and an acceptance by an
AI agent or a bot is an error.

```mermaid
flowchart LR
  DEC["Decision<br/>ADR, DEC"] -->|acceptedBy| PERSON["A person:<br/>actor, date, statement"]
  TIER["Life-cycle tier<br/>poc to operational"] -->|tierDecision| DEC
  RISK["Accepted risk<br/>RISK"] -->|acceptedBy| PERSON
  POAM["POA&M item<br/>POAM"] -->|defers until a due date| FIND["A finding<br/>of the checker"]
  BASE["Code health baseline"] -->|decision| DEC
  EXEMPT["Code coverage exemption"] -->|decision| DEC
```

The tier says how strict the checks are. At `poc` many rules only warn; at `product` and
`operational` most of them are errors.

### Process and ways of working

How work gets done: flows of steps, who performs each step (a person, an AI agent or CI),
and which clauses of a standard each step meets.

```mermaid
flowchart LR
  PROC["Process flow<br/>PROC"] -->|steps| STEP["Step"]
  PROC -->|phases| PH["Life-cycle phase<br/>PH"]
  STEP -->|performer| ROLE["Role<br/>ROLE: person, agent or CI"]
  STEP -->|inputs, outputs| ATY["Artifact type<br/>ATY"]
  ATY -->|openIn| TOOL["Tool<br/>TOOL"]
  STEP -->|satisfies, contributes, evidences| CL["Clause of a standard<br/>STD"]
  MB["Method binding<br/>MB"] -->|performs| STEP
  MB -->|names| SK["Skills, agents,<br/>checks, CI jobs"]
  SOA["Statement of applicability"] -->|scopes| CL
```

### Composition across repositories

Big systems are many repositories. Each one publishes a slice of its model; a system above
picks those slices up at an exact version and links to them.

```mermaid
flowchart LR
  subgraph PARENT["System model"]
    PREQ["Requirement<br/>REQ"]
    LNK["Requirement link<br/>LNK: pinned version,<br/>claimed or accepted"]
    SUB["Subsystem<br/>SUB"]
    LOCK["engmod.lock.yml"]
  end
  subgraph CHILD["Subsystem model (another repository)"]
    PUB["Publication<br/>what it shows others"]
    CAP["Capability<br/>CAP"]
    CREQ["Requirement<br/>REQ"]
  end
  PREQ -->|parent of| LNK
  LNK -->|links to alias::CAP| CAP
  CREQ -->|realizes| CAP
  SUB -->|dependency at an exact version| PUB
  PUB -->|lists| CAP
  LOCK -->|pins the versions of| PUB
```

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
- [Process and method documents](docs/process.md), [strategy documents](docs/strategy.md),
  [requirement kinds](docs/requirement-kinds.md), [requirement links](docs/requirement-links.md),
  [rule rollout](docs/rule-rollout.md) and [Kani proofs](docs/kani-proofs.md).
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
