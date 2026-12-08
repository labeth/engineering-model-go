// ENGMODEL-OWNER-UNIT: FU-MCP-SERVER
package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TRLC-LINKS: REQ-EMG-007, REQ-EMG-008
func TestReadMessageRejectsOversizedPayload(t *testing.T) {
	var input bytes.Buffer
	_, _ = fmt.Fprintf(&input, "Content-Length: %d\r\n\r\n", maxMessageBytes+1)
	reader := bufio.NewReader(bytes.NewReader(input.Bytes()))
	if _, _, err := readMessage(reader); err == nil {
		t.Fatalf("expected oversized payload error")
	}
}

// TRLC-LINKS: REQ-EMG-007, REQ-EMG-008
func TestReadWriteMessageRoundTrip(t *testing.T) {
	body := []byte(`{"jsonrpc":"2.0","id":1,"method":"ping"}`)
	for _, framed := range []framing{framingHeader, framingLine} {
		var out bytes.Buffer
		writer := bufio.NewWriter(&out)
		if err := writeMessage(writer, body, framed); err != nil {
			t.Fatalf("write message: %v", err)
		}
		reader := bufio.NewReader(bytes.NewReader(out.Bytes()))
		got, gotFraming, err := readMessage(reader)
		if err != nil {
			t.Fatalf("read message: %v", err)
		}
		if string(got) != string(body) || gotFraming != framed {
			t.Fatalf("framing %d: got %s (framing %d), want %s", framed, got, gotFraming, body)
		}
	}
}

// Newline-delimited JSON-RPC (the MCP stdio transport) and Content-Length
// framed messages are both read, in any order, with blank lines between them
// and a last line without a newline; each is answered in its own framing.
// Mutation: reading only Content-Length framing, or answering a line with a
// header block, fails this test.
// TRLC-LINKS: REQ-EMG-007
func TestReadMessageAcceptsNewlineDelimitedJSON(t *testing.T) {
	one := `{"jsonrpc":"2.0","id":1,"method":"initialize"}`
	two := `{"jsonrpc":"2.0","id":2,"method":"ping"}`
	three := `{"jsonrpc":"2.0","id":3,"method":"tools/list"}`
	input := one + "\r\n\n" + fmt.Sprintf("Content-Length: %d\r\n\r\n%s", len(two), two) + "\n" + three
	reader := bufio.NewReader(strings.NewReader(input))
	for _, want := range []message{{one, framingLine}, {two, framingHeader}, {three, framingLine}} {
		requireMessage(t, reader, want)
	}
	if _, _, err := readMessage(reader); err == nil {
		t.Fatal("end of input: want io.EOF")
	}
	var out bytes.Buffer
	if err := writeMessage(bufio.NewWriter(&out), []byte(two), framingLine); err != nil || out.String() != two+"\n" {
		t.Fatalf("line response %q, %v; want the body and a newline", out.String(), err)
	}
}

// message is a message body and its framing.
type message struct {
	body    string
	framing framing
}

// requireMessage reads the next message and requires its body and framing.
func requireMessage(t *testing.T, r *bufio.Reader, want message) {
	t.Helper()
	got, framed, err := readMessage(r)
	if err != nil || string(got) != want.body || framed != want.framing {
		t.Fatalf("got %q (framing %d, %v), want %q (framing %d)", got, framed, err, want.body, want.framing)
	}
}

// A newline-delimited message longer than the limit is refused.
// TRLC-LINKS: REQ-EMG-007, REQ-EMG-008
func TestReadMessageRejectsOversizedLine(t *testing.T) {
	line := "{" + strings.Repeat(" ", maxMessageBytes+8) + "}\n"
	if _, _, err := readMessage(bufio.NewReader(strings.NewReader(line))); err == nil || !strings.Contains(err.Error(), "max allowed size") {
		t.Fatalf("oversized line: %v, want the size error", err)
	}
}

// The default model is ./engmod.yml when it is a regular file in the working
// directory, and none for a missing file or a symlink.
// Mutation: following a symlinked engmod.yml fails this test.
// TRLC-LINKS: REQ-EMG-007
func TestDefaultModelPathIsTheWorkingDirectoryModel(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if got := defaultModelPath(); got != "" {
		t.Fatalf("no engmod.yml: %q, want none", got)
	}
	target := filepath.Join(dir, "elsewhere.yml")
	if err := os.WriteFile(target, []byte("schemaVersion: 3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(dir, "engmod.yml")); err == nil {
		if got := defaultModelPath(); got != "" {
			t.Fatalf("symlinked engmod.yml: %q, want none", got)
		}
		_ = os.Remove(filepath.Join(dir, "engmod.yml"))
	}
	if err := os.WriteFile(filepath.Join(dir, "engmod.yml"), []byte("schemaVersion: 3\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := defaultModelPath(); got != "engmod.yml" {
		t.Fatalf("engmod.yml: %q, want engmod.yml", got)
	}
}
