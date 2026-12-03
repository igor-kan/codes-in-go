# Pivot Bron-Kerbosch Maximal Clique Enumerator (`bron_kerbosch_cliques_go_d65`)

> Category: **Combinatorial Search** | Language: **Go 1.22+**

## Overview

Enumerates every maximal clique of an undirected graph with the pivot Bron-Kerbosch recursion, choosing the pivot that maximizes neighbours inside the candidate set and carrying explicit excluded sets to prune non-maximal branches.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(3^(V/3)) worst-case pivot branching with adjacency-matrix intersections` |
| **Space Complexity** | `O(V^2) adjacency matrix plus recursion and clique output` |

## Mathematical & Safety Invariants

- Every reported clique is a complete subgraph with all pairwise edges present.
- Every reported clique is maximal because no vertex outside it is adjacent to all of its members.
- The reported maximum size equals the largest clique size over all reported cliques.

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
go test -v ./src/modules/bron_kerbosch_cliques_go_d65
```

---
© 2026 Igor Kan
