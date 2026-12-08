# Maximum Sum Subrectangle 2D Kadane Engine (`max_subrectangle_go_d67`)

> Category: **Dynamic Programming** | Language: **Go 1.22+**

## Overview

Finds the maximum total over every axis-aligned subrectangle of an integer matrix by compressing each pair of row boundaries into a one-dimensional column sum and running Kadane's linear scan to recover the best row band and column interval.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(rows^2 * cols) row-band compression with a linear Kadane column scan` |
| **Space Complexity** | `O(cols) compressed column accumulation buffer` |

## Mathematical & Safety Invariants

- The reported sum equals the total of the returned rectangle.
- The returned rectangle is non-empty and lies inside the matrix bounds.
- No alternative axis-aligned subrectangle has a strictly larger total.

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
go test -v ./src/modules/max_subrectangle_go_d67
```

---
© 2026 Igor Kan
