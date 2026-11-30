// ENGMODEL-OWNER-UNIT: FU-CLI-ORCHESTRATION
package engws

import (
	"fmt"
	"os"
	"sort"

	"github.com/labeth/engineering-model-go/internal/linkreview"
	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/yamledit"
)

// writeRepins sets pinned.version of every moved link in the link file
// that defines it.
// TRLC-LINKS: REQ-EMG-100, REQ-EMG-215
func (r *bumpRun) writeRepins(b model.Bundle) error {
	byFile := map[string][]string{}
	for _, id := range r.result.Repinned {
		file := linkreview.LinkFile(b, id)
		byFile[file] = append(byFile[file], id)
	}
	for _, file := range sortedFiles(byFile) {
		if err := r.repinFile(file, byFile[file]); err != nil {
			return err
		}
	}
	return nil
}

// repinFile sets pinned.version of the links ids in one link file.
// TRLC-LINKS: REQ-EMG-100, REQ-EMG-215
func (r *bumpRun) repinFile(linksPath string, ids []string) error {
	data, err := os.ReadFile(linksPath)
	if err != nil {
		return err
	}
	edited := data
	for _, id := range ids {
		if edited, err = yamledit.SetKey(edited, yamledit.KeyAt{Find: yamledit.FindListItem(yamledit.ListItem{Keys: []string{"reqLinks"}, IDKey: "id", ID: id, Sub: []string{"pinned"}}), Key: "version"}, yamledit.Scalar(r.target.Version)); err != nil {
			return fmt.Errorf("%s: link %s: %w", linksPath, id, err)
		}
	}
	return writeFileAtomic(linksPath, edited)
}

// sortedFiles returns the keys of byFile in order.
// TRLC-LINKS: REQ-EMG-100
func sortedFiles(byFile map[string][]string) []string {
	files := make([]string, 0, len(byFile))
	for file := range byFile {
		files = append(files, file)
	}
	sort.Strings(files)
	return files
}
