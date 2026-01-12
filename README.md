# VectorDB

> [!NOTE]
> **Learning Project**: This project was created to learn low-level system engineering concepts. It implements a simple vector database from scratch to understand the fundamentals of vector similarity search and language interoperability.

## Architecture

This project demonstrates a hybrid architecture using **Go** for high-level server management and **Rust** for performance-critical mathematical operations.

```mermaid
graph TD
    Client["Client (NC/Telnet)"] -->|TCP/JSON| GoServer["Go Server"]
    
    subgraph "Go Layer (Network & State)"
        GoServer -->|Parse Request| Parser["JSON Parser"]
        GoServer -->|Store/Retrieve| Memory["In-Memory Storage"]
        GoServer -->|Rank Results| MinHeap["MinHeap"]
    end
    
    subgraph "Rust Layer (Compute Engine)"
        GoServer -->|FFI Call| RustEngine["Rust Engine"]
        RustEngine -->|SIMD Optimized| DotProduct["Dot Product"]
        RustEngine -->|SIMD Optimized| Magnitude["Magnitude"]
    end
    
    RustEngine -->|Return float64| GoServer
    MinHeap -->|Top K Results| Client
```

## How It Works

The system is split into two main components to leverage the strengths of each language:

### 1. Go (The Server & Orchestrator)
- **Role**: Handles networking, concurrency, and application state.
- **Responsibilities**:
  - Runs a TCP server on port `8080`.
  - Parses incoming JSON commands (`SET`, `SEARCH`).
  - Manages the in-memory storage (`map[string][]float64`).
  - Implements a MinHeap to efficiently track the top-K similarity scores.

### 2. Rust (The Engine)
- **Role**: Performs heavy mathematical computations.
- **Responsibilities**:
  - Exposes C-compatible functions (`dot_product`, `magnitude`).
  - these functions are called by Go using `cgo`.
  - Intended to be optimized (e.g., using SIMD) for fast vector operations.

## Build and Run

### Prerequisites
- Go 1.20+
- Rust & Cargo

### 1. Build the Rust Engine
First, compile the Rust code into a shared, C-compatible library.

```bash
cd packages/engine
cargo build --release
```

### 2. Run the Go Server
The Go server links against the Rust library. Ensure you are in the `server` directory.

```bash
cd ../server
go run main.go
```

## Usage

You can interact with the server using `netcat` (nc) or simple TCP clients.

**1. Store a Vector (`SET`)**
```json
{"cmd": "SET", "vector": [0.1, 0.2, 0.3], "id": "item1"}
```

**2. Search for Similar Vectors (`SEARCH`)**
```json
{"cmd": "SEARCH", "vector": [0.1, 0.2, 0.35], "topk": 5}
```

### Example Session
```bash
$ nc localhost 8080
{"cmd": "SET", "vector": [1.0, 0.0, 0.0], "id": "red"}
OK
{"cmd": "SET", "vector": [0.0, 1.0, 0.0], "id": "green"}
OK
{"cmd": "SEARCH", "vector": [0.9, 0.1, 0.0], "topk": 1}
Result: [{Score:0.9938837346736189 Data:red}]
```
