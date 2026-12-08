# Liang-Barsky Parametric Line Clipper (`liang_barsky_clip_go_d66`)

> Category: **Computational Geometry** | Language: **Go 1.22+**

## Overview

Clips a line segment against an axis-aligned rectangle by intersecting the segment parameter interval with four half-plane constraints, returning the trimmed endpoints or reporting that the segment misses the rectangle entirely.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(1) four half-plane parametric interval intersections per segment` |
| **Space Complexity** | `O(1) scalar state for the clip parameters` |

## Mathematical & Safety Invariants

- Every returned endpoint lies inside the closed clipping rectangle.
- The returned endpoints remain collinear with the input segment and preserve its direction.
- The clipper reports a miss exactly when the segment parameter interval has no intersection with the rectangle.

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
go test -v ./src/modules/liang_barsky_clip_go_d66
```

---
© 2026 Igor Kan
