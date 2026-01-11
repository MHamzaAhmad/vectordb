package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math"
	"net"
	"sync"
	"vectordb/packages/minheap"
)

type VectorDB struct {
	sync.RWMutex
	db map[string][]float64
}

func NewVectorDb() *VectorDB {
	return &VectorDB{
		db: make(map[string][]float64),
	}
}

func (v *VectorDB) Set(id string, value []float64) {
	v.RWMutex.Lock()
	v.db[id] = value
	v.RWMutex.Unlock()
}

func (v *VectorDB) Get() map[string][]float64 {
	return v.db
}

func (v *VectorDB) Search(vector []float64, topk int) minheap.MinHeap {
	var result minheap.MinHeap
	v.RLock()
	for id, vec := range v.db {
		if len(vec) != len(vector) {
			continue
		}

		var dot, a, b float64
		for i := range vec {
			dot += vec[i] * vector[i]
			a += vec[i] * vec[i]
			b += vector[i] * vector[i]
		}

		if a == 0 || b == 0 {
			continue
		}

		score := dot / (math.Sqrt(a) * math.Sqrt(b))

		if score > 0 {
			result.Push(minheap.Item{Score: score, Data: id}, topk)
		}
	}

	v.RUnlock()
	return result
}

func handle(conn net.Conn) {
	defer conn.Close()

	scanner := bufio.NewScanner(conn)
	db := NewVectorDb()

	for scanner.Scan() {
		line := scanner.Text()
		var req map[string]interface{}

		if err := json.Unmarshal([]byte(line), &req); err != nil {
			fmt.Println("Something went wrong while unmarshal", err)
			continue
		}

		cmd := req["cmd"].(string)

		switch cmd {
		case "SET":
			values := req["vector"].([]interface{})
			vec := make([]float64, len(values))
			for i, v := range values {
				vec[i] = v.(float64)
			}

			db.Set(req["id"].(string), vec)
			fmt.Fprint(conn, "OK")
		case "SEARCH":
			values := req["vector"].([]interface{})
			topk := 10

			if req["topk"] != nil {
				topk = req["topk"].(int)
			}
			vec := make([]float64, len(values))
			for i, v := range values {
				vec[i] = v.(float64)
			}

			result := db.Search(vec, topk)

			fmt.Fprintf(conn, "Result: %s", result)

		}
	}
}

func main() {
	ln, err := net.Listen("tcp", ":8080")
	if err != nil {
		panic(err)
	}

	for {
		fmt.Println("Starting TCP server on 8080")
		conn, err := ln.Accept()
		if err != nil {
			fmt.Println("Connection Error:", err)
			continue
		}

		go handle(conn)
	}

}
