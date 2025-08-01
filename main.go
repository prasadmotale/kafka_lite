package main

import (
	"log"
)

// storage (in-memory)
// server (http, tcp)

func main() {

	cfg := &Config{
		ListenAddr: ":3000",
		StoreProducerFunc: func() Storage {
			return NewMemoryStore()
		},
	}

	s, err := NewServer(cfg)
	if err != nil {
		log.Fatal(err)
	}

	s.Start()
}
