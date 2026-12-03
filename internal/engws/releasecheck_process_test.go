// ENGMODEL-OWNER-UNIT: FU-CLI-ORCHESTRATION
package engws

import (
	"path/filepath"
	"testing"
)

// processModule copies the delivery module of the process family example
// into a git repository tagged at tag.
func processModule(t *testing.T, tag string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "delivery")
	copyTree(t, filepath.Join("..", "..", "examples", "process-family", "repos", "delivery"), dir)
	runGit(t, dir, "init", "-q")
	runGit(t, dir, "add", ".")
	runGit(t, dir, "commit", "-q", "-m", "init")
	runGit(t, dir, "tag", tag)
	return dir
}

// release-check compares the flows of a process module with the previous
// release: a step removed from a flow without a major flow bump is
// process.flow_version_unbumped, and a module tag that bumps less than the
// largest flow change is process.module_version_too_small; a major flow bump
// with a minor tag below v1 passes.
// Mutation: not calling checkFlowVersions from checkReleaseContract fails this test.
// TRLC-LINKS: REQ-EMG-271
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION, FU-PROCESS-EXPORTER
func TestReleaseCheckFlowVersions(t *testing.T) {
	dir := processModule(t, "v0.3.0")
	process := filepath.Join(dir, "model", "process.yml")
	replaceIn(t, process, textEdit{Old: "      next: [COMMENT]\n", New: ""})
	replaceIn(t, process, textEdit{Old: "    - id: COMMENT\n      title: The reviewer comments on the change\n      kind: action\n", New: "    - id: COMMENT\n      title: The reviewer comments on the change\n      kind: action\n      lock: true\n"})
	runGit(t, dir, "commit", "-q", "-am", "lock the review comment")
	assertReleaseCheck(t, releaseCheckCase{name: "patch tag, unbumped flow", dir: dir, args: []string{"--tag", "v0.3.1"}, code: 1,
		out: []string{"process.flow_version_unbumped [error] flow PROC-REVIEW goes from 1.0.0 to 1.0.0", "process.module_version_too_small [error] v0.3.1 is a patch bump over v0.3.0 but a flow change needs a major bump"}})
	replaceIn(t, process, textEdit{Old: "    version: 1.0.0\n    owner: roles::ROLE-PROCESS-OWNER\n    group: change\n    steps:\n    - id: READ", New: "    version: 2.0.0\n    owner: roles::ROLE-PROCESS-OWNER\n    group: change\n    steps:\n    - id: READ"})
	runGit(t, dir, "commit", "-q", "-am", "bump the review flow")
	assertReleaseCheck(t, releaseCheckCase{name: "minor tag, bumped flow", dir: dir, args: []string{"--tag", "v0.4.0"}, code: 0})
}
