// package main

// import "github.com/gorilla/websocket"

// func foo() {
// 	websocket.DefaultDialer.Dial("ws:/foo", nil)
// }

// type Consumer interface {
// 	Start() error
// }

// File: consumer.go
package main

import (
	"fmt"
	"net/http"
	"strings"
)

// handleConsume allows reading a message at a specific offset from a topic.
func (s *Server) handleConsume(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 || parts[2] == "" {
		http.Error(w, "topic required", http.StatusBadRequest)
		return
	}
	topic := parts[2]

	offsetStr := r.URL.Query().Get("offset")
	if offsetStr == "" {
		http.Error(w, "offset required", http.StatusBadRequest)
		return
	}
	var offset int
	_, err := fmt.Sscanf(offsetStr, "%d", &offset)
	if err != nil {
		http.Error(w, "invalid offset", http.StatusBadRequest)
		return
	}
	store := s.getOrCreateTopic(topic)
	data, err := store.Fetch(offset)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	w.Write(data)
}
