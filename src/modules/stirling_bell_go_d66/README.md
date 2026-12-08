# Stirling Number and Bell Number Engine (`stirling_bell_go_d66`)

> Category: **Combinatorics** | Language: **Go 1.22+**

## Overview

Computes Stirling numbers of the second kind by subset-partition recurrence, unsigned Stirling numbers of the first kind by cycle recurrence, and Bell numbers as row sums, exposing both point queries and triangular tables.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(n * k) rolling-row recurrences for both Stirling kinds and O(n^2) Bell accumulation` |
| **Space Complexity** | `O(k) rolling rows plus O(n^2) triangle storage when requested` |

## Mathematical & Safety Invariants

- The second-kind number S(n,k) counts partitions of an n-element set into k nonempty unlabeled blocks.
- The unsigned first-kind number c(n,k) counts permutations of n elements with exactly k cycles and its row sum equals n factorial.
- The Bell number B(n) equals the sum over k of S(n,k) and satisfies the binomial convolution recurrence.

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
go test -v ./src/modules/stirling_bell_go_d66
```

---
© 2026 Igor Kan
