// package main

// import (
// 	"fmt"
// 	"log/slog"
// 	"net/http"
// 	"strings"
// )

// type Producer interface {
// 	Start() error
// }

// type HTTPProducer struct {
// 	listenAddr string
// 	server     *Server
// 	producech  chan<- Message
// }

// func NewHTTPProducer(listenAddr string, producech chan Message) *HTTPProducer {
// 	return &HTTPProducer{
// 		listenAddr: listenAddr,
// 		producech:  producech,
// 	}
// }

// func (p *HTTPProducer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
// 	var (
// 		path  = strings.TrimPrefix(r.URL.Path, "/")
// 		parts = strings.Split(path, "/")
// 	)

// 	if r.Method == "GET" {

// 	}
// 	if r.Method == "POST" {
// 		if len(parts) != 2 {
// 			fmt.Println("invalid path", path)
// 			return
// 		}
// 		topic := parts[1]
// 		p.producech <- Message{
// 			Topic: topic,
// 			Data:  []byte("data in message"),
// 		}
// 		// fmt.Println("topic: ", topic)
// 	}
// 	fmt.Println(parts)
// }

// func (p *HTTPProducer) Start() error {
// 	slog.Info("HTTP transport started", "post", p.listenAddr)
// 	return http.ListenAndServe(p.listenAddr, p)
// }

// File: producer.go
package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

// handleProduce handles incoming messages to a topic.
func (s *Server) handleProduce(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	parts := strings.Split(r.URL.Path, "/")
	if len(parts) < 3 || parts[2] == "" {
		http.Error(w, "topic required", http.StatusBadRequest)
		return
	}
	topic := parts[2]

	data, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "failed to read body", http.StatusInternalServerError)
		return
	}
	store := s.getOrCreateTopic(topic)
	offset, _ := store.Push(data)
	fmt.Fprintf(w, "stored at offset %d\n", offset)
}
