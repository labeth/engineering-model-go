# Acme enterprise architecture workspace

This directory simulates two independently publishable repositories of the
fictional Acme Corp (ADR-EMG-294 to ADR-EMG-298, proposed).

`repos/library` (`kind: library`) is reference data that other modules depend
on and link to. It holds the enterprise architecture of the company: a
business capability map with three levels of business capabilities (`BCAP-`),
a value stream with two stages (`VS-ACME-DELIVER-CHANGE/PLAN` and `/RELEASE`),
a data domain, two org units and one application (`model/enterprise.yml`); the
governance - an obligation, a principle, a policy with two clauses, a
guardrail that implements clause 1 and two decision levels
(`model/governance.yml`); an organisation standard with an owner
(`model/process.yml`); and a decision superseded by its successor, which
names it back. Every record that needs an owner names a role; the level 3
capability inherits the owner of its parent. One capability carries its
identity in the source tool of the architects (`extRef`), so a tool can find
it by `acme-ea:capability:product-development/software-delivery`. The library
publishes three facets (`capabilities`, `governance`, `roles`) and never
names a module that uses it.

`repos/delivery` (`kind: process`) is the release flow of one delivery team.
It depends on the library (`lib`) and links its flow to the records of the
library with trace links pinned to the library version they were reviewed
at: the flow supports a business capability with a stated fit, implements
the guardrail and evidences the obligation (claimed, not yet reviewed). Its
decision names the decision level of the library and the deciding role.

For local development, `engmod.work.yml` replaces both module identities with
their directories under `repos/`. Check the composition with

```sh
go test ./internal/composition -run Enterprise
```

The library is clean; the delivery module reports only
`strategy.link_claimed_only`, the warning for the claimed trace link.
