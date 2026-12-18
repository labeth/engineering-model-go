# Qualification example

A fictitious line replaceable unit for a ground vehicle, a temperature logger with two boards, qualified to
environment, EMC and power-quality standards (`documents.qualification`, ADR-EMG-338). It is composed through
`engmod.work.yml`:

- `repos/standards`: a shared module of standards catalogs (publication `catalog`): MIL-STD-810H methods,
  MIL-STD-461G requirements, MIL-STD-1275E characteristics and IEC 60068-2 parts, by clause ID and a short title of
  our own. It never holds the text of a standard; check the IDs against the edition a contract names.
- `repos/unit`: the product, `HW-LOGGER-UNIT` of kind `lru`, with its certification basis `CB-LGU`, three profiles
  (climatic and dynamic, EMC, power quality) and seven qualification items with their runs, and the parts and boards
  of its electronics document. The schematics are empty placeholders and the release manifests stand for the design
  packages of the boards.

The model is valid at its tier, and flawed so that every qualification check in rollout reports once, as a warning
(`go test ./internal/validate -run Qualification`):

| Finding | Where |
|---|---|
| `part_temperature_outside_environment` | `PART-LDO` is rated from 0 °C (junction); the profile asks for -46 °C; the derived envelope is 0 to 85 °C |
| `item_suspect` | `QI-TEMP-OP-HIGH` passed on revision A; the product, `BRD-MAIN` and the firmware changed since |
| `requirement_unqualified` | `REQ-LGU-006` has only a claimed analysis; `REQ-LGU-007` has no item |
| `condition_uncovered` | the humidity condition has no item and is not tailored out |
| `part_not_approved`, `part_source_unauthorised` | a nonstandard part without a decision; a broker part the policy does not allow |
| `evidence_class_exceeds_model` | the CE102 report is held at CC in a model of class CR; the RS103 report, an `xref`, is not reported |
| `export_class_exceeds_product` (and `export_pending` at tier product) | a dual-use part in an uncontrolled product; a part still pending |

The errors of a passed run without a person's acceptance (`result_unaccepted`) or accepted by an AI model
(`acceptance.actor_not_person`) are shown by the tests with an edit of the example, which stays valid. `QI-VIBRATION`
is of the sensor board only: the product revision changed but `BRD-SENSOR` did not, so its result
carries over. The levels are public default figures of the standards, not a real platform's; a programme's tailored
levels go to a `levelRef`, an `xref` where restricted. The model mirrors the record of qualified status; it is not that
record.
