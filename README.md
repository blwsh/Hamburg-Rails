# Hamburg Rails API

A REST service for routing on a directed, weighted graph of towns in Hamburg.

## How to Run

1.  **Clone the repository**
2.  **Run the service**:
    ```bash
    go run cmd/main.go --graph=resources/graph.txt
    ```
    The server will start on port 8080 by default.

## How to Test

Run all tests including unit tests:
```bash
go test ./...
```

Run benchmarks:
```bash
go test -bench=. ./domain/...
```

## API Examples (curl)

### Load/Update Graph
```bash
curl -s -X POST localhost:8080/admin/graph \
  -H 'Content-Type: text/plain' \
  --data 'AB5, BC4, CD8, DC8, DE6, AD5, CE2, EB3, AE7'
```

### Fixed Route Distance
```bash
curl -s -X POST localhost:8080/routes/distance \
  -H 'Content-Type: application/json' \
  -d '{"path":["A","B","C"]}'
```

### Shortest Path
```bash
curl -s 'localhost:8080/routes/shortest?from=B&to=B'
```

### Count Trips by Stops
```bash
curl -s -X POST localhost:8080/routes/count-by-stops \
  -H 'Content-Type: application/json' \
  -d '{"from":"C","to":"C","maxStops":3}'
```

### Count Trips by Distance
```bash
curl -s -X POST localhost:8080/routes/count-by-distance \
  -H 'Content-Type: application/json' \
  -d '{"from":"C","to":"C","maxDistance":30}'
```

### Route Search (Finder)
```bash
curl -s -X POST localhost:8080/routes/search \
  -H 'Content-Type: application/json' \
  -d '{"from":"A","to":"C", "constraints": {"maxStops": 5, "maxDistance": 25}, "limit": 10}'
```

## Architecture Decision Record (ADR)

### Data Representation
The graph is represented using an **Adjacency List** (`map[Town]map[Town]Distance`). This provides:
-   Efficient lookup for neighbors.
-   Efficient storage for sparse graphs.
-   Space complexity: O(V + E).
-   Time complexity for neighbor lookup: O(1) on average.

### Shortest Path Strategy
We use **Dijkstra's Algorithm** with a **Binary Heap** (priority queue) to find the shortest path.
-   **Tie-breaking**: When multiple paths have the same shortest distance, we use lexicographical ordering of the path as a tie-breaker.
-   **Time Complexity**: O((E + V) log V).
-   **Space Complexity**: O(V + E) for the graph and O(V) for the priority queue and distances map.

### Route Counting
We use **Bounded Iterative DFS** (Depth-First Search) for counting trips under stop or distance constraints.
-   **Pruning**: Traversal is pruned as soon as the current stops exceed `maxStops` or current distance exceeds `maxDistance`.

### Generics for Type-Safe Extensibility
The core logic (`domain.Graph`, `domain.NodeParser`, and all graph algorithms) is implemented using **Go Generics** (`[T comparable]`).
-   **Abstraction**: The algorithms are decoupled from the concrete `Town` type. They work with any type that satisfies the `comparable` constraint.
-   **Pluggability**: Through the `NodeParser[T]` interface, we can easily change how nodes are parsed from and formatted to strings, allowing the system to adapt to different input formats or domain-specific validation rules.

### Clean Architecture
The project is structured into:
-   **Domain**: Core business logic and entities (Graph, Town, Algorithms). No external dependencies.
-   **Use Case**: Application-specific logic (GraphService). Coordinates between domain and external world.
-   **Interface Adapters**: HTTP Handlers, OpenAPI generated code.
-   **Infrastructure**: `cmd/main.go`, file loading, configuration.
