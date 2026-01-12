package main

/*
#cgo LDFLAGS: -L../engine/target/release -lengine
#include <stdlib.h>

double dot_product(double* a, double* b, size_t len);
double magnitude(double* a, double* b, size_t len);
*/
import "C"

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"sync"
	"unsafe"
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

		dot := C.dot_product((*C.double)(unsafe.Pointer(&vec[0])), (*C.double)(unsafe.Pointer(&vector[0])), C.size_t(len(vec)))
		mag := C.magnitude((*C.double)(unsafe.Pointer(&vec[0])), (*C.double)(unsafe.Pointer(&vector[0])), C.size_t(len(vec)))

		score := float64(dot / mag)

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
		// {"cmd": "SET", "vector": [0.2, 0.3, 0.1], "id": "apple"}
		case "SET":
			values := req["vector"].([]interface{})
			vec := make([]float64, len(values))
			for i, v := range values {
				vec[i] = v.(float64)
			}

			db.Set(req["id"].(string), vec)
			fmt.Fprint(conn, "OK")
			// {"cmd": "SEARCH", "vector": [0.2, 0.4, 0.1], "topk": 10}
		case "SEARCH":
			values := req["vector"].([]interface{})
			topk := 10

			if req["topk"] != nil {
				topkFloat := req["topk"].(float64)
				topk = int(topkFloat)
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
