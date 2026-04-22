package mcp

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
)

// SSEServer implements a JSON-RPC 2.0 MCP server over SSE.
type SSEServer struct {
	handler *Handler
	addr    string
	
	// Track active sessions and their message channels
	mu       sync.RWMutex
	sessions map[string]chan interface{}
}

// NewSSEServer creates a new MCP SSE server.
func NewSSEServer(handler *Handler, addr string) *SSEServer {
	return &SSEServer{
		handler:  handler,
		addr:     addr,
		sessions: make(map[string]chan interface{}),
	}
}

// Run starts the HTTP server.
func (s *SSEServer) Run() error {
	mux := http.NewServeMux()
	
	mux.HandleFunc("/sse", s.handleSSE)
	mux.HandleFunc("/messages", s.handleMessages)
	
	log.Printf("[mcp-sse] Server starting on %s (endpoints: /sse, /messages)\n", s.addr)
	return http.ListenAndServe(s.addr, mux)
}

func (s *SSEServer) handleSSE(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	// Create a unique session ID for this connection
	sessionID := r.URL.Query().Get("id")
	if sessionID == "" {
		sessionID = "default"
	} else {
		sessionID = "session-" + sessionID
	}

	messages := make(chan interface{}, 10)
	s.mu.Lock()
	s.sessions[sessionID] = messages
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		delete(s.sessions, sessionID)
		s.mu.Unlock()
		close(messages)
	}()

	// Send the 'endpoint' message as per MCP spec if needed, 
	// though standard SSE is usually just one-way events first.
	fmt.Fprintf(w, "event: endpoint\ndata: %s/messages?id=%s\n\n", s.addr, sessionID)
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}

	for {
		select {
		case <-r.Context().Done():
			return
		case msg, ok := <-messages:
			if !ok {
				return
			}
			data, _ := json.Marshal(msg)
			fmt.Fprintf(w, "event: message\ndata: %s\n\n", data)
			if f, ok := w.(http.Flusher); ok {
				f.Flush()
			}
		}
	}
}

func (s *SSEServer) handleMessages(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	sessionID := r.URL.Query().Get("id")
	if sessionID == "" {
		sessionID = "default"
	}

	var req Request
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Handle request
	if req.ID == nil {
		s.handler.HandleNotification(req.Method, req.Params)
		w.WriteHeader(http.StatusAccepted)
		return
	}

	resp := s.handler.HandleRequest(&req)
	
	// Send response back via the SSE channel for that session
	s.mu.RLock()
	ch, ok := s.sessions[sessionID]
	s.mu.RUnlock()

	if ok {
		ch <- resp
	}

	w.WriteHeader(http.StatusAccepted)
}
