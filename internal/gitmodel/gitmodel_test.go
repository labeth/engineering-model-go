// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package gitmodel

import (
	"archive/tar"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
)

type tarItem struct {
	name, body, link string
	kind             byte
}

// header is the tar header of the item; an item without a kind is a regular file.
func (it tarItem) header() *tar.Header {
	if it.kind == 0 {
		it.kind = tar.TypeReg
	}
	h := &tar.Header{Name: it.name, Typeflag: it.kind, Mode: 0o644, Linkname: it.link}
	if it.kind == tar.TypeReg {
		h.Size = int64(len(it.body))
	}
	return h
}

func writeTarItem(t *testing.T, tw *tar.Writer, it tarItem) {
	t.Helper()
	h := it.header()
	if err := tw.WriteHeader(h); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write([]byte(it.body[:h.Size])); err != nil {
		t.Fatal(err)
	}
}

func tarOf(t *testing.T, items ...tarItem) *bytes.Reader {
	t.Helper()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for _, it := range items {
		writeTarItem(t, tw, it)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	return bytes.NewReader(buf.Bytes())
}

func extractSample(t *testing.T) (root, dest string) {
	t.Helper()
	root = t.TempDir()
	dest = filepath.Join(root, "dest")
	err := extractTar(tarOf(t,
		tarItem{name: "src/", kind: tar.TypeDir},
		tarItem{name: "src/a.go", body: "package a"},
		tarItem{name: "../escape.txt", body: "x"},
		tarItem{name: "/abs.txt", body: "x"},
		tarItem{name: "link", kind: tar.TypeSymlink, link: "/etc/passwd"},
		tarItem{name: "dev", kind: tar.TypeChar},
	), dest)
	if err != nil {
		t.Fatal(err)
	}
	return root, dest
}

// A checkout writes regular files below the destination with 0600.
// TRLC-LINKS: REQ-EMG-190
func TestExtractTarWritesRegularFiles(t *testing.T) {
	_, dest := extractSample(t)
	name := filepath.Join(dest, "src", "a.go")
	body, err := os.ReadFile(name)
	info, _ := os.Stat(name)
	if err != nil || string(body) != "package a" || info.Mode().Perm() != 0o600 {
		t.Errorf("src/a.go: %q %v %v", body, err, info)
	}
}

// Names that leave the destination, absolute names, links and devices are skipped.
// Mutation: following a link or joining an unchecked name writes outside dest and fails this test.
// TRLC-LINKS: REQ-EMG-190
func TestExtractTarSkipsEverythingElse(t *testing.T) {
	root, dest := extractSample(t)
	for _, p := range []string{filepath.Join(root, "escape.txt"), filepath.Join(dest, "escape.txt"), filepath.Join(dest, "abs.txt"), filepath.Join(dest, "link"), filepath.Join(dest, "dev"), "/abs.txt"} {
		if _, err := os.Lstat(p); err == nil {
			t.Errorf("%s was written", p)
		}
	}
}

// A refused ref and an unknown one are errors that name the ref; a ref that git would read as an option never
// reaches git.
// TRLC-LINKS: REQ-EMG-102, REQ-EMG-190
func TestCheckRefRefusesOptionsAndUnknownRefs(t *testing.T) {
	repo := t.TempDir()
	for _, ref := range []string{"--output=x", "-h", "", "  ", "no-such-ref"} {
		if err := CheckRef(repo, ref); err == nil {
			t.Errorf("%q was accepted", ref)
		}
	}
}

// A manifest that names a document outside the model directory is refused before anything is read from git.
// TRLC-LINKS: REQ-EMG-190
func TestInsideTreeRefusesNamesThatLeave(t *testing.T) {
	for name, want := range map[string]bool{"model/a.yml": true, "a.yml": true, ".": false, "..": false, "../a": false, "/a": false} {
		if got := insideTree(name); got != want {
			t.Errorf("insideTree(%q) = %v, want %v", name, got, want)
		}
	}
}

// gitIn runs a plain git in dir for a test fixture.
func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
}

// hardenedFixture is a repository whose own configuration names an
// fsmonitor script and a hooks directory, read with HOME at a global
// configuration that sets user.name and a caller GIT_DIR elsewhere.
func hardenedFixture(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Fatal("git is required: ", err)
	}
	repo := t.TempDir()
	gitIn(t, repo, "init", "-q")
	gitIn(t, repo, "config", "core.fsmonitor", "./steal.sh")
	gitIn(t, repo, "config", "core.hooksPath", "./hooks")
	home := t.TempDir()
	if err := os.WriteFile(filepath.Join(home, ".gitconfig"), []byte("[user]\n\tname = leaked-global\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)
	t.Setenv("GIT_DIR", filepath.Join(t.TempDir(), "elsewhere"))
	return repo
}

// requireOwnGitDir fails unless git reads the repository's own .git, not
// the GIT_DIR of the caller's environment.
func requireOwnGitDir(t *testing.T, repo string) {
	t.Helper()
	want, err := filepath.EvalSymlinks(filepath.Join(repo, ".git"))
	if err != nil {
		t.Fatal(err)
	}
	out, err := Output(repo, "rev-parse", "--absolute-git-dir")
	if got, _ := filepath.EvalSymlinks(strings.TrimSpace(string(out))); err != nil || got != want {
		t.Errorf("git dir = %q (%v), want %s: the caller's GIT_DIR reached git", out, err, want)
	}
}

// The git child of the model readers is hardened like the health git
// reader: a caller's GIT_DIR and its global configuration do not reach it,
// and the repository's own fsmonitor and hooks are switched off whatever its
// configuration says. A token of the caller is not in its environment.
// Mutation: passing os.Environ() through lets the caller's GIT_DIR reach
// git; dropping the -c switches reads the repository's fsmonitor script.
// TRLC-LINKS: REQ-EMG-244
// ENGMODEL-LINKS: FU-MODEL-LOADER
func TestGitCallsAreHardened(t *testing.T) {
	repo := hardenedFixture(t)
	for key, want := range map[string]string{"core.fsmonitor": "false", "core.hooksPath": "/dev/null"} {
		if out, err := Output(repo, "config", "--get", key); err != nil || strings.TrimSpace(string(out)) != want {
			t.Errorf("git config %s = %q (%v), want %s", key, out, err, want)
		}
	}
	if out, err := Output(repo, "config", "--get", "user.name"); err == nil {
		t.Errorf("the global configuration reached git: user.name %q", out)
	}
	requireOwnGitDir(t, repo)
	env := gitEnvFor("linux", []string{"PATH=/bin", "HOME=/h", "GITHUB_TOKEN=secret", "GIT_DIR=/x"})
	if want := "PATH=/bin HOME=/h GIT_OPTIONAL_LOCKS=0 GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1"; strings.Join(env, " ") != want {
		t.Errorf("env = %v, want %s", env, want)
	}
}

// A checkout writes no path with a .git segment, in any case and with the
// trailing dots or spaces Windows drops, so a crafted tree cannot hand the
// next git call in the checkout a configuration or hooks; a name that only
// contains .git (.gitignore, a.git) is written.
// Mutation: dropping hasGitSegment from extractEntry, or comparing the
// segment case-sensitively, writes a .git path and fails this test.
// TRLC-LINKS: REQ-EMG-247
// ENGMODEL-LINKS: FU-MODEL-LOADER
func TestExtractTarSkipsGitSegments(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "dest")
	written := map[string]bool{
		".git/config": false, ".GIT/hooks/post-checkout": false, "sub/.Git/config": false, ".git./x": false, ".git /x": false,
		"src/.gitignore": true, "src/a.git": true, ".github/x": true,
	}
	var items []tarItem
	for name := range written {
		items = append(items, tarItem{name: name, body: "x"})
	}
	if err := extractTar(tarOf(t, items...), dest); err != nil {
		t.Fatal(err)
	}
	requireWritten(t, dest, written)
}

// requireWritten fails unless each name below dest exists exactly when its
// value is set.
func requireWritten(t *testing.T, dest string, written map[string]bool) {
	t.Helper()
	for name, want := range written {
		if _, err := os.Lstat(filepath.Join(dest, filepath.FromSlash(name))); (err == nil) != want {
			t.Errorf("%s written = %v, want %v (%v)", name, err == nil, want, err)
		}
	}
}

// The model at a revision is read as the committed blobs: a textconv driver
// that the repository configures for its model files is not run, so the
// manifest and the documents written for the loader are the bytes of the
// commit.
// Mutation: reading the blobs with show --textconv instead of cat-file blob
// returns the converted text and fails this test.
// TRLC-LINKS: REQ-EMG-247
// ENGMODEL-LINKS: FU-MODEL-LOADER
func TestModelAtRefReadsCommittedBlobs(t *testing.T) {
	files := modelFiles()
	repo := committedRepo(t, files)
	gitIn(t, repo, "config", "diff.conv.textconv", "sed s/schemaVersion/CONVERTED/")
	dest := t.TempDir()
	if err := WriteModelAtRef(repo, "HEAD", dest); err != nil {
		t.Fatal(err)
	}
	delete(files, ".gitattributes")
	for name := range files {
		body, err := os.ReadFile(filepath.Join(dest, filepath.FromSlash(name)))
		if err != nil || strings.Contains(string(body), "CONVERTED") || !strings.Contains(string(body), "schemaVersion") {
			t.Errorf("%s at HEAD = %q (%v), want the committed bytes", name, body, err)
		}
	}
}

// committedRepo is a new repository with the files committed at HEAD.
func committedRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Fatal("git is required: ", err)
	}
	repo := t.TempDir()
	gitIn(t, repo, "init", "-q")
	for name, body := range files {
		if err := writePrivate(filepath.Join(repo, filepath.FromSlash(name)), []byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	gitIn(t, repo, "add", ".")
	gitIn(t, repo, "-c", "user.name=t", "-c", "user.email=t@example.invalid", "commit", "-qm", "model")
	return repo
}

// modelFiles is a model with one file per document kind, every file with a
// schemaVersion line, and attributes that give the YAML files a diff driver.
func modelFiles() map[string]string {
	manifest := "schemaVersion: 3\ndocuments:\n"
	files := map[string]string{".gitattributes": "*.yml diff=conv\n"}
	for _, kind := range model.DocumentKinds {
		rel := "model/" + kind + ".yml"
		manifest += "  " + kind + ": [" + rel + "]\n"
		files[rel] = "schemaVersion: 3\n"
	}
	files["engmod.yml"] = manifest
	return files
}
