# Process family example

Four fictional process modules of Example Corp, composed through `engmod.work.yml`
(the fields are in `internal/model/schema/process.cue` and `docs/data-model.md`; `engprocess -h`
says what each subcommand writes):

- `repos/roles`: the role registry (`kind: process`, publication `roles`).
- `repos/standards`: two fictional standards catalogs, clause IDs and short titles only (publication `catalog`).
- `repos/delivery`: the change, review and release flows and their method bindings (publications `process`,
  `links`, `method`).
- `repos/company`: the company process that pins the three modules, adds a stub flow for the internal audit and
  states the applicability of one standard.

`repos/company/generated/PROCESS.json` is the process projection of the company module (`engprocess export`); the validation
gauntlet regenerates it and fails on drift.
