# Andrew Monotone Chain Convex Hull Builder (`andrew_monotone_hull_go_d64`)

> Category: **Computational Geometry** | Language: **Go 1.22+**

## Overview

Computes the counter-clockwise convex hull of planar integer points with Andrew's monotone chain, removing duplicates and collinear boundary points while exposing a shoelace doubled-area helper.

## Complexity Guarantees

| Metric | Asymptotic Bound |
| :--- | :--- |
| **Time Complexity** | `O(n log n) sort plus O(n) lower and upper monotone chain scans` |
| **Space Complexity** | `O(n) sorted point buffer and hull output` |

## Mathematical & Safety Invariants

- Hull vertices are returned in counter-clockwise order starting at the lowest-leftmost point.
- Every input point lies inside or on the returned hull polygon.
- Collinear boundary points and duplicates are excluded from the hull.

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
go test -v ./src/modules/andrew_monotone_hull_go_d64
```

---
© 2026 Igor Kan
