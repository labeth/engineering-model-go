# Contributing

Thanks for contributing to `engineering-model-go`.

## Development Setup

1. Install Go.
2. Clone the repository.
3. Run the unit checks:

```bash
go test ./...
go vet ./...
```

The tests of the `internal/...` implementation packages run from the repository root (their `TestMain` changes to
the directory holding `go.mod`), so they name repository paths such as `examples/...` and `engmod.yml` directly:
`go test ./internal/integration -run TestAtlasIndustriesCompanyExample`. The package layering (imports point down
only) is the doc comment of `layerRules` in `layering_test.go`, which enforces it with `go list`.

## Code Guidelines

- Keep behavior deterministic.
- Keep model parsing and rendering logic explicit and testable.
- Keep dependency additions minimal and justified.
- Prefer small, focused pull requests.

## Pull Requests

Before opening a PR:

1. Run formatting and tests:

```bash
gofmt -w .
go test ./...
go vet ./...
```

2. Run the full validation gauntlet:

```bash
./scripts/validate-all.sh
```

   It is the single source of truth for local development and CI, and runs the strict gates that always fail the
   build:

   - `go build` succeeds.
   - `engdoc` reports 0 errors (including unresolved `TRLC-LINKS`/`ENGMODEL-LINKS`, dangling code trace links, EARS
     lint and composition checks).
   - `engtrace` reports 0 dangling code trace links per model (exit 1 otherwise).
   - artifact freshness: regenerated `ARCHITECTURE.adoc`, `DECISIONS.adoc`, `TRACE-MATRIX.json` and the other
     generated files show no drift.

   It also runs best-effort gates when their tool is on `PATH` (a missing tool is skipped, a real failure still fails
   the build): Gemara CUE schema validation (`cue`), Structurizr DSL validation (behind
   `ENGMOD_VALIDATE_STRUCTURIZR=1`, via docker or podman) and TRLC validation (`trlc`).

   The GitHub Actions `validate` job runs this script, so PRs that fail any strict gate will be blocked. Generated
   files are deterministic: when you change a model, regenerate them and commit them with the change.

3. Update tests for behavior changes. A test must not depend on what lies above `TMPDIR` (a git work tree or an
   `engmod.work.yml`): use `testutil.NoGitAbove`, `testutil.NoWorkspace` or `testutil.WorkspaceBoundary`
   (`internal/testutil/hermetic.go`).
4. If behavior changed, update the doc comments, the CUE schema comments (`internal/model/schema`) and the command
   help, then regenerate with `go run ./cmd/engdatamodel` and `go run ./cmd/engreference`; update the README if the
   change is visible to a new user. Every file under `docs/` is generated.
5. Keep sample outputs reproducible from the example project.

## Reporting Issues

Please include:

- minimal reproducible model input
- expected behavior
- actual behavior and diagnostics
