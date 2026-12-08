# Degree-Oriented Triangle Counting Engine (`triangle_count_go_d67`)

> Category: **Graph Algorithms** | Language: **Go 1.22+**

## Overview

Counts every triangle of an undirected simple graph by orienting each edge from the lower-degree endpoint to the higher-degree endpoint, intersecting forward adjacency sets so each triangle is discovered exactly once, and reporting both the total and the per-vertex incidence counts.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(sum over oriented edges of out-degree products) after degree ordering` |
| **Space Complexity** | `O(V + E) deduplicated adjacency plus O(V) incidence counters` |

## Mathematical & Safety Invariants

- Every triangle of the graph is counted exactly once by the degree orientation.
- The total triangle count equals one third of the sum of per-vertex incidence counts.
- Duplicate edges and self loops never change the triangle count.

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
go test -v ./src/modules/triangle_count_go_d67
```

---
© 2026 Igor Kan
