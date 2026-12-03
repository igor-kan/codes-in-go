# Heavy-Light Tree Decomposition Path Sum Engine (`heavy_light_paths_go_d65`)

> Category: **Tree Data Structures** | Language: **Go 1.22+**

## Overview

Decomposes a rooted tree into heavy chains with an iterative size pass and assigns contiguous heavy-first positions so that path sums and subtree sums become segment-tree range queries with logarithmic chain crossings.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(log^2 N) per path or subtree query after an O(N) decomposition pass` |
| **Space Complexity** | `O(N) parent, depth, size, heavy-child, head, and segment arrays` |

## Mathematical & Safety Invariants

- Heavy-child positions are contiguous along every chain and each subtree occupies one contiguous position range.
- The sum over any path equals the sum of the accumulated chain segments.
- The heavy child of a node is a child whose subtree size is at least half the node subtree size when such a child exists.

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
go test -v ./src/modules/heavy_light_paths_go_d65
```

---
© 2026 Igor Kan
