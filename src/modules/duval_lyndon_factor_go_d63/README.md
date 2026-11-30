# Duval Linear Lyndon Word Factorization (`duval_lyndon_factor_go_d63`)

> Category: **String Algorithms** | Language: **Go 1.22+**

## Overview

Factors an arbitrary byte string into non-increasing Lyndon words with Duval's linear-time algorithm, reporting each factor's half-open source range.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(n) single pass with two indices and no backtracking` |
| **Space Complexity** | `O(1) auxiliary space excluding output` |

## Mathematical & Safety Invariants

- Concatenating the factors reproduces the original string exactly.
- Each factor is strictly smaller than all of its proper rotations.
- The factor sequence is non-increasing in lexicographic order.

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
go test -v ./src/modules/duval_lyndon_factor_go_d63
```

---
© 2026 Igor Kan
