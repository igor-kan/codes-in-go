# Two-State Maximum Product Subarray Engine (`max_product_subarray_d69`)

> Category: **Arrays** | Language: **Go 1.22+**

## Overview

Finds the largest product of any non-empty contiguous subarray by tracking both the running maximum and the running minimum product, because a very negative prefix flips into the optimum when multiplied by the next negative value.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(n) single pass tracking running maximum and minimum products` |
| **Space Complexity** | `O(1) auxiliary scalars` |

## Mathematical & Safety Invariants

- The reported value is at least the largest single element of the input.
- An all-zero input reports zero rather than an empty product.
- Reversing the input never changes the reported maximum product.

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
go test -v ./src/modules/max_product_subarray_d69
```

---
© 2026 Igor Kan
