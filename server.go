package main

import (
	"fmt"
	"log/slog"
)

type Message struct {
	Topic string
	Data  []byte
}
type Config struct {
	ListenAddr        string
	StoreProducerFunc StoreProducerFunc
}
type Server struct {
	*Config
	topics    map[string]Storage
	consumers []Consumer
	quitch    chan struct{}
	producers []Producer
	producech chan Message
}

func NewServer(cfg *Config) (*Server, error) {
	producech := make(chan Message)
	return &Server{
		Config: cfg,
		topics: make(map[string]Storage),
		quitch: make(chan struct{}),
		producers: []Producer{
			NewHTTPProducer(cfg.ListenAddr, producech),
		},
		producech: producech,
	}, nil
}

func (s *Server) Start() {
	fmt.Println("starting server")
	// for _, consumer := range s.consumers {
	// 	if err := consumer.Start(); err != nil {
	// 		fmt.Println(err)
	// 	}
	// }

	for _, producer := range s.producers {
		go func(p Producer) {
			if err := producer.Start(); err != nil {
				fmt.Println(err)

			}
		}(producer)
	}
	fmt.Println("before loop")
	s.loop()
}

func (s *Server) loop() {
	fmt.Println("looooping..............")
	for {
		select {
		case <-s.quitch:
			return
		case msg := <-s.producech:
			fmt.Println("produced -> ", msg)
			offset, err := s.publish(msg)
			if err != nil {
				slog.Error("failed to publish message", err)
			} else {
				slog.Info("produced message", "offset", offset)
			}
		}
	}
}

func (s *Server) publish(msg Message) (int, error) {
	store := s.getStorageForTopic(msg.Topic)
	return store.Push(msg.Data)
}

func (s *Server) getStorageForTopic(topic string) Storage {
	_, ok := s.topics[topic]
	if !ok {
		s.topics[topic] = s.StoreProducerFunc()
		slog.Info("created new topic", "topic", topic)
	}
	return s.topics[topic]
}
