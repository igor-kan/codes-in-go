# Golomb Ruler Branch-and-Bound Optimizer (`golomb_ruler_branch_go_d64`)

> Category: **Combinatorial Optimization** | Language: **Go 1.22+**

## Overview

Searches for the shortest Golomb ruler with a requested number of marks by placing each mark above the previous one, rejecting repeated pairwise differences, and pruning branches whose minimal completion cannot beat the incumbent.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `Exponential depth-first search with distinct-difference pruning and length bounds` |
| **Space Complexity** | `O(n) mark stack plus O(n^2) difference set` |

## Mathematical & Safety Invariants

- All pairwise differences of the reported marks are distinct.
- Marks are strictly increasing and begin at zero.
- For small orders the reported length matches the known optimum.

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
go test -v ./src/modules/golomb_ruler_branch_go_d64
```

---
© 2026 Igor Kan
