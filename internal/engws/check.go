// ENGMODEL-OWNER-UNIT: FU-CLI-ORCHESTRATION
package engws

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"

	engmodel "github.com/labeth/engineering-model-go"
	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// CheckTarget is a checkout selected for the model check and why.
type CheckTarget struct {
	Entry  Entry
	Reason string // local, depends on <checkout>, top system
}

// SelectCheckTargets returns the checkouts affected by the local set: the
// local checkouts, every checkout that depends on one of them directly or
// transitively inside the workspace, and the top systems (checkouts no other
// checkout depends on). The result is sorted by checkout name.
// TRLC-LINKS: REQ-EMG-068
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION, FU-SYSTEM-COMPOSITION
func SelectCheckTargets(plan Plan) []CheckTarget {
	consumers, dependedOn := checkConsumers(plan)
	reason := checkReasons(plan, consumers)
	for i := range plan.Entries {
		if _, seen := reason[i]; !seen && !dependedOn[i] {
			reason[i] = "top system"
		}
	}
	out := make([]CheckTarget, 0, len(reason))
	for i, why := range reason {
		out = append(out, CheckTarget{Entry: plan.Entries[i], Reason: why})
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Entry.Name < out[b].Entry.Name })
	return out
}

// checkConsumers returns, per checkout index, the checkouts that depend on it
// and whether any checkout does.
// TRLC-LINKS: REQ-EMG-068
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION, FU-SYSTEM-COMPOSITION
func checkConsumers(plan Plan) ([][]int, []bool) {
	byModule := map[string]int{}
	for i, entry := range plan.Entries {
		byModule[entry.Manifest.Module.Path] = i
	}
	consumers := make([][]int, len(plan.Entries))
	dependedOn := make([]bool, len(plan.Entries))
	for i, entry := range plan.Entries {
		for _, j := range checkDependencyIndexes(entry, byModule, i) {
			consumers[j] = append(consumers[j], i)
			dependedOn[j] = true
		}
	}
	return consumers, dependedOn
}

// checkDependencyIndexes returns the indexes of the other checkouts entry i
// depends on.
// TRLC-LINKS: REQ-EMG-068
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION, FU-SYSTEM-COMPOSITION
func checkDependencyIndexes(entry Entry, byModule map[string]int, i int) []int {
	var out []int
	for _, dep := range entry.Manifest.Dependencies {
		if j, ok := byModule[strings.TrimSpace(dep.Path)]; ok && j != i {
			out = append(out, j)
		}
	}
	return out
}

// checkReasons marks the local checkouts and, breadth first, their consumers.
// TRLC-LINKS: REQ-EMG-068
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION, FU-SYSTEM-COMPOSITION
func checkReasons(plan Plan, consumers [][]int) map[int]string {
	reason := map[int]string{}
	var queue []int
	for i, entry := range plan.Entries {
		if entry.Local {
			reason[i] = "local"
			queue = append(queue, i)
		}
	}
	for len(queue) > 0 {
		j := queue[0]
		queue = append(queue[1:], checkNewConsumers(consumers[j], reason, plan.Entries[j].Name)...)
	}
	return reason
}

// checkNewConsumers marks the consumers not yet marked in reason as depending
// on by and returns them.
// TRLC-LINKS: REQ-EMG-068
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION, FU-SYSTEM-COMPOSITION
func checkNewConsumers(consumers []int, reason map[int]string, by string) []int {
	var added []int
	for _, i := range consumers {
		if _, seen := reason[i]; !seen {
			reason[i] = "depends on " + by
			added = append(added, i)
		}
	}
	return added
}

// CheckResult is the outcome of the model check in one checkout.
type CheckResult struct {
	Target   CheckTarget
	Method   string // exec: the repo's pinned .github/engmod-check.mjs or .github/engmod-check; library: in-process
	Errors   int
	Warnings int
	Lines    []string // error lines and other failure output
	Failed   bool
}

// Line is the one-line summary: ok|FAIL repo (n errors, m warnings).
// TRLC-LINKS: REQ-EMG-068
func (r CheckResult) Line() string {
	status := "ok"
	if r.Failed {
		status = "FAIL"
	}
	return fmt.Sprintf("%-4s %s (%d errors, %d warnings) [%s; %s]", status, r.Target.Entry.Name, r.Errors, r.Warnings, r.Method, r.Target.Reason)
}

// CheckOptions configures RunChecks.
type CheckOptions struct {
	// Root is the workspace root the checks run against.
	Root string
	// InProcess forces the library check even when a repo pins its own; without
	// it a repository whose check template cannot take the workspace root is
	// engine.check_template_stale, not checked by the library (ADR-EMG-072).
	InProcess bool
	// Jobs bounds the concurrent exec checks; 0 means GOMAXPROCS.
	Jobs int
	// Refresh re-fetches every registry dependency instead of reusing the
	// module cache (ENGMOD_MODULE_CACHE=refresh), so a moved tag is seen.
	Refresh bool
}

// RunChecks runs the model check in every target. A repository that ships
// .github/engmod-check.mjs (the node wrapper of the current template) or
// .github/engmod-check (the Go directory of an older one) with
// --workspace-root support is checked with its own pinned engine (node, or go
// run, with GOWORK from ToolGoWork, so the root go.work never captures the
// check module); a Go directory's result carries engine.pin_outdated when its
// pin is older than the running engine (ADR-EMG-072). A repository
// without such a check is not checked by another route: its result is the
// error engine.check_template_stale with the remedy engflow upgrade, unless
// opts.InProcess asks for the library in this binary, which then checks every
// target in-process. Exec checks run concurrently; in-process checks run one
// at a time because they share process state (environment, caches).
// TRLC-LINKS: REQ-EMG-068, REQ-EMG-180, REQ-EMG-181
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION, FU-SYSTEM-COMPOSITION
func RunChecks(ctx context.Context, targets []CheckTarget, opts CheckOptions) []CheckResult {
	results := make([]CheckResult, len(targets))
	if opts.Refresh {
		restore := setEnv(engmodel.ModuleCacheEnv, engmodel.ModuleCacheRefresh)
		defer restore()
	}
	job := &checkJob{ctx: ctx, opts: opts, results: results}
	for _, i := range job.dispatch(targets) {
		restore := guardLock(targets[i].Entry.Dir)
		results[i] = libraryCheck(targets[i])
		restore(&results[i])
	}
	job.wg.Wait()
	return results
}

// checkJob is the shared state of one RunChecks call.
type checkJob struct {
	ctx     context.Context
	opts    CheckOptions
	results []CheckResult
	wg      sync.WaitGroup
}

// dispatch starts the exec checks, records the stale ones and returns the
// indexes of the targets to check in-process.
// TRLC-LINKS: REQ-EMG-068, REQ-EMG-180, REQ-EMG-181
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION, FU-SYSTEM-COMPOSITION
func (j *checkJob) dispatch(targets []CheckTarget) []int {
	jobs := j.opts.Jobs
	if jobs <= 0 {
		jobs = runtime.GOMAXPROCS(0)
	}
	sem := make(chan struct{}, jobs)
	var inProcess []int
	for i, target := range targets {
		switch routeOf(target.Entry.Dir, j.opts) {
		case routeExec:
			j.wg.Add(1)
			go func(i int, target CheckTarget) {
				defer j.wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()
				j.results[i] = pinnedExec(j.ctx, j.opts.Root, target)
			}(i, target)
		case routeStale:
			j.results[i] = staleResult(target)
		default:
			inProcess = append(inProcess, i)
		}
	}
	return inProcess
}

// guardLock snapshots dir/engmod.lock.yml and returns a function that puts it
// back byte for byte (or removes a lock the check created). Engines without
// the workspace lock policy (REQ-EMG-064) write engmod.lock.yml from local
// replacements; a check must not change a checkout.
// TRLC-LINKS: REQ-EMG-068
func guardLock(dir string) func(*CheckResult) {
	restoreLocal := guardLockFile(filepath.Join(dir, engmodel.CompositionLocalLockFileName))
	restore := guardLockFile(filepath.Join(dir, engmodel.CompositionLockFileName))
	return func(result *CheckResult) {
		restore(result)
		restoreLocal(result)
	}
}

// guardLockFile restores or removes one lock file after the check.
// TRLC-LINKS: REQ-EMG-068
func guardLockFile(path string) func(*CheckResult) {
	before, err := os.ReadFile(path)
	existed := err == nil
	return func(result *CheckResult) {
		after, err := os.ReadFile(path)
		switch {
		case !existed && err == nil:
			lockRemoveCreated(path, result)
		case existed && (err != nil || !bytes.Equal(before, after)):
			lockRestoreChanged(path, before, result)
		}
	}
}

// lockRemoveCreated removes a lock file the check created.
// TRLC-LINKS: REQ-EMG-068
func lockRemoveCreated(path string, result *CheckResult) {
	if os.Remove(path) == nil {
		result.Lines = append(result.Lines, "note: removed "+filepath.Base(path)+" written by the check")
	}
}

// lockRestoreChanged writes back a lock file the check changed or removed.
// TRLC-LINKS: REQ-EMG-068
func lockRestoreChanged(path string, before []byte, result *CheckResult) {
	if writeFileAtomic(path, before) == nil {
		result.Lines = append(result.Lines, "note: restored "+filepath.Base(path)+" changed by the check")
	}
}

// pinnedCheck describes a repository's own check: the node wrapper
// .github/engmod-check.mjs of the current template, which runs the engflow
// tools the repository pins, or the Go directory .github/engmod-check of an
// older template.
type pinnedCheck struct {
	present bool // a check that accepts --workspace-root
	summary bool // it also accepts --summary
	node    bool // the node wrapper, run with node; else the Go directory, run with go run
}

// detectPinnedCheck inspects dir/.github/engmod-check.mjs and then
// dir/.github/engmod-check; the first that accepts --workspace-root is used.
// Without --workspace-root a template check refuses the workspace file above
// the project, so such a check is not used.
// TRLC-LINKS: REQ-EMG-068, REQ-EMG-180
func detectPinnedCheck(dir string) pinnedCheck {
	if found := detectNodeCheck(dir); found.present {
		return found
	}
	return detectGoCheck(dir)
}

// detectNodeCheck inspects the node wrapper dir/.github/engmod-check.mjs: it
// is used when its source names --workspace-root.
// TRLC-LINKS: REQ-EMG-068, REQ-EMG-180
func detectNodeCheck(dir string) pinnedCheck {
	data, err := os.ReadFile(filepath.Join(dir, ".github", checkWrapperFile))
	if err != nil || !bytes.Contains(data, []byte("--workspace-root")) {
		return pinnedCheck{}
	}
	return pinnedCheck{present: true, node: true, summary: bytes.Contains(data, []byte("--summary"))}
}

// detectGoCheck inspects the Go directory dir/.github/engmod-check: it is used
// when it has a go.mod and a Go source that names "workspace-root".
// TRLC-LINKS: REQ-EMG-068, REQ-EMG-180
func detectGoCheck(dir string) pinnedCheck {
	checkDir := filepath.Join(dir, ".github", "engmod-check")
	if _, err := os.Stat(filepath.Join(checkDir, "go.mod")); err != nil {
		return pinnedCheck{}
	}
	var found pinnedCheck
	files, _ := filepath.Glob(filepath.Join(checkDir, "*.go"))
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		found.present = found.present || bytes.Contains(data, []byte(`"workspace-root"`))
		found.summary = found.summary || bytes.Contains(data, []byte(`"summary"`))
	}
	if !found.present {
		return pinnedCheck{}
	}
	return found
}

// pinnedCheckSupportsWorkspace reports whether the repo's own check is used.
// TRLC-LINKS: REQ-EMG-068
func pinnedCheckSupportsWorkspace(dir string) bool {
	return detectPinnedCheck(dir).present
}

var (
	errorLine   = regexp.MustCompile(`^\S+ \[error\] `)
	warningLine = regexp.MustCompile(`^\S+ \[warning\](?: x(\d+))?`)
)

// ToolGoWork is the GOWORK value for running a repository's own
// .github/engmod-check: its go.work when the repository deliberately builds
// the check against a local engine, else "off". The workspace root go.work
// lists the checkouts, not the tool module, and is never inherited.
// TRLC-LINKS: REQ-EMG-068
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION
func ToolGoWork(repoDir string) string {
	if path := filepath.Join(repoDir, ".github", "engmod-check", GoWorkFileName); fileExists(path) {
		if abs, err := filepath.Abs(path); err == nil {
			return abs
		}
		return path
	}
	return "off"
}

// execCheck runs the repository's own pinned check with summary output.
// TRLC-LINKS: REQ-EMG-068, REQ-EMG-180
// ENGMODEL-LINKS: FLOW-ENGINE-INTEGRATIONS
// The command, the method and (in pinnedExec) the pin diagnostic all come
// from one detection of the check, so they cannot disagree.
func execCheck(ctx context.Context, root string, target CheckTarget) CheckResult {
	check := detectPinnedCheck(target.Entry.Dir)
	result := CheckResult{Target: target, Method: methodExecGo}
	if check.node {
		result.Method = methodExecNode
	}
	out, err := execCheckCommand(ctx, target.Entry.Dir, checkCommandLine(target.Entry.Dir, root, check)).CombinedOutput()
	execCountLines(&result, string(out))
	if err != nil {
		execFailure(&result, strings.TrimSpace(string(out)), err)
	}
	return result
}

// The methods of an exec check, by the check that ran.
const (
	methodExecGo   = "exec .github/engmod-check"
	methodExecNode = "exec .github/" + checkWrapperFile
)

// execFailure marks a failed exec check. Without diagnostic lines (a build,
// flag or trace failure) it shows the tail of the output, and the error itself
// when there is no output, such as node or go missing from PATH.
// TRLC-LINKS: REQ-EMG-068, REQ-EMG-180
func execFailure(result *CheckResult, out string, err error) {
	result.Failed = true
	if result.Errors > 0 {
		return
	}
	if out == "" {
		result.Lines = append(result.Lines, "cannot run the check: "+err.Error())
		return
	}
	result.Lines = append(result.Lines, tail(out, 8)...)
}

// execCheckCommand builds the command of the repository's own check from
// its command line (checkCommandLine) in the checkout. Both routes get the
// same environment: the allowlist, GOWORK by ToolGoWork (which the node
// wrapper passes on to a go run of its own) and ENGMOD_WORK.
// TRLC-LINKS: REQ-EMG-068, REQ-EMG-180
// ENGMODEL-LINKS: FLOW-ENGINE-INTEGRATIONS
func execCheckCommand(ctx context.Context, dir string, line checkCommand) *exec.Cmd {
	cmd := exec.CommandContext(ctx, line.name, line.args...)
	cmd.Dir = dir
	cmd.Env = append(checkEnvironment(os.Environ()), "GOWORK="+ToolGoWork(dir))
	if work := filepath.Join(line.root, model.WorkspaceFileName); fileExists(work) && os.Getenv("ENGMOD_WORK") == "" {
		// Pin the check to the root work file; engines without ENGMOD_WORK
		// support ignore it and find the same file by parent search.
		cmd.Env = append(cmd.Env, "ENGMOD_WORK="+work)
	}
	return cmd
}

// checkCommand is the command line of a repository's own check and the
// workspace root it checks against.
type checkCommand struct {
	root string
	name string
	args []string
}

// checkCommandLine is the program and the arguments of the check in dir:
// node .github/engmod-check.mjs or go run of .github/engmod-check, with
// the model, code root ., the workspace root and --summary when the check
// declares it.
// TRLC-LINKS: REQ-EMG-068, REQ-EMG-180
func checkCommandLine(dir, root string, check pinnedCheck) checkCommand {
	name, args := "go", []string{"-C", ".github/engmod-check", "run", ".",
		"--model", "../../engmod.yml", "--code-root", ".", "--workspace-root", root}
	if check.node {
		// The wrapper runs the tool with the project as working directory;
		// the absolute model path is the one it would add itself.
		name, args = "node", []string{filepath.Join(".github", checkWrapperFile),
			"--model", nodeModelPath(dir), "--code-root", ".", "--workspace-root", root}
	}
	if check.summary {
		args = append(args, "--summary")
	}
	return checkCommand{root: root, name: name, args: args}
}

// nodeModelPath is the absolute path of dir/engmod.yml, the --model the node
// wrapper passes when none is given; dir/engmod.yml when dir has no
// absolute form.
// TRLC-LINKS: REQ-EMG-180
func nodeModelPath(dir string) string {
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	return filepath.Join(dir, "engmod.yml")
}

// execCountLines counts the error and warning lines of the check output and
// keeps the error lines.
// TRLC-LINKS: REQ-EMG-068
// ENGMODEL-LINKS: FLOW-ENGINE-INTEGRATIONS
func execCountLines(result *CheckResult, out string) {
	for _, line := range strings.Split(out, "\n") {
		switch {
		case errorLine.MatchString(line):
			result.Errors++
			result.Lines = append(result.Lines, line)
		case warningLine.MatchString(line):
			result.Warnings += warningCount(line)
		}
	}
}

// warningCount is the repeat count of a warning line (x<n>), else 1.
// TRLC-LINKS: REQ-EMG-068
func warningCount(line string) int {
	if m := warningLine.FindStringSubmatch(line); m[1] != "" {
		n, _ := strconv.Atoi(m[1])
		return n
	}
	return 1
}

// checkEnvAllowlist names the variables a repository's own check receives;
// ENGMOD_* variables pass as well. Everything else (provider API keys, cloud
// credentials, tokens) stays with the caller: sibling checkout code must not
// see it.
var checkEnvAllowlist = map[string]bool{
	"PATH": true, "HOME": true, "USER": true, "LOGNAME": true, "LANG": true, "LC_ALL": true, "TERM": true,
	"GOPATH": true, "GOMODCACHE": true, "GOCACHE": true, "GOENV": true, "GOROOT": true,
	"GOPROXY": true, "GOSUMDB": true, "GOPRIVATE": true, "GONOSUMDB": true, "GONOPROXY": true,
	"GOFLAGS": true, "GOTOOLCHAIN": true, "GOINSECURE": true,
	"TMPDIR": true, "SSL_CERT_FILE": true, "SSL_CERT_DIR": true,
	"HTTP_PROXY": true, "HTTPS_PROXY": true, "NO_PROXY": true, "http_proxy": true, "https_proxy": true, "no_proxy": true,
	"CUE_REGISTRY": true, "CUE_CONFIG_DIR": true, "CUE_CACHE_DIR": true,
	"XDG_CONFIG_HOME": true, "XDG_CACHE_HOME": true, "XDG_RUNTIME_DIR": true,
	"DOCKER_CONFIG": true, "CI": true,
	// The machine cache of the engflow tools the node wrapper runs (a path).
	"ENGFLOW_TOOLS_HOME": true,
}

// checkEnvironment filters environ to the allowlist and ENGMOD_*; GOWORK is
// dropped because the caller sets it per checkout.
// TRLC-LINKS: REQ-EMG-068
func checkEnvironment(environ []string) []string {
	out := make([]string, 0, len(checkEnvAllowlist))
	for _, kv := range environ {
		key, _, _ := strings.Cut(kv, "=")
		if checkEnvAllowlist[key] || strings.HasPrefix(key, "ENGMOD_") {
			out = append(out, kv)
		}
	}
	return out
}

// fileExists reports whether path names an existing file.
// TRLC-LINKS: REQ-EMG-068
func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// tail returns the last n lines of text.
// TRLC-LINKS: REQ-EMG-068
func tail(text string, n int) []string {
	lines := strings.Split(text, "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return lines
}

// libraryCheck validates the model in-process like the template check: load
// the bundle, generate the document (validation, EARS lint, trace integrity),
// add composition diagnostics, and build the trace matrix with the checkout
// as code root; dangling trace links fail. A POA&M defers entry that matches
// nothing of the merged list, the complete list of the check, fails too.
// TRLC-LINKS: REQ-EMG-068, REQ-EMG-223
func libraryCheck(target CheckTarget) CheckResult {
	result := CheckResult{Target: target, Method: "library"}
	manifest := filepath.Join(target.Entry.Dir, "engmod.yml")
	bundle, err := model.LoadBundle(manifest)
	if err != nil {
		return libraryFail(result, "load: %v", err)
	}
	run, failure := libraryGather(bundle, manifest, target.Entry.Dir)
	if failure != "" {
		return libraryFail(result, "%s", failure)
	}
	merged := engmodel.ApplyTierPolicy(bundle, run.diagnostics)
	libraryTally(&result, append(merged, engmodel.UnusedDefers(bundle, merged)...))
	return libraryFinish(result, run)
}

// libraryFinish adds the generation error and the dangling trace links to the
// tallied result and decides whether it failed.
// TRLC-LINKS: REQ-EMG-068
func libraryFinish(result CheckResult, run libraryRun) CheckResult {
	if run.genErr != nil && result.Errors == 0 {
		return libraryFail(result, "generate: %v", run.genErr)
	}
	if run.dangling > 0 {
		result.Lines = append(result.Lines, fmt.Sprintf("trace: %d dangling links", run.dangling))
	}
	result.Failed = run.genErr != nil || result.Errors > 0 || run.dangling > 0
	return result
}

// libraryFail records one failure line and marks the result failed.
// TRLC-LINKS: REQ-EMG-068
func libraryFail(result CheckResult, format string, args ...any) CheckResult {
	result.Failed = true
	result.Errors++
	result.Lines = append(result.Lines, fmt.Sprintf(format, args...))
	return result
}

// libraryRun is what the in-process check gathered about one model.
type libraryRun struct {
	diagnostics []validate.Diagnostic
	dangling    int
	genErr      error // the document generation error, reported after the diagnostics
}

// libraryGather generates the document, adds the composition diagnostics and
// builds the trace matrix. A composition or trace error is the failure text.
// TRLC-LINKS: REQ-EMG-068
func libraryGather(bundle model.Bundle, manifest, codeRoot string) (libraryRun, string) {
	// GenerateAsciiDoc validates alias::ID references against the
	// dependencies' publications (REQ-EMG-065) and returns the composition
	// diagnostics (REQ-EMG-066).
	doc, err := engmodel.GenerateAsciiDoc(engmodel.AsciiDocInputs{Bundle: bundle, Requirements: bundle.Requirements, Design: bundle.Design}, engmodel.AsciiDocOptions{})
	run := libraryRun{diagnostics: doc.Diagnostics, genErr: err}
	if err != nil {
		return run, ""
	}
	if engmodel.HasComposition(bundle) {
		comp, cerr := engmodel.GenerateCompositionFromFile(manifest)
		if cerr != nil {
			return run, fmt.Sprintf("composition: %v", cerr)
		}
		run.diagnostics = append(run.diagnostics, comp.Diagnostics...)
	}
	matrix, traceDiags, terr := engmodel.BuildTraceMatrixFromFiles(manifest, codeRoot)
	if terr != nil {
		return run, fmt.Sprintf("trace: %v", terr)
	}
	run.diagnostics = append(run.diagnostics, traceDiags...)
	run.dangling = matrix.Summary.DanglingLinks
	return run, ""
}

// libraryTally counts the distinct error and warning diagnostics into result.
// TRLC-LINKS: REQ-EMG-068
func libraryTally(result *CheckResult, diagnostics []validate.Diagnostic) {
	seen := map[string]bool{}
	for _, d := range validate.SortDiagnostics(diagnostics) {
		key := d.Code + "|" + d.Path + "|" + d.Message
		if seen[key] {
			continue
		}
		seen[key] = true
		libraryTallyOne(result, d)
	}
}

// libraryTallyOne counts one diagnostic into result.
// TRLC-LINKS: REQ-EMG-068
func libraryTallyOne(result *CheckResult, d validate.Diagnostic) {
	switch d.Severity {
	case validate.SeverityError:
		result.Errors++
		result.Lines = append(result.Lines, fmt.Sprintf("%s [error] %s (%s)", d.Code, d.Message, d.Path))
		if fix := d.FixLine(); fix != "" {
			result.Lines = append(result.Lines, fix)
		}
	case validate.SeverityWarning:
		result.Warnings++
	}
}

// WorkFileDrift reports how root/engmod.work.yml differs from the plan's
// local set, so check can warn that sync was not run.
// TRLC-LINKS: REQ-EMG-068
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION, FU-SYSTEM-COMPOSITION
func WorkFileDrift(plan Plan) string {
	return workFileDrift(plan, true)
}

// CheckAllDrift is WorkFileDrift for check --all, whose plan marks every
// checkout local on purpose: it warns only when a changed or pinned checkout
// is missing from engmod.work.yml, never about the unchanged ones --all adds
// or about extra replacements.
// TRLC-LINKS: REQ-EMG-068
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION
func CheckAllDrift(plan Plan) string {
	needed := Plan{Root: plan.Root, Notes: plan.Notes, Entries: make([]Entry, len(plan.Entries))}
	for i, entry := range plan.Entries {
		entry.Local = entry.Pinned || len(entry.Reasons) > 0
		needed.Entries[i] = entry
	}
	return workFileDrift(needed, false)
}

// workFileDrift compares engmod.work.yml with the plan's local set; extra
// replacements are reported when withExtra is set.
// TRLC-LINKS: REQ-EMG-068
func workFileDrift(plan Plan, withExtra bool) string {
	path := filepath.Join(plan.Root, model.WorkspaceFileName)
	if _, err := os.Stat(path); err != nil {
		if len(plan.Local()) == 0 {
			return ""
		}
		return model.WorkspaceFileName + " is missing; run engws sync"
	}
	workspace, err := model.LoadWorkspace(path)
	if err != nil {
		return fmt.Sprintf("%s is invalid: %v", model.WorkspaceFileName, err)
	}
	diffs := workFileDiffs(plan, workspace, withExtra)
	if len(diffs) == 0 {
		return ""
	}
	sort.Strings(diffs)
	return fmt.Sprintf("%s is out of date (%s); run engws sync", model.WorkspaceFileName, strings.Join(diffs, ", "))
}

// workFileDiffs lists the local checkouts missing from the work file and, with
// withExtra, the replacements no local checkout wants.
// TRLC-LINKS: REQ-EMG-068
func workFileDiffs(plan Plan, workspace model.WorkspaceDocument, withExtra bool) []string {
	have := map[string]string{}
	for _, r := range workspace.Replacements {
		have[r.Module] = filepath.Clean(r.Path)
	}
	want := map[string]string{}
	for _, entry := range plan.Local() {
		want[entry.Manifest.Module.Path] = entry.Name
	}
	diffs := workFileMissing(have, want)
	if withExtra {
		diffs = append(diffs, workFileExtra(have, want)...)
	}
	return diffs
}

// workFileMissing lists the wanted checkouts the work file does not name.
// TRLC-LINKS: REQ-EMG-068
func workFileMissing(have, want map[string]string) []string {
	var diffs []string
	for module, name := range want {
		if have[module] != name {
			diffs = append(diffs, "missing "+name)
		}
	}
	return diffs
}

// workFileExtra lists the work file replacements no wanted checkout needs.
// TRLC-LINKS: REQ-EMG-068
func workFileExtra(have, want map[string]string) []string {
	var diffs []string
	for module, path := range have {
		if _, ok := want[module]; !ok {
			diffs = append(diffs, "extra "+path)
		}
	}
	return diffs
}
