// ENGMODEL-OWNER-UNIT: FU-CODEMAP-INFERENCE

// Package kani reads the output of a cargo kani run and keeps the run record
// generated/kani/results.json, the evidence of Kani proofs of Rust code
// (ADR-EMG-252, REQ-EMG-252 to REQ-EMG-260). Kani proves a property for every
// input within its bounds; the engine reads a harness as verification code of
// kind proof and a recorded run as its evidence.
//
// # What the code scan reads
//
// The code scan (package codemap) reads #[kani::proof] and
// #[kani::proof_for_contract(f)], also through #[cfg_attr(kani, ..)], as a
// harness: a test entry point of kind proof, never implementation. Items under
// #[cfg(kani)] (or cfg(all(kani, ..))), and files or modules with
// #![cfg(kani)], are test-only code: a helper needs no TRLC-LINKS, and a link
// on it is verification.helper_link. #[kani::requires], #[kani::ensures] and
// #[kani::modifies] on a production function are its contracts; the function
// stays production code.
//
// A harness links requirements with TRLC-LINKS directly above it, like a
// test. Its links make a requirement proof-linked: verified, with the harness
// under proofs of its trace row. A harness is not code of the requirement, so
// a requirement that only a harness links is verified, not implemented.
//
// # A harness the trace counts
//
// (The example drops the colon after TRLC-LINKS so that the scan of this file
// does not read it as a marker; a real marker is the name, a colon and the IDs.)
//
//	// TRLC-LINKS REQ-PAY-001
//	pub fn clamp_add(a: u8, b: u8) -> u8 {
//	    a.saturating_add(b)
//	}
//
//	#[cfg(kani)]
//	mod verification {
//	    use super::*;
//
//	    // TRLC-LINKS REQ-PAY-001
//	    #[kani::proof]
//	    #[kani::unwind(5)]
//	    fn clamp_add_never_wraps() {
//	        let a: u8 = kani::any();
//	        let b: u8 = kani::any();
//	        let r = clamp_add(a, b);
//	        assert!(r >= a);                // the property
//	        kani::cover!(r == u8::MAX);     // the inputs reach the interesting path
//	    }
//	}
//
// State the property with assert!, assert_eq!, assert_ne! or kani::assert; a
// harness without one only checks that the code does not panic, so add a
// kani::cover! that shows the code is reached. A cover no input satisfies, or
// an assertion no input reaches, means the kani::assume calls exclude the
// inputs the proof is about. Bound the loops with #[kani::unwind(N)], N one
// more than the most iterations its inputs allow, or record the run with the
// --default-unwind it used. Give every #[kani::stub(original, replacement)] the
// reason it is sound in a // comment after the attribute or on the line above
// it. Check every contract with a #[kani::proof_for_contract(f)] harness, and in
// a crate with harnesses reach every unsafe fn from a harness.
//
// # The run record
//
// engkani record reads the output of one cargo kani run of one crate and
// never runs Kani: CI runs the pinned Kani and saves or pipes its output, so
// the record names exactly the run that produced it. A second record of a
// crate replaces its rows. The record (schema engmod-kani-results/1) has the
// Kani and CBMC versions and one row per harness: the crate name and
// directory (relative to the model), the harness path as Kani prints it, its
// file and line, the verdict (successful, failed, or error when the output has
// no verdict for it), Kani's counts of checks, failed and unreachable checks
// (covers not included), the cover results, the failed descriptions
// (failures), the vacuous checks (vacuousChecks: unsatisfiable covers and
// unreachable own assertions or covers), the unwind bound and its source, and
// sourceSha256: the sha256 of the crate's Cargo.toml, Cargo.lock and every .rs
// file below the crate directory without target/, dot-directories and nested
// crates. Parse reads the regular and the terse output of Kani 0.68.
//
// The record is unsigned, like the Quint evidence: whoever can edit the
// repository can write a passing row. The hash keeps stale rows out but does
// not prove that Kani ran, so CI runs cargo kani and engkani record again and
// compares the record with the committed one. The hash covers the crate only:
// a change in another workspace crate it depends on does not make its rows
// stale.
//
// # What counts as proved
//
// The trace finds the row of each harness by crate directory and harness path
// and compares its sourceSha256 with the crate on disk:
//
//	Row                                         Harness result  Requirement
//	none, or no readable record                 unrecorded      proof-linked, not-run
//	another sha256                              stale           proof-linked, no evidence
//	current, successful, but no property or     vacuous         proof-linked, no evidence
//	  a vacuous check
//	current, successful                         pass            proved: analysis in evidenceMethods,
//	                                                            result passed unless something else fails
//	current, failed or error                    failed          failed, like a failing test
//
// trace.matrix (MCP and engtrace) gives each row proofs (harness, path, line,
// kind, crate, result with its reason, and the verdict, check counts, covers
// and unwind bound of the run), proofLinked and proved, and the summary
// proofLinked and proved (left out when zero). A dependency requirement that
// only harnesses verify has the delegated status proof-linked.
// tests.forRequirement lists the harnesses of a requirement under proofs,
// apart from its tests.
//
// # The rules
//
// The rules read the syntax tree and the record and never run Kani. They were
// new at warn in v0.14, enforce-new in v0.15 and are enforced from v0.16: a
// finding has the severity its rule emits, a warning, and a located POA&M
// defers entry defers it as any warning.
//
//	verification.proof_unrecorded         harness      no row, or no readable record
//	verification.proof_stale              harness      the crate changed since the run was recorded
//	verification.proof_failed             harness      the current recorded run failed
//	verification.proof_missing            requirement  analysis among its verificationMethods, realized
//	                                                   in Rust, and no harness links it (a machine
//	                                                   invariant does not count: Quint proves the model)
//	verification.proof_vacuous            harness      no assertion or cover, or an unsatisfiable cover
//	                                                   or unreachable own check in the current run
//	verification.proof_unbounded          harness      a loop in it, or in a crate function it reaches
//	                                                   by name, without #[kani::unwind] or a recorded bound
//	verification.proof_stub_unreasoned    stub         a #[kani::stub] without a reason comment
//	verification.proof_unsafe_unproved    function     an unsafe fn of a crate with harnesses that no
//	                                                   harness reaches and no proof_for_contract names
//	verification.proof_contract_unchecked function     Kani contracts that no proof_for_contract checks
//
// A harness without TRLC-LINKS is already code.missing_trlc_link. The rules
// judge only crates that hold a harness; the model cannot mark which crates
// require proofs (engineering-flow decides that by tier).
package kani
