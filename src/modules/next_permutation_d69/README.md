# Lexicographic Next Permutation Stepper (`next_permutation_d69`)

> Category: **Combinatorics** | Language: **Go 1.22+**

## Overview

Produces the immediate lexicographic successor of a sequence by locating the rightmost ascent, swapping the pivot with the smallest larger suffix value, and reversing the now-descending suffix.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(n) pivot find, suffix reversal, and successor swap` |
| **Space Complexity** | `O(n) copied output slice` |

## Mathematical & Safety Invariants

- The output is a permutation of the input multiset.
- The output is lexicographically greater than the input exactly when the change flag is true.
- A fully descending sequence reports no successor and is returned unchanged.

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
go test -v ./src/modules/next_permutation_d69
```

---
© 2026 Igor Kan
