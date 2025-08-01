package main

import (
	"fmt"
	"testing"
)

func TestStorage(t *testing.T) {
	s := NewMemoryStore()
	for i := 0; i < 10; i++ {
		key := fmt.Sprintf("test %d", i)
		latestOffset, err := s.Push([]byte(key))
		if err != nil {
			t.Error(err)
		}

		data, err := s.Get(latestOffset)
		if err != nil {
			t.Error(err)
		}
		fmt.Println(string(data))
	}
}
