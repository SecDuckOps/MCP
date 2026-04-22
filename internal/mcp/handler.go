package mcp

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"

	"github.com/SecDuckOps/duckops-mcp-server/internal/tools"
)

const (
	protocolVersion = "2024-11-05"
	serverName      = "duckops-mcp-server"
	serverVersion   = "1.0.0"
)

// Handler routes MCP requests to the appropriate logic.
type Handler struct {
	registry    *tools.Registry
	initialized bool
}

// NewHandler creates a new MCP request handler.
func NewHandler(registry *tools.Registry) *Handler {
	return &Handler{
		registry: registry,
	}
}

// HandleNotification processes notifications (no response expected).
func (h *Handler) HandleNotification(method string, params interface{}) {
	switch method {
	case "notifications/initialized":
		h.initialized = true
		log.Println("[mcp] Client initialized")
	case "notifications/cancelled":
		log.Println("[mcp] Request cancelled by client")
	default:
		log.Printf("[mcp] Unknown notification: %s\n", method)
	}
}

// HandleRequest processes a JSON-RPC request and returns a response.
func (h *Handler) HandleRequest(req *Request) *Response {
	switch req.Method {
	case "initialize":
		return h.handleInitialize(req)
	case "tools/list":
		return h.handleToolsList(req)
	case "tools/call":
		return h.handleToolsCall(req)
	case "ping":
		return &Response{JSONRPC: "2.0", ID: req.ID, Result: map[string]string{}}
	default:
		return &Response{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error: &RPCError{
				Code:    -32601,
				Message: fmt.Sprintf("Method not found: %s", req.Method),
			},
		}
	}
}

func (h *Handler) handleInitialize(req *Request) *Response {
	result := InitializeResult{
		ProtocolVersion: protocolVersion,
		Capabilities: ServerCaps{
			Tools: &ToolsCap{ListChanged: false},
		},
		ServerInfo: ServerInfo{
			Name:    serverName,
			Version: serverVersion,
		},
	}
	return &Response{JSONRPC: "2.0", ID: req.ID, Result: result}
}

func (h *Handler) handleToolsList(req *Request) *Response {
	defs := h.registry.ListAll()
	// Wrap in the MCP tools/list result format
	result := map[string]interface{}{"tools": defs}
	return &Response{JSONRPC: "2.0", ID: req.ID, Result: result}
}

func (h *Handler) handleToolsCall(req *Request) *Response {
	// Parse params
	paramsBytes, err := json.Marshal(req.Params)
	if err != nil {
		return &Response{
			JSONRPC: "2.0", ID: req.ID,
			Error: &RPCError{Code: -32602, Message: "Invalid params"},
		}
	}

	var callParams ToolCallParams
	if err := json.Unmarshal(paramsBytes, &callParams); err != nil {
		return &Response{
			JSONRPC: "2.0", ID: req.ID,
			Error: &RPCError{Code: -32602, Message: "Invalid params structure"},
		}
	}

	output, execErr := h.registry.Execute(callParams.Name, callParams.Arguments)

	content := []ContentBlock{{Type: "text", Text: output}}
	isError := false
	if execErr != nil {
		if strings.TrimSpace(output) == "" {
			isError = true
			content[0].Text = execErr.Error()
		} else {
			content = append(content, ContentBlock{
				Type: "text",
				Text: fmt.Sprintf("tool reported a non-zero exit status: %v", execErr),
			})
		}
	}

	result := map[string]interface{}{
		"content": content,
		"isError": isError,
	}

	return &Response{JSONRPC: "2.0", ID: req.ID, Result: result}
}
