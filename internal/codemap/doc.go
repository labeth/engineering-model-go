// ENGMODEL-OWNER-UNIT: FU-CODEMAP-INFERENCE

// Package codemap scans the source files of a module for the trace markers
// that link code to the engineering model, and finds the declarations they
// sit on. The markers answer four questions: which functional unit owns a
// file, which requirements a declaration implements or verifies, which
// architecture entity an API, interface, schema, runtime resource or adapter
// represents, and which files and declarations need attention when a
// requirement or model entity changes.
//
// # Markers
//
// A file names its owning functional unit once, at its top:
//
//	// ENGMODEL-OWNER-UNIT: FU-CODEMAP-INFERENCE
//	package codemap
//
// Point it at a functional unit, never a group. A file that spans units is
// better split; otherwise name the dominant owner and add declaration links
// for the mixed parts. Generated files are left out of the scan
// (inferenceHints.exclude) rather than given an owner.
//
// A declaration names the requirements it implements or verifies in the
// comment directly above it; stacked lines accumulate. (The examples in this
// comment drop the colon after TRLC-LINKS and ENGMODEL-LINKS so that the
// scan of this file does not read them as markers; a real marker is the name,
// a colon and the IDs.)
//
//	// TRLC-LINKS REQ-EMG-010
//	func inferCodeItems() {}
//
// Link behavior-bearing declarations, the smallest stable boundary that is
// useful for review and impact analysis, and only to requirements the
// declaration directly implements or verifies: never every nearby requirement,
// a whole file for one function, or text that is no requirement ID.
//
// A declaration that represents an authored architecture entity names its
// concrete model IDs (IF-*, FLOW-*, DO-*, CTRL-*, FU-*, DEP-*, TS-*, RISK-*
// and the like), never catalog vocabulary:
//
//	// ENGMODEL-LINKS IF-CLI-ENGMCP, DO-MCP-TOOL-RESULT, EVT-MCP-TOOL-CALL-RECEIVED
//	// TRLC-LINKS REQ-EMG-007, REQ-EMG-008
//	func handleToolCall() {}
//
// Requirement links say why the behavior exists; model links say where the
// code sits in the architecture. The MCP tools interfaces.implementations and
// model.implementations answer from these markers only, so a declaration with
// no concrete ID cannot be found by them. Link HTTP, gRPC and CLI handlers,
// queue publishers and consumers, request, response and event types, external
// clients, auth and validation middleware and persistence adapters to the
// interface, flow, data object, event, control, trust boundary, deployment
// target or referenced element they stand for. Framework code without a
// narrower ID links to its owning FU-* and the closest flow, control,
// deployment target or artifact.
//
// In C and C++ the markers go in // or /* */ comments directly above the
// definition (a template <...> header may stand between); a prototype in a
// header is no definition, so link the definition in the .c or .cpp file. In
// Rust the marker block may stand above or below the attributes of an item
// such as #[derive(..)].
//
// Container build files (Dockerfile, Containerfile, *.Dockerfile,
// *.Containerfile) may carry the three markers as # comment lines, and
// Markdown files the same markers in HTML comments outside code fences (a
// fence closes only on one at least as long, as in CommonMark) and outside
// lines indented four or more columns. These markers apply to the whole file,
// which implements (never verifies) the linked requirements under its
// CODE-<PATH> identifier; they are optional, so an unmarked Dockerfile or
// README raises nothing. Only regular files up to 512 KiB are read; larger
// files and symlinks are skipped.
//
// Runtime manifests name their owner with the annotations
// engmodel.dev/owner-unit and engmodel.dev/runtime-description (the deployed
// responsibility, not the file path); a managed resource outside the
// repository is a referenced element, deployment target, interface, data
// object or control of the model.
//
// # What the scan enforces
//
// On the command line (engdoc, engtrace, engoscal, enggemara) a relative
// --code-root is relative to the current directory, and one that does not
// exist stops the command with status 2; the library options (CodeRoot)
// resolve a relative path against the directory of the model. The default is
// the module root.
//
// The scan covers the module root: the git working tree root, or the
// manifest directory when another engmod.yml encloses the model. Directories
// that hold another engmod.yml, git-ignored files and the
// inferenceHints.exclude globs (dir/** for a subtree) are skipped; there is no
// include list, and inferenceHints.codeSources is rejected
// (model.code_sources_removed). Every file in scope has the ID CODE-<PATH>
// (app/internal/capture.go is CODE-APP-INTERNAL-CAPTURE-GO) and each traced
// declaration CODE-<PATH>--<NAME>; model data such as sourceRefs may name
// them, and validation fails when the file or declaration is gone or the ID
// is ambiguous. referencedElements are for artifacts outside the repository.
//
// A trace-required declaration without TRLC-LINKS is code.missing_trlc_link,
// an error. A TRLC-LINKS or ENGMODEL-LINKS marker whose ID does not resolve in
// the nearest enclosing model is code.dangling_requirement_link or
// code.dangling_model_link (internal/trace), also errors: engdoc then fails
// its zero-error gate and engtrace exits 1. Code is scoped to its nearest
// enclosing model root, so links resolve against the closest model rather
// than the whole tree. A requirement with no implementing code or test is the
// warning requirement.orphan, and a requirement linked from code that does
// not exist raises requirement.internal_link. Not enforced: a file without
// ENGMODEL-OWNER-UNIT, and model links on public APIs and schemas.
//
// Language details the table below does not show:
//
//   - JavaScript (.js, .mjs, .cjs): named functions and generators, methods,
//     classes and directly bound function values. Anonymous callbacks and
//     top-level statements are not declarations; classic-script load order
//     and runtime behavior are not inferred. Syntax errors and several
//     declarations on one line are errors rather than ambiguous trace credit.
//   - Python (.py): functions (async and nested too), methods and classes.
//     Decorated declarations keep their definition-line coordinates, and
//     multiline decorators do not detach the trace comments above them.
//     Strings and docstrings cannot create markers. Syntax errors fail
//     declaration coverage; lambdas and top-level script effects are outside
//     the scope.
//   - C and C++ (.c; .h, .hh, .hpp, .hxx, .cc, .cpp, .cxx, .h read with the
//     C++ grammar): a function's name is its declarator as written
//     (Class::method, Pool<T>::take, operator==, ~Queue), qualified by the
//     classes it is defined in, not by namespaces. Prototypes and forward
//     declarations take no markers (a marker above one is
//     code.trace_unattached). The preprocessor is not run: syntax the grammar
//     cannot read outside a function body (a macro, an #ifdef that splits a
//     declaration, a compiler extension) is the warning code.parse_error at
//     its line, since a declaration there may be missed; such errors inside a
//     function body or in a file under tests/ are not reported. Overloads
//     share an automatic trace identifier; a TRACE-ID marker names one apart.
//     enghealth does not read C or C++.
//   - Verilog (.v) is read lexically, one requirement-link block per module;
//     HDL syntax is not validated, designs are not elaborated and macros are
//     not expanded. An unresolved macro invocation that may affect a module
//     declaration and a malformed module boundary are errors; a macro in an
//     expression inside a module is a warning that asks for independent build
//     evidence; every conditional branch is inspected. Linked tb_*.v and
//     *_tb.v testbenches are verification links with status not-run until
//     result evidence is supplied.
//
// Test-source links do not count as production implementation in the trace
// matrix, and test_*.py, *_test.py and testbench links stay not-run until a
// result artifact under test-results/ reports them.
//
//	Language    Trace-required declarations                       Linkable, not required
//	Go          functions, methods, tests (helpers in *_test.go   types, API and schema structs,
//	            exempt)                                           interfaces
//	TypeScript  function declarations, methods, exported          classes, interfaces, type
//	            function variables, handlers                      aliases, components
//	TSX         as TypeScript, plus components and hooks          props types, interfaces, aliases
//	Rust        free functions, impl and trait methods, tests     structs, enums, unions, traits,
//	            (helpers under #[cfg(test)] exempt)               impl blocks, aliases, statics,
//	                                                              consts
//	Python      functions and methods (helpers in test-path       classes
//	            files exempt)
//	C, C++      function definitions with a body: free           defaulted or deleted functions;
//	            functions, Class::method definitions, in-class   named classes, structs, unions
//	            members, constructors, destructors, operators,   and enums with a body
//	            function templates (files under tests/ exempt)
//
// # What counts as a test
//
// A requirement is test-linked only through a declaration that the test
// runner of its language executes. TRLC-LINKS on any other declaration in
// test code (a helper, fake, fixture or impl FakeClock) verifies nothing and
// is the warning verification.helper_link at path:line; move the link onto the
// test. Helpers in test code need no link and do not raise
// code.missing_trlc_link; test entry points do.
//
//	Language    Test entry point                                   Test-only code
//	Go          TestX, BenchmarkX, FuzzX, ExampleX in *_test.go    every declaration in *_test.go
//	            (not TestMain, not methods)
//	Rust        #[test], #[rstest], #[test_case(..)],              items under #[cfg(test)] or
//	            #[wasm_bindgen_test], #[<path>::test] such as      #[cfg(kani)], files with
//	            #[tokio::test]; a Kani harness verifies as a       #![cfg(test)] or #![cfg(kani)],
//	            proof (see package kani)                           .rs files under tests/
//	Python      module-level test* functions and test* methods     every declaration in a test-path
//	            of a class, in test_*.py or *_test.py              file, conftest.py, tests/
//	JavaScript, no detection yet: any TRLC-LINKS in a test-path    the whole test-path file
//	TypeScript, file verifies (file level)
//	C, C++,
//	YAML,
//	Verilog,
//	Java
//
// Rust unit tests can stay inline in production files:
//
//	// TRLC-LINKS REQ-SIM-001
//	pub fn now_ms() -> u64 { 0 }       // implements REQ-SIM-001
//
//	#[cfg(test)]
//	mod tests {
//	    struct FakeClock;               // test-only: no link needed
//	    // TRLC-LINKS REQ-SIM-001
//	    #[test]
//	    fn reads_clock() {}             // verifies REQ-SIM-001
//	}
//
// A Go test is environment gated when it skips depending on an environment
// variable or testing.Short(): one of its first three statements is an if
// whose condition or initializer calls os.Getenv, os.LookupEnv or
// testing.Short() and whose body calls t.Skip, t.Skipf or t.SkipNow. A gate in
// a later statement or in a helper the test calls is not detected, so such a
// test counts as ungated. A requirement whose every linked Go test is gated is
// gatedOnly in the trace matrix and verification.gated_only.
//
// # Tested and passed
//
// The trace matrix keeps two facts apart. summary.tested and
// summary.testLinked count the requirements with at least one linked test or
// verification artifact; a linked test is not a verification.
// summary.passed counts the requirements whose linked verification has a
// recorded pass and no recorded failure in a parsed test-results/ artifact
// (JUnit XML, JSON or text). Each row with a linked verification has a result:
// passed, failed (a fail, blocked, partial or flaky result) or not-run; the
// CSV export adds a result column. The MCP tool trace.matrix with summaryOnly
// returns only the summary and the diagnostics.
package codemap
