# Karp Minimum Mean Weight Cycle Solver (`karp_min_mean_cycle_go_d63`)

> Category: **Graph Optimization** | Language: **Go 1.22+**

## Overview

Computes the minimum mean weight over all directed cycles using Karp's dynamic program of shortest exact-length walks and the max-difference ratio formula.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(V * E) dynamic program over exact walk lengths` |
| **Space Complexity** | `O(V^2) walk-length table` |

## Mathematical & Safety Invariants

- The returned mean equals the minimum cycle weight divided by its length.
- A DAG admits no cycle, so the solver reports absence instead of a spurious mean.
- Shifting every edge weight by c shifts the optimal mean by exactly c.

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
go test -v ./src/modules/karp_min_mean_cycle_go_d63
```

---
© 2026 Igor Kan
