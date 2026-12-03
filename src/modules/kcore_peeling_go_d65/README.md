# Bucketed Degeneracy Peeling k-Core Decomposer (`kcore_peeling_go_d65`)

> Category: **Graph Algorithms** | Language: **Go 1.22+**

## Overview

Computes core numbers for every vertex by repeatedly removing a currently minimum-degree vertex through a lazy binary heap and decrementing only neighbours whose residual degree exceeds the removed vertex core number.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O((V + E) log V) lazy-heap peeling with stale-entry rejection` |
| **Space Complexity** | `O(V + E) adjacency, degree, removed, core, and count arrays` |

## Mathematical & Safety Invariants

- A vertex core number never exceeds its original degree.
- For every k the vertices with core number at least k induce a subgraph of minimum degree at least k.
- The reported maximum core equals the largest index with a nonzero core-count entry.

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
go test -v ./src/modules/kcore_peeling_go_d65
```

---
© 2026 Igor Kan
