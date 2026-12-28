// Package service offers bounded stdio protocols. Source always arrives inline.
// URIs are opaque document IDs and are never used to open files.
package service

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"
)

const MaxFrame = 2 << 20

type M = map[string]any
type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}
type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func invalidParams() *rpcError { return &rpcError{-32602, "Invalid params"} }
func unknown() *rpcError       { return &rpcError{-32601, "Method not found"} }

type session struct {
	writer                                   io.Writer
	lineMode, started, stopped, exit, failed bool
	documents                                map[string]*document
}

func (s *session) send(m M) {
	data, err := json.Marshal(m)
	if err != nil {
		s.failed = true
		return
	}
	if s.lineMode {
		data = append(data, '\n')
	} else {
		if _, err = fmt.Fprintf(s.writer, "Content-Length: %d\r\n\r\n", len(data)); err != nil {
			s.failed = true
			return
		}
	}
	if _, err = s.writer.Write(data); err != nil {
		s.failed = true
	}
}
func (s *session) handle(data []byte) {
	var r request
	if !utf8.Valid(data) || json.Unmarshal(data, &r) != nil {
		s.send(M{"jsonrpc": "2.0", "id": nil, "error": rpcError{-32700, "Parse error"}})
		return
	}
	if r.JSONRPC != "2.0" || r.Method == "" || len(r.ID) > 256 {
		s.send(M{"jsonrpc": "2.0", "id": nil, "error": rpcError{-32600, "Invalid request"}})
		return
	}
	var result any
	var problem *rpcError
	if s.lineMode {
		result, problem = s.mcp(r)
	} else {
		result, problem = s.lsp(r)
	}
	if len(r.ID) == 0 {
		return
	}
	reply := M{"jsonrpc": "2.0", "id": r.ID}
	if problem != nil {
		reply["error"] = problem
	} else {
		reply["result"] = result
	}
	s.send(reply)
}

func readFrame(reader *bufio.Reader) ([]byte, error) {
	length := -1
	for i := 0; i < 16; i++ {
		line, err := reader.ReadSlice('\n')
		if err != nil {
			return nil, err
		}
		if len(line) > 1024 {
			return nil, fmt.Errorf("header too large")
		}
		h := strings.TrimSuffix(strings.TrimSuffix(string(line), "\n"), "\r")
		if h == "" {
			if length < 1 || length > MaxFrame {
				return nil, fmt.Errorf("bad length")
			}
			raw := make([]byte, length)
			_, err = io.ReadFull(reader, raw)
			return raw, err
		}
		name, v, ok := strings.Cut(h, ":")
		if !ok {
			return nil, fmt.Errorf("bad header")
		}
		if strings.EqualFold(strings.TrimSpace(name), "Content-Length") {
			if length != -1 {
				return nil, fmt.Errorf("duplicate length")
			}
			length, err = strconv.Atoi(strings.TrimSpace(v))
			if err != nil || length <= 0 || length > MaxFrame {
				return nil, fmt.Errorf("bad length")
			}
		}
	}
	return nil, fmt.Errorf("too many headers")
}
func LSP(in io.Reader, out io.Writer) int {
	s := session{writer: out, documents: map[string]*document{}}
	br := bufio.NewReader(in)
	for !s.exit && !s.failed {
		frame, err := readFrame(br)
		if err != nil {
			if err == io.EOF && s.stopped {
				return 0
			}
			return 1
		}
		s.handle(frame)
	}
	if s.failed || !s.stopped {
		return 1
	}
	return 0
}
func MCP(in io.Reader, out io.Writer) int {
	s := session{writer: out, lineMode: true}
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 4096), MaxFrame)
	for scanner.Scan() {
		s.handle(scanner.Bytes())
		if s.failed {
			return 1
		}
	}
	if scanner.Err() != nil {
		return 1
	}
	return 0
}
