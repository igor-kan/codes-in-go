# In-Place Cycle Sort Permutation Sorter (`cycle_sort_go_d67`)

> Category: **Sorting** | Language: **Go 1.22+**

## Overview

Sorts a slice of integers in place by walking each cycle of the permutation that sends every element to its final rank, rotating the cycle members into position so the algorithm performs the theoretically minimal number of writes while tolerating duplicates.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(n^2) worst-case rank scan with the minimal number of element writes` |
| **Space Complexity** | `O(1) auxiliary storage` |

## Mathematical & Safety Invariants

- The output slice is sorted in non-decreasing order.
- The output is a permutation of the input multiset.
- Already ordered input produces zero writes.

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
go test -v ./src/modules/cycle_sort_go_d67
```

---
© 2026 Igor Kan
