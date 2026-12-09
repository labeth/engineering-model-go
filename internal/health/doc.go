// ENGMODEL-OWNER-UNIT: FU-CODE-HEALTH

// Package health measures the maintainability of the source of a model: the
// engine behind enghealth scan, check and baseline. It reads Go, Rust,
// TypeScript and TSX, JavaScript and Python with the tree-sitter grammars of
// the code scan. It needs no health block in engmod.yml (the block only
// configures it) and it is separate from engdoc: nothing in validation or
// generation changes. The root package offers it as ScanHealth, CheckHealth,
// ImportHealthReport, EncodeHealthReport, EncodeHealthCheck, HealthSARIF and
// HealthCheckSARIF.
//
// # What it measures
//
// For each function, method and named closure: cyclomatic complexity,
// logical lines, nesting depth, bumps (top-level control structures that
// contain another control structure, the bumpy road), boolean operators in one
// condition, parameters and, in tests, the longest run of consecutive
// assertions. Anonymous closures count toward the function around them; a
// named closure or nested function is a unit of its own and its rows are not
// counted again in the function around it.
//
// Ten smells follow, each with a warn and a high limit (ADR-EMG-047):
// health.complex_method, health.large_method, health.deep_nesting,
// health.bumpy_road, health.complex_conditional, health.excess_arguments,
// health.primitive_obsession, health.brain_method,
// health.large_assertion_block and health.duplicated_assertion_block. A smell
// that cannot be computed for a language (primitive obsession needs known
// types, so never for JavaScript) is listed as unsupported in the report and
// is never a silent zero.
//
// The definitions, limits, weights and bands are this project's own, built
// from public ideas (McCabe complexity, the brain method of Lanza and
// Marinescu, the bumpy road of Tornhill's public writing). They are not
// CodeScene's Code Health and make no claim to match it; no CodeScene code or
// weights are used.
//
// # Score
//
// A file starts at 10.0. Each finding deducts the weight of its code times a
// severity factor (warn 1, high 2). The deductions of one function add up;
// across the functions of the file the worst function counts fully, the next
// times 0.5 and every other function times 0.25, but what the functions beyond
// the second count adds up to at most 2.0 points in total (scoring version 2,
// ADR-EMG-059; if it would be more, those deductions are scaled down together,
// so the number of mediocre functions in a file cannot decide its band alone).
// The result is clamped to 1.0..10.0 and rounded to one decimal. Bands: green
// from 8.0, yellow from 4.0, red below. Every score carries the deductions that
// produced it. The report carries scoringVersion; scores of different versions
// are not comparable. Test files are scored apart and left out of the
// production roll-ups.
//
// Weights (scoring version 2; version 1 had the same weights and no cap):
//
//	complex_method 1.0       large_method 0.8          deep_nesting 1.0
//	bumpy_road 1.0           complex_conditional 0.6   excess_arguments 0.5
//	primitive_obsession 0.3  brain_method 1.5          large_assertion_block 0.3
//	duplicated_assertion_block 0.3
//
// Example: function A with a high complex_method (2.0) and a warn
// deep_nesting (1.0), function B with a warn large_method (0.8) and function C
// with a warn excess_arguments (0.5) count 2.0 + 1.0 + 0.8 x 0.5 + 0.5 x 0.25
// = 3.525, so the file scores 6.475, rounded to 6.5, yellow. With the cap: a
// file whose worst function deducts 3.0, whose second deducts 2.0 and whose
// other eight functions deduct 2.0 each counts 3.0 + 2.0 x 0.5 +
// min(8 x 2.0 x 0.25 = 4.0, 2.0) = 6.0 and scores 4.0, yellow (version 1
// counted 8.0 and scored 2.0, red); each of the eight is shown with counted
// 0.25 x 2.0 x 0.5 = 0.25 in the deductions, so the counted amounts still add
// up to what was deducted.
//
// # Roll-ups
//
// File; functional unit (the LOC-weighted mean of its production files and
// the worst file, attributed by the file-level owner-unit marker);
// requirement (the functions that requirement-linked symbols lie in, joined by
// path and line range: the findings and the worst file score); and project
// (LOC-weighted mean, worst file, files per band). A tests block reports the
// test files.
//
// # Scope and skipped files
//
// The scan covers the code scope the other tools use: the module root minus
// git-ignored files, nested modules, dot directories, node_modules, vendor,
// inferenceHints.exclude, health.exclude and the default excludes
// generated/**, vendor/**, node_modules/**, .engmod/** and .git/**. Paths
// given on the command line are files or directories inside the project root,
// after the flags.
//
// A source file above 4 MiB, one that is not a regular file or cannot be read,
// one whose path holds a control character, and one the engine cannot analyse
// (including syntax nested more than 10,000 levels deep or an analysis that
// exceeds its 15 second budget) is a health.file_skipped or
// health.file_failed diagnostic; so is a directory the walk cannot read
// (health.file_skipped, with the directory as its path). A file the parser
// could only partly read (ERROR or MISSING syntax nodes, counted in
// syntaxErrors of the file, at most 1000) is analysed as far as the parser
// recovered it and gets a health.syntax_error diagnostic, since the functions
// it lost are not measured. When the code scan of the model fails, the unit
// and requirement roll-ups are empty and a health.rollup_unavailable
// diagnostic says so (for example one line longer than the scanner accepts).
// A file that was not analysed is not a clean file: these diagnostics have the
// level of health.regression at the tier (a warning up to mvp, an error from
// product and from mvp with the safety bundle), so from product they count in
// the errors of the summary and fail scan --fail-on-error. The parse has a 10
// second timeout.
//
// # Result cache
//
// scan and check cache the result of each file under .engmod/cache/health,
// keyed by the content, the limits, the scoring version and the engine
// version, which is what makes a repeated run fast. The cache is not trusted
// by default, because its key can be computed from public inputs and a
// committed entry could turn a finding into a pass. It is therefore off where
// the environment variable CI is non-empty unless --cache is given, and it is
// refused for a run (a note on stderr; the run goes on without it) while
// git ls-files .engmod lists any tracked file. Each entry also carries a
// structural digest (sha256 over the key and the canonical JSON of the
// result), so an entry that was edited or truncated is a miss. The digest is
// not a signature and does not stop a forged entry made with the public key
// rule, which is why the two rules above exist. --no-cache turns the cache
// off.
//
// # Report formats
//
// json is the report engmod-health/1 (docs/health-report.schema.json, JSON
// Schema draft 2020-12): engine and scoring version, the tier, the level
// (error or warning) of each code at that tier, files with scores, deductions
// and functions, waived findings, roll-ups and a summary. It has no timestamp
// and no absolute path, every list is sorted and the encoding is canonical, so
// two runs on one tree are byte-identical. sarif is SARIF 2.1.0 (one run,
// driver enghealth, one rule per code, one result per finding, stable
// partialFingerprints; a waived finding is a suppressed result).
//
// scan --import loads a report that another engine wrote and validates it
// against the schema: another schema string, a missing required field, an
// unknown field, a scoringVersion other than 1 or 2, a score outside
// 1.0..10.0, a band that does not match its score or a path outside the
// repository is a setup error. It renders the report in any format; with
// --tier or --model the levels are recomputed for that tier. The scores of an
// imported report are taken as they are and not recomputed; the scoring
// version that was read is printed on stderr. The levels of an imported report
// are not trusted either: --fail-on-error with --import needs --model or
// --tier (otherwise exit 2).
//
// Text output escapes every control character of a path or message (\x0a,
// \x1b), so a file name cannot start a workflow command in a CI log or move a
// terminal cursor; --out writes through a temporary file and a rename and
// refuses an existing target that is not a regular file (a symbolic link, for
// instance).
//
// # Tiers and limits
//
// Severity follows the tier policy of engdoc (ValidateBundle uses the same
// table): every smell code is a warning up to mvp and an error at product and
// operational (from mvp with the safety bundle), lifecycle.raise: [health.*]
// makes them errors at any tier, and a project without a tier gets warnings.
// health.file_below_floor (a file below 10.0 that no baseline entry covers)
// has the same row. At product and operational the scan applies stricter
// default limits (ADR-EMG-059); below product the defaults apply. Warn and
// high limits:
//
//	code                   product and operational   below product
//	complex_method         8 and 15                  10 and 20
//	large_method           50 and 100                70 and 120
//	deep_nesting           3 and 4                   4 and 5
//	bumpy_road             2 and 3                   2 and 3
//	complex_conditional    3 and 5                   3 and 5
//	excess_arguments       4 and 6                   5 and 7
//	large_assertion_block  5 and 8                   6 and 10
//
// A health.thresholds entry or an override still replaces the limits of its
// code. The strict limits are calibrated by the dogfood report (kept in git at
// c0ee5a0:docs/code-health-dogfood.md); the project owner confirms or moves
// them.
//
// To keep a finding at product or operational, add a decision with status
// accepted that explains why, and a waiver for the code, file and qualified
// function name (Type.Method) in the health block. The finding then appears
// under waived with its decision instead of in the function and no longer
// lowers the score. A waiver that matches no finding is health.waiver_unused
// (an error where the debt is an error), so a stale waiver does not hide debt.
// A decision that is missing or not accepted is health.waiver_unjustified.
//
// # The regression gate (check)
//
// check compares the source files that changed against a base revision and
// fails only on a regression, so a project with existing debt can hold new
// code to the bar at once (ADR-EMG-053, ADR-EMG-059). A finding is keyed by
// file, qualified function name and code. It is new when it is absent at base,
// worsened when it is present at base and at head either of a higher severity
// or with a metric that grew by at least 20 percent, and existing otherwise. A
// regression (health.regression) is a new or worsened finding of severity
// high. A function that was renamed or moved with the same body is not new, a
// deleted file or function produces nothing, and a finding that a waiver
// covers is left out of both sides, so it is existing and never a regression
// (it is counted as waived). The base file is read with git show as raw bytes;
// nothing is checked out.
//
// The comparison is always with the merge base of --base and the head, as
// git diff base...head does, so a branch that is behind the base does not see
// the later work of the base as its own regressions; Base of the report is
// that merge base and a note says when it differs from the tip of the base
// revision; without a common ancestor the tip is used, with a note. The
// limits, excludes, thresholds, overrides, waivers and the result cache are
// those of scan. The check reads only the model, git and the changed files; it
// does not build the roll-ups, so it takes about 0.3 s on a one-file change
// with a warm cache.
//
// The check also evaluates health.file_below_floor for the changed source
// files at the head: a file that gets below the floor, or is new below it,
// with no baseline entry covering it (the baseline of the head manifest is
// read for this only; a regression is still never baselined) is listed under
// belowFloor in the JSON report, as a SARIF result of the rule
// health.file_below_floor, and fails the check where the code is an error
// (product and operational; from mvp with the safety bundle). A changed file
// that was already below the floor at the base and is not covered fails like a
// new one.
//
// health.regression is a warning below product and an error from product
// (from mvp with the safety bundle; lifecycle.raise is honoured). The check
// exits 1 when at least one regression is an error at the tier; each is
// printed as
//
//	file:line function: code (new|worsened) metric before -> metric after
//
// with its message. It also exits 1 when a changed source file was skipped
// (above 4 MiB, the same cap for the work tree and for --head, or not a
// regular file) or has syntax errors the change brought in at a tier where a
// regression is an error, since its findings are unknown; when the policy is
// weakened against the base revision without a recorded policyDecision where
// health.policy_weakened is an error; and when a changed file is below the
// floor with no baseline cover where health.file_below_floor is an error.
//
// Exit 2 is a setup error, never a pass: the model does not load, an unknown
// tier, a path outside the project or a bad flag or format, the project is not
// in a git work tree, an invalid revision, a base revision that is not
// available (an unknown name, or a shallow clone that lacks it; the message
// says to fetch more history, for example fetch-depth: 0 in CI) or a manifest
// at the base that is not YAML. In a repository without a commit there is no
// base: every finding is new, and a note says so. The git child gets an
// allow-listed environment with the user and system configuration switched off
// (GIT_CONFIG_GLOBAL=/dev/null, GIT_CONFIG_NOSYSTEM=1, so a safe.directory
// setting does not apply), the hooks, the filesystem monitor, external diff
// and textconv drivers disabled, and at most 64 KiB of its stderr kept; a file
// name with a control character is refused (exit 2).
//
// The text output of check is a short summary: the changed files with score
// and band before and after, the regressions, the counts of new, worsened,
// existing and waived findings, and the verdict. json is the delta report
// engmod-health-delta/1 (base and head commits, notes, files, all entries, the
// blocking entries and the skipped files) plus levels, regressionLevel,
// counts, waived, policyWeakened, policyLevel, policyDecision, belowFloor,
// floorLevel and failed; it is sorted, canonical and without timestamps or
// absolute paths, so two runs are byte-identical. sarif is SARIF 2.1.0 with
// the regressions as its results (rule health.regression, the level it has at
// the tier, the smell code in the properties of the result; the artifact uri
// is the repository-relative path with each segment percent-encoded, for
// example app/%5Bid%5D.tsx), plus health.file_skipped for each skipped
// changed file, health.policy_weakened for each unrecorded weakening and
// health.file_below_floor for each changed file below the floor that no
// baseline entry covers, their rules present only when there are results. With
// --out the failure is still printed on stderr.
package health
