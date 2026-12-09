# Bidirectional Kadane Maximum Circular Subarray Engine (`max_circular_subarray_go_d68`)

> Category: **Dynamic Programming** | Language: **Go 1.22+**

## Overview

Computes the maximum sum over all non-empty circular subarrays by combining the best linear Kadane window with the total sum minus the minimum linear window, guarding the all-negative case where the wrap-around window would be empty.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(n) simultaneous maximum and minimum Kadane scans` |
| **Space Complexity** | `O(1) auxiliary scalars` |

## Mathematical & Safety Invariants

- The reported value is at least the maximum single element of the array.
- A wrap-around candidate is used only when it strictly beats the best linear window.
- All-negative input reports its largest element without wrapping.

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
go test -v ./src/modules/max_circular_subarray_go_d68
```

---
© 2026 Igor Kan
