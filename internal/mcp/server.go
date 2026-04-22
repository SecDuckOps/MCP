package mcp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"sync"
)

// Server implements a JSON-RPC 2.0 stdio MCP server.
type Server struct {
	handler *Handler
	mu      sync.Mutex
	writer  io.Writer
}

// NewServer creates a new MCP server with the given handler.
func NewServer(handler *Handler) *Server {
	return &Server{
		handler: handler,
		writer:  os.Stdout,
	}
}

// Run starts the server, reading JSON-RPC requests from stdin.
func (s *Server) Run() error {
	scanner := bufio.NewScanner(os.Stdin)
	// Allow up to 10MB per line (tools can produce large output)
	scanner.Buffer(make([]byte, 0, 64*1024), 10*1024*1024)

	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var req Request
		if err := json.Unmarshal(line, &req); err != nil {
			s.sendError(nil, -32700, "Parse error", err.Error())
			continue
		}

		// Notifications (no ID) don't get a response
		if req.ID == nil {
			s.handler.HandleNotification(req.Method, req.Params)
			continue
		}

		resp := s.handler.HandleRequest(&req)
		s.sendResponse(resp)
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("stdin read error: %w", err)
	}
	return nil
}

func (s *Server) sendResponse(resp *Response) {
	s.mu.Lock()
	defer s.mu.Unlock()

	data, err := json.Marshal(resp)
	if err != nil {
		fmt.Fprintf(s.writer, `{"jsonrpc":"2.0","id":null,"error":{"code":-32603,"message":"internal marshal error"}}`)
		fmt.Fprintln(s.writer)
		return
	}
	fmt.Fprintln(s.writer, string(data))
}

func (s *Server) sendError(id interface{}, code int, message, data string) {
	resp := &Response{
		JSONRPC: "2.0",
		ID:      id,
		Error: &RPCError{
			Code:    code,
			Message: message,
			Data:    data,
		},
	}
	s.sendResponse(resp)
}
