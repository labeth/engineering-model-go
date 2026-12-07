# Kani proofs as verification evidence

[Kani](https://model-checking.github.io/kani/) proves properties of Rust code for every input within its bounds. The
engine reads Kani harnesses as verification code of kind **proof** and a recorded run of `cargo kani` as evidence
(ADR-EMG-252, REQ-EMG-252 to REQ-EMG-260). This page says how to write a harness the trace counts, how to record a
run, and what the rules report.

## What the code scan reads

| Rust | The engine reads it as |
| --- | --- |
| `#[kani::proof]`, `#[kani::proof_for_contract(f)]`, also `#[cfg_attr(kani, kani::proof)]` | a **harness**: a test entry point of kind proof (`Symbol.IsTest`, `Symbol.Proof`), never implementation |
| items under `#[cfg(kani)]` (or `cfg(all(kani, ..))`) on them or an enclosing item, a file or module with `#![cfg(kani)]` | test-only code: a helper needs no `TRLC-LINKS`, and a link on it is `verification.helper_link` |
| `#[kani::requires(..)]`, `#[kani::ensures(..)]`, `#[kani::modifies(..)]` (also through `cfg_attr(kani, ..)`) on a production function | its **contracts** (`Symbol.Contracts`); the function stays production code |

A harness links requirements with `TRLC-LINKS` directly above it, like a test. Its links make the requirement
**proof-linked**: verified, and listed with the harness under `proofs` of its trace row. A harness is not code of the
requirement, so a requirement that only a harness links is `verified`, not `implemented`.

## A harness the trace counts

```rust
// TRLC-LINKS: REQ-PAY-001
pub fn clamp_add(a: u8, b: u8) -> u8 {
    a.saturating_add(b)
}

#[cfg(kani)]
mod verification {
    use super::*;

    // TRLC-LINKS: REQ-PAY-001
    #[kani::proof]
    #[kani::unwind(5)]
    fn clamp_add_never_wraps() {
        let a: u8 = kani::any();
        let b: u8 = kani::any();
        let r = clamp_add(a, b);
        assert!(r >= a);                // the property
        kani::cover!(r == u8::MAX);     // the inputs reach the interesting path
    }
}
```

- **State the property** with `assert!`, `assert_eq!`, `assert_ne!` or `kani::assert`. A harness without one only
  checks that the code does not panic; that is a property too, but then add a `kani::cover!` so the run shows the code
  under proof is reached (`verification.proof_vacuous` otherwise).
- **Show it is not vacuous** with `kani::cover!`: a cover that no input satisfies, or an assertion that no input
  reaches, means the `kani::assume` calls exclude the inputs the proof is about. The record lists those checks and the
  rule reports them.
- **Bound the loops** with `#[kani::unwind(N)]`, N one more than the most iterations its inputs allow, or record the
  run with the `--default-unwind` it used (`verification.proof_unbounded` otherwise).
- **Say why a stub is sound**: a `#[kani::stub(original, replacement)]` replaces code under proof, and the proof holds
  only for the replacement. Write the reason in a `//` comment after the attribute or on the line above it
  (`verification.proof_stub_unreasoned` otherwise).
- **Check every contract**: a function with `kani::requires` or `kani::ensures` needs a
  `#[kani::proof_for_contract(f)]` harness; until then its contract is only an assumption
  (`verification.proof_contract_unchecked`).
- **Prove the unsafe code**: in a crate with harnesses, every `unsafe fn` should be reached by a harness or named by a
  `proof_for_contract` (`verification.proof_unsafe_unproved`).

## Record a run

`engkani record` reads the output of one `cargo kani` run of one crate. It never runs Kani; CI runs the pinned Kani and
saves or pipes its output, so the record names exactly the run that produced it.

```bash
(cd crates/pay && cargo kani --default-unwind 8) 2>&1 | tee kani.log
go run ./cmd/engkani record --model engmod.yml --crate crates/pay --log kani.log --default-unwind 8
git add generated/kani/results.json
```

Flags: `--model` (the manifest; the record is written next to it), `--crate` (a directory with a `Cargo.toml` that has
a `[package]` table), `--log` (the output, `-` for standard input, the default), `--default-unwind N` (recorded for each
harness without `#[kani::unwind]`) and `--results path` (another record file). A second record of a crate replaces its
rows. Exit codes: 0 every harness passed; 1 a harness failed (it is recorded) or the record could not be written; 2 a
usage error, a directory without a crate, output without a harness, or a cut output (the final `Complete - ...` line
names more harnesses than the output holds).

`generated/kani/results.json` (schema `engmod-kani-results/1`):

```json
{
  "schema": "engmod-kani-results/1",
  "kaniVersion": "0.68.0",
  "cbmcVersion": "6.11.0",
  "harnesses": [
    {
      "crate": "pay",
      "crateDir": "crates/pay",
      "harness": "verification::clamp_add_never_wraps",
      "file": "crates/pay/src/lib.rs",
      "line": 33,
      "verdict": "successful",
      "checks": 1,
      "failedChecks": 0,
      "unreachableChecks": 0,
      "covers": {"total": 1, "satisfied": 1, "unsatisfiable": 0, "unreachable": 0},
      "unwind": 5,
      "unwindSource": "attribute",
      "sourceSha256": "7eb94cc3…"
    }
  ]
}
```

One row per harness: the crate name and directory (relative to the model), the harness path as Kani prints it, where
the record found the harness, the verdict (`successful`, `failed`, or `error` when the output has no verdict for it),
Kani's own counts of checks, failed and unreachable checks (covers not included), the cover results, the failed
descriptions (`failures`), the vacuous checks (`vacuousChecks`: unsatisfiable covers and unreachable assertions or covers
of the harness itself), the unwind bound and its source, and the sha256 of the crate sources: its `Cargo.toml`,
`Cargo.lock` and every `.rs` file below the crate directory without `target/`, dot-directories and nested crates. The
parser reads the regular and the terse output format of Kani 0.68.

The record is unsigned, like the Quint evidence: anyone who can edit the repository can write a passing row. The hash
keeps stale rows out; it does not prove that Kani ran, so CI runs `cargo kani` and `engkani record` again and compares
the record with the committed one. The hash covers the crate only: a change in another workspace crate it depends on
does not make its rows stale.

## What counts as proved

The trace finds the row of each harness by crate directory and harness path and compares its `sourceSha256` with the
crate on disk:

| The row | Harness result | The requirement |
| --- | --- | --- |
| none, or no readable record | `unrecorded` | proof-linked, no result (`not-run`) |
| another sha256 | `stale` | proof-linked, no result: no evidence |
| current, verdict `successful`, but the harness states no property or the run has vacuous checks | `vacuous` | proof-linked, no result: no evidence (`verification.proof_vacuous`) |
| current, verdict `successful` | `pass` | **proved**: `proved: true`, `analysis` in `evidenceMethods`, result `passed` unless something else fails |
| current, verdict `failed` or `error` | `failed` | failed, like a failing test (`verification.failed` names the harness) |

`trace.matrix` (MCP and `engtrace`) gives each row `proofs` (harness, path, line, kind, crate, result with its reason,
and the verdict, check counts, covers and unwind bound of the run), `proofLinked` and `proved`, and the summary
`proofLinked` and `proved` (both left out when zero). A dependency requirement that only harnesses verify has the
delegated status `proof-linked`. `tests.forRequirement` lists the harnesses of a requirement under `proofs`, apart from
its tests.

## The rules

All are deterministic: they read the syntax tree and the record, never run Kani. All are new in v0.14, at `warn` in
v0.14, at `enforce-new` in v0.15 and enforced from v0.16 (they left `RuleRollouts()`, docs/rule-rollout.md): a finding
has the severity its rule emits, a warning, and a located POA&M defers entry defers it as it defers any warning.

| Code | Where | Reports |
| --- | --- | --- |
| `verification.proof_unrecorded` | harness | no row in the record, or no readable record |
| `verification.proof_stale` | harness | the crate changed since the run was recorded |
| `verification.proof_failed` | harness | the current recorded run failed |
| `verification.proof_missing` | requirement | `analysis` among its `verificationMethods`, realized in Rust (Rust production code links it, or a unit it applies to owns Rust code), and no harness links it. A machine invariant that lists it does not count: Quint proves the model, not the Rust code |
| `verification.proof_vacuous` | harness | a `#[kani::proof]` without assertion or cover, or a current run with an unsatisfiable cover or an unreachable own assertion or cover |
| `verification.proof_unbounded` | harness | a loop in the harness, or in a crate function it reaches by name, without `#[kani::unwind]` or a recorded bound |
| `verification.proof_stub_unreasoned` | stub attribute | a `#[kani::stub]` without a reason comment |
| `verification.proof_unsafe_unproved` | function | an `unsafe fn` of a crate with harnesses that no harness reaches and no `proof_for_contract` names |
| `verification.proof_contract_unchecked` | function | a function with Kani contracts that no `proof_for_contract` harness checks |

A harness without `TRLC-LINKS` is already `code.missing_trlc_link`, so there is no separate rule for an orphan
harness. The rules judge only crates that hold a harness; the model cannot mark which crates require proofs, which
engineering-flow decides by tier.

### Proposed, not implemented

- **Contract harness without a target in the crate**: `proof_for_contract(f)` naming no function of the crate (a
  renamed function). Kani fails to compile it, so the record already shows it.
- **Bound too small**: a recorded `unwinding assertion` failure. Kani reports it as a failed check, so
  `verification.proof_failed` covers it; a dedicated message could name `#[kani::unwind]`.
- **Requirement method mismatch**: a harness that links a requirement whose `verificationMethods` lack `analysis`. A
  model consistency signal rather than a proof defect.
- **Crates that require proofs in the model**: a model field marking the units or crates that must have harnesses, so
  `proof_missing` and `proof_unsafe_unproved` need no tier logic outside the engine. It is a schema change.
