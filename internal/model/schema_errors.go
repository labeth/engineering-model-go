// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

import (
	"fmt"
	"strconv"
	"strings"

	"cuelang.org/go/cue"
	cueerrors "cuelang.org/go/cue/errors"
	"cuelang.org/go/cue/token"
)

// schemaErrorDetails is the text of a schema validation error: the summary
// lines of schemaErrorSummary, then the CUE details.
// TRLC-LINKS: REQ-EMG-046
// ENGMODEL-LINKS: FU-MODEL-LOADER
func schemaErrorDetails(instance cue.Value, err error) string {
	details := strings.TrimSpace(cueerrors.Details(err, nil))
	if summary := schemaErrorSummary(instance, err); len(summary) > 0 {
		return strings.Join(summary, "\n") + "\n" + details
	}
	return details
}

// schemaErrorSummary names the record and the field of the CUE schema errors
// inside a list item with an id, one line per field, such as
//
//	model/process.yml:15:5: process.standards[1] (STD-EXSEC): required field edition is missing; add it to the record
//
// so an author finds the record a missing field belongs to, which the CUE
// error alone gives only as a list index without a position in the model.
// The errors of one field (the branches of a disjunction) make one line.
// Errors outside such a record add no line.
// TRLC-LINKS: REQ-EMG-046
// ENGMODEL-LINKS: FU-MODEL-LOADER
func schemaErrorSummary(instance cue.Value, err error) []string {
	var lines []string
	for _, errs := range errorsByPath(err) {
		if line := recordErrorLine(instance, errs); line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

// errorsByPath groups the errors of err by their path, in the order of the
// first error of each path.
// TRLC-LINKS: REQ-EMG-046
func errorsByPath(err error) [][]cueerrors.Error {
	var groups [][]cueerrors.Error
	index := map[string]int{}
	for _, e := range cueerrors.Errors(err) {
		key := strings.Join(e.Path(), "\x00")
		i, seen := index[key]
		if !seen {
			i = len(groups)
			index[key] = i
			groups = append(groups, nil)
		}
		groups[i] = append(groups[i], e)
	}
	return groups
}

// recordErrorLine is the summary line of the errors of one path, or "" when
// no list item with an id encloses the path.
// TRLC-LINKS: REQ-EMG-046
func recordErrorLine(instance cue.Value, errs []cueerrors.Error) string {
	path := documentPath(errs[0].Path())
	recordEnd, id := enclosingRecord(instance, path)
	if recordEnd == 0 {
		return ""
	}
	where := ""
	if pos := errorPosition(instance.LookupPath(cuePath(path[:recordEnd])), errs); pos.IsValid() {
		where = pos.String() + ": "
	}
	field := fieldError{name: displayPath(path[recordEnd:]), value: instance.LookupPath(cuePath(path))}
	return fmt.Sprintf("%s%s (%s): %s", where, displayPath(path[:recordEnd]), id, field.problem(errs))
}

// errorPosition is the first position of the errors in a model file (a field
// that is not allowed, a value of the wrong type), else the position of the
// record (a required field the record does not write has no position of its
// own).
// TRLC-LINKS: REQ-EMG-046
func errorPosition(record cue.Value, errs []cueerrors.Error) token.Pos {
	for _, e := range errs {
		if pos := modelPosition(e); pos.IsValid() {
			return pos
		}
	}
	return record.Pos()
}

// modelPosition is the first position of e in a model file, not a schema
// file.
// TRLC-LINKS: REQ-EMG-046
func modelPosition(e cueerrors.Error) token.Pos {
	for _, pos := range e.InputPositions() {
		if pos.IsValid() && !strings.HasSuffix(pos.Filename(), ".cue") {
			return pos
		}
	}
	return token.NoPos
}

// documentPath drops the schema definition (#ProcessDocument) that heads the
// path of an error.
// TRLC-LINKS: REQ-EMG-046
func documentPath(path []string) []string {
	if len(path) > 0 && strings.HasPrefix(path[0], "#") {
		return path[1:]
	}
	return path
}

// enclosingRecord returns the length of the longest prefix of path that ends
// at a list index whose item has a string id, and that id.
// TRLC-LINKS: REQ-EMG-046
func enclosingRecord(instance cue.Value, path []string) (int, string) {
	for end := len(path); end > 0; end-- {
		if _, err := strconv.Atoi(path[end-1]); err != nil {
			continue
		}
		item := instance.LookupPath(cuePath(path[:end]))
		if id, err := item.LookupPath(cue.MakePath(cue.Str("id"))).String(); err == nil && id != "" {
			return end, id
		}
	}
	return 0, ""
}

// fieldError is the field of an error below its record: its path from the
// record ("" for the record itself) and the value the model writes there.
type fieldError struct {
	name  string
	value cue.Value
}

// problem says what is wrong with the field: a required field the record
// does not write, a field that is not allowed, a value that none of the
// allowed values (the branches of a disjunction) matches, or the CUE message.
// TRLC-LINKS: REQ-EMG-046
func (f fieldError) problem(errs []cueerrors.Error) string {
	msg := errorMessage(errs[0])
	switch {
	case f.name == "":
		return msg
	case !f.value.Exists() && strings.HasPrefix(msg, "incomplete value"):
		return fmt.Sprintf("required field %s is missing; add it to the record", f.name)
	case msg == "field not allowed":
		return fmt.Sprintf("field %s is not allowed; remove it or check its spelling", f.name)
	case len(errs) > 1 || strings.Contains(msg, "empty disjunction"):
		return fmt.Sprintf("field %s: the value %v is none of the values the schema allows", f.name, f.value)
	}
	return fmt.Sprintf("field %s: %s", f.name, msg)
}

// errorMessage is the message of a CUE error without its path.
// TRLC-LINKS: REQ-EMG-046
func errorMessage(e cueerrors.Error) string {
	format, args := e.Msg()
	return fmt.Sprintf(format, args...)
}

// cuePath is the CUE path of the elements of an error path: an index for a
// number, a string label otherwise.
// TRLC-LINKS: REQ-EMG-046
func cuePath(path []string) cue.Path {
	selectors := make([]cue.Selector, 0, len(path))
	for _, p := range path {
		if n, err := strconv.Atoi(p); err == nil {
			selectors = append(selectors, cue.Index(n))
			continue
		}
		selectors = append(selectors, cue.Str(p))
	}
	return cue.MakePath(selectors...)
}

// displayPath writes path elements as the YAML path of the diagnostics:
// process.standards[1].
// TRLC-LINKS: REQ-EMG-046
func displayPath(path []string) string {
	var b strings.Builder
	for _, p := range path {
		if _, err := strconv.Atoi(p); err == nil {
			b.WriteString("[" + p + "]")
			continue
		}
		if b.Len() > 0 {
			b.WriteByte('.')
		}
		b.WriteString(p)
	}
	return b.String()
}
