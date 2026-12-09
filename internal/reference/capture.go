// ENGMODEL-OWNER-UNIT: FU-ASCIIDOC-GENERATOR
package reference

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// helpTimeout bounds one -h run of a command.
const helpTimeout = 30 * time.Second

// CommandNames lists the commands of root/cmd, sorted.
// TRLC-LINKS: REQ-EMG-292
func CommandNames(root string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(root, "cmd"))
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names, nil
}

// Capture runs each built command of binDir with -h, and each subcommand its
// help lists with <sub> -h, from root with an empty environment but PATH, so
// the text depends on nothing of the machine. The process name is the bare
// command name.
// TRLC-LINKS: REQ-EMG-292
func Capture(root, binDir string, names []string) ([]Command, error) {
	commands := make([]Command, 0, len(names))
	for _, name := range names {
		c, err := captureCommand(helpRun{root: root, binary: filepath.Join(binDir, name), name: name})
		if err != nil {
			return nil, err
		}
		commands = append(commands, c)
	}
	return commands, nil
}

// helpRun is one built command to ask for help: the directory it runs in,
// the binary and the name it runs as.
type helpRun struct {
	root, binary, name string
}

// captureCommand captures the help of one command and of each subcommand it
// lists.
// TRLC-LINKS: REQ-EMG-292
func captureCommand(r helpRun) (Command, error) {
	help, err := r.help()
	if err != nil {
		return Command{}, err
	}
	c := Command{Name: r.name, Help: help}
	for _, sub := range Subcommands(help) {
		subHelp, err := r.help(sub)
		if err != nil {
			return Command{}, err
		}
		c.Subs = append(c.Subs, Sub{Name: sub, Help: subHelp})
	}
	return c, nil
}

// help runs the command with args and -h and returns what it printed. A
// help request may exit 0 or 2 (the flag package's convention); another
// failure is an error.
// TRLC-LINKS: REQ-EMG-292
func (r helpRun) help(args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), helpTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, r.binary, append(args, "-h")...)
	cmd.Args[0] = r.name
	cmd.Dir = r.root
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + r.root}
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Run(); err != nil && !isHelpExit(err) {
		return "", fmt.Errorf("%s %s -h: %w: %s", r.name, strings.Join(args, " "), err, out.String())
	}
	return out.String(), nil
}

// isHelpExit reports whether err is exit status 2, the status flag.ExitOnError
// uses for -h.
// TRLC-LINKS: REQ-EMG-292
func isHelpExit(err error) bool {
	exit, ok := err.(*exec.ExitError)
	return ok && exit.ExitCode() == 2
}
