// ENGMODEL-OWNER-UNIT: FU-CLI-ORCHESTRATION
package engws

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// nodeWrapperReporting is a .github/engmod-check.mjs that names
// --workspace-root and --summary and reports its arguments, working directory
// and environment as error lines, then fails.
const nodeWrapperReporting = `#!/usr/bin/env node
// Adds --workspace-root unless given; passes --summary through.
console.log('tool.args [error] ' + process.argv.slice(2).join(' '));
console.log('tool.cwd [error] ' + process.cwd());
for (const key of ['GOWORK', 'ENGMOD_WORK', 'ENGFLOW_TOOLS_HOME', 'ENGWS_TEST_SECRET_TOKEN', 'NODE_OPTIONS']) {
  console.log('tool.env [error] ' + key + '=' + (process.env[key] ?? '<unset>'));
}
process.exit(1);
`

// nodeWrapperPassing is a .github/engmod-check.mjs that names
// --workspace-root and passes.
const nodeWrapperPassing = `#!/usr/bin/env node
// Adds --workspace-root unless given.
console.log('engmod model validated');
`

// writeNodeWrapper writes dir/.github/engmod-check.mjs.
func writeNodeWrapper(t *testing.T, dir, source string) {
	t.Helper()
	write(t, filepath.Join(dir, ".github", checkWrapperFile), source)
}

// needNode skips the rest of a test when node is not on PATH, except in CI,
// where the node route must not go untested unnoticed.
func needNode(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("node"); err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("node is not on PATH in CI; the node check wrapper route is untested")
		}
		t.Skip("node is not on PATH")
	}
}

// The node wrapper of the current template is the repository's own check when
// it names --workspace-root, and wins over a Go directory; without the flag it
// is not used, so a current Go directory is (older projects), and a checkout
// with neither is engine.check_template_stale.
// Mutation: detecting only .github/engmod-check (the bug), preferring the Go
// directory, or using a wrapper without the flag fails a row.
// TRLC-LINKS: REQ-EMG-180
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION
func TestNodeCheckWrapperRouting(t *testing.T) {
	cases := []nodeRoutingCase{
		{"wrapper with the flag", nodeWrapperReporting, "", routeExec, true, true},
		{"wrapper with the flag, no --summary", nodeWrapperPassing, "", routeExec, true, false},
		{"wrapper with the flag and a current Go directory", nodeWrapperPassing, templateGoMod, routeExec, true, false},
		{"wrapper without the flag", "console.log('no flag');\n", "", routeStale, false, false},
		{"wrapper without the flag and a current Go directory", "console.log('no flag');\n", templateGoMod, routeExec, false, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) { assertNodeRouting(t, c) })
	}
}

// nodeRoutingCase is one checkout's wrapper and Go directory and the route
// and check they give.
type nodeRoutingCase struct {
	name    string
	wrapper string
	gomod   string // "" writes no Go directory
	route   checkRoute
	node    bool
	summary bool
}

// assertNodeRouting writes the checks of the case and checks the route, the
// detected check and, for a stale checkout, the result.
// TRLC-LINKS: REQ-EMG-180
func assertNodeRouting(t *testing.T, c nodeRoutingCase) {
	t.Helper()
	root := t.TempDir()
	dir := checkout(t, repoSpec{Root: root, Name: "if-a"})
	writeNodeWrapper(t, dir, c.wrapper)
	if c.gomod != "" {
		writeTemplate(t, dir, templateFiles{c.gomod, currentSource})
	}
	if got := routeOf(dir, CheckOptions{Root: root}); got != c.route {
		t.Fatalf("route %d, want %d", got, c.route)
	}
	got := detectPinnedCheck(dir)
	if got.node != c.node || got.summary != c.summary {
		t.Fatalf("detected %+v, want node %v summary %v", got, c.node, c.summary)
	}
	if c.route == routeStale {
		result := RunChecks(context.Background(), []CheckTarget{{Entry: Entry{Checkout: Checkout{Name: "if-a", Dir: dir}}, Reason: "local"}}, CheckOptions{Root: root})[0]
		assertStaleNamesBothChecks(t, result, dir)
	}
}

// assertStaleNamesBothChecks checks a stale result whose message names the
// wrapper and the Go directory and whose fix installs the current template.
// TRLC-LINKS: REQ-EMG-180
func assertStaleNamesBothChecks(t *testing.T, result CheckResult, dir string) {
	t.Helper()
	assertStaleResult(t, result, dir)
	if want := "no .github/engmod-check.mjs or .github/engmod-check that takes --workspace-root"; !strings.Contains(result.Lines[0], want) {
		t.Fatalf("stale line %q lacks %q", result.Lines[0], want)
	}
	if want := "  fix: run engflow upgrade --root " + dir + " to install the current check template (.github/engmod-check.mjs)"; !strings.HasPrefix(result.Lines[1], want) {
		t.Fatalf("fix line %q, want prefix %q", result.Lines[1], want)
	}
}

// The node wrapper runs with node in the checkout, with the arguments of the
// Go route (the absolute model, code root ., the workspace root, --summary)
// and its environment: GOWORK=off without a tool go.work, ENGMOD_WORK naming
// the root work file, ENGFLOW_TOOLS_HOME for the pinned tools, and no other
// variable of the caller. A Go directory next to it with an older pin is not
// run, so its pin is not reported.
// Mutation: running the wrapper without --workspace-root or --summary,
// passing the unfiltered environment (NODE_OPTIONS or a token), dropping
// ENGFLOW_TOOLS_HOME from the allowlist, or reporting the Go directory's pin
// fails this test.
// TRLC-LINKS: REQ-EMG-068, REQ-EMG-180, REQ-EMG-181
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION
func TestNodeCheckWrapperRunsWithTheGoRouteArguments(t *testing.T) {
	needNode(t)
	withEngineVersion(t, "v0.12.0")
	t.Setenv("ENGMOD_WORK", "")
	t.Setenv("ENGFLOW_TOOLS_HOME", "/tools/home")
	t.Setenv("ENGWS_TEST_SECRET_TOKEN", "s3cret")
	t.Setenv("NODE_OPTIONS", "--require /nonexistent/preload.js")
	root := t.TempDir()
	dir := checkout(t, repoSpec{Root: root, Name: "if-a"})
	writeNodeWrapper(t, dir, nodeWrapperReporting)
	writeTemplate(t, dir, templateFiles{engineRequire("v0.10.0"), currentSource})
	work := filepath.Join(root, "engmod.work.yml")
	write(t, work, "schemaVersion: 3\nreplacements: []\n")
	target := CheckTarget{Entry: Entry{Checkout: Checkout{Name: "if-a", Dir: dir}}, Reason: "local"}
	result := RunChecks(context.Background(), []CheckTarget{target}, CheckOptions{Root: root})[0]
	if result.Method != "exec .github/engmod-check.mjs" || !result.Failed {
		t.Fatalf("want a failing exec of the wrapper, got %+v", result)
	}
	assertLinesExactly(t, result.Lines,
		"tool.args [error] --model "+filepath.Join(dir, "engmod.yml")+" --code-root . --workspace-root "+root+" --summary",
		"tool.cwd [error] "+evalSymlinks(t, dir),
		"tool.env [error] GOWORK=off",
		"tool.env [error] ENGMOD_WORK="+work,
		"tool.env [error] ENGFLOW_TOOLS_HOME=/tools/home",
		"tool.env [error] ENGWS_TEST_SECRET_TOKEN=<unset>",
		"tool.env [error] NODE_OPTIONS=<unset>",
	)
}

// assertLinesExactly fails unless lines are want, in order.
// TRLC-LINKS: REQ-EMG-180
func assertLinesExactly(t *testing.T, lines []string, want ...string) {
	t.Helper()
	if strings.Join(lines, "\n") != strings.Join(want, "\n") {
		t.Fatalf("lines:\n%s\nwant:\n%s", strings.Join(lines, "\n"), strings.Join(want, "\n"))
	}
}

// evalSymlinks resolves path, the form process.cwd() reports.
func evalSymlinks(t *testing.T, path string) string {
	t.Helper()
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	return resolved
}

// The default engws check passes for a checkout whose only check is a
// passing node wrapper, as in projects from the current engineering-flow
// template, and names the wrapper as the method.
// Mutation: reporting such a checkout as engine.check_template_stale (the
// bug) makes the exit code 1 and fails this test.
// TRLC-LINKS: REQ-EMG-180
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION
func TestCheckCLIRunsTheNodeCheckWrapper(t *testing.T) {
	needNode(t)
	root := t.TempDir()
	dir := checkout(t, repoSpec{Root: root, Name: "if-a"})
	writeNodeWrapper(t, dir, nodeWrapperPassing)
	code, out, errOut := runMain(t, allPublished("if-a"), "--root", root, "check")
	if code != 0 || strings.Contains(out, "engine.check_template_stale") {
		t.Fatalf("check exits %d:\n%s\n%s", code, out, errOut)
	}
	assertOutputHas(t, out, "ok   if-a (0 errors, 0 warnings) [exec .github/engmod-check.mjs; local]",
		"runs each checkout's own .github/engmod-check.mjs or .github/engmod-check")
}

// A wrapper that cannot start because node is not on PATH fails its checkout
// and says why; it is not checked by the Go directory or the library instead.
// Mutation: dropping the start error from execFailure (an empty line, the old
// behaviour), or falling back to another route, fails this test.
// TRLC-LINKS: REQ-EMG-180
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION
func TestNodeCheckWrapperWithoutNodeSaysWhy(t *testing.T) {
	root := t.TempDir()
	dir := checkout(t, repoSpec{Root: root, Name: "if-a"})
	writeNodeWrapper(t, dir, nodeWrapperPassing)
	writeTemplate(t, dir, templateFiles{templateGoMod, currentSource})
	t.Setenv("PATH", t.TempDir())
	target := CheckTarget{Entry: Entry{Checkout: Checkout{Name: "if-a", Dir: dir}}, Reason: "local"}
	result := RunChecks(context.Background(), []CheckTarget{target}, CheckOptions{Root: root})[0]
	if !result.Failed || result.Method != "exec .github/engmod-check.mjs" || len(result.Lines) != 1 {
		t.Fatalf("want one failure line of the wrapper route, got %+v", result)
	}
	if line := result.Lines[0]; !strings.HasPrefix(line, "cannot run the check: ") || !strings.Contains(line, `"node"`) {
		t.Fatalf("failure line %q does not name node", line)
	}
}
