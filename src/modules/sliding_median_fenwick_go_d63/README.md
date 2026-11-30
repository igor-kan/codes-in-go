# Coordinate-Compressed Fenwick Sliding Median Tracker (`sliding_median_fenwick_go_d63`)

> Category: **Streaming Statistics** | Language: **Go 1.22+**

## Overview

Tracks the exact median of every fixed-width sliding window by coordinate-compressing all observations, indexing multiplicities in a Fenwick tree, and selecting the lower and upper middle ranks in logarithmic time.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(N log N) build plus O(log N) add/remove and order-statistic query per slide` |
| **Space Complexity** | `O(N) compressed ranks and Fenwick counters` |

## Mathematical & Safety Invariants

- Every reported median equals the median of that window when sorted independently.
- Fenwick multiplicities always sum to the active window width.
- Ranks are stable because compression is computed once over the full sequence.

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
go test -v ./src/modules/sliding_median_fenwick_go_d63
```

---
© 2026 Igor Kan
