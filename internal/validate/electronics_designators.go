// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

// The model rules of the reference designators a block states
// (ADR-EMG-333): a designator names one part of its board, so two blocks of
// one board cannot both state it; a connector designator is stated for the
// ports on it; and once a block of a board states designators, every port
// of that board names a connector a block states. Each rule fires only on
// the opt-in designators field, so a model without it reports nothing new.

import (
	"fmt"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// The codes of the designator rules.
const (
	codeDesignatorDuplicate   = "electronics.designator_duplicate"
	codeDesignatorUnused      = "electronics.designator_unused"
	codePortDesignatorUnowned = "electronics.port_designator_unowned"
)

// designatorOwner is the first block of a board that states a designator.
type designatorOwner struct {
	block string
	path  string
}

// designatorScan holds what the designator rules have seen so far: the
// first owner of each designator of a board, and the boards whose blocks
// state designators.
type designatorScan struct {
	c       *electronicsChecker
	owners  map[string]designatorOwner
	stating map[string]bool
}

// checkDesignators reports a designator two blocks of one board state, a
// connector designator no port of its board names and a port of a board
// with designators whose connector no block of the board states.
// TRLC-LINKS: REQ-EMG-361
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) checkDesignators() {
	s := designatorScan{c: c, owners: map[string]designatorOwner{}, stating: map[string]bool{}}
	for i, b := range c.e.Blocks {
		for j, d := range b.Designators {
			s.stating[strings.TrimSpace(b.Board)] = true
			s.check(indexedPath(indexedPath("electronics.blocks", i)+".designators", j), b, strings.TrimSpace(d))
		}
	}
	for i, p := range c.e.Ports {
		c.checkPortOwner(indexedPath("electronics.ports", i), p, s.stating)
	}
}

// check reports one designator of a block that an earlier block of the
// board (or the block itself) states already, or a connector designator
// that no port of the board names.
// TRLC-LINKS: REQ-EMG-361
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (s designatorScan) check(path string, b model.Block, d string) {
	key := strings.TrimSpace(b.Board) + "|" + d
	if first, dup := s.owners[key]; dup {
		who := fmt.Sprintf("block %q", first.block)
		if first.block == b.ID {
			who = "the block itself"
		}
		s.c.add(Diagnostic{Code: codeDesignatorDuplicate, Severity: SeverityError, Path: path,
			Message: fmt.Sprintf("block %q states designator %s of board %q, which %s states already at %s", b.ID, d, b.Board, who, first.path)})
		return
	}
	s.owners[key] = designatorOwner{block: b.ID, path: path}
	if model.IsConnectorDesignator(d) && !s.c.portOnConnector(b.Board, d) {
		s.c.add(Diagnostic{Code: codeDesignatorUnused, Severity: SeverityWarning, Path: path,
			Message: fmt.Sprintf("block %q states connector %s, which no port of board %q names", b.ID, d, b.Board)})
	}
}

// portOnConnector reports whether a port of the board is on the connector;
// a port without a board is on every board.
// TRLC-LINKS: REQ-EMG-361
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) portOnConnector(board, connector string) bool {
	board = strings.TrimSpace(board)
	for _, p := range c.e.Ports {
		on := strings.TrimSpace(p.Board)
		if (on == "" || on == board) && strings.TrimSpace(p.Connector) == connector {
			return true
		}
	}
	return false
}

// checkPortOwner reports a port of a board with designators whose connector
// no block of that board states. A port without a board is asked only in a
// model of one board: with several, the KiCad checks decide its board.
// TRLC-LINKS: REQ-EMG-361
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *electronicsChecker) checkPortOwner(path string, p model.Port, stating map[string]bool) {
	board := strings.TrimSpace(p.Board)
	if board == "" && len(c.e.Boards) == 1 {
		board = strings.TrimSpace(c.e.Boards[0].ID)
	}
	if !stating[board] {
		return
	}
	if _, ok := c.e.BlockOfDesignator(board, p.Connector); !ok {
		c.add(Diagnostic{Code: codePortDesignatorUnowned, Severity: SeverityWarning, Path: path + ".connector",
			Message: fmt.Sprintf("port %q is on connector %s, which no block of board %q states in its designators, although blocks of the board state theirs", p.ID, strings.TrimSpace(p.Connector), board)})
	}
}
