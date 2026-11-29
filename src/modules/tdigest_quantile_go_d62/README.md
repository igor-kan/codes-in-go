# Merging t-Digest Quantile Sketch with Arcsine Scale (`tdigest_quantile_go_d62`)

> Category: **Streaming Sketches** | Language: **Go 1.22+**

## Overview

Accumulates a one-pass quantile sketch as weighted centroids, compressing them with the arcsine scale function so tails retain high resolution while the centroid count stays bounded.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(log C) centroid merge over C centroids per compression, O(C) quantile query` |
| **Space Complexity** | `O(compression) centroids` |

## Mathematical & Safety Invariants

- Every reported quantile lies within the observed minimum and maximum.
- Quantiles are nondecreasing in the requested probability.
- Merging two sketches preserves the total observation count.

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
go test -v ./src/modules/tdigest_quantile_go_d62
```

---
© 2026 Igor Kan
