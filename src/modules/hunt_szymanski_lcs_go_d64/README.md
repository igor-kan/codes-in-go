# Hunt-Szymanski Longest Common Subsequence (`hunt_szymanski_lcs_go_d64`)

> Category: **Dynamic Programming** | Language: **Go 1.22+**

## Overview

Computes a longest common subsequence by listing every matching index pair in descending right-sequence order, running a strict patience longest-increasing-subsequence pass over those indices, and back-tracking predecessor links into an actual common subsequence.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O((r + n) log n) patience refinement over r matching index pairs` |
| **Space Complexity** | `O(r) match and predecessor buffers` |

## Mathematical & Safety Invariants

- The returned sequence is a subsequence of both input sequences.
- Its length equals the quadratic dynamic-programming LCS optimum.
- Equal inputs yield the whole input as the returned sequence.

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
go test -v ./src/modules/hunt_szymanski_lcs_go_d64
```

---
© 2026 Igor Kan
