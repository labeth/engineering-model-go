// ENGMODEL-OWNER-UNIT: FU-MCP-SERVER
package main

import (
	"bufio"
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/labeth/engineering-model-go/internal/cliflags"
	"github.com/labeth/engineering-model-go/internal/mcp"
)

// ENGMODEL-LINKS: IF-CLI-ENGMCP, FU-MCP-SERVER, DO-MCP-TOOL-RESULT, CTRL-MCP-PATH-BOUNDARY, CTRL-STRICT-MCP-INPUT-SCHEMA, EVT-MCP-TOOL-CALL-RECEIVED
const maxMessageBytes = 8 * 1024 * 1024

// mcpGuide says what engmcp serves and how it is reached.
const mcpGuide = `engmcp is the Model Context Protocol server of the model: JSON-RPC on stdin
and stdout, each message framed with a Content-Length header or one JSON value
per line (the stdio transport most MCP clients use). The model is
initializationOptions.modelPath of the initialize request, else ./engmod.yml.
tools/list gives the 60+ tools with their descriptions and input schemas; the
families and the write rule of model.patch are the package documentation of
internal/mcp (go doc ./internal/mcp).

  engmcp                          # configure it as a stdio MCP server
`

// TRLC-LINKS: REQ-EMG-007, REQ-EMG-008, REQ-EMG-063, REQ-EMG-064
// ENGMODEL-LINKS: IF-CLI-ENGMCP, DO-MCP-TOOL-RESULT, CTRL-MCP-PATH-BOUNDARY, CTRL-STRICT-MCP-INPUT-SCHEMA, FU-MCP-SERVER, EVT-MCP-TOOL-CALL-RECEIVED, FLOW-MCP-TOOL-CALL
func main() {
	modelEnv := cliflags.Register(nil)
	flag.Usage = cliflags.Usage(flag.CommandLine, "engmcp [--workspace off|<engmod.work.yml>] [--lock check|write]", mcpGuide)
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	modelEnv.MustApply()
	mcp.ApplyReadOnlyResolutionDefaults()
	s := mcp.NewServer()
	s.SetDefaultModelPath(defaultModelPath())
	r := bufio.NewReader(os.Stdin)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()

	for serveOne(s, r, w) {
	}
}

// serveOne reads one message, handles it and writes the response. It
// reports whether to go on: false at the end of input or after a read or
// write failure; a handler error is logged and the next message is read.
// TRLC-LINKS: REQ-EMG-007, REQ-EMG-008, REQ-EMG-063, REQ-EMG-064
// ENGMODEL-LINKS: IF-CLI-ENGMCP, DO-MCP-TOOL-RESULT, CTRL-MCP-PATH-BOUNDARY, CTRL-STRICT-MCP-INPUT-SCHEMA, FU-MCP-SERVER, EVT-MCP-TOOL-CALL-RECEIVED, FLOW-MCP-TOOL-CALL
func serveOne(s *mcp.Server, r *bufio.Reader, w *bufio.Writer) bool {
	msg, framed, err := readMessage(r)
	if err != nil {
		if err != io.EOF {
			_, _ = fmt.Fprintf(os.Stderr, "read mcp message: %v\n", err)
		}
		return false
	}
	resp, err := s.Handle(msg)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "handle mcp message: %v\n", err)
		return true
	}
	if len(resp) == 0 {
		return true
	}
	if err := writeMessage(w, resp, framed); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "write mcp message: %v\n", err)
		return false
	}
	return true
}

// framing is how a message is delimited on stdio: a Content-Length header
// block, or one JSON value per line (the stdio transport of the MCP
// specification, which most MCP clients use).
type framing int

const (
	framingHeader framing = iota
	framingLine
)

// readMessage reads one message in either framing and says which it was: a
// message that starts with { or [ is one newline-delimited JSON-RPC message,
// anything else a Content-Length header block. Blank lines between messages
// are skipped.
// TRLC-LINKS: REQ-EMG-007, REQ-EMG-008
// ENGMODEL-LINKS: IF-CLI-ENGMCP, FU-MCP-SERVER, DO-MCP-TOOL-RESULT, CTRL-MCP-PATH-BOUNDARY, CTRL-STRICT-MCP-INPUT-SCHEMA, EVT-MCP-TOOL-CALL-RECEIVED
func readMessage(r *bufio.Reader) ([]byte, framing, error) {
	first, err := skipBlank(r)
	if err != nil {
		return nil, framingHeader, err
	}
	if first == '{' || first == '[' {
		line, err := readLine(r)
		return line, framingLine, err
	}
	body, err := readHeaderMessage(r)
	return body, framingHeader, err
}

// skipBlank discards the whitespace before a message and returns its first
// byte, unread.
// TRLC-LINKS: REQ-EMG-007
// ENGMODEL-LINKS: IF-CLI-ENGMCP, FU-MCP-SERVER, DO-MCP-TOOL-RESULT, CTRL-MCP-PATH-BOUNDARY, CTRL-STRICT-MCP-INPUT-SCHEMA, EVT-MCP-TOOL-CALL-RECEIVED
func skipBlank(r *bufio.Reader) (byte, error) {
	for {
		b, err := r.Peek(1)
		if err != nil {
			return 0, err
		}
		if !strings.ContainsRune(" \t\r\n", rune(b[0])) {
			return b[0], nil
		}
		_, _ = r.ReadByte()
	}
}

// readLine reads one newline-delimited message of at most maxMessageBytes; the
// last message may end at the end of input without a newline.
// TRLC-LINKS: REQ-EMG-007, REQ-EMG-008
// ENGMODEL-LINKS: IF-CLI-ENGMCP, FU-MCP-SERVER, DO-MCP-TOOL-RESULT, CTRL-MCP-PATH-BOUNDARY, CTRL-STRICT-MCP-INPUT-SCHEMA, EVT-MCP-TOOL-CALL-RECEIVED
func readLine(r *bufio.Reader) ([]byte, error) {
	var line []byte
	for {
		chunk, err := r.ReadSlice('\n')
		line = append(line, chunk...)
		if len(line) > maxMessageBytes+2 {
			return nil, fmt.Errorf("message exceeds max allowed size (%d)", maxMessageBytes)
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			continue
		}
		if err == nil || (err == io.EOF && len(line) > 0) {
			return bytes.TrimRight(line, "\r\n"), nil
		}
		return nil, err
	}
}

// readHeaderMessage reads one Content-Length framed message.
// TRLC-LINKS: REQ-EMG-007, REQ-EMG-008
// ENGMODEL-LINKS: IF-CLI-ENGMCP, FU-MCP-SERVER, DO-MCP-TOOL-RESULT, CTRL-MCP-PATH-BOUNDARY, CTRL-STRICT-MCP-INPUT-SCHEMA, EVT-MCP-TOOL-CALL-RECEIVED
func readHeaderMessage(r *bufio.Reader) ([]byte, error) {
	headers, err := readHeaders(r)
	if err != nil {
		return nil, err
	}
	n, err := contentLength(headers)
	if err != nil {
		return nil, err
	}
	body := make([]byte, n)
	if _, err := io.ReadFull(r, body); err != nil {
		return nil, err
	}
	return body, nil
}

// TRLC-LINKS: REQ-EMG-007, REQ-EMG-008
// ENGMODEL-LINKS: IF-CLI-ENGMCP, FU-MCP-SERVER, DO-MCP-TOOL-RESULT, CTRL-MCP-PATH-BOUNDARY, CTRL-STRICT-MCP-INPUT-SCHEMA, EVT-MCP-TOOL-CALL-RECEIVED
func readHeaders(r *bufio.Reader) (map[string]string, error) {
	headers := map[string]string{}
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			return headers, nil
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) == 2 {
			headers[strings.ToLower(strings.TrimSpace(parts[0]))] = strings.TrimSpace(parts[1])
		}
	}
}

// TRLC-LINKS: REQ-EMG-007, REQ-EMG-008
// ENGMODEL-LINKS: IF-CLI-ENGMCP, FU-MCP-SERVER, DO-MCP-TOOL-RESULT, CTRL-MCP-PATH-BOUNDARY, CTRL-STRICT-MCP-INPUT-SCHEMA, EVT-MCP-TOOL-CALL-RECEIVED
func contentLength(headers map[string]string) (int, error) {
	cl := headers["content-length"]
	if cl == "" {
		return 0, fmt.Errorf("missing Content-Length header")
	}
	n, err := strconv.Atoi(cl)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("invalid Content-Length %q", cl)
	}
	if n > maxMessageBytes {
		return 0, fmt.Errorf("Content-Length exceeds max allowed size (%d)", maxMessageBytes)
	}
	return n, nil
}

// writeMessage writes a response in the framing of the request it answers.
// TRLC-LINKS: REQ-EMG-007, REQ-EMG-008
// ENGMODEL-LINKS: IF-CLI-ENGMCP, FU-MCP-SERVER, DO-MCP-TOOL-RESULT, CTRL-MCP-PATH-BOUNDARY, CTRL-STRICT-MCP-INPUT-SCHEMA, EVT-MCP-TOOL-CALL-RECEIVED
func writeMessage(w *bufio.Writer, body []byte, framed framing) error {
	var b bytes.Buffer
	if framed == framingLine {
		_, _ = b.Write(bytes.TrimRight(body, "\r\n"))
		_ = b.WriteByte('\n')
	} else {
		_, _ = fmt.Fprintf(&b, "Content-Length: %d\r\n\r\n", len(body))
		_, _ = b.Write(body)
	}
	if _, err := w.Write(b.Bytes()); err != nil {
		return err
	}
	return w.Flush()
}

// defaultModelPath is the engmod.yml of the working directory when it is a
// regular file, else "": the model the server loads when the initialize
// request names none, so a client that cannot send initializationOptions
// (most MCP clients) works when it starts the server in the project root.
// TRLC-LINKS: REQ-EMG-007
// ENGMODEL-LINKS: IF-CLI-ENGMCP, FU-MCP-SERVER, DO-MCP-TOOL-RESULT, CTRL-MCP-PATH-BOUNDARY, CTRL-STRICT-MCP-INPUT-SCHEMA, EVT-MCP-TOOL-CALL-RECEIVED
func defaultModelPath() string {
	info, err := os.Lstat("engmod.yml")
	if err != nil || !info.Mode().IsRegular() {
		return ""
	}
	return "engmod.yml"
}
