# Zeckendorf Greedy Fibonacci Numeral Engine (`zeckendorf_go_d67`)

> Category: **Combinatorics** | Language: **Go 1.22+**

## Overview

Builds the ascending Fibonacci table and represents every non-negative integer as a sum of pairwise non-consecutive Fibonacci numbers by subtracting the largest usable term at each step, exposing the ascending index vector and the reconstructed total.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(log n) Fibonacci table construction plus one greedy scan per query` |
| **Space Complexity** | `O(log n) Fibonacci values and digit buffer` |

## Mathematical & Safety Invariants

- The chosen Fibonacci indices are pairwise non-consecutive.
- The sum of the chosen Fibonacci values recovers the input integer exactly.
- The representation of zero is the empty index vector with total zero.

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
go test -v ./src/modules/zeckendorf_go_d67
```

---
© 2026 Igor Kan
