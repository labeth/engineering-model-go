# Acme enterprise architecture workspace

This directory simulates three independently publishable repositories of the
fictional Acme Corp (ADR-EMG-294 to ADR-EMG-299, accepted; ADR-EMG-300 to ADR-EMG-305, proposed). The dependencies
point one way: `delivery` depends on `library` and `roles`, `library` depends
on `roles`, and `roles` depends on nothing.

`repos/roles` (`kind: library`) holds the roles and the decision levels
(`DRL-`) that the other modules name as owners and authorities.

`repos/library` (`kind: library`) is reference data that other modules depend
on and link to. It holds the enterprise architecture of the company: a
business capability map with three levels of business capabilities (`BCAP-`),
a value stream with two stages (`VS-ACME-DELIVER-CHANGE/PLAN` and `/RELEASE`)
classified by category and group, a value stream that specialises it with a
stage that refines `/RELEASE`, a data domain with its classes, scopes,
placement and the capabilities that create and use its data, two org units
and one application with its user base (`model/enterprise.yml`); the
governance - an obligation, a principle, a policy with two clauses and a
guardrail that implements clause 1, the obligation with its area, sources,
key dates and what it asks of the build service (`model/governance.yml`); an
organisation standard with an owner
(`model/process.yml`); and a decision superseded by its successor, which
names it back. Every record that needs an owner names a role of the roles
library (`roles::ROLE-...`); the level 3 capability inherits the owner of its
parent. One capability carries its
identity in the source tool of the architects (`extRef`), so a tool can find
it by `acme-ea:capability:product-development/software-delivery`. The library
publishes two facets (`capabilities`, `governance`) and never names a module
that uses it. Its extension document (`model/extensions.yml`, ADR-EMG-300)
keeps the display data of its pages in the namespace `acme.display`, keyed by
record and stage IDs; the engine passes it through unchanged.

`repos/delivery` (`kind: process`) is the release flow of one delivery team.
It depends on the library (`lib`) and the roles library (`roles`). Its flow
realizes a stage of the value stream; its steps, in two step groups, follow the guardrail, cite
the standard and use a business capability; trace links pinned to the
library version they were reviewed at say that the flow supports a business
capability with a stated fit, implements the guardrail and evidences the
obligation (claimed, not yet reviewed). Its decision names a decision level
and the deciding role of the roles library.

For local development, `engmod.work.yml` replaces the three module identities
with their directories under `repos/`. Check the composition with

```sh
go test ./internal/composition -run Enterprise
```

The roles library and the library are clean; the delivery module reports only
`strategy.link_claimed_only`, the warning for the claimed trace link.
