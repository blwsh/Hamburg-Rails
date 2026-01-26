# Senior Go Developer Case Study — “Hamburg Rails” (REST Edition)

## Context (read first)
We model a local commuter railroad around Hamburg as a **directed, weighted graph**: towns are nodes; one-way routes are edges; weights are positive distances. Your task is to build a small **REST service** that can:
1) compute the distance of an explicit route (exact sequence of towns),
2) count trips between two towns under stop or distance constraints,
3) return a shortest path (and one representative path if there are ties).

**Input format:** edges like `AB5` mean “A → B (distance 5)”. No self-loops; at most one edge per ordered pair. Treat town names case-insensitively; normalize to UPPER-CASE.

**Seed graph for examples:** `AB5, BC4, CD8, DC8, DE6, AD5, CE2, EB3, AE7`

Everything else you need (API spec, constraints, tests) is defined below.


## 0) Goal & Deliverables
Build a small, production-ish REST service that answers routing questions on a directed, weighted graph of towns in Hamburg.

**Deliverables**
1. A running HTTP API (Go 1.24+) with:
    - endpoints defined below,
    - graceful shutdown (`context` aware), and minimal operational features (logging, metrics).
2. Tests (unit + at least one property/fuzz test) that demonstrate correctness on the supplied sample graph and your own additional cases.
3. A short **README** including:
    - how to run, how to test,
    - API examples (curl),
    - an **Architecture Decision Record** explaining data representation and shortest-path strategy, and a note on time/space complexity.
4. An **OpenAPI** (YAML or JSON) or an embedded `/openapi.json` endpoint.

Time guidance: Aim for ~4–6 hours of focused work.

---

## 1) Domain Recap
- Directed graph; nodes = towns, edges = one-way routes with positive integer distances.
- Same ordered pair appears at most once (e.g., AB5 unique); no self-loops.
- We care about: fixed-route distances, route counting with stop or distance constraints, shortest paths, and constrained path enumeration.

**Seed graph (example)**
AB5, BC4, CD8, DC8, DE6, AD5, CE2, EB3, AE7

Your service should support loading **any** graph of this format at runtime.

---

## 2) Non-trivial Constraints
Handle the following realistically:

1. **Runtime data loading**
    - Accept graph data at startup via file path (`--graph=/path/graph.txt`) **and** allow hot reload via `POST /admin/graph` with the edge list body.
    - Validate duplicates, malformed tokens, non-ASCII town names, and very small/very large graphs (target up to ~5k nodes / 50k edges in memory).

2. **Ambiguity resolution**
    - Define and document behavior when multiple shortest paths tie (return distance **and** one lexicographically minimal path).
    - For route counting with stop constraints, define `stops` = number of **edges traversed** (document it).

3. **Performance & correctness**
    - Use an appropriate algorithm for non-negative weights (e.g., Dijkstra with a binary heap). Document complexity.
    - Avoid recursion for deep enumeration; prefer iterative traversal or bounded DFS with early exits.

4. **Observability**
    - Structured logs (request id, path, status, duration).
    - A `/metrics` endpoint exposing at least two counters/histograms (plain text is fine).

5. **API contracts & errors**
    - Deterministic error messages and HTTP status codes.
    - Input validation with clear, actionable messages (e.g., unknown towns, unreachable).

6. **Test strategy**
    - Include **one property or fuzz test** (e.g., parser, or invariants on random tiny DAGs).
    - Table-driven tests per handler.

---

## 3) REST API (Required)

### 3.1 Health & Metadata
- `GET /healthz` → `200 OK` `{ "status": "ok" }`
- `GET /openapi.json` → OpenAPI spec (or serve a static file).

### 3.2 Graph Management
- `GET /graph` → current edge list and node count.
- `POST /admin/graph`
    - Body (text/plain): `AB5, BC4, ...`
    - Idempotent: fully replaces the in-memory graph if valid; otherwise `400` with diagnostics.

### 3.3 Fixed Route Distance
- `POST /routes/distance`
    - Req: `{ "path": ["A","B","C"] }`
    - Res: `{ "distance": 9 }` or `{ "error": "NO SUCH ROUTE" }` (use `404`).

### 3.4 Count Trips (by stops)
- `POST /routes/count-by-stops`
    - Req: `{ "from":"C","to":"C","maxStops":3 }`
    - Opt: `minStops` (default 1)
    - Res: `{ "count": 2 }`

### 3.5 Count Trips (by distance)
- `POST /routes/count-by-distance`
    - Req: `{ "from":"C","to":"C","maxDistance":30 }`
    - Res: `{ "count": 7 }`

### 3.6 Shortest Path
- `GET /routes/shortest?from=A&to=C`
    - Res: `{ "distance": 9, "path": ["A","B","C"] }`
    - For `from==to`, allow cycles and return the shortest **non-zero** loop (e.g., `B→…→B`).

### 3.7 Optional: Route Finder (composable filters)
- `POST /routes/search`
    - Req:
      ```json
      {
        "from":"A","to":"C",
        "constraints": { "maxStops": 5, "maxDistance": 25, "distinctNodes": false },
        "limit": 10
      }
      ```
    - Res: up to `limit` routes (path + distance), ordered by distance then lexicographically.

**Notes**
- Town identifiers: `^[A-Za-z]{1,16}$`; treat case-insensitively in input, normalize to UPPER-CASE in storage/output.
- Return `422` for semantically invalid requests (e.g., `maxStops < 0`), `400` for malformed JSON.

---

## 4) Tech Expectations (Go-specific)
- Go 1.24+, modules, no hidden global state; clean package structure.
- Clear interfaces for the graph and path-finding to enable testing/mocking.
- Context-aware handlers; timeouts via server config; graceful shutdown on SIGINT/SIGTERM.
- Errors: no panics in normal flow.
- Concurrency: protect hot-reload; reads should not block long.
- Benchmarks: at least one `BenchmarkShortestPath_*` on a synthetic graph.

---

## 5) Sample Cases (must pass)
With the seed graph:
- Distance A-B-C = **9**
- Distance A-D = **5**
- Distance A-D-C = **13**
- Distance A-E-B-C-D = **22**
- Distance A-E-D → **NO SUCH ROUTE**
- Trips C→C with max 3 stops = **2** (`C-D-C`, `C-E-B-C`)
- Trips A→C with exactly 4 stops = **3** (`A-B-C-D-C`, `A-D-C-D-C`, `A-D-E-B-C`)
- Shortest A→C distance = **9**
- Shortest B→B distance = **9**
- Trips C→C with distance < 30 = **7**

(You may add more tests; document any interpretation choices.)

---

## 6) Hints
- Prefer iterative bounded DFS for constrained route counts; Dijkstra for shortest paths.
- Prune: stop when distance > `maxDistance` or stops > `maxStops`.
- For large graphs, use adjacency lists and minimize allocations in hot loops.

---

## 7) Example curl (put in README)
```bash
# load graph
curl -s -X POST localhost:8080/admin/graph \
  -H 'Content-Type: text/plain' \
  --data 'AB5, BC4, CD8, DC8, DE6, AD5, CE2, EB3, AE7'

# fixed route distance
curl -s -X POST localhost:8080/routes/distance \
  -H 'Content-Type: application/json' \
  -d '{"path":["A","B","C"]}'

# shortest path
curl -s 'localhost:8080/routes/shortest?from=B&to=B'
