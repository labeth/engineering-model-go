// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

import "testing"

// A port's block is the block of its board that states its connector: a
// port without a board resolves on the one board of a model, and with two
// boards it needs its board. Designators compare without surrounding space
// and case-sensitively, as KiCad references do.
// TRLC-LINKS: REQ-EMG-361
func TestPortBlockResolvesTheConnectorOnItsBoard(t *testing.T) {
	e := ElectronicsModel{
		Boards: []Board{{ID: "BRD-A"}},
		Blocks: []Block{
			{ID: "BLK-MCU", Board: "BRD-A", Designators: []string{"U1"}},
			{ID: "BLK-IO", Board: "BRD-A", Designators: []string{" J2 ", "R1"}},
		},
	}
	for _, c := range []struct {
		port  Port
		block string
	}{
		{Port{Connector: "J2"}, "BLK-IO"},
		{Port{Board: "BRD-A", Connector: "U1"}, "BLK-MCU"},
		{Port{Board: "BRD-A", Connector: "j2"}, ""},
		{Port{Board: "BRD-B", Connector: "J2"}, ""},
	} {
		got, ok := e.PortBlock(c.port)
		if got.ID != c.block || ok != (c.block != "") {
			t.Errorf("PortBlock(%+v) = %q, %v; want %q", c.port, got.ID, ok, c.block)
		}
	}
	e.Boards = append(e.Boards, Board{ID: "BRD-B"})
	if got, ok := e.PortBlock(Port{Connector: "J2"}); ok {
		t.Errorf("a port without a board in a model of two boards resolves to %q", got.ID)
	}
	if (Block{Designators: []string{"U1"}}).HasDesignator(" ") {
		t.Error("a blank designator is stated")
	}
}

// A connector designator has the letters J, P or CN before its number.
// TRLC-LINKS: REQ-EMG-361
func TestConnectorDesignators(t *testing.T) {
	for ref, want := range map[string]bool{"J4": true, "P1": true, "CN2": true, " J10 ": true, "JP1": false, "U1": false, "R1": false, "C3": false, "": false} {
		if got := IsConnectorDesignator(ref); got != want {
			t.Errorf("IsConnectorDesignator(%q) = %v, want %v", ref, got, want)
		}
	}
}
