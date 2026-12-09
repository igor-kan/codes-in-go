# Patience Sorting Longest Increasing Subsequence Engine (`patience_lis_go_d68`)

> Category: **Dynamic Programming** | Language: **Go 1.22+**

## Overview

Computes the longest strictly increasing subsequence length by maintaining the patience-sorting pile tops, replacing the first tail not smaller than each value through a hand-written lower-bound search.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(n log n) binary-searched pile placement` |
| **Space Complexity** | `O(n) minimal tail array` |

## Mathematical & Safety Invariants

- The tail array is strictly increasing at every step.
- The final tail array length equals an independent quadratic dynamic-program length.
- An empty input yields length zero and a non-decreasing input yields the full length.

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
go test -v ./src/modules/patience_lis_go_d68
```

---
© 2026 Igor Kan
