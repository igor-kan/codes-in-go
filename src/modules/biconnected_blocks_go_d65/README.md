# Tarjan Edge-Stack Biconnected Component Partitioner (`biconnected_blocks_go_d65`)

> Category: **Graph Algorithms** | Language: **Go 1.22+**

## Overview

Partitions the edges of an undirected graph into vertex-biconnected blocks with a Tarjan low-link depth-first search that pushes tree and back edges onto a stack and pops a block whenever a child low-link reaches its parent discovery time, also reporting articulation vertices.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(V + E) single depth-first pass with low-link values and an explicit edge stack` |
| **Space Complexity** | `O(V + E) discovery, low-link, articulation, and block storage` |

## Mathematical & Safety Invariants

- Every input edge occurs in exactly one reported block.
- A vertex is reported as an articulation point exactly when deleting it increases the number of connected components.
- Two distinct blocks share at most one vertex.

## Module Architecture

| File | Lifecycle Role |
| :--- | :--- |
| `types.go` | Stage 01 |
| `errors.go` | Stage 02 |
| `interface.go` | Stage 03 |
| `core.go` | Stage 04 |
| `validation.go` | Stage 05 |
| `fast_path.go` | Stage 06 |
| `concurrent.go` | Stage 07 |
| `invariants.go` | Stage 08 |
| `unit_test.go` | Stage 09 |
| `property_test.go` | Stage 10 |
| `benchmark_test.go` | Stage 11 |
| `README.md` | Stage 12 |

## Verification & Execution Example

```text
go test -v ./src/modules/biconnected_blocks_go_d65
```

---
© 2026 Igor Kan
